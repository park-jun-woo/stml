//ff:func feature=react type=generator control=selection
//ff:what view.linkTrigger — 키가 이벤트 키이고 action에 아직 계기가 없으면 둘을 잇는다
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// linkTrigger ties action el to event key when key is an event key and
// neither side is tied yet.
func (v *view) linkTrigger(el *stml.Element, key string) {
	if _, isEvent := v.events[key]; !isEvent {
		return
	}
	if _, tied := v.triggerOf[el]; tied {
		return
	}
	if _, tied := v.actionOf[key]; tied {
		return
	}
	v.triggerOf[el] = key
	v.actionOf[key] = el
}
