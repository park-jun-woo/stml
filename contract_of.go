//ff:func feature=contract type=accessor control=sequence
//ff:what contractOf — 컴포넌트 요소의 계약(컴포넌트가 아니거나 계약이 없으면 nil)
package stml

// contractOf returns the contract of component element el; nil for other
// elements and components without a contract.
func contractOf(site *Site, el *Element) *Contract {
	if el.Kind != KindComponent {
		return nil
	}
	return site.Components[el.Name]
}
