// Package adidas turns the adidas.jp JSON APIs into domain products.
package adidas

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/saadrupai/com-crawler/internal/domain"
)

// Getter fetches a site-relative path and decodes its JSON body.
// The browser client implements it; tests use a fake.
type Getter interface {
	GetJSON(ctx context.Context, path string, v any) error
}

type Config struct {
	BaseURL    string
	Category   string // listing query, e.g. "メンズ-ウェア・服"
	MaxReviews int    // per product; 0 means none
}

type Source struct {
	get Getter
	cfg Config
}

func NewSource(g Getter, cfg Config) *Source {
	return &Source{get: g, cfg: cfg}
}

// List walks the category listing until it has limit unique products
// or runs out of pages.
func (s *Source) List(ctx context.Context, limit int) ([]domain.ProductRef, error) {
	var refs []domain.ProductRef
	seen := map[string]bool{}

	for start := 0; len(refs) < limit; {
		var res listingResponse
		path := fmt.Sprintf("/api/plp/content-engine?query=%s&start=%d", url.QueryEscape(s.cfg.Category), start)
		if err := s.get.GetJSON(ctx, path, &res); err != nil {
			return refs, fmt.Errorf("listing at %d: %w", start, err)
		}

		items := res.Raw.ItemList.Items
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			if it.ProductID == "" || seen[it.ProductID] {
				continue
			}
			seen[it.ProductID] = true
			refs = append(refs, mapListingItem(s.cfg.BaseURL, it))
		}

		start += len(items)
		if start >= res.Raw.ItemList.Count {
			break
		}
	}

	if len(refs) > limit {
		refs = refs[:limit]
	}
	return refs, nil
}

// Product collects one product. The product endpoint is required; sizes,
// size chart, ratings and reviews are optional and recorded in Notes when
// missing. A block from the site always aborts.
func (s *Source) Product(ctx context.Context, ref domain.ProductRef) (domain.Product, error) {
	var pr productResponse
	if err := s.get.GetJSON(ctx, "/api/products/"+url.PathEscape(ref.ID), &pr); err != nil {
		return domain.Product{}, fmt.Errorf("product %s: %w", ref.ID, err)
	}
	p := mapProduct(s.cfg.BaseURL, ref, pr)

	optional := []struct {
		name string
		run  func() error
	}{
		{"sizes", func() error { return s.sizes(ctx, &p) }},
		{"size chart", func() error { return s.sizeChart(ctx, &p, pr.AttributeList.SizeChartID) }},
		{"ratings", func() error { return s.ratings(ctx, &p) }},
		{"reviews", func() error { return s.reviews(ctx, &p) }},
	}
	for _, part := range optional {
		err := part.run()
		if errors.Is(err, domain.ErrBlocked) || ctx.Err() != nil {
			return domain.Product{}, fmt.Errorf("product %s %s: %w", ref.ID, part.name, err)
		}
		if err != nil {
			p.Notes = append(p.Notes, fmt.Sprintf("%s: %v", part.name, err))
		}
	}
	return p, nil
}

func (s *Source) sizes(ctx context.Context, p *domain.Product) error {
	var r availabilityResponse
	if err := s.get.GetJSON(ctx, "/api/products/"+url.PathEscape(p.ID)+"/availability", &r); err != nil {
		return err
	}
	p.Sizes = mapAvailability(r)
	return nil
}

func (s *Source) sizeChart(ctx context.Context, p *domain.Product, chartID string) error {
	if chartID == "" {
		return errors.New("no size chart for this product")
	}
	var r sizeChartResponse
	path := fmt.Sprintf("/size-chart/api/size-chart/%s?locale=ja_JP&productId=%s", url.PathEscape(chartID), url.QueryEscape(p.ID))
	if err := s.get.GetJSON(ctx, path, &r); err != nil {
		return err
	}
	p.SizeChart = mapSizeChart(r)
	if p.SizeChart.Empty() {
		return errors.New("size chart has no garment measurements")
	}
	return nil
}

func (s *Source) ratings(ctx context.Context, p *domain.Product) error {
	if p.ModelNumber == "" {
		return errors.New("no model number")
	}
	var r ratingsResponse
	path := "/api/models/" + url.PathEscape(p.ModelNumber) + "/ratings?bazaarVoiceLocale=ja_JP"
	if err := s.get.GetJSON(ctx, path, &r); err != nil {
		return err
	}
	p.Rating = mapRatings(r)
	return nil
}

const reviewPageSize = 20

func (s *Source) reviews(ctx context.Context, p *domain.Product) error {
	if s.cfg.MaxReviews <= 0 || p.ModelNumber == "" {
		return nil
	}
	for offset := 0; offset < s.cfg.MaxReviews; offset += reviewPageSize {
		n := min(reviewPageSize, s.cfg.MaxReviews-offset)
		path := fmt.Sprintf("/api/models/%s/reviews?bazaarVoiceLocale=ja_JP&includeLocales=ja%%2A&limit=%d&offset=%d&sort=newest",
			url.PathEscape(p.ModelNumber), n, offset)

		var r reviewsResponse
		if err := s.get.GetJSON(ctx, path, &r); err != nil {
			return err
		}
		p.Reviews = append(p.Reviews, mapReviews(r)...)
		if len(r.Reviews) < n || offset+len(r.Reviews) >= r.TotalResults {
			break
		}
	}
	return nil
}
