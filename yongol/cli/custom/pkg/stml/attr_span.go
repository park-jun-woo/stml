//ff:type feature=stml type=model
//ff:what attrSpan — 시작 태그 원문 안 속성 하나의 바이트 범위(이름, 값, 바깥 따옴표, 다음 읽을 곳)
package stml

// attrSpan is where one attribute sits in the raw bytes of a start tag.
type attrSpan struct {
	keyStart, keyEnd int
	valStart, valEnd int  // keyStart..keyStart when the attribute has no value
	hasValue         bool // "=" was written
	quote            byte // '\'', '"' or 0
	next             int  // where scanning continues
}
