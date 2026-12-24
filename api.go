// Package stml retains the public library import path.
package stml

import impl "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
import "github.com/tangine/tangstd/go/pkg/diagnostic"

type Attr = impl.Attr
type Block = impl.Block

func Check(site *Site) []diagnostic.Diagnostic { return impl.Check(site) }

var CodeInfos = impl.CodeInfos

const CodeRead = impl.CodeRead
const CodeSyntax = impl.CodeSyntax
const CodeTag = impl.CodeTag
const CodeHTMLAttr = impl.CodeHTMLAttr
const CodeUnknownData = impl.CodeUnknownData
const CodeFileKind = impl.CodeFileKind
const CodeValue = impl.CodeValue
const CodeDuplicateAttr = impl.CodeDuplicateAttr
const CodeStructure = impl.CodeStructure
const CodeNotRead = impl.CodeNotRead
const CodeText = impl.CodeText
const CodeBlockSyntax = impl.CodeBlockSyntax
const CodeBlockShape = impl.CodeBlockShape
const CodeBlockDuplicate = impl.CodeBlockDuplicate
const CodeContractSyntax = impl.CodeContractSyntax
const CodeContractSchema = impl.CodeContractSchema
const CodeRootOnly = impl.CodeRootOnly
const CodeHost = impl.CodeHost
const CodeSlot = impl.CodeSlot
const CodeCarry = impl.CodeCarry
const CodeRolesAccess = impl.CodeRolesAccess
const CodeNoTSX = impl.CodeNoTSX
const CodeRouteCollision = impl.CodeRouteCollision
const CodeRouteParam = impl.CodeRouteParam
const CodeLinkTarget = impl.CodeLinkTarget
const CodeRedirectSegments = impl.CodeRedirectSegments
const CodeRedirectTarget = impl.CodeRedirectTarget
const CodeOutlet = impl.CodeOutlet
const CodeLayoutRef = impl.CodeLayoutRef
const CodeSitemapPage = impl.CodeSitemapPage
const CodeSitemapItem = impl.CodeSitemapItem
const CodeSitemapDuplicate = impl.CodeSitemapDuplicate
const CodeSitemapIndex = impl.CodeSitemapIndex
const CodeUnwrittenKey = impl.CodeUnwrittenKey
const CodeWritePath = impl.CodeWritePath
const CodeReservedRead = impl.CodeReservedRead
const CodeSharedKey = impl.CodeSharedKey
const CodeEventKey = impl.CodeEventKey
const CodeActionTrigger = impl.CodeActionTrigger
const CodeKeyCycle = impl.CodeKeyCycle
const CodeInvalidates = impl.CodeInvalidates
const CodeNoContract = impl.CodeNoContract
const CodeUnknownProp = impl.CodeUnknownProp
const CodeMissingProp = impl.CodeMissingProp
const CodeUnknownEvent = impl.CodeUnknownEvent
const CodeKindConflict = impl.CodeKindConflict
const CodeSegmentUnread = impl.CodeSegmentUnread
const CodeGroupLabel = impl.CodeGroupLabel
const CodeUnusedLayout = impl.CodeUnusedLayout
const CodeUnreadKey = impl.CodeUnreadKey
const CodeUnusedContract = impl.CodeUnusedContract

type Contract = impl.Contract
type CtxRef = impl.CtxRef
type Element = impl.Element
type Entry = impl.Entry

const SitemapFile = impl.SitemapFile
const LayoutsDir = impl.LayoutsDir
const ComponentsDir = impl.ComponentsDir

var Grammar = impl.Grammar

type Kind = impl.Kind

const KindLayout = impl.KindLayout
const KindFetch = impl.KindFetch
const KindAction = impl.KindAction
const KindComponent = impl.KindComponent
const KindOutlet = impl.KindOutlet

type Layout = impl.Layout
type Page = impl.Page

func ParseDir(dir string) (*Site, []diagnostic.Diagnostic) { return impl.ParseDir(dir) }

type Ref = impl.Ref

const KeyRoute = impl.KeyRoute
const KeyQuery = impl.KeyQuery
const KeyCurrentClaim = impl.KeyCurrentClaim
const KeyCarry = impl.KeyCarry
const KeyEnv = impl.KeyEnv
const KeySession = impl.KeySession

type Schema = impl.Schema
type Site = impl.Site
type Sitemap = impl.Sitemap
type SitemapBlock = impl.SitemapBlock
type SitemapItem = impl.SitemapItem
type Value = impl.Value
type ValueKind = impl.ValueKind

const ValueRef = impl.ValueRef
const ValueLiteral = impl.ValueLiteral
const ValueObject = impl.ValueObject
const ValueArray = impl.ValueArray
