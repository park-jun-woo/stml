//ff:type feature=stml type=model
//ff:what keyInfo — 예약 키가 아닌 ctx 키 하나를 쓰는 곳과 읽는 곳
package stml

// keyInfo is one non-reserved ctx key of a scope with the uses that write
// and read it.
type keyInfo struct {
	Name    string
	Writers []keyUse
	Readers []keyUse
}
