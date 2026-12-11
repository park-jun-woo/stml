//ff:func feature=stml type=parser control=selection
//ff:what treeBuilder.token — 토큰 하나를 종류별로 트리에 반영한다(시작·끝 태그, 글자, 주석, 문서형)
package stml

import (
	"github.com/park-jun-woo/yongol/pkg/diagnostic"
	"golang.org/x/net/html"
)

// token applies one token at byte offset off.
func (b *treeBuilder) token(tt html.TokenType, tok html.Token, raw []byte, off int) {
	switch tt {
	case html.StartTagToken:
		b.open(tok.Data, raw, off, false)
	case html.SelfClosingTagToken:
		b.open(tok.Data, raw, off, true)
	case html.EndTagToken:
		b.close(tok.Data, off)
	case html.TextToken:
		b.text(tok.Data, raw, off)
	case html.CommentToken:
		b.comment(tok.Data, raw, off)
	default:
		b.report(b.pos(off), diagnostic.LevelCheck, CodeTag, "<!DOCTYPE> is not allowed in STML", "STML files are fragments; start with the page's root element")
	}
}
