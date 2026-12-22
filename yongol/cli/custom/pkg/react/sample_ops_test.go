//ff:func feature=react type=test-helper control=sequence
//ff:what sampleOps — 시험 사이트 op 표(sampleOpenAPI와 같은 내용)
package react

// sampleOps matches sampleOpenAPI.
func sampleOps() map[string]Op {
	return map[string]Op{
		"Login":          {Method: "POST", Path: "/api/login", HasBody: true, BodyFields: []string{"email", "password"}, Public: true},
		"Refresh":        {Method: "POST", Path: "/api/refresh", HasBody: true, BodyFields: []string{"refresh_token"}, Public: true},
		"Logout":         {Method: "POST", Path: "/api/logout", HasBody: true, BodyFields: []string{"refresh_token"}},
		"GetMe":          {Method: "GET", Path: "/api/me"},
		"ListPosts":      {Method: "GET", Path: "/api/posts", Params: []Param{{Name: "q", In: "query"}, {Name: "limit", In: "query", Type: "integer"}, {Name: "page", In: "query", Type: "integer"}, {Name: "draft", In: "query", Type: "boolean"}}},
		"CreatePost":     {Method: "POST", Path: "/api/posts", HasBody: true, BodyFields: []string{"title", "body"}},
		"GetPost":        {Method: "GET", Path: "/api/posts/{id}", Params: []Param{{Name: "id", In: "path", Required: true, Type: "integer"}}},
		"DeletePost":     {Method: "DELETE", Path: "/api/posts/{id}", Params: []Param{{Name: "id", In: "path", Required: true, Type: "integer"}, {Name: "reason", In: "query"}}},
		"ListUserPosts":  {Method: "GET", Path: "/api/users/{id}/posts", Params: []Param{{Name: "id", In: "path", Required: true}}},
		"RevokeSessions": {Method: "POST", Path: "/api/sessions/revoke"},
	}
}
