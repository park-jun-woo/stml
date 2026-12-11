package stml

// lifecycles are the states of a fetch (or an array field, for empty) a
// guard can test with "<ref>.<lifecycle>".
var lifecycles = map[string]bool{"loading": true, "error": true, "empty": true, "forbidden": true, "notfound": true}
