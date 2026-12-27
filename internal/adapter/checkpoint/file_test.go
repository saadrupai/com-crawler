package checkpoint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/saadrupai/com-crawler/internal/domain"
)

func TestFile_RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out", "checkpoint.jsonl")
	f := New(path)

	got, err := f.Load()
	if err != nil || got != nil {
		t.Fatalf("missing file: got %v, %v", got, err)
	}

	for _, id := range []string{"A", "B"} {
		if err := f.Save(domain.Product{ID: id, Name: "スリーストライプス " + id}); err != nil {
			t.Fatal(err)
		}
	}

	got, err = New(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].ID != "B" || got[0].Name != "スリーストライプス A" {
		t.Errorf("got %+v", got)
	}
}

func TestFile_IgnoresTruncatedTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.jsonl")
	if err := os.WriteFile(path, []byte(`{"ID":"A"}`+"\n"+`{"ID":"B","Na`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := New(path).Load()
	if err != nil || len(got) != 1 || got[0].ID != "A" {
		t.Errorf("got %+v, %v", got, err)
	}
}
