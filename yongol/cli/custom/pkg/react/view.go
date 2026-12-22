//ff:type feature=react type=model
//ff:what view — 페이지나 레이아웃 하나를 React 컴포넌트로 만드는 동안의 상태(키 쓰는 요소, 이벤트, 이름, import, 쓰는 훅)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// view is one page or layout while it becomes a React component. The ctx
// keys are resolved here into direct wiring: response keys become slot
// constants, event keys become callbacks.
type view struct {
	in        *Input
	component string // React component name (PostDetailPage)
	layout    bool
	root      *stml.Element
	elements  []*stml.Element

	responses map[string]*stml.Element // response key -> the fetch/action writing it
	events    map[string]eventSource   // event key -> the component writing it
	actionOf  map[string]*stml.Element // event key -> the action it triggers
	triggerOf map[*stml.Element]string // action -> its event key
	hookVar   map[*stml.Element]string // fetch/action -> useQuery/useMutation constant
	slotVar   map[string]string        // response key -> slot constant
	fixedVar  map[string]string        // reserved ref ("route\x00PostID") -> hoisted constant
	fixedInit []string                 // hoisted constant lines, in first-use order
	logoutVar map[string]string        // logout op -> handler constant
	logouts   []string                 // handler declarations, in first-use order

	names *namer
	imp   *imports

	useParams, useSearch, useSetSearch, useLocation, useClaims bool
	useNavigate, useQueryClient, useMenu                       bool
}
