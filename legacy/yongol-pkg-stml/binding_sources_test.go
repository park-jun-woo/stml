//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingSources — 짝 목록에서 원천 쪽만 순서대로 뽑고 빈 목록은 nil인지 본다
package stml

import (
	"strings"
	"testing"
)

func TestBindingSources(t *testing.T) {
	cases := []struct {
		name string
		list []Binding
		want []string
	}{
		{"two pairs", []Binding{{From: Source{Kind: SourceItem, Name: "id"}, To: Ref{Name: "ID"}}, {From: Source{Kind: SourceRoute, Name: "X"}}}, []string{"item.id", "route.X"}},
		{"empty", nil, nil},
	}
	for _, c := range cases {
		var got []string
		for _, s := range bindingSources(c.list) {
			got = append(got, string(s.Kind)+"."+s.Name)
		}
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%s: bindingSources = %v, want %v", c.name, got, c.want)
		}
	}
}
