//ff:func feature=contract type=rule control=sequence
//ff:what ruleNoContract — 계약 파일 없는 data-component를 진단한다(STV-052)
package stml

// ruleNoContract reports components without components/<name>.yaml.
func ruleNoContract(f *facts) []finding { return f.each(f.noContractAt) }
