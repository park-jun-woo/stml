//ff:type feature=stml type=model
//ff:what blockParser — data-in·data-out 값 하나를 읽는 상태(쓴 그대로의 값, 읽는 위치, 값 첫 바이트 위치)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// blockParser reads one data-in or data-out value. The grammar is TANGDOWN's
// input/output block grammar (with {...}, into {...}) with the keyword ctx.
type blockParser struct {
	src  string         // the value exactly as written
	i    int            // read offset into src
	base diagnostic.Pos // position of src[0]
}
