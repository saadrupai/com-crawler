package xlsx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/saadrupai/com-crawler/internal/domain"
)

type sheet struct {
	name   string
	header []string
	widths map[string]float64
	rows   func(p domain.Product) [][]any
}

var sheets = []sheet{
	{
		name: "Products",
		header: []string{
			"product_id", "model_number", "url", "name", "category", "breadcrumb",
			"price_jpy", "standard_price_jpy", "on_sale", "sizes", "sizes_in_stock",
			"size_sense", "description_title", "description_subtitle", "description_text",
			"description_items", "special_features", "keywords",
			"rating", "review_count", "recommended_pct", "image_count", "coordinate_count",
			"size_chart_rows", "notes", "crawled_at",
		},
		widths: map[string]float64{"C": 40, "D": 30, "F": 30, "L": 40, "N": 40, "O": 60, "P": 40, "R": 30, "Y": 30},
		rows: func(p domain.Product) [][]any {
			var all, inStock []string
			for _, s := range p.Sizes {
				all = append(all, s.Size)
				if s.InStock {
					inStock = append(inStock, s.Size)
				}
			}
			return [][]any{{
				p.ID, p.ModelNumber, p.URL, p.Name, p.Category, strings.Join(p.Breadcrumbs, " > "),
				p.Price.Current, p.Price.Standard, p.Price.OnSale(),
				strings.Join(all, ", "), strings.Join(inStock, ", "),
				sizeSense(p.Rating.Aspects), p.Description.Title, p.Description.Subtitle, p.Description.Text,
				strings.Join(p.Description.Bullets, "\n"), features(p.Features), strings.Join(p.Keywords, ", "),
				p.Rating.Average, p.Rating.Count, p.Rating.RecommendedPct, len(p.Images), len(p.Coordinates),
				len(p.SizeChart.Measurements), strings.Join(p.Notes, "\n"), p.CrawledAt.Format("2006-01-02 15:04:05"),
			}}
		},
	},
	{
		name:   "SizeChart",
		header: []string{"product_id", "measurement_order", "measurement", "size_order", "size", "value"},
		rows: func(p domain.Product) [][]any {
			var rows [][]any
			for mi, m := range p.SizeChart.Measurements {
				for si, size := range p.SizeChart.Sizes {
					rows = append(rows, []any{p.ID, mi + 1, m.Name, si + 1, size, m.Values[si]})
				}
			}
			return rows
		},
	},
	{
		name:   "RatingAspects",
		header: []string{"product_id", "aspect", "label", "average", "scale", "min_label", "max_label", "display"},
		rows: func(p domain.Product) [][]any {
			var rows [][]any
			for _, a := range p.Rating.Aspects {
				rows = append(rows, []any{p.ID, a.Name, a.Label, a.Average, a.Range, a.MinLabel, a.MaxLabel, fmt.Sprintf("%.1f / %d", a.Average, a.Range)})
			}
			return rows
		},
	},
	{
		name:   "Reviews",
		header: []string{"product_id", "review_id", "date", "rating", "title", "text", "reviewer_id", "recommended", "helpful_yes", "helpful_no"},
		widths: map[string]float64{"E": 30, "F": 80},
		rows: func(p domain.Product) [][]any {
			var rows [][]any
			for _, r := range p.Reviews {
				rows = append(rows, []any{p.ID, r.ID, r.Date.Format("2006-01-02"), r.Rating, r.Title, r.Text, r.ReviewerID, r.Recommended, r.HelpfulYes, r.HelpfulNo})
			}
			return rows
		},
	},
	{
		name:   "Coordinates",
		header: []string{"product_id", "coordinate_order", "coordinate_product_id", "name", "price_jpy", "image_url", "url"},
		widths: map[string]float64{"D": 30, "F": 50, "G": 50},
		rows: func(p domain.Product) [][]any {
			var rows [][]any
			for i, c := range p.Coordinates {
				rows = append(rows, []any{p.ID, i + 1, c.ProductID, c.Name, c.Price, c.ImageURL, c.URL})
			}
			return rows
		},
	},
	{
		name:   "Images",
		header: []string{"product_id", "image_order", "image_url"},
		widths: map[string]float64{"C": 90},
		rows: func(p domain.Product) [][]any {
			var rows [][]any
			for i, u := range p.Images {
				rows = append(rows, []any{p.ID, i + 1, u})
			}
			return rows
		},
	},
}

func features(fs []domain.Feature) string {
	parts := make([]string, 0, len(fs))
	for _, f := range fs {
		if f.Description == "" {
			parts = append(parts, f.Name)
			continue
		}
		parts = append(parts, f.Name+": "+f.Description)
	}
	return strings.Join(parts, "\n")
}

func sizeSense(aspects []domain.AspectRating) string {
	parts := make([]string, 0, len(aspects))
	for _, a := range aspects {
		parts = append(parts, fmt.Sprintf("%s: %.1f / %d", a.Label, a.Average, a.Range))
	}
	return strings.Join(parts, "; ")
}

func Export(path string, products []domain.Product) error {
	f := excelize.NewFile()
	defer f.Close()

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F2937"}},
	})
	if err != nil {
		return err
	}

	for i, s := range sheets {
		if i == 0 {
			if err := f.SetSheetName("Sheet1", s.name); err != nil {
				return err
			}
		} else if _, err := f.NewSheet(s.name); err != nil {
			return err
		}
		if err := writeSheet(f, s, products, headerStyle); err != nil {
			return fmt.Errorf("sheet %s: %w", s.name, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return f.SaveAs(path)
}

func writeSheet(f *excelize.File, s sheet, products []domain.Product, headerStyle int) error {
	header := make([]any, len(s.header))
	for i, h := range s.header {
		header[i] = h
	}
	if err := f.SetSheetRow(s.name, "A1", &header); err != nil {
		return err
	}

	row := 2
	for _, p := range products {
		for _, values := range s.rows(p) {
			cell, _ := excelize.CoordinatesToCellName(1, row)
			if err := f.SetSheetRow(s.name, cell, &values); err != nil {
				return err
			}
			row++
		}
	}

	last, _ := excelize.CoordinatesToCellName(len(s.header), 1)
	if err := f.SetCellStyle(s.name, "A1", last, headerStyle); err != nil {
		return err
	}
	lastCol, _ := excelize.ColumnNumberToName(len(s.header))
	if err := f.SetColWidth(s.name, "A", lastCol, 14); err != nil {
		return err
	}
	for col, w := range s.widths {
		if err := f.SetColWidth(s.name, col, col, w); err != nil {
			return err
		}
	}
	if err := f.SetPanes(s.name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	end, _ := excelize.CoordinatesToCellName(len(s.header), max(row-1, 1))
	return f.AutoFilter(s.name, "A1:"+end, nil)
}
