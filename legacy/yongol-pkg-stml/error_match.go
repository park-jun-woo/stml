//ff:type feature=stml type=model
//ff:what ErrorMatch — data-on-error 값의 한 항목("409" 또는 "409:email_taken")
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// ErrorMatch is one "<status>[:<code>]" item of data-on-error: an HTTP
// status (400..599) and, optionally, the error code the response body
// carries.
type ErrorMatch struct {
	Status int
	Code   string // "" when the case matches every code of the status
	Pos    diagnostic.Pos
}
