//ff:func feature=react type=test-helper control=sequence
//ff:what ref — 시험용 ctx 참조 값(ctx["k"] 또는 ctx["k"]["s"])
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// ref builds the value ctx["path[0]"]["path[1]"].
func ref(path ...string) stml.Value {
	return stml.Value{Kind: stml.ValueRef, Ref: &stml.CtxRef{Path: path}}
}
