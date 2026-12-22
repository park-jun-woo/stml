package stml

import "regexp"

// Value shapes. Each is the whole-value pattern of one kind of name.
var (
	opNameRe    = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)                                      // operationId
	pageNameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)                                    // page or layout name (file name without .html)
	kebabRe     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)                            // component name, icon, class
	featureRe   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)                                        // features.yaml feature id
	roleRe      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)                               // role name
	routeRe     = regexp.MustCompile(`^/$|^(/([a-z0-9][a-z0-9_.-]*|:[A-Za-z_][A-Za-z0-9_]*))+$`) // route pattern
	schemaRefRe = regexp.MustCompile(`^#/components/schemas/[A-Za-z_][A-Za-z0-9_.-]*$`)          // OpenAPI schema reference
	blockNameRe = regexp.MustCompile(`^[\p{L}_](?:[\p{L}\p{Nd}_-]*[\p{L}\p{Nd}_])?$`)            // data-in / data-out entry name, prop, event
	accessRe    = regexp.MustCompile(`^(auth|guest|public)$`)                                    // data-access
	emptyRe     = regexp.MustCompile(`^$`)                                                       // valueless attribute
	falseRe     = regexp.MustCompile(`^false$`)                                                  // data-menu
	urlRe       = regexp.MustCompile(`^\S+$`)                                                    // href
)
