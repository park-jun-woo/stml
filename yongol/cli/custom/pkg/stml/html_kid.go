//ff:type feature=stml type=model
//ff:what htmlKid — 요소 내용 한 칸(자식 요소 또는 공백을 접은 글자), 문서 순서
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// htmlKid is one item of an element's content in document order: a child
// element or a run of text (whitespace collapsed, whitespace-only runs are
// not kept).
type htmlKid struct {
	Node *htmlNode      // nil for text
	Text string         // "" for an element
	Pos  diagnostic.Pos // first non-space byte of the text, or the element's '<'
}
