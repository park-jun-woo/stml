//ff:func feature=stml type=test control=iteration dimension=1
//ff:what rules — 규칙 목록의 코드가 codes.yaml의 살아 있는 STV·STL 코드와 정확히 같고 한 번씩만 있다
package stml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuleDocuments(t *testing.T) {
	want := map[string]bool{}
	for _, c := range CodeInfos {
		if !c.Retired && !strings.HasPrefix(c.Code, "STP-") {
			want[c.Code] = true
		}
	}
	files, err := filepath.Glob("yongol/cli/services/stml/*.md")
	if err != nil || len(files) != len(want) {
		t.Fatalf("TANGDOWN documents = %d, want %d (%v)", len(files), len(want), err)
	}
	for code := range want {
		stem := strings.ReplaceAll(code, "-", "")
		doc, err := os.ReadFile("yongol/cli/services/stml/" + stem + ".md")
		if err != nil || !strings.Contains(string(doc), "- `"+code+"` 의 경우에") {
			t.Errorf("missing case %s (%v)", code, err)
		}
	}
}
