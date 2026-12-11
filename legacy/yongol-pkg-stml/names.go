package stml

import "regexp"

// Value shapes. Each is the whole-value pattern of one kind of name.
var (
	opNameRe    = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)                                         // operationId, component name
	pageNameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)                                       // page or layout file name without .html
	identRe     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)                                    // one field or prop name
	fieldPathRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)         // dotted field path
	queryNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)                                  // URL query parameter name
	featureRe   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)                                           // features.yaml feature id (FTV-006)
	kebabRe     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)                               // icon, variant, size
	roleRe      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)                                  // role name
	routeRe     = regexp.MustCompile(`^/$|^(/([a-z0-9][a-z0-9_.-]*|:[A-Za-z_][A-Za-z0-9_]*\??))+$`) // route pattern
	staticRe    = regexp.MustCompile(`^/[^\s]*$`)                                                   // static path target
)
