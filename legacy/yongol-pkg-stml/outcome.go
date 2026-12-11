//ff:type feature=stml type=model
//ff:what Outcome — 결과별 분기 <template data-outcome> 하나(조건 또는 나머지)
package stml

// Outcome is a <template data-outcome> inside an action: when the 2xx
// response matches When (or always, for the default "*"), the action goes
// to the template's data-redirect and carries its data-carry values.
type Outcome struct {
	Default bool   // data-outcome="*"
	When    *Guard // condition on the response; nil for the default
}
