//ff:type feature=react type=model
//ff:what opArgs — op 호출 하나의 인자 식(경로 매개변수, 쿼리 매개변수, 본문 항목, 본문 전체)
package react

// opArgs are the argument expressions of one op call, as "key: expr".
type opArgs struct {
	path  []string
	query []string
	body  []string
	whole string // a bare data-in: the whole request body
}
