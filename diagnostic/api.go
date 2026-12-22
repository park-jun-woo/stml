// Package diagnostic retains the public library import path.
package diagnostic

import impl "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

func ByteCol(src []byte, line, col int) int                 { return impl.ByteCol(src, line, col) }
func CheckCode(code string, level Level) error              { return impl.CheckCode(code, level) }
func CheckCodeUse(infos []CodeInfo, dirs ...string) []error { return impl.CheckCodeUse(infos, dirs...) }

type CodeInfo = impl.CodeInfo

func CodeLevel(code string) (level Level, ok bool) { return impl.CodeLevel(code) }
func Compare(a, b Diagnostic) int                  { return impl.Compare(a, b) }

type Diagnostic = impl.Diagnostic

func Equal(a, b Diagnostic) bool { return impl.Equal(a, b) }

type Example = impl.Example

func Generable(diags []Diagnostic) bool                 { return impl.Generable(diags) }
func GenerateCodes(pkg string, infos []CodeInfo) []byte { return impl.GenerateCodes(pkg, infos) }

type Level = impl.Level

const LevelCheck = impl.LevelCheck
const LevelLint = impl.LevelLint

func MustParseCodes(data []byte) []CodeInfo      { return impl.MustParseCodes(data) }
func ParseCodes(data []byte) ([]CodeInfo, error) { return impl.ParseCodes(data) }

type Phase = impl.Phase

const PhaseParse = impl.PhaseParse
const PhaseValidate = impl.PhaseValidate

type Pos = impl.Pos

func Sort(diags []Diagnostic) { impl.Sort(diags) }
