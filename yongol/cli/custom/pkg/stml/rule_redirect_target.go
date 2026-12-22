//ff:func feature=stml type=rule control=sequence
//ff:what ruleRedirectTarget — data-redirect가 없는 페이지를 가리키면 진단한다(STV-031)
package stml

// ruleRedirectTarget reports data-redirect names that are no page.
func ruleRedirectTarget(f *facts) []finding { return f.each(f.redirectTargetAt) }
