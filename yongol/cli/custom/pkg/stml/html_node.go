//ff:type feature=stml type=model
//ff:what htmlNode — 토큰에서 만든 위치 보존 HTML 요소 하나(태그, 위치, 속성, 내용). 파일 종류별 모델로 바꾸기 전 단계
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// htmlNode is one element of a parsed STML file before it is read as a
// page, layout or sitemap element. The tree keeps text runs so the
// sitemap can read its labels and pages can report text.
type htmlNode struct {
	Tag   string         // lower-case tag name
	Pos   diagnostic.Pos // the '<' of the start tag
	Attrs []Attr
	Kids  []htmlKid
}
