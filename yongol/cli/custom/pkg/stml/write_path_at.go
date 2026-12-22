//ff:func feature=stml type=rule control=sequence
//ff:what writePathAt — 쓰기 하나가 규칙 밖인지
package stml

// writePathAt reports u when it is a write its element may not make.
func writePathAt(u keyUse) []finding {
	if !u.Write {
		return nil
	}
	if msg := writeProblem(u); msg != "" {
		return []finding{{u.Ref.Pos, msg, "See GRAMMAR.md, ctx and reserved keys"}}
	}
	return nil
}
