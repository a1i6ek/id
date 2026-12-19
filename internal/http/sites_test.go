package http

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Each site's handlers are its own: auth/ signs people in, my/ is their
// profile and settings, admin/ manages everything. A package of one site that
// imported another's would tie the sites back together, so what they share
// lives in http/ itself.
func TestNoSiteImportsAnothersHandlers(t *testing.T) {
	const module = "github.com/a1i6ek/id/internal/http/"
	sites := []string{"auth", "my", "admin"}

	for _, site := range sites {
		err := filepath.WalkDir(site, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imported, _ := strconv.Unquote(spec.Path.Value)
				for _, other := range sites {
					if other != site && strings.HasPrefix(imported, module+other+"/") {
						t.Errorf("%s imports %s: one site's handlers never use another's", path, imported)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
