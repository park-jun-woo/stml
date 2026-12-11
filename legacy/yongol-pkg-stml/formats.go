package stml

// formats is the closed set of data-format values. yongol owns the set and
// the generator owns one runtime implementation of each (temporary decision
// 7: the Korean business formats are in the base set). Change it here.
var formats = map[string]bool{
	"money": true, "money.manwon": true, "money.eok": true, "money.hangul": true,
	"date": true, "datetime": true, "relative": true,
	"phone": true, "area.pyeong": true, "percent": true, "bytes": true, "mask.rrn": true,
	"label": true, // enum value → label from the label dictionary (location undecided, temporary decision 2)
}
