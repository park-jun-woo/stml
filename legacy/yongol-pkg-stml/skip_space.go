//ff:func feature=stml type=util control=iteration dimension=1
//ff:what skipSpace — HTML 공백(스페이스, 탭, 줄바꿈, 폼피드)을 건너뛴 위치
package stml

// skipSpace returns the first index at or after i that is not HTML
// whitespace.
func skipSpace(raw []byte, i int) int {
	for i < len(raw) && (raw[i] == ' ' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\t' || raw[i] == '\f') {
		i++
	}
	return i
}
