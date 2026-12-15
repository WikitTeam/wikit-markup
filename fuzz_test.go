package wikitm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// No panics, no hangs. Seeded with every case source.
//
//	go test -fuzz=FuzzRender -fuzztime=5m
func FuzzRender(f *testing.F) {
	filepath.WalkDir(filepath.Join("testdata", "cases"), func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".wikitm") {
			if src, err := os.ReadFile(path); err == nil {
				f.Add(string(src))
			}
		}
		return nil
	})
	f.Add("[[/ul]][[ul]]")
	f.Fuzz(func(t *testing.T, src string) {
		caseOptions().Render(src)
		Options{Context: MessageContext}.Render(src)
	})
}
