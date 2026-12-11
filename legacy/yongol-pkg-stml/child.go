//ff:type feature=stml type=model
//ff:what Child — 요소 내용 한 칸(자식 요소 또는 글자), 문서 순서
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Child is one item of an element's content in document order: either a
// child element or a run of text. Text is whitespace-collapsed and trimmed;
// whitespace-only runs are not kept.
type Child struct {
	Element *Element       // nil for text
	Text    string         // static text (a label, a message); "" for an element
	Pos     diagnostic.Pos // first non-space byte of the text, or the element's '<'
}
