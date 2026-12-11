//ff:func feature=stml type=parser control=sequence
//ff:what decorator.access — data-access 값(guest, public, auth, pending:<용도>)을 읽는다
package stml

import (
	"fmt"
	"strings"
)

// access reads a data-access value.
func (d *decorator) access(a Attr) *Access {
	kind, purpose, pending := strings.Cut(a.Value, ":")
	ok := (kind == "guest" || kind == "public" || kind == "auth") && !pending
	ok = ok || (kind == "pending" && isIdent(purpose))
	if !ok {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("data-access %q is not an access", a.Value), `Use guest, public, auth or pending:<use> (e.g. pending:mfa)`)
		return nil
	}
	return &Access{Kind: kind, Purpose: purpose, Pos: a.ValuePos}
}
