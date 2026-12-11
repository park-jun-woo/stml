//ff:func feature=stml type=rule control=sequence
//ff:what ruleLinkTarget — data-link가 없는 페이지를 가리키면 진단한다(STV-029)
package stml

// ruleLinkTarget reports data-link names that are no page.
func ruleLinkTarget(f *facts) []finding { return f.each(f.linkTargetAt) }
