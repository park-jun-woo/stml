//ff:type feature=react type=model
//ff:what argMode — op 인자를 만드는 자리(fetch 호출, action 호출)
package react

// argMode says which kind of element an op call is built for.
type argMode int

const (
	argFetch  argMode = iota // a fetch: useQuery, no request body
	argAction                // an action: useMutation, may take the event value as the whole body
)
