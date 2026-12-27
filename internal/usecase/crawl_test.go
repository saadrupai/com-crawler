package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/saadrupai/com-crawler/internal/domain"
)

type fakeSource struct {
	refs   []domain.ProductRef
	errs   map[string]error
	mu     sync.Mutex
	visits []string
}

func (f *fakeSource) List(_ context.Context, limit int) ([]domain.ProductRef, error) {
	return f.refs[:min(limit, len(f.refs))], nil
}

func (f *fakeSource) Product(_ context.Context, r domain.ProductRef) (domain.Product, error) {
	f.mu.Lock()
	f.visits = append(f.visits, r.ID)
	f.mu.Unlock()
	if err := f.errs[r.ID]; err != nil {
		return domain.Product{}, err
	}
	return domain.Product{ID: r.ID, Name: "name " + r.ID}, nil
}

type memStore struct {
	mu    sync.Mutex
	saved []domain.Product
}

func (m *memStore) Load() ([]domain.Product, error) {
	return append([]domain.Product(nil), m.saved...), nil
}
func (m *memStore) Save(p domain.Product) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = append(m.saved, p)
	return nil
}

func refs(n int) []domain.ProductRef {
	out := make([]domain.ProductRef, n)
	for i := range out {
		out[i] = domain.ProductRef{ID: fmt.Sprintf("P%02d", i)}
	}
	return out
}

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestRun_StopsAtTarget(t *testing.T) {
	src := &fakeSource{refs: refs(20)}
	store := &memStore{}

	res, err := NewCrawler(src, store, quiet, 3).Run(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Products) != 5 || len(store.saved) != 5 {
		t.Errorf("products=%d saved=%d, want 5", len(res.Products), len(store.saved))
	}
	for _, p := range res.Products {
		if p.CrawledAt.IsZero() {
			t.Errorf("%s has no crawl time", p.ID)
		}
	}
}

func TestRun_SkipsNotFoundAndCountsFailures(t *testing.T) {
	src := &fakeSource{refs: refs(6), errs: map[string]error{
		"P01": fmt.Errorf("gone: %w", domain.ErrNotFound),
		"P02": errors.New("bad json"),
	}}
	res, err := NewCrawler(src, &memStore{}, quiet, 1).Run(context.Background(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Products) != 4 || res.Skipped != 1 || res.Failed != 1 {
		t.Errorf("got products=%d skipped=%d failed=%d", len(res.Products), res.Skipped, res.Failed)
	}
}

func TestRun_BlockedStopsAndKeepsPartial(t *testing.T) {
	src := &fakeSource{refs: refs(10), errs: map[string]error{
		"P03": fmt.Errorf("p: %w", domain.ErrBlocked),
	}}
	store := &memStore{}
	res, err := NewCrawler(src, store, quiet, 1).Run(context.Background(), 10)
	if !errors.Is(err, domain.ErrBlocked) {
		t.Fatalf("want ErrBlocked, got %v", err)
	}
	if len(res.Products) != 3 || len(store.saved) != 3 {
		t.Errorf("want the 3 products before the block, got %d", len(res.Products))
	}
}

func TestRun_ResumesFromCheckpoint(t *testing.T) {
	store := &memStore{saved: []domain.Product{{ID: "P00"}, {ID: "P01"}}}
	src := &fakeSource{refs: refs(10)}

	res, err := NewCrawler(src, store, quiet, 1).Run(context.Background(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.Resumed != 2 || len(res.Products) != 4 {
		t.Errorf("resumed=%d products=%d", res.Resumed, len(res.Products))
	}
	for _, id := range src.visits {
		if id == "P00" || id == "P01" {
			t.Errorf("re-crawled %s", id)
		}
	}
}

func TestRun_CheckpointAlreadyComplete(t *testing.T) {
	store := &memStore{saved: []domain.Product{{ID: "A"}, {ID: "B"}, {ID: "C"}}}
	src := &fakeSource{}
	res, err := NewCrawler(src, store, quiet, 1).Run(context.Background(), 2)
	if err != nil || len(res.Products) != 2 || len(src.visits) != 0 {
		t.Errorf("err=%v products=%d visits=%d", err, len(res.Products), len(src.visits))
	}
}
