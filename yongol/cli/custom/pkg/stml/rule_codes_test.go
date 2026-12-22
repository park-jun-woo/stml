//ff:func feature=stml type=test control=iteration dimension=1
//ff:what rules — 규칙 목록의 코드가 codes.yaml의 살아 있는 STV·STL 코드와 정확히 같고 한 번씩만 있다
package stml

import (
	"os"

	"strings"
	"testing"
)

func TestRuleCodes(t *testing.T) {
	want := map[string]bool{}
	for _, c := range CodeInfos {
		if !c.Retired && !strings.HasPrefix(c.Code, "STP-") {
			want[c.Code] = true
		}
	}
	seen := map[string]bool{}
	for _, r := range rules {
		if !want[r.Code] || seen[r.Code] {
			t.Errorf("rule %s: in codes.yaml %v, seen before %v", r.Code, want[r.Code], seen[r.Code])
		}
		stem := strings.ReplaceAll(r.Code, "-", "")
		generated, err := os.ReadFile("../policy/" + stem + ".go")
		if err != nil || !strings.Contains(string(generated), "func Checking"+stem+"(") {
			t.Errorf("missing generated case %s (%v)", r.Code, err)
		}
		seen[r.Code] = true
	}
	if len(seen) != len(want) {
		t.Errorf("rules cover %d of %d check codes", len(seen), len(want))
	}
}
