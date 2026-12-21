//ff:func feature=stml type=test control=iteration dimension=1
//ff:what rules — 규칙 목록의 코드가 codes.yaml의 살아 있는 STV·STL 코드와 정확히 같고 한 번씩만 있다
package stml

import (
	"os"
	"path/filepath"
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
	files, err := filepath.Glob("yongol/stml/services/stml/*.md")
	if err != nil || len(files) != len(want) {
		t.Fatalf("TANGDOWN documents = %d, want %d (%v)", len(files), len(want), err)
	}
	seen := map[string]bool{}
	for _, r := range rules {
		if !want[r.Code] || seen[r.Code] {
			t.Errorf("rule %s: in codes.yaml %v, seen before %v", r.Code, want[r.Code], seen[r.Code])
		}
		stem := strings.ReplaceAll(r.Code, "-", "")
		doc, err := os.ReadFile("yongol/stml/services/stml/" + stem + ".md")
		if err != nil || !strings.Contains(string(doc), "- `"+r.Code+"` 의 경우에") {
			t.Errorf("missing case %s (%v)", r.Code, err)
		}
		generated, err := os.ReadFile("yongol/stml/custom/pkg/stml/" + stem + ".go")
		if err != nil || !strings.Contains(string(generated), "func Checking"+stem+"(") {
			t.Errorf("missing generated case %s (%v)", r.Code, err)
		}
		seen[r.Code] = true
	}
	if len(seen) != len(want) {
		t.Errorf("rules cover %d of %d check codes", len(seen), len(want))
	}
}
