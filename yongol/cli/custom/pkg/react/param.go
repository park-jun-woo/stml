//ff:type feature=react type=model
//ff:what Param — OA 매개변수 하나(이름, 자리 path|query, 필수 여부)
package react

// Param is one path or query parameter of an operation.
type Param struct {
	Name     string
	In       string // path | query
	Required bool
	Type     string // OA schema type: string | integer | number | boolean ("" = string)
}
