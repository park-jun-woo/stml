//ff:type feature=stml type=model
//ff:what Access — data-access 값(guest, public, auth, pending:<용도>)과 위치
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Access is a data-access declaration: who may open the page (or every
// page of a sitemap block or subtree).
//
//	guest          only signed-out visitors; signed-in users are sent on
//	public         anyone, signed in or not
//	auth           signed-in users (data-roles narrows it further)
//	pending:<use>  holders of a pending token of that use (e.g. pending:mfa)
type Access struct {
	Kind    string // guest, public, auth, pending
	Purpose string // the token use after "pending:"; "" otherwise
	Pos     diagnostic.Pos
}
