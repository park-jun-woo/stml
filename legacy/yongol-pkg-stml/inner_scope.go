//ff:func feature=stml type=parser control=sequence
//ff:what innerScope — 요소 자신의 fetch·options·each·action·fieldset이 여는, 자식에게 줄 데이터 맥락
package stml

import "slices"

// innerScope returns the scope el's children are read in: a data-fetch or
// data-options opens a new data source, data-each descends into an array
// (a data-each on the data-fetch element itself reads that fetch),
// data-action opens a request body and a fieldset data-field a nested
// group of it.
func innerScope(el *Element, s Scope) Scope {
	in := s
	if el.Fetch != nil {
		in.Fetch, in.Each = el.Fetch.Name, nil
	}
	if el.Options != nil {
		in.Fetch, in.Each = el.Options.Name, nil
	}
	if el.Each != nil {
		in.Each = append(slices.Clone(in.Each), el.Each.Name)
	}
	if el.Action != nil {
		in.Action, in.Group = el.Action.Name, nil
	}
	if el.Field != nil && el.Tag == "fieldset" {
		in.Group = append(slices.Clone(in.Group), el.Field.Name)
	}
	return in
}
