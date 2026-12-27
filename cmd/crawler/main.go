package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/saadrupai/com-crawler/internal/adapter/adidas"
	"github.com/saadrupai/com-crawler/internal/adapter/browser"
	"github.com/saadrupai/com-crawler/internal/adapter/checkpoint"
	"github.com/saadrupai/com-crawler/internal/adapter/xlsx"
	"github.com/saadrupai/com-crawler/internal/domain"
	"github.com/saadrupai/com-crawler/internal/usecase"
)

type options struct {
	baseURL    string
	category   string
	count      int
	workers    int
	rate       float64
	maxReviews int
	headless   bool
	out        string
	checkpoint string
	exportOnly bool
}

func main() {
	var o options
	flag.StringVar(&o.baseURL, "base-url", "https://www.adidas.jp", "shop origin")
	flag.StringVar(&o.category, "category", "メンズ-ウェア・服", "listing category to crawl")
	flag.IntVar(&o.count, "n", 250, "number of products to collect")
	flag.IntVar(&o.workers, "workers", 2, "concurrent product workers")
	flag.Float64Var(&o.rate, "rate", 1, "max requests per second")
	flag.IntVar(&o.maxReviews, "max-reviews", 50, "reviews to collect per product (0 to skip)")
	flag.BoolVar(&o.headless, "headless", false, "run Chrome without a window")
	flag.StringVar(&o.out, "out", "output/adidas_men.xlsx", "spreadsheet path")
	flag.StringVar(&o.checkpoint, "checkpoint", "output/checkpoint.jsonl", "resume file")
	flag.BoolVar(&o.exportOnly, "export-only", false, "only rebuild the spreadsheet from the checkpoint")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, o, log); err != nil {
		log.Error("crawl finished with error", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, o options, log *slog.Logger) error {
	store := checkpoint.New(o.checkpoint)

	if o.exportOnly {
		products, err := store.Load()
		if err != nil {
			return err
		}
		return export(o.out, products, log)
	}

	client, err := browser.New(ctx, browser.Config{
		BaseURL:    o.baseURL,
		Headless:   o.headless,
		RatePerSec: o.rate,
		MaxRetries: 3,
		Timeout:    30 * time.Second,
		Warmup:     5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer client.Close()

	src := adidas.NewSource(client, adidas.Config{BaseURL: o.baseURL, Category: o.category, MaxReviews: o.maxReviews})
	res, crawlErr := usecase.NewCrawler(src, store, log, o.workers).Run(ctx, o.count)
	log.Info("crawl done", "products", len(res.Products), "resumed", res.Resumed, "skipped", res.Skipped, "failed", res.Failed)

	if len(res.Products) > 0 {
		if err := export(o.out, res.Products, log); err != nil {
			return errors.Join(crawlErr, err)
		}
	}
	if errors.Is(crawlErr, domain.ErrBlocked) {
		return fmt.Errorf("%w; rerun later to resume from %s", crawlErr, o.checkpoint)
	}
	return crawlErr
}

func export(path string, products []domain.Product, log *slog.Logger) error {
	if err := xlsx.Export(path, products); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	log.Info("spreadsheet written", "path", path, "products", len(products))
	return nil
}
