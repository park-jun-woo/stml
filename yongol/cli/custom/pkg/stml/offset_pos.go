//ff:func feature=stml type=util control=iteration dimension=1
//ff:what offsetPos — 속성 값 첫 바이트 위치에서 값 안 바이트 위치까지 줄·열을 센다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// offsetPos returns the position of byte off of text, a value that starts
// at base: lines advance at '\n', columns count bytes.
func offsetPos(base diagnostic.Pos, text string, off int) diagnostic.Pos {
	p := base
	for i := 0; i < off && i < len(text); i++ {
		if text[i] == '\n' {
			p.Line, p.Col = p.Line+1, 1
			continue
		}
		p.Col++
	}
	return p
}
