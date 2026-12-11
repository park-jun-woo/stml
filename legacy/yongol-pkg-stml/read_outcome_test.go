//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readOutcome — data-outcome: "*"는 기본 갈래, 그 밖은 2xx 응답에 대한 조건식
package stml

import (
	"testing"
)

func TestReadOutcome(t *testing.T) {
	cases := []struct {
		value string
		ok    func(o *Outcome) bool
	}{
		{"*", func(o *Outcome) bool { return o.Default && o.When == nil }},
		{"status = 'done'", func(o *Outcome) bool { return !o.Default && o.When.Expr != nil && o.When.Pos.Col == 25 }},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<template data-outcome="`+c.value+`"></template>`))
		if len(ds) != 0 || !c.ok(p.Elements[0].Outcome) {
			t.Errorf("%q: diags %v; outcome %+v", c.value, ds, p.Elements[0].Outcome)
		}
	}
}
