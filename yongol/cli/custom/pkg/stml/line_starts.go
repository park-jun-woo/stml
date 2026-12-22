//ff:func feature=stml type=util control=iteration dimension=1
//ff:what lineStarts — 원문에서 각 줄이 시작하는 바이트 위치 목록을 만든다
package stml

// lineStarts returns the byte offset of the start of every line of src.
func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}
