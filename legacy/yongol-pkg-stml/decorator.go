//ff:type feature=stml type=model
//ff:what decorator — 요소 트리에 data-* 선언을 읽어 넣는 상태(파일 종류와 진단)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// decorator reads the attributes of an element tree into the typed fields
// of Element, for one file of the given kind (kindPage, kindLayout,
// kindSitemap).
type decorator struct {
	kind  string
	diags []diagnostic.Diagnostic
}
