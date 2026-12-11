package stml

import "regexp"

// sinkRe is the closed set of data-capture sinks: the access token, the
// refresh token, a pending token (an MFA step, temporary decision 10) and a
// claim.
var sinkRe = regexp.MustCompile(`^auth\.(token|refresh|pending|claims\.[A-Za-z_][A-Za-z0-9_]*)$`)
