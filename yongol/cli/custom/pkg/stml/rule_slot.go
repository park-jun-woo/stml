//ff:func feature=stml type=rule control=sequence
//ff:what ruleSlot — data-outlet 없는 <slot>을 진단한다(STV-009)
package stml

// ruleSlot reports <slot> elements that are not the outlet.
func ruleSlot(f *facts) []finding { return f.each(slotAt) }
