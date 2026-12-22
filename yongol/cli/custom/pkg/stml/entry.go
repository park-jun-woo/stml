//ff:type feature=stml type=model
//ff:what Entry — 블록이나 객체 값 안의 이름: 값 한 쌍
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Entry is one "name: value" pair of a block or of a nested object.
type Entry struct {
	Name    string
	NamePos diagnostic.Pos
	Value   Value
}
