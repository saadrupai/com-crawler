package adidas

import (
	"math"
	"strings"
	"time"

	"github.com/saadrupai/com-crawler/internal/domain"
)

const linkCompleteTheLook = "complete-the-look"

func mapListingItem(baseURL string, it listingItem) domain.ProductRef {
	return domain.ProductRef{
		ID:          it.ProductID,
		ModelNumber: it.ModelID,
		URL:         absURL(baseURL, it.Link),
		Features:    it.EcomTechnologies,
		Tags:        unique(it.Category, it.Sport, it.ProductType),
	}
}

func mapProduct(baseURL string, ref domain.ProductRef, r productResponse) domain.Product {
	p := domain.Product{
		ID:          r.ID,
		ModelNumber: firstNonEmpty(r.ModelNumber, ref.ModelNumber),
		URL:         ref.URL,
		Name:        r.Name,
		Category:    strings.Join(r.AttributeList.Category, ", "),
		Price:       mapPrice(r.PricingInformation),
		Description: domain.Description{
			Title:    strings.TrimSpace(r.ProductDescription.Title),
			Subtitle: strings.TrimSpace(r.ProductDescription.Subtitle),
			Text:     strings.TrimSpace(r.ProductDescription.Text),
			Bullets:  r.ProductDescription.USPs,
		},
		Features: mapFeatures(ref, r),
		Keywords: mapKeywords(ref, r),
	}

	for _, b := range r.BreadcrumbList {
		if t := strings.TrimSpace(b.Text); t != "" {
			p.Breadcrumbs = append(p.Breadcrumbs, t)
		}
	}
	for _, v := range r.ViewList {
		if v.VideoURL == "" && v.ImageURL != "" {
			p.Images = append(p.Images, v.ImageURL)
		}
	}
	for _, l := range r.ProductLinkList {
		if l.Type != linkCompleteTheLook {
			continue
		}
		p.Coordinates = append(p.Coordinates, domain.Coordinate{
			ProductID: l.ProductID,
			Name:      l.Name,
			Price:     yen(l.PricingInformation.CurrentPrice),
			ImageURL:  l.Image,
			URL:       absURL(baseURL, l.URL),
		})
	}
	return p
}

func mapKeywords(ref domain.ProductRef, r productResponse) []string {
	a := r.AttributeList
	return unique(
		a.Category, a.ProductType, a.Sport, a.SportSubSub, a.Brand,
		a.Technologies, a.Features, a.Functions, a.SearchColor, ref.Tags,
	)
}

func mapFeatures(ref domain.ProductRef, r productResponse) []domain.Feature {
	names := unique(r.AttributeList.Technologies)
	if len(names) == 0 {
		names = unique(ref.Features)
	}
	d := r.ProductDescription
	var out []domain.Feature
	for _, name := range names {
		out = append(out, domain.Feature{
			Name:        name,
			Description: sentenceMentioning(name, d.Text, d.Subtitle, strings.Join(d.USPs, "\n")),
		})
	}
	return out
}

func sentenceMentioning(term string, texts ...string) string {
	for _, t := range texts {
		for _, line := range strings.Split(t, "\n") {
			for _, s := range strings.SplitAfter(line, "。") {
				if s = strings.TrimSpace(s); strings.Contains(s, term) {
					return s
				}
			}
		}
	}
	return ""
}

func mapPrice(pi pricing) domain.Price {
	p := domain.Price{Current: yen(pi.CurrentPrice), Standard: yen(pi.StandardPrice)}
	if p.Standard == 0 {
		p.Standard = p.Current
	}
	return p
}

func mapAvailability(r availabilityResponse) []domain.SizeStock {
	sizes := make([]domain.SizeStock, 0, len(r.VariationList))
	for _, v := range r.VariationList {
		sizes = append(sizes, domain.SizeStock{
			Size:      v.Size,
			InStock:   v.AvailabilityStatus == "IN_STOCK" && v.Availability > 0,
			Available: v.Availability,
		})
	}
	return sizes
}

func mapSizeChart(r sizeChartResponse) domain.SizeChart {
	for _, s := range r.Sections {
		if s.Name != "garment-measurement" || len(s.Component.Table) < 2 {
			continue
		}
		header := s.Component.Table[0]
		if len(header) < 2 {
			return domain.SizeChart{}
		}
		chart := domain.SizeChart{Sizes: header[1:]}
		for _, row := range s.Component.Table[1:] {
			if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
				continue
			}
			values := make([]string, len(chart.Sizes))
			copy(values, row[1:])
			chart.Measurements = append(chart.Measurements, domain.Measurement{
				Name:   strings.TrimSpace(row[0]),
				Values: values,
			})
		}
		return chart
	}
	return domain.SizeChart{}
}

func mapRatings(r ratingsResponse) domain.RatingSummary {
	s := domain.RatingSummary{
		Average: math.Round(r.OverallRating*10) / 10,
		Count:   r.ReviewCount,
	}
	if r.RecommendationPercentage != nil {
		s.RecommendedPct = *r.RecommendationPercentage
	}
	for _, a := range r.SecondaryRatings {
		s.Aspects = append(s.Aspects, domain.AspectRating{
			Name:     a.Name,
			Label:    a.Label,
			Average:  math.Round(a.AverageRating*10) / 10,
			Range:    a.ValueRange,
			MinLabel: a.MinLabel.Value,
			MaxLabel: a.MaxLabel.Value,
		})
	}
	return s
}

func mapReviews(r reviewsResponse) []domain.Review {
	out := make([]domain.Review, 0, len(r.Reviews))
	for _, v := range r.Reviews {
		date, _ := time.Parse(time.RFC3339, v.SubmissionTime)
		out = append(out, domain.Review{
			ID:          v.ID,
			ReviewerID:  v.UserNickname,
			Date:        date,
			Rating:      v.Rating,
			Title:       strings.TrimSpace(v.Title),
			Text:        strings.TrimSpace(v.Text),
			Recommended: v.IsRecommended,
			HelpfulYes:  v.PositiveFeedbackCount,
			HelpfulNo:   v.NegativeFeedbackCount,
		})
	}
	return out
}

func yen(v float64) int { return int(math.Round(v)) }

func absURL(base, path string) string {
	if path == "" || strings.HasPrefix(path, "http") {
		return path
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(path, "/")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func unique(lists ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lists {
		for _, s := range l {
			s = strings.TrimSpace(s)
			if s == "" || seen[s] {
				continue
			}
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
