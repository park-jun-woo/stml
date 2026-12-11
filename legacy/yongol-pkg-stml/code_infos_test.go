//ff:func feature=stml type=test control=iteration dimension=1
//ff:what CodeInfos — codes_gen.go가 최신이고, 코드가 CheckCode를 통과하며 ST 접두사·중복 없음·P→V→L 번호 연속이고, 패키지가 살아 있는 코드를 모두 쓴다
package stml

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(gen) != string(diagnostic.GenerateCodes("stml", infos)) {
		t.Errorf("codes_gen.go is stale (%v): regenerate with diagnostic.GenerateCodes", err)
	}
	next := map[byte]int{}
	prev := -1
	for _, c := range infos {
		rank := strings.IndexByte("PVL", c.Code[2])
		next[c.Code[2]]++
		want := fmt.Sprintf("ST%c-%03d", c.Code[2], next[c.Code[2]])
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code != want || rank < prev || (!c.Retired && c.Summary == "") {
			t.Errorf("%s: err %v, want %s in P, V, L order", c.Code, err, want)
		}
		prev = rank
	}
	if len(infos) != 65 {
		t.Errorf("got %d codes, want 65", len(infos))
	}
	for _, err := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(err)
	}
}
