//ff:type feature=stml type=model
//ff:what Kind — 요소 종류(뼈대, fetch, action, 컴포넌트, outlet)
package stml

// Kind is what an element does.
type Kind int

// The element kinds.
const (
	KindLayout    Kind = iota // skeleton element: tag and class only
	KindFetch                 // data-fetch="Op": OA GET call
	KindAction                // data-action="Op": OA non-GET call
	KindComponent             // data-component="name": drawn by a user component
	KindOutlet                // <slot data-outlet> in a layout
)
