//ff:func feature=stml type=test control=iteration dimension=1
//ff:what elementSources — 파라미터, 짝 목록 넷, data-match, 조건식 셋(state, enabled-when, outcome)의 원천을 이 순서로 모으는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestElementSources(t *testing.T) {
	src := func(name string) Source { return Source{Kind: SourceField, Name: name} }
	guard := func(name string) *Guard { return &Guard{Expr: &GuardExpr{Kind: GuardTruthy, Ref: src(name)}} }
	m := src("match")
	full := &Element{
		Params:         []Param{{Source: src("p1")}, {Source: src("p2")}},
		LinkParams:     []Binding{{From: src("lp")}},
		RedirectParams: []Binding{{From: src("rp")}},
		LinkQuery:      []Binding{{From: src("lq")}},
		Props:          []Binding{{From: src("pr")}},
		Match:          &m,
		State:          guard("st"),
		EnabledWhen:    guard("en"),
		Outcome:        &Outcome{When: guard("oc")},
		Emit:           []Binding{{From: src("emit-not-a-source")}},
	}
	cases := []struct {
		name string
		el   *Element
		want []string
	}{
		{"every kind", full, []string{"p1", "p2", "lp", "rp", "lq", "pr", "match", "st", "en", "oc"}},
		{"nothing", &Element{Outcome: &Outcome{Default: true}}, nil},
	}
	for _, c := range cases {
		var got []string
		for _, s := range elementSources(c.el) {
			got = append(got, s.Name)
		}
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%s: elementSources = %v, want %v", c.name, got, c.want)
		}
	}
}
