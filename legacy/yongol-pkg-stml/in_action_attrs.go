package stml

// inActionAttrs must sit inside a data-action element (STV-003): they are
// part of what the action sends or how its result is shown.
var inActionAttrs = []string{"data-field", "data-on-error", "data-on-success", "data-outcome", "data-confirm-input", "data-emit"}
