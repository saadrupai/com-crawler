// Package browser fetches JSON through a real Chrome tab.
//
// adidas.jp sits behind Akamai, which rejects plain HTTP clients. Running the
// requests as same-origin fetch() calls inside a normal browser session is the
// simplest reliable transport, and keeps the rest of the code unaware of it.
package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/time/rate"

	"github.com/saadrupai/com-crawler/internal/domain"
)

type Config struct {
	BaseURL    string
	Headless   bool
	RatePerSec float64
	MaxRetries int
	Timeout    time.Duration
	Warmup     time.Duration
}

type Client struct {
	cfg     Config
	ctx     context.Context
	cancel  context.CancelFunc
	limiter *rate.Limiter
}

// New starts Chrome and opens BaseURL so later fetches share its origin and cookies.
func New(ctx context.Context, cfg Config) (*Client, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", cfg.Headless),
		chromedp.WindowSize(1280, 900),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	tabCtx, cancelTab := chromedp.NewContext(allocCtx)

	c := &Client{
		cfg:     cfg,
		ctx:     tabCtx,
		cancel:  func() { cancelTab(); cancelAlloc() },
		limiter: rate.NewLimiter(rate.Limit(cfg.RatePerSec), 1),
	}

	// Load the home page like a normal visit and let its scripts settle
	// before any API call, otherwise the first requests are rejected.
	if _, err := chromedp.Run(tabCtx, chromedp.Navigate(cfg.BaseURL)); err != nil {
		c.Close()
		return nil, fmt.Errorf("open %s: %w", cfg.BaseURL, err)
	}
	select {
	case <-time.After(cfg.Warmup):
	case <-ctx.Done():
		c.Close()
		return nil, ctx.Err()
	}
	return c, nil
}

func (c *Client) Close() { c.cancel() }

type fetchResult struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
}

const fetchJS = `fetch(%q, {headers: {"Accept": "application/json"}})
  .then(async r => ({status: r.status, body: await r.text()}))`

// GetJSON requests path (relative to BaseURL) and decodes the JSON body into v.
// It retries transient failures with exponential backoff.
func (c *Client) GetJSON(ctx context.Context, path string, v any) error {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<attempt) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		res, err := c.fetch(ctx, path)
		if err != nil {
			lastErr = err
			continue
		}

		switch {
		case res.Status == http.StatusOK:
			if err := json.Unmarshal([]byte(res.Body), v); err != nil {
				return fmt.Errorf("decode %s: %w", path, err)
			}
			return nil
		case res.Status == http.StatusNotFound:
			return fmt.Errorf("%s: %w", path, domain.ErrNotFound)
		case res.Status == http.StatusForbidden:
			return fmt.Errorf("%s: %w", path, domain.ErrBlocked)
		case res.Status == http.StatusTooManyRequests || res.Status >= 500:
			lastErr = fmt.Errorf("%s: status %d", path, res.Status)
		default:
			return fmt.Errorf("%s: unexpected status %d", path, res.Status)
		}
	}
	return fmt.Errorf("giving up after %d attempts: %w", c.cfg.MaxRetries+1, lastErr)
}

func (c *Client) fetch(ctx context.Context, path string) (fetchResult, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return fetchResult{}, err
	}

	runCtx, cancel := context.WithTimeout(c.ctx, c.cfg.Timeout)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()

	res, err := chromedp.Run(runCtx,
		chromedp.Evaluate[fetchResult](fmt.Sprintf(fetchJS, path), chromedp.EvalAwaitPromise))
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return res, fmt.Errorf("fetch %s: timeout", path)
		}
		return res, fmt.Errorf("fetch %s: %w", path, err)
	}
	return res, nil
}
