package xlsx

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/saadrupai/com-crawler/internal/domain"
)

func TestExport_WritesLinkedSheets(t *testing.T) {
	p := domain.Product{
		ID: "KE3538", Name: "スリーストライプス Tシャツ",
		Breadcrumbs: []string{"オリジナルス", "Tシャツ"},
		Price:       domain.Price{Current: 4290, Standard: 5500},
		Sizes:       []domain.SizeStock{{Size: "J/S", InStock: true}, {Size: "J/M"}},
		SizeChart: domain.SizeChart{
			Sizes: []string{"J/S", "J/M"},
			Measurements: []domain.Measurement{
				{Name: "胸囲", Values: []string{"93cm", "98cm"}},
				{Name: "うしろ着丈", Values: []string{"70cm", "71cm"}},
			},
		},
		Keywords: []string{"ウェア・服", "ライフスタイル"},
		Features: []domain.Feature{{Name: "クライマクール", Description: "涼しくドライな着心地。"}, {Name: "UPF50"}},
		Rating: domain.RatingSummary{Average: 4.8, Count: 3, RecommendedPct: 67,
			Aspects: []domain.AspectRating{{Name: "Fit", Label: "フィット感", Average: 2.3, Range: 5}}},
		Reviews:     []domain.Review{{ID: "1", ReviewerID: "harry", Rating: 5, Date: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)}},
		Coordinates: []domain.Coordinate{{ProductID: "KE3571", Name: "スプリンター ショーツ", Price: 6589}},
		Images:      []string{"https://assets.adidas.com/a.jpg"},
	}

	path := filepath.Join(t.TempDir(), "out.xlsx")
	if err := Export(path, []domain.Product{p}); err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if got, want := f.GetSheetList(), []string{"Products", "SizeChart", "RatingAspects", "Reviews", "Coordinates", "Images"}; len(got) != len(want) {
		t.Fatalf("sheets = %v", got)
	}

	check := func(sheet, cell, want string) {
		t.Helper()
		got, _ := f.GetCellValue(sheet, cell)
		if got != want {
			t.Errorf("%s!%s = %q, want %q", sheet, cell, got, want)
		}
	}
	check("Products", "A2", "KE3538")
	check("Products", "F2", "オリジナルス > Tシャツ")
	check("Products", "G2", "4290")
	check("Products", "J2", "J/S, J/M")
	check("Products", "K2", "J/S")
	check("Products", "L2", "フィット感: 2.3 / 5")
	check("Products", "Q2", "クライマクール: 涼しくドライな着心地。\nUPF50")
	check("Products", "R2", "ウェア・服, ライフスタイル")

	rows, _ := f.GetRows("SizeChart")
	if len(rows) != 5 {
		t.Fatalf("size chart rows = %d, want header + 4", len(rows))
	}
	check("SizeChart", "C2", "胸囲")
	check("SizeChart", "E3", "J/M")
	check("SizeChart", "F3", "98cm")
	check("SizeChart", "C4", "うしろ着丈")

	check("RatingAspects", "H2", "2.3 / 5")
	check("Reviews", "C2", "2026-12-14")
	check("Reviews", "G2", "harry")
	check("Coordinates", "E2", "6589")
	check("Images", "C2", "https://assets.adidas.com/a.jpg")
}
