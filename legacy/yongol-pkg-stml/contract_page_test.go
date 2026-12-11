//ff:func feature=stml type=test control=iteration dimension=1
//ff:what contractPage — 뿌리에 data-contract가 있을 때만 계약 전용 페이지인지(빈 페이지·뿌리 아닌 곳은 아님) 본다
package stml

import "testing"

func TestContractPage(t *testing.T) {
	cases := []struct {
		name string
		p    *Page
		want bool
	}{
		{"empty page", &Page{}, false},
		{"plain root", &Page{Elements: []*Element{{Tag: "main"}}}, false},
		{"contract root", &Page{Elements: []*Element{{Tag: "main", Contract: &Ref{Name: "Chart"}}}}, true},
		{"contract only below root", &Page{Elements: []*Element{{Tag: "main", Children: []Child{{Element: &Element{Contract: &Ref{Name: "C"}}}}}}}, false},
	}
	for _, c := range cases {
		if got := contractPage(c.p); got != c.want {
			t.Errorf("%s: contractPage = %v, want %v", c.name, got, c.want)
		}
	}
}
