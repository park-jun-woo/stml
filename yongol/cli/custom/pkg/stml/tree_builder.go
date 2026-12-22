//ff:type feature=stml type=model
//ff:what treeBuilder — 토큰을 받아 위치가 붙은 요소 트리를 만드는 상태(파일, 줄 시작, 열린 요소, 최상위 내용, 진단)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// treeBuilder turns tokenizer output into an element tree. HTML's implied
// end tags and tree fix-ups are not applied: every non-void element must be
// closed explicitly, and anything else is a STP-002 diagnostic.
type treeBuilder struct {
	file  string
	lines []int       // byte offset of each line start
	stack []*htmlNode // open elements, innermost last
	top   []htmlKid   // top-level content
	diags []diagnostic.Diagnostic
}
