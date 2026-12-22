// Package react retains the public library import path.
package react

import impl "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/react"

type Auth = impl.Auth

func Generate(in Input) (map[string][]byte, error) { return impl.Generate(in) }

type Head = impl.Head
type HeadImage = impl.HeadImage
type HeadLink = impl.HeadLink
type Input = impl.Input
type Op = impl.Op
type Param = impl.Param
