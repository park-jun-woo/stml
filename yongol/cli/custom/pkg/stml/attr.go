//ff:type feature=stml type=model
//ff:what Attr — 요소에 적힌 속성 하나(이름, 값, 값 없음 여부, 이름·값 위치, 바깥 따옴표)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Attr is one attribute exactly as written on a start tag.
type Attr struct {
	Name      string         // lower-case attribute name
	Value     string         // value with character references decoded; data-in and data-out as written (byte positions)
	Valueless bool           // written without "="
	Quote     byte           // '\'', '"' or 0 (unquoted / valueless)
	Pos       diagnostic.Pos // first byte of the name
	ValuePos  diagnostic.Pos // first byte of the value inside the quotes; Pos when valueless
}
