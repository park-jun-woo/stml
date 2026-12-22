//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what judge — 측정값을 독립 맥락에 담아 해당 진단의 사안을 판정한다
package stml

import "github.com/tangine/tangine/go/pkg/tangine"

func judge(check func(tangine.Context, tangine.Backing) (float64, any), facts map[string]any) bool {
	ctx := tangine.NewContext()
	for key, value := range facts {
		ctx.Set(key, value)
	}
	score, _ := check(ctx, nil)
	return score > 0
}
