package domain

import "time"

type ProductRef struct {
	ID          string
	ModelNumber string
	URL         string
	Features    []string
	Tags        []string
}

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
	Features    []Feature
	Keywords    []string
	Coordinates []Coordinate
	Rating      RatingSummary
	Reviews     []Review

	Notes     []string
	CrawledAt time.Time
}

type Price struct {
	Current  int
	Standard int
}

func (p Price) OnSale() bool { return p.Current > 0 && p.Current < p.Standard }

type SizeStock struct {
	Size      string
	InStock   bool
	Available int
}

type SizeChart struct {
	Sizes        []string
	Measurements []Measurement
}

type Measurement struct {
	Name   string
	Values []string
}

func (c SizeChart) Empty() bool { return len(c.Sizes) == 0 || len(c.Measurements) == 0 }

type Feature struct {
	Name        string
	Description string
}

type Description struct {
	Title    string
	Subtitle string
	Text     string
	Bullets  []string
}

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
