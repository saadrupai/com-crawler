package checkpoint

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/saadrupai/com-crawler/internal/domain"
)

type File struct {
	path string
	mu   sync.Mutex
}

func New(path string) *File { return &File{path: path} }

func (f *File) Load() ([]domain.Product, error) {
	fh, err := os.Open(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer fh.Close()

	var out []domain.Product
	dec := json.NewDecoder(fh)
	for {
		var p domain.Product
		err := dec.Decode(&p)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return out, nil
		}
		if err != nil {
			return out, fmt.Errorf("read %s after %d products: %w", f.path, len(out), err)
		}
		out = append(out, p)
	}
}

func (f *File) Save(p domain.Product) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	fh, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fh.Write(append(b, '\n')); err != nil {
		fh.Close()
		return err
	}
	return fh.Close()
}
