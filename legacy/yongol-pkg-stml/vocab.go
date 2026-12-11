//ff:type feature=stml type=model
//ff:what vocab — data-* 어휘 하나(읽기 함수와 읽는 파일 종류)
package stml

// vocab is one data-* attribute of the page and layout vocabulary: how to
// read it and in which kinds of file ("page", "layout" or both).
type vocab struct {
	read  func(*decorator, *Element, Attr)
	kinds string
}
