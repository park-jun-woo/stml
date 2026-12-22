//ff:func feature=react type=test-helper control=sequence
//ff:what obj — 시험용 객체 꼴 블록({이름: 값, …})
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// obj builds an object-form block.
func obj(entries ...stml.Entry) *stml.Block {
	return &stml.Block{Entries: entries}
}
