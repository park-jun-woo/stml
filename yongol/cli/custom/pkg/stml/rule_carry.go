//ff:func feature=stml type=rule control=sequence
//ff:what ruleCarry — carry 쓰기·읽기를 진단한다(data-redirect action만 쓰고, 읽는 이름은 그 페이지로 오는 action이 쓴다; STV-018)
package stml

// ruleCarry reports carry writes by anything but an action with
// data-redirect and carry reads that no redirect to the page carries.
func ruleCarry(f *facts) []finding { return f.eachUse(f.carryAt) }
