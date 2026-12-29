// Package cli is the process boundary shared by the command and integration tests.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/safe"
	"github.com/Zeruik/eidra-lang/internal/service"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
)

const help = `Eidra Language 路 TechABJ
Usage: eidra COMMAND [OPTIONS] FILE
  fmt           preview, --check or --out FILE.eidra
  check         resolve names and types
  build         build NAME.eidrap [--changed a,b] (new entry images only)
  review        run trusted tests and finite checks: review NAME.eidrap --replace lib=trial --function entry:lib.fn [--cases (stdin)] [--expect SHA256]
  project       project NAME.eidrap [--replace lib=trial,lib2=trial2] | use --project NAME.eidrap with check, compile, link, run or test
  link          link ENTRY.eidra --units a,b --out FILE.eidra
  inspect       validate an EIB image without running it
  compile       write an EIB image and a build manifest
  ir            emit versioned symbolic IR
  run           execute main from source or EIB (--engine vm|ref)
  test          run all named tests
  verify        finite proof [--function NAME] [--out FILE.receipt.json]
  audit         independently check --receipt FILE.receipt.json
  replay        turn a counterexample into a test [--out FILE.eidra]
  guard         compare protected syntax in BEFORE AFTER
  compare       compare two finite targets BEFORE AFTER --function NAME
  lsp | mcp     serve a local stdio protocol (no FILE)
  version       print tool version

Use --json for a machine-readable report. Runtime accepts --fuel N.
Supply relative paths inside the current directory. No network required.
`

type Options struct {
	Cases                                                                                          bool
	oracle                                                                                         *caseTable
	Command, File, Other, Engine, Out, Function, Receipt, Units, Project, Changed, Replace, Expect string
	Image                                                                                          *bytecode.Image
	JSON, Check                                                                                    bool
	Fuel                                                                                           int
}
type Report struct {
	Schema     string           `json:"schema"`
	Version    string           `json:"version"`
	Command    string           `json:"command"`
	Status     string           `json:"status"`
	Trust      string           `json:"trust"`
	Digest     string           `json:"sourceSha256,omitempty"`
	Data       any              `json:"data,omitempty"`
	Diagnostic *core.Diagnostic `json:"diagnostic,omitempty"`
	Plain      string           `json:"-"`
	Exit       int              `json:"exit"`
}

func New(command string) Report {
	return Report{Schema: "eidra.report/1", Version: core.Version, Command: command, Status: "error", Trust: "none"}
}
func (r Report) Failure(d *core.Diagnostic, exit int) Report {
	r.Diagnostic = d
	r.Exit = exit
	return r
}
func (r Report) OK(status, trust, plain string, data any) Report {
	r.Status = status
	r.Trust = trust
	r.Plain = plain
	r.Data = data
	return r
}

func usage(s string) *core.Diagnostic {
	return core.Error("E3100", "usage", core.Span{}, "%s", s).Suggest("See eidra help.")
}

func parse(args []string) (Options, *core.Diagnostic) {
	o := Options{Fuel: core.MaxSteps, Engine: "vm"}
	for _, a := range args {
		if a == "--json" {
			o.JSON = true
		}
	}
	if len(args) == 0 {
		o.Command = "help"
		return o, nil
	}
	o.Command = args[0]
	switch o.Command {
	case "--version", "-V":
		o.Command = "version"
	case "--help", "-h":
		o.Command = "help"
	}
	seen := make(map[string]bool)
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			if seen[arg] {
				return o, usage("duplicate option")
			}
			seen[arg] = true
		}
		switch arg {
		case "--json":
		case "--cases":
			o.Cases = true
		case "--check":
			o.Check = true
		case "--expect", "--replace", "--changed", "--project", "--units", "--fuel", "--engine", "--out", "--function", "--receipt":
			i++
			if i == len(args) || args[i] == "" || strings.HasPrefix(args[i], "-") {
				return o, usage("missing option value")
			}
			v := args[i]
			switch arg {
			case "--expect":
				o.Expect = v
			case "--replace":
				o.Replace = v
			case "--changed":
				o.Changed = v
			case "--project":
				o.Project = v
			case "--units":
				o.Units = v
			case "--fuel":
				n, err := strconv.Atoi(v)
				if err != nil || n < 1 || n > core.MaxSteps {
					return o, usage("invalid fuel limit")
				}
				o.Fuel = n
			case "--engine":
				o.Engine = v
			case "--out":
				o.Out = v
			case "--function":
				o.Function = v
			case "--receipt":
				o.Receipt = v
			}
		default:
			if strings.HasPrefix(arg, "-") || arg == "" {
				return o, usage("unknown option")
			}
			if o.File == "" {
				o.File = arg
			} else if o.Other == "" {
				o.Other = arg
			} else {
				return o, usage("too many input files")
			}
		}
	}
	allowed := map[string]string{
		"--cases": " review ", "--expect": " review ", "--replace": " project review ", "--changed": " build ", "--fuel": " run test ", "--engine": " run test ", "--units": " link ", "--project": " link check compile run test ", "--out": " link compile ir fmt verify replay ",
		"--function": " verify audit replay compare review ", "--receipt": " audit ", "--check": " fmt ",
	}
	for flag, commands := range allowed {
		if seen[flag] && !strings.Contains(commands, " "+o.Command+" ") {
			return o, usage("option not supported for this command")
		}
	}
	if o.Other != "" && o.Command != "guard" && o.Command != "compare" {
		return o, usage("unexpected second file")
	}
	if o.Engine != "ref" && o.Engine != "vm" {
		return o, usage("unknown execution engine")
	}
	return o, nil
}

type handler func(Options, Report, *core.Program) Report

