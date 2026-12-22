//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateDeterministic — 같은 입력을 여러 번 생성해도 결과가 바이트까지 같다
package react

import (
	"maps"
	"slices"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	in := sampleInput(t)
	first, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		again, err := Generate(in)
		if err != nil {
			t.Fatal(err)
		}
		if !maps.EqualFunc(first, again, slices.Equal[[]byte]) {
			t.Fatal("two runs gave different files")
		}
	}
}
