//ff:func feature=stml type=rule control=sequence
//ff:what ruleRootOnly — 페이지 속성(data-route 등)이 페이지 뿌리 밖에 있으면 진단한다(STV-001)
package stml

// ruleRootOnly reports page attributes below the page root or in a layout.
func ruleRootOnly(f *facts) []finding { return f.each(rootOnlyAt) }
