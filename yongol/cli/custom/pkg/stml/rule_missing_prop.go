//ff:func feature=contract type=rule control=sequence
//ff:what ruleMissingProp — 컴포넌트에 필수 prop이 빠지면 진단한다(STV-054)
package stml

// ruleMissingProp reports components missing a required prop.
func ruleMissingProp(f *facts) []finding { return f.each(f.missingPropAt) }
