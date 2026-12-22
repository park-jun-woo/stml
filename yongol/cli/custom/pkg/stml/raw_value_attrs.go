package stml

// rawValueAttrs are the attributes whose values are kept exactly as written
// (no character-reference decoding): the block attributes, so every block
// position is a byte position of the file.
var rawValueAttrs = map[string]bool{"data-in": true, "data-out": true}
