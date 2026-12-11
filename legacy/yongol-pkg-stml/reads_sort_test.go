//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readsSort — data-fetch가 query.sort를 파라미터로 읽을 때만 참인지(다른 쿼리·다른 종류의 sort는 거짓) 본다
package stml

import "testing"

func TestReadsSort(t *testing.T) {
	prm := func(kind SourceKind, name string) Param { return Param{Source: Source{Kind: kind, Name: name}} }
	cases := []struct {
		name   string
		params []Param
		want   bool
	}{
		{"no params", nil, false},
		{"other query", []Param{prm(SourceQuery, "page")}, false},
		{"sort from route", []Param{prm(SourceRoute, SortQuery)}, false},
		{"query.sort after others", []Param{prm(SourceQuery, "page"), prm(SourceQuery, SortQuery)}, true},
	}
	for _, c := range cases {
		if got := readsSort(&Element{Fetch: &Ref{Name: "List"}, Params: c.params}); got != c.want {
			t.Errorf("%s: readsSort = %v, want %v", c.name, got, c.want)
		}
	}
}
