//ff:type feature=stml type=model
//ff:what Attr — 요소에 적힌 속성 하나(이름, 값, 값 없음 여부, 이름·값 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Attr is one attribute exactly as written on a start tag. Every attribute
// is kept, read or not, so nothing on the page is dropped silently.
type Attr struct {
	Name      string         // lower-case attribute name
	Value     string         // value with character references decoded
	Valueless bool           // written without "=" (e.g. data-outlet)
	Pos       diagnostic.Pos // first byte of the name
	ValuePos  diagnostic.Pos // first byte of the value inside the quotes; Pos when valueless
}
