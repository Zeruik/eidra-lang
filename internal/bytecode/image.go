// Package bytecode assembles symbolic IR and validates source-carrying EIB images.
package bytecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ir"
	"github.com/Zeruik/eidra-lang/internal/value"
)

const Version = 1
const magic = "EIB\x00\x01\x00\x00\x00"
const Width = 5 // opcode followed by an unsigned little-endian immediate

const (
	Tick byte = iota + 1
	Load
	Store
	Literal
	Unary
	Binary
	Builtin
	Call
	List
	BranchFalse
	Jump
	Short
	Requires
	Ensures
	Assert
	Invariant
	Reset
	Decrease
	Save
	Result
	Finish
	Show
	Record
	Field
	Fold
	Collect
	BranchErr
	Admit
)

var codes = map[string]byte{
	"tick": Tick, "load": Load, "store": Store, "literal": Literal, "unary": Unary,
	"binary": Binary, "builtin": Builtin, "call": Call, "list": List, "branchFalse": BranchFalse,
	"jump": Jump, "short": Short, "requires": Requires, "ensures": Ensures, "assert": Assert,
	"invariant": Invariant, "reset": Reset, "decrease": Decrease, "save": Save, "result": Result, "finish": Finish, "show": Show, "record": Record, "field": Field, "fold": Fold, "collect": Collect,
	"branchErr": BranchErr, "admit": Admit,
}

type Meta struct {
	Collect    *ir.Collection
	Fold       *ir.Fold
	Loc        core.Span
	Type       core.Type
	Kind, Text string
	Literal    value.Value
}
type Function struct {
	Name     string
	Loc      core.Span
	Params   []ir.Parameter
	Slots    []core.Type
	Measures int
	Code     []byte
	Table    []Meta
}
type Image struct {
	Functions []*Function
	ByName    map[string]*Function
	IRDigest  [32]byte
}

func Assemble(m ir.Module) *Image {
	if m.Version != ir.Version || m.Edition != core.Edition {
		panic("unsupported internal IR")
	}
	canonical, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	im := &Image{ByName: map[string]*Function{}, IRDigest: sha256.Sum256(canonical)}
	for _, sym := range m.Functions {
		f := &Function{Name: sym.Name, Loc: sym.Loc, Params: sym.Params, Slots: sym.Slots, Measures: sym.Measures}
		labels := map[int]int{}
		pc := 0
		for _, in := range sym.Code {
			if in.Op == "label" {
				labels[in.N] = pc
			} else {
				pc++
			}
		}
		f.Table = make([]Meta, 0, pc)
		f.Code = make([]byte, 0, pc*Width)
		for _, in := range sym.Code {
			if in.Op == "label" {
				continue
			}
			code := codes[in.Op]
			if code == 0 {
				panic("unrecognized IR opcode")
			}
			n := in.N
			switch code {
			case Jump, BranchFalse, Short, BranchErr:
				target, ok := labels[n]
				if !ok || target >= pc {
					panic("unbound IR label")
				}
				n = target
			}
			meta := Meta{Collect: in.Collect, Fold: in.Fold, Loc: in.Loc, Type: in.Type, Kind: in.Op, Text: in.Text}
			if code == Literal {
				meta.Literal = value.Literal(in.Type, in.Text)
			}
			f.Table = append(f.Table, meta)
			f.Code = append(f.Code, code)
			f.Code = binary.LittleEndian.AppendUint32(f.Code, uint32(n))
		}
		im.Functions = append(im.Functions, f)
		im.ByName[f.Name] = f
	}
	return im
}

func Compile(p *core.Program) *Image { return Assemble(ir.Lower(p)) }

// Encode embeds source for transparent, deterministic validation. No paths,
// wall-clock timestamps, environment values, or process identifiers are stored.
func Encode(src string, im *Image) []byte {
	out := append([]byte(nil), magic...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(src)))
	out = append(out, src...)
	out = append(out, im.IRDigest[:]...)
	for _, f := range im.Functions {
		out = binary.LittleEndian.AppendUint32(out, uint32(len(f.Code)))
		out = append(out, f.Code...)
	}
	h := sha256.Sum256(out)
	return append(out, h[:]...)
}

// Decode never decodes untrusted metadata or jumps. The loader reconstructs
// the trusted table from bounded source, then checks every serialized byte.
// The VM executes instruction slices from the validated file.
func Decode(raw []byte) (*core.Program, *Image, *core.Diagnostic) {
	bad := core.Error("E3200", "artifact", core.Span{}, "invalid, altered or incompatible EIB image").Suggest("Rebuild from trusted edition 1 source.")
	if len(raw) < 76 || len(raw) > 8<<20 || !bytes.HasPrefix(raw, []byte(magic)) {
		return nil, nil, bad
	}
	n := int(binary.LittleEndian.Uint32(raw[8:12]))
	if n < 0 || n > core.MaxSource || n > len(raw)-76 {
		return nil, nil, bad
	}
	digest := sha256.Sum256(raw[:len(raw)-32])
	if !bytes.Equal(digest[:], raw[len(raw)-32:]) {
		return nil, nil, bad
	}
	src := string(raw[12 : 12+n])
	p, d := core.Analyze(src)
	if d != nil {
		return nil, nil, bad
	}
	im := Compile(p)
	if !bytes.Equal(raw, Encode(src, im)) {
		return nil, nil, bad
	}
	offset := 12 + n + 32
	for _, f := range im.Functions {
		offset += 4
		end := offset + len(f.Code)
		f.Code = raw[offset:end:end]
		offset = end
	}
	return p, im, nil
}
