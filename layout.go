//ff:type feature=stml type=model
//ff:what Layout — 레이아웃 파일 하나(이름, 뿌리 요소, 문서 순서 요소 목록)
package stml

// Layout is one layouts/<name>.html file. It has exactly one outlet
// (<slot data-outlet>) where the page is drawn.
type Layout struct {
	Name     string   // file name without .html
	File     string   // path of the file
	Root     *Element // the single root element; nil when the file failed to parse
	Elements []*Element
}
