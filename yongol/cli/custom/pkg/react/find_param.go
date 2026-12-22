//ff:func feature=react type=util control=iteration dimension=1
//ff:what findParam — op의 경로·쿼리 매개변수 중 이름이 같은 것(없으면 nil)
package react

// findParam returns the parameter called name, or nil.
func findParam(op Op, name string) *Param {
	for i := range op.Params {
		if op.Params[i].Name == name {
			return &op.Params[i]
		}
	}
	return nil
}
