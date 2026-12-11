package stml

// bindless are the elements data-bind cannot show a value in: inputs show
// data-field, br and hr have no content.
var bindless = map[string]bool{"input": true, "select": true, "textarea": true, "br": true, "hr": true}
