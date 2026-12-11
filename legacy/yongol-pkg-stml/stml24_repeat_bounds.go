//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml24RepeatBounds — 반복 입력 묶음의 data-min이 data-max보다 큰가
package stml

import "fmt"

// stml24RepeatBounds reports a repeated group whose data-min exceeds its
// data-max: no item count satisfies it.
func stml24RepeatBounds(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		r := v.El.Repeat
		if r != nil && r.Max > 0 && r.Min > r.Max {
			out = append(out, finding{Pos: v.El.Pos, Message: fmt.Sprintf("data-min %d is greater than data-max %d", r.Min, r.Max), Advice: "Swap them or fix one"})
		}
	}
	return out
}
