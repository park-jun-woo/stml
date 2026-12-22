//ff:func feature=stml type=test-helper control=iteration dimension=1
//ff:what okBlocks — 문법서의 바른 예 블록(```<lang> ok <path>)을 [경로, 내용] 목록으로 모은다
package stml

import "strings"

// okBlocks collects the code blocks of doc marked "ok" in their info
// string ("```html ok frontend/index.html"), in order, as [path, body];
// path is what follows the mark ("" when missing).
func okBlocks(doc string) [][2]string {
	var blocks [][2]string
	inOK, open := false, false
	for _, line := range strings.Split(doc, "\n") {
		words := strings.Fields(strings.TrimPrefix(line, "```"))
		switch {
		case strings.HasPrefix(line, "```") && open:
			open, inOK = false, false
		case strings.HasPrefix(line, "```") && len(words) >= 2 && words[1] == "ok":
			open, inOK = true, true
			blocks = append(blocks, [2]string{strings.Join(words[2:], " "), ""})
		case strings.HasPrefix(line, "```"):
			open = true
		case inOK:
			blocks[len(blocks)-1][1] += line + "\n"
		}
	}
	return blocks
}
