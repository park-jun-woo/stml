//ff:func feature=stml type=rule control=sequence
//ff:what ruleWritePath — 쓰는 경로가 규칙 밖이면 진단한다(예약 키 쓰기 예외, 한 단 쓰기; STV-045)
package stml

// ruleWritePath reports data-out paths that may not be written.
func ruleWritePath(f *facts) []finding { return f.eachUse(writePathAt) }
