//ff:func feature=stml type=util control=sequence
//ff:what refText — ctx 참조를 쓴 꼴(ctx["a"]["b"])로
package stml

import "strings"

// refText writes r as it is written in a block.
func refText(r *CtxRef) string {
	return `ctx["` + strings.Join(r.Path, `"]["`) + `"]`
}
