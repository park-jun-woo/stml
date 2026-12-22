//ff:func feature=stml type=rule control=sequence
//ff:what ruleReservedRead — 예약 키 읽기 규칙 위반(session 읽기, 레이아웃의 route, 맨 예약 키)을 진단한다(STV-046)
package stml

// ruleReservedRead reports reads of reserved keys that break their rules.
func ruleReservedRead(f *facts) []finding { return f.eachUse(reservedReadAt) }
