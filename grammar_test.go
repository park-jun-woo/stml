//ff:func feature=stml type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예 블록을 경로대로 임시 폴더에 쓰고 ParseDir·Check로 읽어 진단이 하나도 없다(lint 포함)
package stml

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGrammar(t *testing.T) {
	files := map[string]string{}
	blocks := okBlocks(Grammar)
	for _, b := range blocks {
		if _, dup := files[b[0]]; dup || !strings.HasPrefix(b[0], "frontend/") {
			t.Errorf("ok block %q: needs a path under frontend/, once", b[0])
		}
		files[b[0]] = b[1]
	}
	if len(blocks) < 10 {
		t.Fatalf("%d ok blocks, want the full example", len(blocks))
	}
	if got := siteCodes(filepath.Join(writeSite(t, files), "frontend")); len(got) != 0 {
		t.Errorf("GRAMMAR.md example: %v", got)
	}
}
