//ff:type feature=react type=model
//ff:what fixedNames — 생성 페이지·레이아웃이 고정으로 쓰는 TS 이름(훅 결과, 런타임 함수, 콜백 인자)
package react

// fixedNames are identifiers a generated view uses as they are; ctx-derived
// names never take them.
var fixedNames = []string{
	"params", "searchParams", "setSearchParams", "location", "claims", "navigate", "queryClient", "menu", "MENU",
	"api", "call", "literal", "opaque", "sub", "group", "list", "need", "slotOf", "carryOf", "withQuery",
	"saveSession", "clearSession", "refreshToken", "useClaims", "useMenu", "Outlet",
	"useParams", "useSearchParams", "useLocation", "useNavigate", "useQuery", "useMutation", "useQueryClient",
	"EventValue", "components", "Number", "String", "JSON",
	"e", "d", "v", "prev",
}
