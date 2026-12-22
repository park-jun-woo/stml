//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what elem — 시험용 요소(태그, 종류, 이름, in, out, 자식; 자식의 Parent를 잇는다)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// elem builds one element with its children.
func elem(tag string, kind stml.Kind, name string, in, out *stml.Block, children ...*stml.Element) *stml.Element {
	el := &stml.Element{Tag: tag, Kind: kind, Name: name, In: in, Out: out, Children: children}
	for _, c := range children {
		c.Parent = el
	}
	return el
}
