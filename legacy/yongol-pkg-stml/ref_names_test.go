//ff:func feature=stml type=test control=iteration dimension=1
//ff:what refNames — Ref 이름들을 정렬해 공백으로 잇고 빈 목록은 빈 문자열인지 본다
package stml

import "testing"

func TestRefNames(t *testing.T) {
	cases := []struct {
		name string
		refs []Ref
		want string
	}{
		{"empty", nil, ""},
		{"one", []Ref{{Name: "admin"}}, "admin"},
		{"sorted", []Ref{{Name: "owner"}, {Name: "admin"}, {Name: "manager"}}, "admin manager owner"},
	}
	for _, c := range cases {
		if got := refNames(c.refs); got != c.want {
			t.Errorf("%s: refNames = %q, want %q", c.name, got, c.want)
		}
	}
}
