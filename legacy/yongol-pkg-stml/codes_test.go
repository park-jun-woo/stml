//ff:func feature=stml type=test control=iteration dimension=1
//ff:what codes — 규칙 표의 코드가 codes.yaml의 살아 있는 STV·STL 코드와 정확히 같고(파싱 코드 제외), 한 번씩만 있다
package stml

import (
	"testing"
)

func TestCodes(t *testing.T) {
	parse := map[string]bool{CodeRead: true, CodeSyntax: true, CodeTag: true, CodeHTMLAttr: true, CodeUnknownData: true,
		CodeFileKind: true, CodeValue: true, CodeDuplicateAttr: true, CodeOverride: true, CodeStructure: true, CodeNotRead: true}
	want := map[string]bool{}
	for _, c := range CodeInfos() {
		if !c.Retired && !parse[c.Code] {
			want[c.Code] = true
		}
	}
	seen := map[string]bool{}
	for _, r := range rules {
		if !want[r.ID] || seen[r.ID] {
			t.Errorf("rule %s: in codes.yaml %v, seen before %v", r.ID, want[r.ID], seen[r.ID])
		}
		seen[r.ID] = true
	}
	if len(seen) != len(want) || len(parse) != 11 {
		t.Errorf("rules cover %d of %d rule codes", len(seen), len(want))
	}
}
