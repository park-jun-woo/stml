//ff:func feature=stml type=test control=iteration dimension=1
//ff:what fieldPieces — 공백 덩어리로 나눈 낱말마다 값 안 위치를 준다(같은 낱말이 거듭돼도 제자리)
package stml

import (
	"fmt"
	"testing"
)

func TestFieldPieces(t *testing.T) {
	cases := []struct {
		value string
		want  string
	}{
		{"", "[]"},
		{"   ", "[]"},
		{"a", "[{a 0}]"},
		{"  a  bb\tc ", "[{a 2} {bb 5} {c 8}]"},
		{"a a", "[{a 0} {a 2}]"},
		{"ab b", "[{ab 0} {b 3}]"},
	}
	for _, c := range cases {
		if got := fmt.Sprint(fieldPieces(c.value)); got != c.want {
			t.Errorf("fieldPieces(%q) = %s, want %s", c.value, got, c.want)
		}
	}
}
