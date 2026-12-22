//ff:func feature=stml type=test control=iteration dimension=1
//ff:what CodeInfos 예시 — 살아 있는 코드마다 example.bad는 그 코드를 내고 example.good은 진단이 하나도 없다(lint 포함)
package stml

import (
	"slices"
	"testing"
)

func TestCodeExamples(t *testing.T) {
	for _, c := range CodeInfos {
		if c.Retired {
			continue
		}
		bad := siteCodes(exampleSite(t, c.Example.Bad))
		good := siteCodes(exampleSite(t, c.Example.Good))
		if c.Example.Bad == "" || !slices.Contains(bad, c.Code) || len(good) != 0 {
			t.Errorf("%s: bad gives %v, good gives %v", c.Code, bad, good)
		}
	}
}
