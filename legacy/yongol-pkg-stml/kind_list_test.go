//ff:func feature=stml type=test control=iteration dimension=1
//ff:what kindList — 원천 종류들을 쓰는 꼴로 쉼표 이어 보여 준다
package stml

import "testing"

func TestKindList(t *testing.T) {
	cases := []struct {
		kinds []SourceKind
		want  string
	}{
		{nil, ""},
		{[]SourceKind{SourceRoute}, "route.<Name>"},
		{[]SourceKind{SourceItem, SourceLiteral, SourceEvent}, "item.<field>, 'text' or a number, <event>"},
		{[]SourceKind{SourceMe, SourceEnv, SourceQuery, SourceCarry, SourceOp, SourceField}, "me.<claim>, env.<flag>, query.<name>, carry.<name>, <Op>.<field>, <field>"},
	}
	for _, c := range cases {
		if got := kindList(c.kinds); got != c.want {
			t.Errorf("kindList(%v) = %q, want %q", c.kinds, got, c.want)
		}
	}
}
