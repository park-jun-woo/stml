//ff:type feature=stml type=model
//ff:what fileReader — 페이지·레이아웃 파일 하나를 요소 모델로 읽는 상태(파일, 레이아웃 여부, 읽은 요소, 진단)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// fileReader reads the element tree of one page or layout file into
// Elements.
type fileReader struct {
	file     string
	layout   bool       // a layouts/*.html file (<slot> allowed)
	elements []*Element // every element in document order
	diags    []diagnostic.Diagnostic
}
