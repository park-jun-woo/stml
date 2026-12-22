//ff:func feature=stml type=test control=iteration dimension=1
//ff:what CodeInfos — codes_gen.go가 최신이고, 코드가 CheckCode를 통과하며 P→V→L 번호가 연속이고, 살아 있는 코드는 설명 항목을 모두 갖고, 패키지가 그 코드를 모두 쓴다
package stml

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(gen) != string(diagnostic.GenerateCodes("stml", CodeInfos)) {
		t.Errorf("codes_gen.go is stale (%v): regenerate with diagnostic.GenerateCodes", err)
	}
	next := map[byte]int{}
	prev := -1
	for _, c := range CodeInfos {
		rank := strings.IndexByte("PVL", c.Code[2])
		next[c.Code[2]]++
		want := fmt.Sprintf("ST%c-%03d", c.Code[2], next[c.Code[2]])
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || c.Code != want || rank < prev {
			t.Errorf("%s: err %v, want %s in P, V, L order", c.Code, err, want)
		}
		if !c.Retired && (c.Explain == "" || c.Example.Good == "" || c.Fix == "" || c.Basis == "") {
			t.Errorf("%s: live code needs explain, example, fix and basis", c.Code)
		}
		prev = rank
	}
	if len(CodeInfos) != 86 {
		t.Errorf("got %d codes, want 86", len(CodeInfos))
	}
	for _, err := range diagnostic.CheckCodeUse(CodeInfos, ".") {
		t.Error(err)
	}
}
