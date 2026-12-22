//ff:type feature=stml type=model
//ff:what Contract — 컴포넌트 계약 하나(components/<name>.yaml: props, 필수 prop, 이벤트, 구현 .tsx 경로)
package stml

// Contract is components/<name>.yaml: the props a component takes (its
// data-in keys) and the events it emits (its data-out keys).
type Contract struct {
	Name       string             // component name (kebab-case)
	File       string             // path of the .yaml
	TSX        string             // path of components/<name>.tsx; "" when missing
	Props      map[string]*Schema // prop name -> schema
	PropOrder  []string           // prop names in written order
	Required   []string           // required prop names
	Events     map[string]*Schema // event name -> payload schema
	EventOrder []string           // event names in written order
}
