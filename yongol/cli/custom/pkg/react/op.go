//ff:type feature=react type=model
//ff:what Op — OA operation 하나를 부르는 법(메서드, 경로, 매개변수, 요청 본문 필드, 인증 없이 부르는지)
package react

// Op is one OpenAPI operation as the generated client calls it.
type Op struct {
	Method     string   // GET, POST, PUT, PATCH, DELETE (upper case)
	Path       string   // OpenAPI path template, e.g. /api/v1/posts/{id}
	Params     []Param  // path and query parameters
	HasBody    bool     // a JSON request body is declared
	BodyFields []string // top-level request body properties
	Public     bool     // security: [] (no bearer token)
}
