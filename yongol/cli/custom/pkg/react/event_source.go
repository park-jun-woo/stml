//ff:type feature=react type=model
//ff:what eventSource — 이벤트 키를 쓰는 컴포넌트 요소와 그 이벤트 이름
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// eventSource is the component that writes an event key and the event.
type eventSource struct {
	Element *stml.Element
	Event   string // event name as in the contract (data-out entry name)
}
