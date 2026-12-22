//ff:func feature=react type=test-helper control=sequence
//ff:what ent — 시험용 블록 항목(이름: 값)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// ent builds one "name: value" entry.
func ent(name string, v stml.Value) stml.Entry {
	return stml.Entry{Name: name, Value: v}
}
