//ff:func feature=stml type=test control=iteration dimension=1
//ff:what corpus — 레거시·진행 저장소 예제 STML이 파싱·단독 검사 진단 0건
package stml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCorpus parses every example frontend directory of the legacy yongol
// repository and of the public one and expects no diagnostic at all, parse
// or check, check or lint. A frontend directory is one holding page files
// directly: frontend/ of a single-site project or frontend/<domain>/.
// Missing repositories are skipped.
func TestCorpus(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	legacy := filepath.Join(home, ".clari", "repos", "geul", "repos", "yongol", "examples")
	public := filepath.Join("..", "..", "v0.7.56", "examples")
	patterns := []string{
		filepath.Join(legacy, "*", "frontend"),
		filepath.Join(legacy, "*", "specs", "frontend"),
		filepath.Join(legacy, "*", "specs", "frontend", "*"),
		filepath.Join(public, "*", "frontend"),
		filepath.Join(public, "*", "specs", "frontend"),
		filepath.Join(public, "*", "specs", "frontend", "*"),
	}
	isSite := func(dir string) bool {
		pages, _ := filepath.Glob(filepath.Join(dir, "*.html"))
		return len(pages) > 0 && filepath.Base(dir) != LayoutsDir
	}
	var dirs []string
	for _, p := range patterns {
		matches, _ := filepath.Glob(p)
		dirs = append(dirs, matches...)
	}
	check := func(t *testing.T, dir string) {
		site, diags := ParseDir(dir)
		diags = append(diags, Check(site)...)
		if len(diags) > 0 {
			t.Errorf("%d diagnostics:\n%v", len(diags), diags)
		}
		if len(site.Pages) == 0 {
			t.Errorf("no pages parsed")
		}
	}
	n := 0
	for _, dir := range dirs {
		if !isSite(dir) {
			continue
		}
		n++
		t.Run(strings.TrimPrefix(dir, home), func(t *testing.T) { check(t, dir) })
	}
	if n == 0 {
		t.Skip("no example frontend directory found")
	}
}
