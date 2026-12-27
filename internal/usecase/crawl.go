package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/saadrupai/com-crawler/internal/domain"
)

type Source interface {
	List(ctx context.Context, limit int) ([]domain.ProductRef, error)
	Product(ctx context.Context, ref domain.ProductRef) (domain.Product, error)
}

type Store interface {
	Load() ([]domain.Product, error)
	Save(domain.Product) error
}

type Crawler struct {
	src     Source
	store   Store
	log     *slog.Logger
	workers int
	now     func() time.Time
}

func NewCrawler(src Source, store Store, log *slog.Logger, workers int) *Crawler {
	return &Crawler{src: src, store: store, log: log, workers: max(1, workers), now: time.Now}
}

type Result struct {
	Products []domain.Product
	Resumed  int
	Skipped  int
	Failed   int
}

var errTargetReached = errors.New("target reached")

func (c *Crawler) Run(ctx context.Context, target int) (Result, error) {
	done, err := c.store.Load()
	if err != nil {
		return Result{}, fmt.Errorf("load checkpoint: %w", err)
	}
	res := Result{Products: done, Resumed: len(done)}
	if len(res.Products) >= target {
		res.Products = res.Products[:target]
		return res, nil
	}

	have := make(map[string]bool, len(done))
	for _, p := range done {
		have[p.ID] = true
	}

	refs, err := c.src.List(ctx, target+max(target/5, 10)+len(done))
	if err != nil {
		if len(refs) == 0 {
			return res, fmt.Errorf("list products: %w", err)
		}
		c.log.Warn("listing stopped early, continuing with what was listed", "listed", len(refs), "err", err)
	}

	todo := refs[:0:0]
	for _, r := range refs {
		if !have[r.ID] {
			todo = append(todo, r)
		}
	}
	c.log.Info("crawl starting", "target", target, "resumed", len(done), "to_visit", len(todo))

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	type outcome struct {
		ref domain.ProductRef
		p   domain.Product
		err error
	}
	jobs := make(chan domain.ProductRef)
	results := make(chan outcome)

	var wg sync.WaitGroup
	for range c.workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ref := range jobs {
				p, err := c.src.Product(ctx, ref)
				results <- outcome{ref, p, err}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, r := range todo {
			select {
			case jobs <- r:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()

	for o := range results {
		switch {
		case ctx.Err() != nil:
			continue
		case o.err == nil:
			o.p.CrawledAt = c.now()
			if err := c.store.Save(o.p); err != nil {
				cancel(fmt.Errorf("save checkpoint: %w", err))
				continue
			}
			res.Products = append(res.Products, o.p)
			c.log.Info("product saved", "id", o.p.ID, "progress", fmt.Sprintf("%d/%d", len(res.Products), target), "notes", len(o.p.Notes))
			if len(res.Products) >= target {
				cancel(errTargetReached)
			}
		case errors.Is(o.err, domain.ErrNotFound):
			res.Skipped++
			c.log.Info("product skipped, not found", "id", o.ref.ID)
		case errors.Is(o.err, domain.ErrBlocked):
			cancel(o.err)
		default:
			res.Failed++
			c.log.Warn("product failed", "id", o.ref.ID, "err", o.err)
		}
	}

	if cause := context.Cause(ctx); cause != nil && !errors.Is(cause, errTargetReached) {
		return res, fmt.Errorf("crawl stopped after %d products: %w", len(res.Products), cause)
	}
	return res, nil
}
