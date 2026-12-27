// Package domain holds the core entities of the crawler.
// It has no dependencies on transport, storage or output formats.
package domain

import "time"

// Product is one crawled product details page.
type Product struct {
	ID          string
	ModelNumber string
	URL         string
	Name        string
	Category    string
	Breadcrumbs []string
	Price       Price
	Images      []string
	Sizes       []SizeStock
	SizeChart   SizeChart
	Description Description
	Features    []string
	Keywords    []string
	Coordinates []Coordinate
	Rating      RatingSummary
	Reviews     []Review
	CrawledAt   time.Time
}

// Price is in Japanese yen, tax included.
type Price struct {
	Current  int
	Standard int
}

// OnSale reports whether the current price is below the standard price.
func (p Price) OnSale() bool { return p.Current > 0 && p.Current < p.Standard }

// SizeStock is one selectable size and whether it can be bought.
type SizeStock struct {
	Size      string
	InStock   bool
	Available int
}

// SizeChart keeps garment measurements as ordered data:
// Sizes[i] lines up with Measurements[n].Values[i].
type SizeChart struct {
	Sizes        []string
	Measurements []Measurement
}

// Measurement is one row of the size chart, e.g. chest or back length.
type Measurement struct {
	Name   string
	Values []string
}

// Empty reports whether the product has no size chart.
func (c SizeChart) Empty() bool { return len(c.Sizes) == 0 || len(c.Measurements) == 0 }

type Description struct {
	Title    string
	Subtitle string
	Text     string
	Bullets  []string
}

// Coordinate is a product suggested to complete the look.
type Coordinate struct {
	ProductID string
	Name      string
	Price     int
	ImageURL  string
	URL       string
}

type RatingSummary struct {
	Average        float64
	Count          int
	RecommendedPct int
	Aspects        []AspectRating
}

// AspectRating is a slider rating such as fit, length or comfort.
type AspectRating struct {
	Name     string
	Label    string
	Average  float64
	Range    int
	MinLabel string
	MaxLabel string
}

type Review struct {
	ID          string
	ReviewerID  string
	Date        time.Time
	Rating      int
	Title       string
	Text        string
	Recommended bool
	HelpfulYes  int
	HelpfulNo   int
}