var handlers = map[string]handler{"inspect": check, "run": execute, "test": execute, "check": check}
var servers = map[string]func(io.Reader, io.Writer) int{"lsp": service.LSP, "mcp": service.MCP}

func Main(args []string, in io.Reader, out, errout io.Writer) int {
	if len(args) == 1 && servers[args[0]] != nil {
		return servers[args[0]](in, out)
	}
	o, d := parse(args)
	r := New(o.Command)
	if d == nil && o.Cases {
		o.oracle, d = readCases(in, o.Function)
	}
	if d != nil {
		r = r.Failure(d, 2)
	} else if o.Command == "help" || o.Command == "version" {
		plain := "eidra " + core.Version + "\n"
		if o.Command == "help" {
			plain = help
		}
		if o.File != "" {
			r = r.Failure(usage("unexpected input file"), 2)
		} else {
			r = r.OK("ok", "metadata", plain, strings.TrimSpace(plain))
		}
	} else {
		r = Dispatch(o)
	}
	if o.JSON {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			return 2
		}
	} else {
		if r.Plain != "" {
			if _, err := io.WriteString(out, r.Plain); err != nil {
				return 2
			}
		}
		if d := r.Diagnostic; d != nil {
			where := ""
			if d.Start != nil {
				where = fmt.Sprintf("%d:%d ", d.Start.Line, d.Start.Column)
			}
			fmt.Fprintf(errout, "%s%s [%s] %s", where, d.Code, d.Phase, d.Message)
			if d.Obligation != "" {
				fmt.Fprintf(errout, " (%s)", d.Obligation)
			}
			fmt.Fprintln(errout)
			if d.Hint != "" {
				fmt.Fprintln(errout, "hint:", d.Hint)
			}
		}
	}
	return r.Exit
}

func Dispatch(o Options) Report {
	if o.Cases && o.oracle == nil {
		return New(o.Command).Failure(usage("missing cases"), 2)
	}
	r := New(o.Command)
	if o.Command == "review" || o.Command == "build" || o.Command == "test" && strings.HasSuffix(o.File, ".eidrap") || o.Command == "project" || o.Project != "" {
		return project(o, r)
	}
	if o.Command == "link" {
		return link(o, r)
	}
	h := handlers[o.Command]
	if h == nil {
		return r.Failure(usage("unknown command"), 2)
	}
	if o.File == "" {
		return r.Failure(usage("missing input file"), 2)
	}
	if strings.HasSuffix(o.File, ".eib") && (o.Command == "run" || o.Command == "test" || o.Command == "inspect") {
		if o.Engine != "vm" {
			return r.Failure(usage("EIB requires --engine vm"), 2)
		}
		raw, d := safe.Read(o.File, safe.MaxArtifact)
		if d != nil {
			return r.Failure(d, 2)
		}
		p, im, d := bytecode.Decode([]byte(raw))
		if d != nil {
			return r.Failure(d, 1)
		}
		r.Digest = core.Digest(p.Source)
		if o.Command == "inspect" {
			return r.OK("validated", "compiler", "valid EIB 1 (not executed)\n", map[string]any{"bytecode": bytecode.Version, "artifactSha256": core.Digest(raw), "declarations": len(im.Functions), "executed": false})
		}
		o.Image = im
		return h(o, r, p)
	}
	if o.Command == "inspect" {
		return r.Failure(usage("inspect requires an .eib file"), 2)
	}
	if !strings.HasSuffix(o.File, ".eidra") {
		return r.Failure(usage("expected a .eidra file"), 2)
	}
	src, d := safe.Read(o.File, core.MaxSource)
	if d != nil {
		return r.Failure(d, 2)
	}
	r.Digest = core.Digest(src)
	if o.Command == "fmt" {
		return h(o, r, &core.Program{Source: src})
	}
	p, d := core.Analyze(src)
	if d != nil {
		return r.Failure(d, 1)
	}
	return h(o, r, p)
}
func check(o Options, r Report, p *core.Program) Report {
	return r.OK("checked", "static", "checked\n", map[string]int{"edition": core.Edition, "declarations": len(p.Functions)})
}
func execute(o Options, r Report, p *core.Program) Report {
	run := func(name string, fuel int) value.Result { return ref.Run(p, name, nil, fuel) }
	if o.Engine == "vm" {
		im := o.Image
		if im == nil {
			im = bytecode.Compile(p)
		}
		run = func(name string, fuel int) value.Result { return vm.Run(im, name, nil, fuel) }
	}
	if o.Command == "test" {
		var names []string
		fuel := o.Fuel
		for _, f := range p.Functions {
			if !f.Test {
				continue
			}
			res := run(f.Key(), fuel)
			if res.Err != nil {
				return r.Failure(res.Err.At(p.Source), 1)
			}
			fuel -= res.Steps
			names = append(names, f.Key())
		}
		if len(names) == 0 {
			return r.Failure(core.Error("E3101", "test", core.Span{}, "no tests declared"), 1)
		}
		return r.OK("tested", "examples", fmt.Sprintf("%d tests passed\n", len(names)), map[string]any{"tests": names, "engine": o.Engine, "steps": o.Fuel - fuel})
	}
	if f := p.ByName["main"]; f == nil || len(f.Params) > 0 || f.Test {
		return r.Failure(core.Error("E3102", "entry", core.Span{}, "expected main() with no parameters"), 1)
	}
	res := run("main", o.Fuel)
	if res.Err != nil {
		return r.Failure(res.Err.At(p.Source), 1)
	}
	return r.OK("runtime-checked", "execution", res.Output+res.Value.String()+"\n", map[string]any{
		"engine": o.Engine, "value": res.Value.Data(), "type": res.Value.T, "output": res.Output, "steps": res.Steps, "allocationCharge": res.Alloc,
	})
}
