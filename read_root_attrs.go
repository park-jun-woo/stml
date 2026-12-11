//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what readRootAttrs — 페이지 뿌리의 data-route·data-layout·data-access·data-roles·data-feature를 Page에 담는다
package stml

// readRootAttrs reads the page attributes written on the page root.
func readRootAttrs(p *Page) {
	for _, a := range p.Root.Attrs {
		switch a.Name {
		case "data-route":
			p.Route, p.RoutePos = a.Value, a.ValuePos
		case "data-layout":
			p.Layout = a.Value
		case "data-access":
			p.Access = a.Value
		case "data-roles":
			p.Roles = splitItems(a.Value, ",")
		case "data-feature":
			p.Feature = a.Value
		}
	}
}
