// Package core defines the edition 1 syntax tree and the shared typed front end.
package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	Version       = "0.22.0-alpha.1"
	Edition       = 1
	MaxSource     = 256 << 10
	MaxTokens     = 24000
	MaxDepth      = 96
	MaxDecls      = 256
	MaxSlots      = 256
	MaxArgs       = 16
	MaxItems      = 4096
	MaxText       = 64 << 10
	MaxSteps      = 1000000
	MaxDepthCalls = 64
	MaxAlloc      = 8 << 20
	MaxOutput     = 64 << 10
)

type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

func (s Span) To(t Span) Span { return Span{s.Start, t.End} }

type Position struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

func Locate(source string, at int) Position {
	at = min(max(at, 0), len(source))
	prefix := source[:at]
	return Position{strings.Count(prefix, "\n") + 1, utf8.RuneCountInString(prefix[strings.LastIndexByte(prefix, '\n')+1:]) + 1}
}

type Diagnostic struct {
	FieldShape Type      `json:"-"`
	Code       string    `json:"code"`
	Phase      string    `json:"phase"`
	Message    string    `json:"message"`
	Span       Span      `json:"span"`
	Start      *Position `json:"start,omitempty"`
	End        *Position `json:"end,omitempty"`
	Hint       string    `json:"hint,omitempty"`
	Obligation string    `json:"obligation,omitempty"`
}

func (d *Diagnostic) Error() string { return d.Code + " " + d.Message }
func (d *Diagnostic) At(src string) *Diagnostic {
	if d == nil {
		return nil
	}
	a, b := Locate(src, d.Span.Start), Locate(src, d.Span.End)
	d.Start, d.End = &a, &b
	return d
}
func Error(code, phase string, loc Span, format string, args ...any) *Diagnostic {
	return &Diagnostic{Code: code, Phase: phase, Span: loc, Message: fmt.Sprintf(format, args...)}
}
func (d *Diagnostic) Suggest(s string) *Diagnostic { d.Hint = s; return d }
func (d *Diagnostic) For(id string) *Diagnostic    { d.Obligation = id; return d }

// The front end only recovers its own explicit diagnostics.
func catch(dst **Diagnostic) {
	if v := recover(); v != nil {
		if d, ok := v.(*Diagnostic); ok {
			*dst = d
			return
		}
		panic(v)
	}
}
func Digest(src string) string {
	h := sha256.Sum256([]byte(src))
	return hex.EncodeToString(h[:])
}

type Type string

const (
	Int       Type = "Int"
	Bool      Type = "Bool"
	Text      Type = "Text"
	IntResult Type = "IntResult"
)

// Payload returns the success type, or the empty type for non-results.
func (t Type) Payload() Type {
	if t == IntResult {
		return Int
	}
	if strings.HasPrefix(string(t), "Result<") && strings.HasSuffix(string(t), ">") {
		return t[7 : len(t)-1]
	}
	return ""
}
func (t Type) Scalar() bool { return t == Int || t == Bool || t == Text }
func List(t Type) Type      { return "List<" + t + ">" }

// ListElement defines the closed element family. Eligibility never grants
// scalar operations (in particular equality or text conversion) to a role.
func (t Type) ListElement() bool { return t.Scalar() || t.Role() || t.Record() }

func (t Type) Item() Type {
	if t == Text {
		return Text
	}
	if strings.HasPrefix(string(t), "List<") && strings.HasSuffix(string(t), ">") {
		if elem := t[5 : len(t)-1]; elem.ListElement() {
			return elem
		}
	}
	return ""
}

type Domain struct{ Lo, Hi int64 }
type Binding struct {
	Name    string
	Loc     Span
	Type    Type
	Range   *Domain
	Slot    int
	Mutable bool
}
type Expr struct {
	Labels  []Target
	Match   *Match
	Collect *Collection
	Fold    *Fold
	Op      string
	Loc     Span
	NameLoc Span
	Value   string
	Args    []*Expr
	Type    Type
	Slot    int
	Depth   int
}
type Clause struct {
	ID    string
	Loc   Span
	Value *Expr
}
type Traversal struct {
	Position Binding
	Snapshot int
}
type Stmt struct {
	Traversal  *Traversal
	Op         string
	Loc        Span
	Binding    Binding
	Value      *Expr
	ID         string
	Then, Else []*Stmt
	Invariants []Clause
	Decreases  *Expr
}
type Func struct {
	RoleRefs          []Span // binder followed by its type uses
	FirstMatch        Span   // Diagnostic site only. The kernel checks the tree independently.
	Name, Module      string
	Loc, NameLoc      Span
	Task, Test        bool
	Params            []Binding
	Return            Type
	Requires, Ensures []Clause
	Body              []*Stmt
	Slots             []Type
}

func (f *Func) Key() string {
	if f.Module != "" {
		return f.Module + "." + f.Name
	}
	return f.Name
}
func (f *Func) Obligation(id string) string { return f.Key() + "#" + id }

type Reference struct {
	Use, Decl           Span
	Name, Detail, Scope string
	Function            bool
}
type Program struct {
	RoleInstances []RoleInstance
	Aliases       []*Alias
	TypeRefs      []Reference
	Projections   []Projection
	Source        string
	Functions     []*Func
	ByName        map[string]*Func
	Refs          []Reference
}

func Analyze(source string) (*Program, *Diagnostic) {
	p, d := Parse(source)
	if d != nil {
		return nil, d.At(source)
	}
	if d = Check(p); d != nil {
		return nil, d.At(source)
	}
	return p, nil
}
