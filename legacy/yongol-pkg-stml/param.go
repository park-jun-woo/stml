//ff:type feature=stml type=model
//ff:what Param — data-param-* 하나(파라미터 이름, 적힌 접미사, 값 원천, 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Param is one data-param-<name> attribute: an operation argument (path or
// query parameter) and where its value comes from.
type Param struct {
	Name   string         // the suffix in camelCase, as the legacy parser derived it ("gallery-id" → "galleryId")
	Attr   string         // the suffix as written ("gallery-id")
	Source Source         // where the value comes from
	Pos    diagnostic.Pos // the attribute name
}
