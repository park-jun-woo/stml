//ff:func feature=stml type=test control=iteration dimension=1
//ff:what confirmShape — 행동의 문구(빈 값·type-match 금지), dialog의 값·type-match의 data-match와 입력 하나, 짝 없는 data-match를 위치까지 진단하는지 본다
package stml

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestConfirmShape(t *testing.T) {
	cpos := diagnostic.Pos{Line: 3, Col: 9}
	mpos := diagnostic.Pos{Line: 4, Col: 2}
	inputs := func(n int) []Child {
		var out []Child
		for range n {
			out = append(out, Child{Element: &Element{Tag: "input", ConfirmInput: true}})
		}
		return out
	}
	cases := []struct {
		name string
		el   *Element
		pos  diagnostic.Pos
		msg  string // "" when no finding
	}{
		{"action with empty message", &Element{Tag: "form", Action: &Ref{Name: "A"}, Confirm: &Confirm{Pos: cpos}}, cpos, "holds the confirmation message"},
		{"action with type-match", &Element{Tag: "button", Action: &Ref{Name: "A"}, Confirm: &Confirm{TypeMatch: true, Pos: cpos}}, cpos, "holds the confirmation message"},
		{"action with message", &Element{Tag: "button", Action: &Ref{Name: "A"}, Confirm: &Confirm{Message: "Sure?", Pos: cpos}}, cpos, ""},
		{"neither action nor dialog", &Element{Tag: "div", Confirm: &Confirm{Message: "x", Pos: cpos}}, cpos, ""},
		{"dialog with message", &Element{Tag: "dialog", Confirm: &Confirm{Message: "Sure?", Pos: cpos}}, cpos, `data-confirm "Sure?" on a dialog is not read`},
		{"type-match without data-match", &Element{Tag: "dialog", Confirm: &Confirm{TypeMatch: true, Pos: cpos}, Children: inputs(1)}, cpos, "needs data-match and exactly one"},
		{"type-match without input", &Element{Tag: "dialog", Confirm: &Confirm{TypeMatch: true, Pos: cpos}, Match: &Source{Pos: mpos}}, cpos, "needs data-match and exactly one"},
		{"type-match with two inputs", &Element{Tag: "dialog", Confirm: &Confirm{TypeMatch: true, Pos: cpos}, Match: &Source{Pos: mpos}, Children: inputs(2)}, cpos, "needs data-match and exactly one"},
		{"type-match complete", &Element{Tag: "dialog", Confirm: &Confirm{TypeMatch: true, Pos: cpos}, Match: &Source{Pos: mpos}, Children: inputs(1)}, cpos, ""},
		{"data-match without type-match", &Element{Tag: "dialog", Confirm: &Confirm{Pos: cpos}, Match: &Source{Pos: mpos}}, mpos, "data-match is read only by a type-match dialog"},
		{"plain dialog", &Element{Tag: "dialog", Confirm: &Confirm{Pos: cpos}}, cpos, ""},
	}
	for _, c := range cases {
		got := confirmShape(c.el)
		want := 0
		if c.msg != "" {
			want = 1
		}
		if len(got) != want {
			t.Errorf("%s: confirmShape = %v, want %d findings", c.name, got, want)
			continue
		}
		if want == 1 && (got[0].Pos != c.pos || !strings.Contains(got[0].Message, c.msg) || got[0].Advice == "") {
			t.Errorf("%s: confirmShape = %v, want one finding at %v containing %q", c.name, got, c.pos, c.msg)
		}
	}
}
