//ff:func feature=stml type=util control=sequence
//ff:what byteAt — i번째 바이트, 범위 밖이면 0
package stml

// byteAt returns raw[i], or 0 when i is out of range.
func byteAt(raw []byte, i int) byte {
	if i < 0 || i >= len(raw) {
		return 0
	}
	return raw[i]
}
