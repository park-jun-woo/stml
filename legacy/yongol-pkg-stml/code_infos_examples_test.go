//ff:func feature=stml type=test control=iteration dimension=1
//ff:what CodeInfos 예시 — codes.yaml의 example.bad는 그 코드를 내고 example.good은 진단이 하나도 없다(파싱 + 단독 검사)
package stml

import (
	"slices"
	"testing"
)

func TestCodeInfosExamples(t *testing.T) {
	n := 0
	for _, c := range CodeInfos() {
		if c.Example.Bad == "" {
			continue
		}
		n++
		bad := siteCodes(exampleSite(t, c.Example.Bad))
		good := siteCodes(exampleSite(t, c.Example.Good))
		if !slices.Contains(bad, c.Code) || len(good) != 0 {
			t.Errorf("%s: bad gives %v, good gives %v", c.Code, bad, good)
		}
	}
	if n < 60 {
		t.Errorf("only %d codes have an example", n)
	}
}
