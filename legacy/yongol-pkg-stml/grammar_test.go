//ff:func feature=stml type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예 블록을 사이트(프런트 폴더)별로 임시 폴더에 경로대로 쓰고 CLI처럼 읽어 진단이 하나도 없다
package stml

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGrammar(t *testing.T) {
	sites := map[string]map[string]string{}
	blocks := okBlocks(Grammar)
	for _, b := range blocks {
		dir := filepath.Dir(b[0])
		if base := filepath.Base(dir); base == LayoutsDir || base == ComponentsDir {
			dir = filepath.Dir(dir)
		}
		if sites[dir] == nil {
			sites[dir] = map[string]string{}
		}
		if _, dup := sites[dir][b[0]]; dup || !strings.HasPrefix(b[0], "frontend") {
			t.Errorf("ok block %q: needs a path under frontend/, once", b[0])
		}
		sites[dir][b[0]] = b[1]
	}
	if len(blocks) == 0 || len(sites) != 2 {
		t.Fatalf("%d ok blocks in %d sites, want blocks in 2 sites", len(blocks), len(sites))
	}
	for dir, files := range sites {
		if got := siteCodes(filepath.Join(writeSite(t, files), dir)); len(got) != 0 {
			t.Errorf("%s: %v", dir, got)
		}
	}
}
