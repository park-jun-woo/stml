//ff:type feature=stml type=model
//ff:what CtxRef — ctx 참조 하나(ctx["k"] 또는 ctx["k"]["s"])와 위치
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// CtxRef is ctx["k"] or ctx["k"]["s"]: Path holds one or two keys.
type CtxRef struct {
	Path []string
	Pos  diagnostic.Pos // the 'c' of ctx
}
