package adidas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/saadrupai/com-crawler/internal/domain"
)

const base = "https://www.adidas.jp"

type fakeGetter struct {
	routes map[string]string
	errs   map[string]error
	calls  []string
}

func (f *fakeGetter) GetJSON(_ context.Context, path string, v any) error {
	f.calls = append(f.calls, path)
	for prefix, err := range f.errs {
		if strings.HasPrefix(path, prefix) {
			return err
		}
	}

	best := ""
	for prefix := range f.routes {
		if strings.HasPrefix(path, prefix) && len(prefix) > len(best) {
			best = prefix
		}
	}
	if best == "" {
		return fmt.Errorf("%s: %w", path, domain.ErrNotFound)
	}
	b, err := os.ReadFile(filepath.Join("testdata", f.routes[best]))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func fullProductRoutes() map[string]string {
	return map[string]string{
		"/api/products/KE3538":              "product.json",
		"/api/products/KE3538/availability": "availability.json",
		"/size-chart/api/size-chart/":       "sizechart.json",
		"/api/models/DB785/ratings":         "ratings.json",
		"/api/models/DB785/reviews":         "reviews.json",
	}
}

var ref = domain.ProductRef{
	ID:          "KE3538",
	ModelNumber: "DB785",
	URL:         base + "/スリーストライプス-tシャツ/KE3538.html",
	Tags:        []string{"ウェア・服", "ライフスタイル", "Tシャツ"},
}

func TestProduct_MapsAllParts(t *testing.T) {
	g := &fakeGetter{routes: fullProductRoutes()}
	src := NewSource(g, Config{BaseURL: base, MaxReviews: 50})

	p, err := src.Product(context.Background(), ref)
	if err != nil {
		t.Fatalf("Product: %v", err)
	}

	if p.Name != "スリーストライプス Tシャツ" || p.ModelNumber != "DB785" || p.URL != ref.URL {
		t.Errorf("identity fields wrong: %+v", p)
	}
	if want := []string{"オリジナルス", "ウェア・服", "Tシャツ"}; !reflect.DeepEqual(p.Breadcrumbs, want) {
		t.Errorf("breadcrumbs = %v, want %v", p.Breadcrumbs, want)
	}
	if p.Price != (domain.Price{Current: 4290, Standard: 5500}) || !p.Price.OnSale() {
		t.Errorf("price = %+v", p.Price)
	}
	if len(p.Images) != 2 {
		t.Errorf("want 2 images (video skipped), got %v", p.Images)
	}
	if !strings.HasPrefix(p.Description.Text, "クラシックなデザイン。") || len(p.Description.Bullets) != 3 {
		t.Errorf("description = %+v", p.Description)
	}
	wantCoord := []domain.Coordinate{{
		ProductID: "KE3571", Name: "スプリンター ショーツ", Price: 6589,
		ImageURL: "https://assets.adidas.com/i/KE3571.jpg",
		URL:      base + "/スプリンター-ショーツ/KE3571.html",
	}}
	if !reflect.DeepEqual(p.Coordinates, wantCoord) {
		t.Errorf("coordinates = %+v", p.Coordinates)
	}
	if want := []string{"ウェア・服", "Tシャツ", "ライフスタイル", "オリジナルス", "クライマクール", "ブラック"}; !reflect.DeepEqual(p.Keywords, want) {
		t.Errorf("keywords = %v, want %v", p.Keywords, want)
	}
	wantFeat := []domain.Feature{{
		Name:        "クライマクール",
		Description: "汗を吸収・発散させるクライマクールテクノロジー搭載の生地が、涼しくドライな着心地を保つ。",
	}}
	if !reflect.DeepEqual(p.Features, wantFeat) {
		t.Errorf("features = %+v", p.Features)
	}
	if len(p.Notes) != 0 {
		t.Errorf("unexpected notes: %v", p.Notes)
	}
}

func TestMapFeatures_FallsBackToListingCodes(t *testing.T) {
	got := mapFeatures(domain.ProductRef{Features: []string{"heat_rdy"}}, productResponse{})
	if len(got) != 1 || got[0].Name != "heat_rdy" || got[0].Description != "" {
		t.Errorf("got %+v", got)
	}
}

func TestProduct_SizesAndChartKeepOrder(t *testing.T) {
	g := &fakeGetter{routes: fullProductRoutes()}
	p, err := NewSource(g, Config{BaseURL: base}).Product(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}

	wantSizes := []domain.SizeStock{
		{Size: "J/S", InStock: true, Available: 15},
		{Size: "J/M", InStock: false, Available: 0},
		{Size: "J/L", InStock: true, Available: 3},
	}
	if !reflect.DeepEqual(p.Sizes, wantSizes) {
		t.Errorf("sizes = %+v", p.Sizes)
	}

	want := domain.SizeChart{
		Sizes: []string{"J/S", "J/M", "J/L"},
		Measurements: []domain.Measurement{
			{Name: "胸囲", Values: []string{"93cm", "98cm", "100cm"}},

			{Name: "うしろ着丈", Values: []string{"70cm", "71cm", ""}},
		},
	}
	if !reflect.DeepEqual(p.SizeChart, want) {
		t.Errorf("size chart = %+v", p.SizeChart)
	}
}

func TestProduct_RatingsAndReviews(t *testing.T) {
	g := &fakeGetter{routes: fullProductRoutes()}
	p, err := NewSource(g, Config{BaseURL: base, MaxReviews: 50}).Product(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}

	r := p.Rating
	if r.Average != 4.8 || r.Count != 4111 || r.RecommendedPct != 98 {
		t.Errorf("rating summary = %+v", r)
	}
	if len(r.Aspects) != 2 || r.Aspects[0].Label != "フィット感" || r.Aspects[0].Average != 3.1 || r.Aspects[0].MinLabel != "タイト過ぎる" {
		t.Errorf("aspects = %+v", r.Aspects)
	}

	if len(p.Reviews) != 2 {
		t.Fatalf("want 2 reviews, got %d", len(p.Reviews))
	}
	first := p.Reviews[0]
	if first.ReviewerID != "harry" || first.Rating != 5 || !first.Recommended || first.HelpfulYes != 2 {
		t.Errorf("first review = %+v", first)
	}
	if want := time.Date(2026, 12, 14, 14, 11, 47, 0, time.UTC); !first.Date.Equal(want) {
		t.Errorf("date = %v, want %v", first.Date, want)
	}
}

func TestProduct_ReviewsDisabled(t *testing.T) {
	g := &fakeGetter{routes: fullProductRoutes()}
	p, err := NewSource(g, Config{BaseURL: base, MaxReviews: 0}).Product(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Reviews) != 0 {
		t.Errorf("reviews fetched while disabled")
	}
	for _, c := range g.calls {
		if strings.Contains(c, "/reviews") {
			t.Errorf("unexpected call %s", c)
		}
	}
}

func TestProduct_OptionalPartMissingIsNoted(t *testing.T) {
	routes := fullProductRoutes()
	delete(routes, "/size-chart/api/size-chart/")
	g := &fakeGetter{routes: routes}

	p, err := NewSource(g, Config{BaseURL: base}).Product(context.Background(), ref)
	if err != nil {
		t.Fatalf("missing size chart should not fail the product: %v", err)
	}
	if len(p.Notes) != 1 || !strings.HasPrefix(p.Notes[0], "size chart:") {
		t.Errorf("notes = %v", p.Notes)
	}
}

func TestProduct_BlockedAborts(t *testing.T) {
	g := &fakeGetter{
		routes: fullProductRoutes(),
		errs:   map[string]error{"/api/models/": domain.ErrBlocked},
	}
	_, err := NewSource(g, Config{BaseURL: base}).Product(context.Background(), ref)
	if !errors.Is(err, domain.ErrBlocked) {
		t.Fatalf("want ErrBlocked, got %v", err)
	}
}

func TestProduct_NotFound(t *testing.T) {
	g := &fakeGetter{routes: map[string]string{}}
	_, err := NewSource(g, Config{BaseURL: base}).Product(context.Background(), domain.ProductRef{ID: "HB9386"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestList_PagesDedupesAndLimits(t *testing.T) {
	g := &fakeGetter{routes: map[string]string{
		"/api/plp/content-engine?query=%E3%83%A1%E3%83%B3%E3%82%BA&start=0": "listing.json",
		"/api/plp/content-engine?query=%E3%83%A1%E3%83%B3%E3%82%BA&start=2": "listing_page2.json",
	}}
	src := NewSource(g, Config{BaseURL: base, Category: "メンズ"})

	refs, err := src.List(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range refs {
		ids = append(ids, r.ID)
	}
	if want := []string{"KE3538", "KE3571", "IX1234"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if refs[1].Features[0] != "AEROREADY" || refs[0].URL != base+"/スリーストライプス-tシャツ/KE3538.html" {
		t.Errorf("ref mapping wrong: %+v", refs[:2])
	}
	if len(refs[2].Tags) != 0 {
		t.Errorf("unknown attribute shape should be ignored, got %v", refs[2].Tags)
	}

	refs, _ = src.List(context.Background(), 1)
	if len(refs) != 1 {
		t.Errorf("limit not applied: %d", len(refs))
	}
}
