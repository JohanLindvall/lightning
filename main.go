// Command lightning generates a fast, allocation-light json.Unmarshaler implementation
// for the types declared in a Go source file.
//
// Usage:
//
//	lightning <file.go> [more.go ...]
//
// It is normally run from a //go:generate directive:
//
//	//go:generate go run github.com/JohanLindvall/lightning $GOFILE
//
// or after go install github.com/JohanLindvall/lightning@latest:
//
//	//go:generate lightning $GOFILE
//
// For each input file FOO.go it writes FOO_unmarshal.go next to it, containing an
// UnmarshalJSON method for every top-level struct, slice or map type. A type that another
// one references gets an internal decode function instead, unless it carries a
// //lightning: directive or belongs to a reference cycle that no outside type enters.
// Generic types and type aliases are skipped with a warning. The generated code calls the
// helpers in pkg/unstable.
//
// Supported field types: string, bool, all sized int/uint kinds, float32, float64,
// json.Number, time.Time, json.RawMessage, nested (named or anonymous) structs, slices,
// fixed-size arrays, maps with string or integer keys, pointers, types defined over
// these, and the empty interface. Types with their own UnmarshalJSON, and all other types
// from other packages, are decoded by calling that method. A []byte field accepts both a
// base64 string and a JSON array of numbers, like encoding/json.
//
// Numbers are converted to the field's type without a range check, unlike encoding/json:
// an out-of-range integer wraps (256 into a uint8 is 0) and a float32 beyond its range
// becomes ±Inf.
//
// Fields are mapped by their `json:"..."` tag: a tag renames the key, `json:"-"` omits
// the field, and `Name|Alias` maps several JSON keys onto one field. Untagged exported
// fields use the Go field name. Unlike encoding/json, key matching is exact and
// case-sensitive. Unknown members are skipped unless the root is //lightning:strict.
//
// //lightning: directives in a type's doc comment select per-type behavior; README.md is
// the reference for them and for the struct-tag options.
//
// lightning only decodes, and it operates on a complete []byte, which decoded values may
// alias, rather than an io.Reader. To read or edit JSON whose schema is not known at
// generate time, use pkg/json.
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file.go> [more.go ...]\n", filepath.Base(os.Args[0]))
		os.Exit(2)
	}
	for _, in := range os.Args[1:] {
		if err := generate(in); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", in, err)
			os.Exit(1)
		}
	}
}

// generate writes inPath's FOO_unmarshal.go, reporting progress and warnings on stderr.
func generate(inPath string) error { return generateTo(inPath, os.Stderr) }

// generateTo is generate with the diagnostic stream injected, so parallel tests can read
// it.
func generateTo(inPath string, warn io.Writer) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, inPath, nil, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return err
	}

	g := &gen{
		warn:        warn,
		fset:        fset,
		pkg:         file.Name.Name,
		types:       map[string]ast.Expr{},
		scalarTypes: map[string]string{},
		sibling:     map[string]bool{},
		foreign:     map[string]string{},
		needForeign: map[string]bool{},
		unmarshaler: map[string]bool{},
		used:        map[string]bool{},
		memo:        map[string]string{},
		directives:  map[string][]string{},
		warned:      map[string]bool{},
		depthFns:    map[string]bool{},
	}

	// Helper names carry the import path so decoders generated for different files and
	// packages cannot collide. Without a go.mod the package name stands in.
	if ip, ok := importPathFor(inPath); ok {
		g.pathFrag = sanitizeIdent(ip)
	} else {
		g.pathFrag = sanitizeIdent(file.Name.Name)
	}

	g.collectQualifiers(file)
	g.collectUnmarshalers(file)
	g.registerSiblings(inPath, file)

	// An unknown directive is an error, since ignoring it would silently change what is
	// generated. A known one that cannot take effect only warns: the generated code is
	// still correct.
	attached := map[*ast.CommentGroup]bool{}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		attached[gd.Doc] = true
		// Directives on a type(...) block apply to every spec in it; diagnose them once.
		for _, dir := range lightningDirectives(gd.Doc) {
			if !knownDirectives[dir] {
				g.errs = append(g.errs, fmt.Errorf("unknown directive //lightning:%s", dir))
			}
		}
		for _, s := range gd.Specs {
			ts, ok := s.(*ast.TypeSpec)
			if !ok {
				continue
			}
			name := ts.Name.Name
			attached[ts.Doc] = true
			for _, dir := range lightningDirectives(ts.Doc) {
				if !knownDirectives[dir] {
					g.errs = append(g.errs, fmt.Errorf("unknown directive //lightning:%s on type %s", dir, name))
				}
			}
			// No method can be declared on a generic type or an alias. Skip them with a
			// warning, as a schema file may legitimately contain helpers.
			if ts.TypeParams != nil {
				g.warnf("generic type %s gets no UnmarshalJSON: a decoder cannot be generated for a type with type parameters", name)
				continue
			}
			if ts.Assign.IsValid() {
				// An alias to a struct literal still decodes as a field type, so register
				// it without making it a root.
				if st, isStruct := ts.Type.(*ast.StructType); isStruct {
					g.types[name] = st
				}
				g.warnf("type alias %s gets no UnmarshalJSON: a method can only be declared on a defined type (drop the '=' to define one)", name)
				continue
			}
			dirs := lightningDirectives(gd.Doc, ts.Doc)
			def := ts.Type
			// A type defined over a named one (`type raw Rule`) is a root only if it
			// carries a directive. Opt-in, because the same spelling declares a
			// methodless twin for reflection-based decoding.
			if id, ok := def.(*ast.Ident); ok {
				def = g.underlying(file, id.Name)
				if _, scalar := def.(*ast.Ident); scalar {
					// Resolved at the point of use (scalarKind), so declaration order
					// does not matter.
					g.scalarTypes[name] = id.Name
					g.warnDirectives(dirs, name, "a defined scalar type gets no UnmarshalJSON; where it is used as a field it decodes as its underlying kind")
					continue
				}
				if len(dirs) == 0 {
					continue
				}
			}
			if !g.register(name, def) {
				reason := "not a struct, slice or map type"
				if _, ok := ts.Type.(*ast.ArrayType); ok {
					reason = "a fixed-size array type gets no UnmarshalJSON"
				}
				g.warnDirectives(dirs, name, reason)
				continue
			}
			g.order = append(g.order, name)
			if len(dirs) > 0 {
				g.directives[name] = dirs
			}
			// A struct's aliasing is governed per field by the ,nocopy tag.
			if _, isStruct := def.(*ast.StructType); isStruct && slices.Contains(dirs, "nocopy") && !slices.Contains(dirs, "destructive") {
				g.warnf("//lightning:nocopy on struct type %s has no effect; use the ,nocopy tag on its string/raw fields", name)
			}
		}
	}
	// Warn about directives not attached to a type declaration, which would otherwise be
	// ignored silently. A blank line before the type is enough to detach one.
	for _, cg := range file.Comments {
		if attached[cg] {
			continue
		}
		for _, c := range cg.List {
			dir, ok := directiveIn(c)
			if !ok {
				continue
			}
			pos := g.fset.Position(c.Pos())
			if knownDirectives[dir] {
				g.warnf("//lightning:%s at %s has no effect: it is not attached to a type declaration (a blank line between a directive and its type detaches it)", dir, pos)
			} else {
				g.warnf("//lightning:%s at %s is not a known directive, and is not attached to a type declaration", dir, pos)
			}
		}
	}
	// A type with a hand-written UnmarshalJSON stays registered, so fields of that type
	// resolve, but is not a root.
	g.order = slices.DeleteFunc(g.order, func(name string) bool {
		if !g.unmarshaler[name] {
			return false
		}
		g.warnf("type %s has its own UnmarshalJSON and is decoded through it; no method is generated", name)
		return true
	})
	if len(g.order) == 0 {
		return errors.New("no top-level struct, slice or map types found")
	}
	g.checkReservedNames()

	// A type referenced by another gets only an internal decoder. Giving it a method
	// would make reflection-based decoders of a methodless twin of the outer type use the
	// generated code for the nested one.
	refs := make(map[string]map[string]bool, len(g.order))
	for _, name := range g.order {
		r := map[string]bool{}
		walkNames(g.types[name], func(n string) {
			if g.structNamed(n) != nil && n != name {
				r[n] = true
			}
		})
		refs[name] = r
	}
	emitted := g.entryTypes(refs)

	// A directive on a referenced type makes it a root as well. Its decoder inside the
	// referencing root still follows that root's directives.
	for _, name := range g.order {
		if !emitted[name] && len(g.directives[name]) > 0 {
			emitted[name] = true
		}
	}

	g.computeDepthThreading()

	var methods []string
	for _, name := range g.order {
		if !emitted[name] {
			continue // nested in another type; its decoder is emitted there
		}
		has := func(dir string) bool { return slices.Contains(g.directives[name], dir) }
		g.compact = has("compact")
		g.destructive = has("destructive")
		g.nocopy = g.destructive || has("nocopy")
		g.arena = has("arena")
		g.strict = has("strict")
		g.emptySlice = has("emptyslice")
		g.prefix = "lightning" + g.pathFrag + name
		// Safe to reset per root: g.prefix is per root too, so no two roots share a
		// decoder.
		g.arenaElems, g.arenaStruct = nil, g.prefix+"Arenas"
		methods = append(methods, g.genUnmarshal(name))
	}
	if len(g.errs) > 0 {
		return errors.Join(g.errs...)
	}

	src := g.assemble(inPath, methods)
	out, ferr := format.Source([]byte(src))
	if ferr != nil {
		out = []byte(src) // written anyway, for inspection
	}

	outPath := strings.TrimSuffix(inPath, ".go") + "_unmarshal.go"
	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		return err
	}
	if ferr != nil {
		// Unparseable output is a generator bug.
		return fmt.Errorf("generated code did not parse, wrote unformatted %s: %w", outPath, ferr)
	}
	// Best effort. Discarded explicitly because errcheck only exempts a literal
	// os.Stderr.
	_, _ = fmt.Fprintf(warn, "wrote %s\n", outPath)
	return nil
}

// gen holds the state accumulated while walking the type graph.
type gen struct {
	warn        io.Writer
	fset        *token.FileSet
	pkg         string
	types       map[string]ast.Expr // named struct, slice and map types
	scalarTypes map[string]string   // defined scalar type -> the type it is declared over, possibly another defined type
	sibling     map[string]bool     // types from the package's other files: resolvable as fields, never roots
	unmarshaler map[string]bool     // types with a hand-written UnmarshalJSON: delegated to, never generated for
	order       []string

	used map[string]bool   // reserved decoder function names
	memo map[string]string // type-key -> decoder function name (dedupe)

	// The //lightning: directives each top-level type carries:
	//   compact      elide inter-token SkipWS
	//   nocopy       slice/map root aliases keys/elements
	//   destructive  unescape strings into the input buffer, destroying it; implies nocopy
	//   arena        batch small scalar-slice backings into per-decode arena chunks
	//   strict       an unknown object key is an error
	//   emptyslice   [] decodes to a non-nil slice
	directives map[string][]string

	// The current root's directives.
	compact     bool
	destructive bool //
	nocopy      bool // // also set by destructive
	arena       bool //
	strict      bool //
	emptySlice  bool //
	// An arena is typed, so a root gets a generated struct (arenaStruct) with one arena
	// per element kind, and its decoders thread a pointer to it. arenaElems lists the
	// fields in first-use order. Only the kinds batchSliceFn matches appear; they are
	// predeclared, so need no import.
	arenaElems  []arenaElem
	arenaStruct string
	pathFrag    string // import path sanitized into an identifier fragment
	prefix      string // current per-type prefix for generated function names

	// Decoders of a type that can reach a reference cycle take a recursion depth, because
	// a Go stack overflow cannot be recovered. Schemas without a cycle are unaffected.
	// See computeDepthThreading.
	threadDepth map[string]bool // named type -> its decoders carry depth
	cyclic      map[string]bool // named type -> lies on a reference cycle
	depthFns    map[string]bool // generated function name -> takes a depth param
	depthArg    string          // what a call site inside the current body passes

	// The names the input file imports encoding/json and time under, "" when it does not
	// import them. The need* flags are set where a qualified name is emitted and select
	// the generated file's imports.
	jsonQual   string
	timeQual   string
	needJSON   bool
	needTime   bool
	needUnsafe bool
	// foreign maps every other import's name, in the input file and its siblings, to its
	// path. needForeign marks those the generated file must import.
	foreign     map[string]string
	needForeign map[string]bool

	decoders []string        // generated decoder functions, in creation order
	errs     []error         // generation errors; reported together after the walk
	warned   map[string]bool // diagnostics already reported (see warnf)

}

// registerSiblings makes the struct, slice, map and defined scalar types of the package's
// other files resolvable, without making them roots. Test files and generated files are
// excluded. The reaching root's directives govern the decoders emitted for them; the
// sibling's own directives are ignored.
//
// A sibling that imports a package under a conflicting name is skipped with a warning,
// since the generated file prints type expressions as written, under one set of imports.
func (g *gen) registerSiblings(inPath string, file *ast.File) {
	dir := filepath.Dir(inPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	self := filepath.Base(inPath)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == self || !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_unmarshal.go") ||
			strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			continue
		}
		sib, err := parser.ParseFile(g.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil || sib.Name.Name != file.Name.Name {
			continue
		}
		if !g.qualifiersAgree(sib) {
			g.warnf("%s: its encoding/json or time import alias differs from %s's; the types it declares are not resolvable from here", name, self)
			continue
		}
		g.collectUnmarshalers(sib)
		for ts := range definedTypes(sib) {
			n := ts.Name.Name
			if g.types[n] != nil || g.scalarTypes[n] != "" {
				continue
			}
			if id, ok := ts.Type.(*ast.Ident); ok {
				g.scalarTypes[n] = id.Name
			} else if !g.register(n, ts.Type) {
				continue
			}
			g.sibling[n] = true
		}
	}
}

// collectUnmarshalers records every type on which file declares an UnmarshalJSON method,
// so that fields of the type are decoded by calling it. Callers never pass a generated
// file, so methods from an earlier run do not count.
func (g *gen) collectUnmarshalers(file *ast.File) {
	for _, d := range file.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "UnmarshalJSON" || fd.Recv == nil || len(fd.Recv.List) != 1 {
			continue
		}
		recv := unparen(fd.Recv.List[0].Type)
		if st, ok := recv.(*ast.StarExpr); ok {
			recv = unparen(st.X)
		}
		if id, ok := recv.(*ast.Ident); ok {
			g.unmarshaler[id.Name] = true
		}
	}
}

// delegate emits the read for a field whose type has its own UnmarshalJSON. As in
// encoding/json, the method is also called for null, and its argument aliases the input.
// On failure the value's start is reported, since the method's error has no position.
func delegate(dest string) string {
	return fmt.Sprintf(`start := i
end, err := unstable.SkipValue(data, i)
if err != nil {
	return end, err
}
if err := %s.UnmarshalJSON(data[start:end]); err != nil {
	return start, err
}
i = end`, dest)
}

// qualifiersAgree reports whether sib's import names are consistent with those already
// recorded, and records the new ones.
func (g *gen) qualifiersAgree(sib *ast.File) bool {
	for name, path := range imports(sib) {
		switch path {
		case "encoding/json":
			if g.jsonQual != "" && g.jsonQual != name {
				return false
			}
			g.jsonQual = name
		case "time":
			if g.timeQual != "" && g.timeQual != name {
				return false
			}
			g.timeQual = name
		default:
			if p, ok := g.foreign[name]; ok && p != path {
				return false
			}
			g.foreign[name] = path
		}
	}
	return true
}

// allNamed returns the input file's roots in declaration order, then the siblings' types
// by name.
func (g *gen) allNamed() []string {
	return append(slices.Clone(g.order), slices.Sorted(maps.Keys(g.sibling))...)
}

// collectQualifiers records the names file imports packages under. The generated file
// prints types from the schema's own AST, so it must import them under the same names.
func (g *gen) collectQualifiers(file *ast.File) {
	for name, path := range imports(file) {
		switch path {
		case "encoding/json":
			g.jsonQual = name
		case "time":
			g.timeQual = name
		default:
			g.foreign[name] = path
		}
	}
}

// imports yields the name and path of each package file imports by a usable name.
func imports(file *ast.File) iter.Seq2[string, string] {
	return func(yield func(name, path string) bool) {
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			name := lastElem(path)
			if imp.Name != nil {
				name = imp.Name.Name
			}
			if name != "_" && name != "." && !yield(name, path) {
				return
			}
		}
	}
}

// lastElem is an import path's last element, the name a package is assumed to have.
func lastElem(path string) string { return path[strings.LastIndexByte(path, '/')+1:] }

// typeStr renders a type expression as it will appear in the generated file, and records
// the packages it names. Emit type names through it, or the import is missed.
func (g *gen) typeStr(e ast.Expr) string {
	g.noteQualifiers(e)
	var b strings.Builder
	_ = printer.Fprint(&b, g.fset, e) // writing to a strings.Builder never fails
	return b.String()
}

// noteQualifiers marks the packages named anywhere in a type expression as needed by the
// generated file. The name may be nested, as in struct{ W time.Time }.
func (g *gen) noteQualifiers(e ast.Expr) {
	ast.Inspect(e, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok {
			switch id.Name {
			case g.jsonQual:
				g.needJSON = true
			case g.timeQual:
				g.needTime = true
			default:
				if _, ok := g.foreign[id.Name]; ok {
					g.needForeign[id.Name] = true
				}
			}
		}
		return true
	})
}

// reservedIdents are the identifiers the generated code puts in scope around the schema's
// own type names. A schema type with one of these names would be shadowed by, or collide
// with, the generated declaration, and the output would not compile.
//
// Adding a local to an emitted body means adding its name here, unless it is prefixed
// with "lightning". Predeclared names that only echo the schema's own type text (bool,
// uint16, any) are not listed.
var reservedIdents = map[string]bool{
	// 1. decoder parameters and locals
	"a": true, "b": true, "bend": true, "berr": true, "body": true, "data": true,
	"depth": true, "end": true, "err": true, "f": true, "first": true, "i": true,
	"idx": true, "ierr": true, "k": true, "ke": true, "kerr": true, "key": true, "kn": true, "ks": true,
	"lax": true, "m": true, "n": true, "ni": true, "out": true, "s": true,
	"start": true, "t": true, "v": true, "val": true, "zero": true,
	// 2. imports of the generated file
	"unstable": true, "unsafe": true,
	// 3. predeclared identifiers the generated code uses
	"append": true, "byte": true, "cap": true, "error": true, "false": true,
	"int": true, "len": true, "make": true, "max": true, "new": true,
	"nil": true, "string": true, "true": true,
}

// checkReservedNames reports every root type whose name the generated code would capture.
func (g *gen) checkReservedNames() {
	for _, name := range g.order {
		if reservedIdents[name] || name == g.jsonQual || name == g.timeQual {
			g.errs = append(g.errs, fmt.Errorf("type name %q collides with an identifier used by the generated code; rename it", name))
		}
	}
}

func (g *gen) uniq(base string) string {
	name := base
	for n := 2; g.used[name]; n++ {
		name = base + strconv.Itoa(n)
	}
	g.used[name] = true
	return name
}

// knownDirectives are the //lightning: directives; any other name is an error.
var knownDirectives = map[string]bool{
	"emptyslice":  true,
	"compact":     true,
	"nocopy":      true,
	"destructive": true,
	"arena":       true,
	"strict":      true,
	"root":        true,
}

// directiveIn returns the name of the //lightning: directive c carries, ignoring
// whitespace anywhere in it. A comment that mentions a directive mid-sentence does not
// match.
func directiveIn(c *ast.Comment) (string, bool) {
	text := strings.Join(strings.Fields(strings.TrimPrefix(c.Text, "//")), "")
	return strings.CutPrefix(text, "lightning:")
}

// lightningDirectives returns the name of every directive in the given comment groups.
func lightningDirectives(groups ...*ast.CommentGroup) []string {
	var out []string
	for _, cg := range groups {
		if cg == nil {
			continue
		}
		for _, c := range cg.List {
			if dir, ok := directiveIn(c); ok {
				out = append(out, dir)
			}
		}
	}
	return out
}

// warnf reports a diagnostic that does not stop generation. Identical messages are
// reported once, since one struct can yield several decoders.
func (g *gen) warnf(format string, args ...any) {
	msg := fmt.Sprintf("warning: "+format+"\n", args...)
	if g.warned[msg] {
		return
	}
	g.warned[msg] = true
	_, _ = fmt.Fprint(g.warn, msg) // best effort
}

// warnDirectives warns that the known directives in dirs have no effect on the named
// type.
func (g *gen) warnDirectives(dirs []string, typeName, reason string) {
	for _, dir := range dirs {
		if knownDirectives[dir] {
			g.warnf("//lightning:%s on type %s has no effect: %s", dir, typeName, reason)
		}
	}
}

// importPathFor returns the import path of the package inPath belongs to, derived from
// the enclosing go.mod. It reports false when there is none.
func importPathFor(inPath string) (string, bool) {
	abs, err := filepath.Abs(inPath)
	if err != nil {
		return "", false
	}
	dir := filepath.Dir(abs)
	for d := dir; ; {
		if data, err := os.ReadFile(filepath.Join(d, "go.mod")); err == nil {
			mod := modulePath(data)
			if mod == "" {
				return "", false
			}
			rel, err := filepath.Rel(d, dir)
			if err != nil {
				return "", false
			}
			if rel = filepath.ToSlash(rel); rel == "." {
				return mod, true
			}
			return mod + "/" + rel, true
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", false
		}
		d = parent
	}
}

// modulePath returns the module path declared in a go.mod file, or "".
func modulePath(goMod []byte) string {
	for _, line := range strings.Split(string(goMod), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

// sanitizeIdent turns an import path or package name into an identifier fragment:
// "github.com/foo/bar-baz" becomes "GithubComFooBarBaz".
func sanitizeIdent(s string) string {
	var b strings.Builder
	upNext := true
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			if upNext {
				b.WriteRune(unicode.ToUpper(r))
				upNext = false
			} else {
				b.WriteRune(r)
			}
		default:
			upNext = true
		}
	}
	return b.String()
}

// skipWS returns the statement setting i to the first non-whitespace index at or
// after src. In compact mode it becomes a plain i = src, or nothing when src is i.
func (g *gen) skipWS(src string) string {
	set := ""
	if src != "i" {
		set = "i = " + src
	}
	if g.compact {
		return set
	}
	// Written out so that the common 0 or 1 bytes of whitespace need no call; a helper
	// around this block exceeds the inlining budget.
	//
	// Cursor tests here and in the templates below are unsigned because the compiler
	// cannot prove a reader's result non-negative: the unsigned form also removes the
	// bounds check on data[i].
	return strings.TrimPrefix(set+"\n", "\n") + `if uint(i) < uint(len(data)) && data[i] <= ' ' {
		i++
		if uint(i) < uint(len(data)) && data[i] <= ' ' {
			i = unstable.SkipWSRun(data, i+1)
		}
	}`
}

// readKey emits the object-key read, declaring key and ni. The no-escape path is written
// inline because ReadKey does not inline; an escaped key or an error falls back to it.
// The scan takes an offset because reslicing data would cost extra instructions in every
// decoder's hottest loop.
func (g *gen) readKey() string {
	return `var key string
	var ni int
	if uint(i) >= uint(len(data)) || data[i] != '"' {
		return i, unstable.ErrInvalidJSON
	}
	ks := i + 1
	if ke := unstable.IndexCloseOrEscapeAt(data, ks); uint(ke) < uint(len(data)) && data[ke] == '"' {
		key, ni = unstable.UnsafeStr(data[ks:ke]), ke+1
	} else {
		var err error
		if key, ni, err = unstable.ReadKey(data, i); err != nil {
			return ni, err
		}
	}`
}

// csuf returns the suffix that separates the decoders of roots with different directives,
// in memo keys and function names.
func (g *gen) csuf() string {
	s := ""
	for _, v := range []struct {
		on   bool
		name string
	}{
		{g.compact, "Compact"},
		{g.destructive, "Destructive"},
		{g.arena, "Arena"},
		{g.strict, "Strict"},
		{g.emptySlice, "EmptySlice"},
	} {
		if v.on {
			s += v.name
		}
	}
	return s
}

// reserve returns the name of the decoder that key identifies, and whether the caller
// still has to generate it. name is its descriptive part, and threads says whether it
// takes a depth parameter.
//
// The prefix and variant are added here, so that roots with different directives never
// share a decoder; key must carry every other input to the body. The name is recorded
// before the body is generated, so that recursive types terminate.
func (g *gen) reserve(key, name string, threads bool) (fn string, isNew bool) {
	key = g.prefix + g.csuf() + ":" + key
	if fn, ok := g.memo[key]; ok {
		return fn, false
	}
	fn = g.uniq(g.prefix + "decode" + name + g.csuf())
	g.memo[key] = fn
	if threads {
		g.depthFns[fn] = true
	}
	return fn, true
}

// optSuffix names the field options a decoder's body depends on.
func optSuffix(nocopy, lax bool) string {
	s := ""
	if nocopy {
		s = "NoCopy"
	}
	if lax {
		s += "Lax"
	}
	return s
}

// arenaParam and arenaArg thread the arena struct through the decoders of an
// //lightning:arena root. All of them take it, used or not, so call sites need no
// bookkeeping.
func (g *gen) arenaParam() string {
	if g.arena {
		return ", a *" + g.arenaStruct
	}
	return ""
}

func (g *gen) arenaArg() string {
	if g.arena {
		return ", a"
	}
	return ""
}

// arenaElem is an element kind a root allocates from an arena, and its arena struct
// field.
type arenaElem struct{ typ, field string }

// arenaElemType maps the aliases byte and rune to the types they name, so that each pair
// shares one arena.
func arenaElemType(name string) string {
	switch name {
	case "byte":
		return "uint8"
	case "rune":
		return "int32"
	}
	return name
}

// arenaField returns the arena-struct field for elements of type elt, adding it on first
// use.
func (g *gen) arenaField(elt ast.Expr) string {
	typ := arenaElemType(g.typeStr(elt))
	for _, e := range g.arenaElems {
		if e.typ == typ {
			return e.field
		}
	}
	f := "a" + typ
	g.arenaElems = append(g.arenaElems, arenaElem{typ, f})
	return f
}

// arenaArgForExpr is arenaArg for a call site whose decoder may be a batched slice
// reader, which takes the arena for its element type instead of the whole struct.
func (g *gen) arenaArgForExpr(expr ast.Expr) string {
	if !g.arena {
		return ""
	}
	if t, ok := unparen(expr).(*ast.ArrayType); ok && t.Len == nil && batchSliceFn(t.Elt) != "" {
		return ", &a." + g.arenaField(t.Elt)
	}
	return g.arenaArg()
}

// arenaTypeDecl returns the declaration of the current root's arena struct, and the
// statement creating it. NewArena sets a smaller chunk size than the arena package's
// default.
func (g *gen) arenaTypeDecl() (typeDecl, stmt string) {
	if !g.arena {
		return "", ""
	}
	var fields, inits strings.Builder
	for _, e := range g.arenaElems {
		fmt.Fprintf(&fields, "\t%s unstable.Arena[%s]\n", e.field, e.typ)
		if inits.Len() > 0 {
			inits.WriteString(", ")
		}
		fmt.Fprintf(&inits, "%s: unstable.NewArena[%s]()", e.field, e.typ)
	}
	typeDecl = fmt.Sprintf("type %s struct {\n%s}\n\n", g.arenaStruct, fields.String())
	return typeDecl, fmt.Sprintf("a := %s{%s}\n\t", g.arenaStruct, inits.String())
}

// genUnmarshal returns the UnmarshalJSON method for a root type, generating the decoders
// it reaches.
func (g *gen) genUnmarshal(name string) string {
	var call string
	// A null document sets a slice or map root to nil and leaves a struct root alone,
	// like encoding/json. The method handles null before calling the root decoder, so it
	// must do this itself.
	var nullReset string
	nocopy := g.nocopy //
	g.depthArg = "0"
	// Here the arena struct is a local value; inside a decoder `a` is already a pointer.
	rootArenaArg := ""
	if g.arena {
		rootArenaArg = ", &a"
	}
	switch t := g.types[name].(type) {
	case *ast.ArrayType:
		fn := g.sliceDecoder(t.Elt, name, nocopy, false, true)
		// A batched reader takes its element kind's arena, already spelled as an address.
		rootSliceArena := rootArenaArg
		if arg := g.arenaArgForExpr(t); g.arena && arg != g.arenaArg() {
			rootSliceArena = arg
		}
		call = fmt.Sprintf("%s((*[]%s)(v), data, i%s%s)", fn, g.typeStr(t.Elt), g.depthArgFor(fn), rootSliceArena)
		nullReset = "*v = nil\n\t\t"
	case *ast.MapType:
		fn := g.mapDecoder(t.Key, t.Value, name, nocopy, false)
		call = fmt.Sprintf("%s((*map[%s]%s)(v), data, i%s%s)", fn, g.typeStr(t.Key), g.typeStr(t.Value), g.depthArgFor(fn), rootArenaArg)
		nullReset = "*v = nil\n\t\t"
	default:
		fn := g.namedStruct(name)
		call = fmt.Sprintf("%s(v, data, i%s%s)", fn, g.depthArgFor(fn), rootArenaArg)
	}
	// Only now are the root's arena element kinds known.
	arenaType, arenaDecl := g.arenaTypeDecl()
	return arenaType + fmt.Sprintf(`func (v *%[1]s) UnmarshalJSON(data []byte) error {
	%[3]si := unstable.SkipWS(data, 0)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] == 'n' {
		end, err := unstable.ExpectNull(data, i)
		if err != nil {
			return err
		}
		if unstable.SkipWS(data, end) != len(data) {
			return unstable.ErrInvalidJSON
		}
		%[4]sreturn nil
	}
	end, err := %[2]s
	if err != nil {
		return err
	}
	if unstable.SkipWS(data, end) != len(data) {
		return unstable.ErrInvalidJSON
	}
	return nil
}`, name, call, arenaDecl, nullReset)
}

func (g *gen) namedStruct(name string) string {
	fn, isNew := g.reserve("named:"+name, name, g.threadDepth[name])
	if !isNew {
		return fn
	}
	g.genStructBody(fn, "*"+name, g.structNamed(name))
	return fn
}

// anonStruct returns the decoder for an anonymous struct type, named after the
// field it was first reached through.
func (g *gen) anonStruct(t *ast.StructType, hint string) string {
	fn, isNew := g.reserve("anon:"+g.typeStr(t), cap1(hint), g.exprThreadsDepth(t))
	if !isNew {
		return fn
	}
	g.genStructBody(fn, "*"+g.typeStr(t), t)
	return fn
}

// fieldInfo describes one decodable field of a struct or of its embedded structs.
type fieldInfo struct {
	tagInfo // keys, not names, is what the field answers to
	keys    []string
	dest    string
	typ     ast.Expr
	tagged  bool
	depth   int
	allocs  []string
}

// collectFields appends st's decodable fields to out, flattening embedded structs by Go's
// promotion rules. An embedded field with a JSON name or a reader, or whose type is not a
// struct known to the generator, is a named field instead. prefix is the Go access path
// ("v.", "v.Inner."), depth the embedding depth, and allocs the guards that allocate the
// pointer embeds on the path. seen guards against embedding cycles.
func (g *gen) collectFields(st *ast.StructType, prefix string, depth int, allocs []string, seen map[string]bool, out *[]fieldInfo) {
	for _, f := range st.Fields.List {
		tag := jsonTag(f.Tag)
		if len(tag.unknown) > 0 {
			g.warnTagOptions(tag.unknown, fieldLabel(f))
		}
		if len(tag.names) > 0 {
			g.warnTagNames(tag.names, fieldLabel(f))
		}
		if tag.skip {
			continue
		}
		var names []string
		for _, nm := range f.Names {
			if ast.IsExported(nm.Name) {
				names = append(names, nm.Name)
			}
		}
		if len(f.Names) == 0 { // embedded (anonymous) field
			name := embeddedName(f.Type)
			if name == "" {
				g.errs = append(g.errs, fmt.Errorf("unsupported embedded field %s", g.typeStr(f.Type)))
				continue
			}
			if len(tag.names) == 0 && len(tag.readers) == 0 {
				if est, pointee, isPtr, ok := g.embeddedStruct(f.Type); ok {
					child := allocs
					if isPtr {
						child = append(append([]string(nil), allocs...),
							fmt.Sprintf("if %[1]s == nil {\n%[1]s = new(%[2]s)\n}", prefix+name, pointee))
					}
					if k := g.typeStr(f.Type); !seen[k] {
						seen[k] = true
						g.collectFields(est, prefix+name+".", depth+1, child, seen, out)
						delete(seen, k)
					}
					continue
				}
			}
			// A foreign struct's fields cannot be promoted, as they are not visible here.
			// The foreign types the generator knows decode as a field named after the
			// type.
			if sel, ok := unparen(f.Type).(*ast.SelectorExpr); ok && len(tag.readers) == 0 && !g.isRaw(sel) && !g.isNumber(sel) && !g.isTime(sel) {
				g.errs = append(g.errs, fmt.Errorf("unsupported type %s: a type from another package cannot be embedded (name it as a field to delegate to its UnmarshalJSON)", g.typeStr(f.Type)))
				continue
			}
			names = []string{name}
		}
		for _, name := range names {
			keys := tag.names
			if len(keys) == 0 {
				keys = []string{name}
			}
			*out = append(*out, fieldInfo{tagInfo: tag, keys: keys, dest: prefix + name, typ: f.Type,
				tagged: len(tag.names) > 0, depth: depth, allocs: allocs})
		}
	}
}

// embeddedName returns the selector for an embedded field of type expr, or "" if it
// cannot be embedded.
func embeddedName(expr ast.Expr) string {
	switch t := unparen(expr).(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return embeddedName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

// embeddedStruct resolves an embedded field's type to the struct whose fields should be
// promoted, and returns its name for new(). ok is false for any other type.
func (g *gen) embeddedStruct(expr ast.Expr) (st *ast.StructType, pointee string, isPtr, ok bool) {
	e := unparen(expr)
	if star, isStar := e.(*ast.StarExpr); isStar {
		isPtr = true
		e = unparen(star.X)
	}
	if st = g.structOf(e); st == nil {
		return nil, "", false, false
	}
	return st, g.typeStr(e), isPtr, true
}

// fieldArm is the code that decodes one field, and the JSON names it is dispatched on.
type fieldArm struct {
	keys []string
	code string
}

// maxInlineCmp is the longest string constant cmd/compile compares with inline loads on
// amd64 and arm64 (its maxRewriteLen). Longer ones become a runtime.memequal call.
const maxInlineCmp = 16

// skipUnknown skips an object member whose key matched no field. It calls the string and
// number scanners directly to avoid SkipValue's frame, partitioning the first byte
// exactly as SkipValue does so that the two agree on malformed input. memberHead has
// already bounds-checked data[i].
//
// The '[' test comes first because that order is faster. There is no '{' arm calling
// SkipObject: it would be inlined into every struct decoder, and the code growth cancels
// the gain.
const skipUnknown = `var end int
		var err error
		switch lightningC := data[i]; {
		case lightningC >= '[':
			end, err = unstable.SkipValue(data, i)
		case lightningC == '"':
			end, err = unstable.SkipString(data, i)
		default:
			end, err = unstable.SkipNumber(data, i)
		}
		if err != nil {
			return end, err
		}
		i = end`

// unknownKey is the code for a member that no field answers to: skip it, or, under
// //lightning:strict, return an *UnknownKeyError with the value's position.
func (g *gen) unknownKey() string {
	if g.strict {
		// Copied: key may alias the input, and the error outlives the decode.
		return "return i, &unstable.UnknownKeyError{Key: string([]byte(key))}"
	}
	return skipUnknown
}

// keyDispatch emits the statement that runs the decode of the field key names, or
// unknownKey.
//
// When every name fits maxInlineCmp a plain `switch key` is optimal. Otherwise it
// switches on len(key) and compares the long names in chunks, so that no comparison calls
// runtime.memequal. Unmatched keys reach one shared skip through a goto, rather than a
// copy per length.
func (g *gen) keyDispatch(arms []fieldArm) string {
	maxLen := 0
	for _, a := range arms {
		for _, k := range a.keys {
			maxLen = max(maxLen, len(k))
		}
	}
	if maxLen <= maxInlineCmp {
		return fmt.Sprintf("switch key {\n%s\n\t\tdefault:\n\t\t\t%s\n\t\t}", keyCases(arms), g.unknownKey())
	}

	// A field whose names differ in length has its decode code repeated in each bucket.
	byLen := map[int][]fieldArm{}
	var lens []int
	for _, a := range arms {
		perLen := map[int][]string{}
		for _, k := range a.keys {
			perLen[len(k)] = append(perLen[len(k)], k)
		}
		for l, ks := range perLen {
			if _, seen := byLen[l]; !seen {
				lens = append(lens, l)
			}
			byLen[l] = append(byLen[l], fieldArm{keys: ks, code: a.code})
		}
	}
	slices.Sort(lens)

	var b strings.Builder
	b.WriteString("switch len(key) {\n")
	for _, l := range lens {
		fmt.Fprintf(&b, "\t\tcase %d:\n", l)
		if l <= maxInlineCmp {
			b.WriteString("\t\t\tswitch key {\n" + keyCases(byLen[l]))
			b.WriteString("\t\t\tdefault:\n\t\t\t\tgoto lightningSkipKey\n\t\t\t}\n")
			continue
		}
		for n, a := range byLen[l] {
			kw := "if"
			if n > 0 {
				kw = "} else if"
			}
			conds := make([]string, len(a.keys))
			for j, k := range a.keys {
				conds[j] = chunkedKeyEq(k)
			}
			fmt.Fprintf(&b, "\t\t\t%s %s {\n%s\n", kw, strings.Join(conds, " || "), a.code)
		}
		b.WriteString("\t\t\t} else {\n\t\t\t\tgoto lightningSkipKey\n\t\t\t}\n")
	}
	b.WriteString("\t\tdefault:\n\t\t\tgoto lightningSkipKey\n\t\t}\n")
	// The skip has its own block because a goto must not jump over variable declarations.
	b.WriteString("\t\tgoto lightningKeyDone\n")
	b.WriteString("\tlightningSkipKey:\n\t\t{\n\t\t\t" + g.unknownKey() + "\n\t\t}\n")
	b.WriteString("\tlightningKeyDone:")
	return b.String()
}

func keyCases(arms []fieldArm) string {
	var b strings.Builder
	for _, a := range arms {
		quoted := make([]string, len(a.keys))
		for j, k := range a.keys {
			quoted[j] = strconv.Quote(k)
		}
		fmt.Fprintf(&b, "\tcase %s:\n%s\n", strings.Join(quoted, ", "), a.code)
	}
	return b.String()
}

// chunkedKeyEq compares key with k at most maxInlineCmp bytes at a time. The emitted code
// must run where len(key) == len(k) is known, which also proves the slice bounds.
func chunkedKeyEq(k string) string {
	if len(k) <= maxInlineCmp {
		return "key == " + strconv.Quote(k)
	}
	var parts []string
	for off := 0; off < len(k); off += maxInlineCmp {
		end := off + maxInlineCmp
		if end >= len(k) {
			parts = append(parts, fmt.Sprintf("key[%d:] == %s", off, strconv.Quote(k[off:])))
			break
		}
		parts = append(parts, fmt.Sprintf("key[%d:%d] == %s", off, end, strconv.Quote(k[off:end])))
	}
	return strings.Join(parts, " && ")
}

func (g *gen) genStructBody(fn, paramType string, st *ast.StructType) {
	prevDepth := g.enterBody(fn, true)
	defer func() { g.depthArg = prevDepth }()

	var fields []fieldInfo
	g.collectFields(st, "v.", 0, nil, map[string]bool{}, &fields)

	// Resolve each JSON name by Go's promotion rules: the shallowest field wins, and a
	// single tagged field breaks a tie. Other ties are ambiguous: an error among the
	// struct's own fields, and silently dropped when deeper, as in encoding/json.
	type claim struct {
		field int
		clash bool
	}
	winner := map[string]claim{}
	for i, f := range fields {
		for _, k := range f.keys {
			w, taken := winner[k]
			held := fields[w.field]
			switch {
			case !taken || f.depth < held.depth || f.depth == held.depth && f.tagged && !held.tagged:
				winner[k] = claim{field: i}
			case f.depth == held.depth && f.tagged == held.tagged:
				winner[k] = claim{w.field, true}
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(winner)) {
		if w := winner[k]; w.clash && fields[w.field].depth == 0 {
			g.errs = append(g.errs, fmt.Errorf("%s: json name %q is mapped more than once", strings.TrimPrefix(paramType, "*"), k))
		}
	}

	var arms []fieldArm
	for i, f := range fields {
		var won []string
		for _, k := range f.keys {
			if winner[k] == (claim{field: i}) {
				won = append(won, k)
			}
		}
		if len(won) == 0 {
			continue
		}
		hint := f.dest[strings.LastIndexByte(f.dest, '.')+1:]
		var code string
		switch {
		case len(f.readers) > 0:
			if f.nocopy || f.number {
				g.errs = append(g.errs, fmt.Errorf("reader on %s cannot be combined with nocopy or number: the reader controls the value and its ownership", f.dest))
			}
			code = g.customReader(f.dest, f.readers, f.lax)
		case f.number && g.isAny(f.typ):
			code = g.anyValueNumber(f.dest)
		case f.number:
			g.warnf("json tag option \"number\" on %s is ignored: it applies to a field of type any (interface{})", "field "+strings.TrimPrefix(f.dest, "v."))
			fallthrough
		case f.lax:
			code = g.laxField(f.dest, f.typ, hint, f.nocopy)
		default:
			code = g.field(f.dest, f.typ, hint, f.nocopy, false)
		}
		if f.unwrap {
			code = unwrapField(code)
		}
		if len(f.allocs) > 0 {
			code = strings.Join(f.allocs, "\n") + "\n" + code
		}
		arms = append(arms, fieldArm{keys: won, code: code})
	}
	dispatch := g.keyDispatch(arms)

	g.emitContainer(container{
		fn: fn, typ: strings.TrimPrefix(paramType, "*"), param: "v", open: '{', countsLevel: true,
		member: g.memberHead() + "\n\t\t" + dispatch,
	})
}

// container describes a decoder for emitContainer to write.
type container struct {
	fn, typ     string // the decoder's name and the type it fills
	param       string // the name of its pointer parameter
	open        byte   // '{' or '['
	countsLevel bool   // see elemCountsLevel
	nils        bool   // null sets the value to nil, rather than leaving it alone
	init        string // statements before the opener is stepped over
	start       string // statements after it
	empty       string // statements before the return for an empty container
	member      string // the decode of one member, from its first byte
	done        string // statements before any return of a filled container
}

// emitContainer writes the decoder of an object or array.
//
// A closer at the loop top after the first iteration can only follow a comma, so it is a
// trailing comma and rejected. Wide decoders are sensitive to this loop's layout:
// rotating it was measurably slower.
func (g *gen) emitContainer(c container) {
	null, expect := "return unstable.ExpectNull(data, i)", "ErrExpectObject"
	if c.nils {
		null = `end, err := unstable.ExpectNull(data, i)
		if err != nil {
			return end, err
		}
		*out = nil
		return end, nil`
	}
	if c.open == '[' {
		expect = "ErrExpectArray"
	}
	g.decoders = append(g.decoders, fmt.Sprintf(`func %[1]s(%[2]s *%[3]s, data []byte, i int%[4]s) (int, error) {
	%[5]sif uint(i) >= uint(len(data)) {
		return i, unstable.ErrTruncated
	}
	if data[i] == 'n' {
		%[6]s
	}
	if data[i] != '%[7]c' {
		return i, unstable.%[8]s
	}
	%[9]si++
	%[10]sfor first := true; ; first = false {
		%[11]s
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}
		if data[i] == '%[12]c' {
			if first {
				%[13]s%[14]sreturn i + 1, nil
			}
			return i, unstable.ErrInvalidJSON
		}
		%[15]s
		%[11]s
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}
		if data[i] == '%[12]c' {
			%[14]sreturn i + 1, nil
		}
		if data[i] != ',' {
			return i, unstable.ErrInvalidJSON
		}
		i++
	}
}`, c.fn, c.param, c.typ, g.depthParam(c.fn)+g.arenaParam(), g.depthGuard(c.fn, c.countsLevel), null, c.open, expect,
		c.init, c.start, g.skipWS("i"), c.open+2, c.empty, c.done, c.member))
}

// memberHead emits the read of an object member's key and the step to its value.
func (g *gen) memberHead() string {
	return g.readKey() + `
		` + g.skipWS("ni") + `
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return i, unstable.ErrExpectColon
		}
		` + g.skipWS("i+1") + `
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}`
}

// field returns the code that decodes the JSON value at data[i] into the lvalue dest,
// advancing i, and returning (end, err) on failure. hint suggests a name for any decoder
// this needs. nocopy makes string and raw leaves alias the input; lax selects the lenient
// time reader. Both propagate through slices, maps and pointers but stop at structs,
// whose own field tags govern.
func (g *gen) field(dest string, expr ast.Expr, hint string, nocopy, lax bool) string {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		return g.field(dest, t.X, hint, nocopy, lax)

	case *ast.StarExpr:
		inner := g.field("(*"+dest+")", t.X, hint, nocopy, lax)
		// A non-nil pointer is decoded into, as in encoding/json. Fields the document
		// omits keep their values.
		return fmt.Sprintf(`if data[i] == 'n' {
	end, err := unstable.ExpectNull(data, i)
	if err != nil {
		return end, err
	}
	%[1]s = nil
	i = end
} else {
	if %[1]s == nil {
		%[1]s = new(%[2]s)
	}
	%[3]s
}`, dest, g.typeStr(t.X), inner)

	case *ast.Ident:
		if isScalar(t.Name) {
			return g.scalarAs(dest, t.Name, "", nocopy)
		}
		if g.unmarshaler[t.Name] {
			return delegate(dest)
		}
		if g.structNamed(t.Name) != nil {
			return g.callDecoder(dest, g.namedStruct(t.Name))
		}
		if t.Name == "any" {
			return g.anyValue(dest)
		}
		if kind, ok := g.scalarKind(t.Name); ok {
			return g.scalarAs(dest, kind, t.Name, nocopy)
		}
		switch u := g.types[t.Name].(type) {
		case *ast.ArrayType:
			fn := g.sliceDecoder(u.Elt, t.Name, nocopy, lax, false)
			return g.callDecoderOn(fmt.Sprintf("(*[]%s)(&%s)", g.typeStr(u.Elt), dest), fn, g.arenaArgForExpr(u))
		case *ast.MapType:
			fn := g.mapDecoder(u.Key, u.Value, t.Name, nocopy, lax)
			if fn == "" {
				return g.skipEmit()
			}
			return g.callDecoderOn(fmt.Sprintf("(*map[%s]%s)(&%s)", g.typeStr(u.Key), g.typeStr(u.Value), dest), fn, g.arenaArg())
		}
		return g.unsupportedf("unknown type %q for %s", t.Name, dest)

	case *ast.SelectorExpr:
		if g.isRaw(t) {
			return g.rawMessage(dest, nocopy)
		}
		if g.isNumber(t) {
			return g.numberRead(dest, nocopy)
		}
		if g.isTime(t) {
			return g.timeRead(dest, lax)
		}
		// Assume it implements json.Unmarshaler; if not, the generated code fails to
		// compile.
		return delegate(dest)

	case *ast.StructType:
		return g.callDecoder(dest, g.anonStruct(t, hint))

	case *ast.ArrayType:
		if t.Len != nil {
			if fn := batchArrayFn(t.Elt); fn != "" {
				return fmt.Sprintf(`end, err := %s((%s)[:], data, i)
	if err != nil {
		return end, err
	}
	i = end`, fn, dest)
			}
			return g.callDecoder(dest, g.arrayDecoder(t, hint, nocopy, lax))
		}
		return g.callDecoderArena(dest, g.sliceDecoder(t.Elt, hint, nocopy, lax, false), g.arenaArgForExpr(t))

	case *ast.MapType:
		fn := g.mapDecoder(t.Key, t.Value, hint, nocopy, lax)
		if fn == "" {
			return g.skipEmit()
		}
		return g.callDecoder(dest, fn)

	case *ast.InterfaceType:
		if !isAnyInterface(t) {
			return g.unsupportedf("unsupported type %s for %s: only the empty interface (any) can hold an arbitrary JSON value", g.typeStr(t), dest)
		}
		return g.anyValue(dest)

	default:
		return g.unsupportedf("unsupported type %s for %s", g.typeStr(expr), dest)
	}
}

// callDecoder emits a call of decoder fn on &dest.
func (g *gen) callDecoder(dest, fn string) string {
	return g.callDecoderArena(dest, fn, g.arenaArg())
}

// callDecoderArena is callDecoder with an explicit arena argument; see arenaArgForExpr.
func (g *gen) callDecoderArena(dest, fn, arenaArg string) string {
	return g.callDecoderOn("&"+dest, fn, arenaArg)
}

// callDecoderOn is callDecoder with an explicit receiver expression, such as the
// conversion `(*[]Item)(&v.Items)` for a field of a named slice type.
func (g *gen) callDecoderOn(recv, fn, arenaArg string) string {
	return fmt.Sprintf(`end, err := %s(%s, data, i%s%s)
if err != nil {
	return end, err
}
i = end`, fn, recv, g.depthArgFor(fn), arenaArg)
}

// unsupportedf records a generation error and returns placeholder code, so that the walk
// continues and reports every unsupported field at once.
func (g *gen) unsupportedf(format string, args ...any) string {
	g.errs = append(g.errs, fmt.Errorf(format, args...))
	return g.skipEmit()
}

// laxField emits the decode for a field tagged "lax". The value is decoded into a scratch
// variable and committed on success. On an error it is skipped and dest left alone, but
// only if it is well-formed JSON: the skip must be SkipValueStrict, since SkipValue only
// balances brackets and would accept values such as [1,].
//
// A null must have the same effect as without lax. Where the plain decode leaves the
// field alone the commit is guarded, so as not to write the scratch's zero.
func (g *gen) laxField(dest string, expr ast.Expr, hint string, nocopy bool) string {
	fn := g.valueDecoder(expr, hint, nocopy, true)
	if fn == "" {
		// The map key type is unsupported, which mapDecoder has reported.
		return g.skipEmit()
	}
	commit := "} else {\n\t" + dest + " = lax\n}"
	if !g.nullAssigns(expr) {
		commit = "} else if data[i] != 'n' {\n\t" + dest + " = lax\n}"
	}
	return fmt.Sprintf(`var lax %[1]s
end, err := %[2]s(&lax, data, i%[4]s%[5]s)
if err != nil {
	end, err = unstable.SkipValueStrict(data, i)
	if err != nil {
		return end, err
	}
%[6]s
i = end`, g.typeStr(expr), fn, dest, g.depthArgFor(fn), g.arenaArgForExpr(expr), commit)
}

// nullAssigns reports whether decoding a null sets a field of this type, rather than
// leaving it alone. It must follow what the emitted decoders do, including readInto's
// divergence from encoding/json, so that plain and ",lax" fields agree.
func (g *gen) nullAssigns(expr ast.Expr) bool {
	switch t := unparen(expr).(type) {
	case *ast.StarExpr, *ast.MapType, *ast.InterfaceType:
		return true
	case *ast.ArrayType:
		return t.Len == nil
	case *ast.StructType:
		return false
	case *ast.Ident:
		if g.structNamed(t.Name) != nil || g.unmarshaler[t.Name] {
			return false // a delegated type's method decides what null means
		}
		return true
	case *ast.SelectorExpr:
		return g.isRaw(t) || g.isNumber(t) || g.isTime(t)
	}
	return true
}

// valueDecoder returns the name of a function decoding the JSON value at data[i] into a
// *T, where T is the type expr. Types without a decoder of their own get a wrapper around
// the inline field code. It returns "" for an unsupported map key type.
func (g *gen) valueDecoder(expr ast.Expr, hint string, nocopy, lax bool) string {
	switch t := unparen(expr).(type) {
	case *ast.Ident:
		if g.structNamed(t.Name) != nil {
			return g.namedStruct(t.Name)
		}
	case *ast.StructType:
		return g.anonStruct(t, hint)
	case *ast.ArrayType:
		if t.Len == nil {
			return g.sliceDecoder(t.Elt, hint, nocopy, lax, false)
		}
		return g.arrayDecoder(t, hint, nocopy, lax)
	case *ast.MapType:
		return g.mapDecoder(t.Key, t.Value, hint, nocopy, lax)
	}
	suffix := optSuffix(nocopy, lax)
	fn, isNew := g.reserve("value:"+suffix+":"+g.typeStr(expr), g.baseName(expr)+suffix+"Value", g.exprThreadsDepth(expr))
	if !isNew {
		return fn
	}
	prevDepth := g.enterBody(fn, false)
	inner := g.field("(*v)", expr, hint, nocopy, lax)
	g.depthArg = prevDepth
	body := fmt.Sprintf(`func %[1]s(v *%[2]s, data []byte, i int%[4]s) (int, error) {
	%[3]s
	return i, nil
}`, fn, g.typeStr(expr), inner, g.depthParam(fn)+g.arenaParam())
	g.decoders = append(g.decoders, body)
	return fn
}

// scalarKind resolves a scalar type, or a type defined over one, to its builtin kind. The
// hop limit ends an invalid cyclic definition, which the parser accepts.
func (g *gen) scalarKind(name string) (string, bool) {
	for hops := 0; hops < 64; hops++ {
		if isScalar(name) {
			return name, true
		}
		u, ok := g.scalarTypes[name]
		if !ok {
			return "", false
		}
		name = u
	}
	return "", false
}

// underlying follows name's chain of definitions, in the input file or already
// registered, to a type literal, or to the identifier of a scalar type. It returns nil if
// there is none.
func (g *gen) underlying(file *ast.File, name string) ast.Expr {
	for seen := map[string]bool{}; !seen[name]; {
		seen[name] = true
		if t := g.types[name]; t != nil {
			return t
		}
		if isScalar(name) || g.scalarTypes[name] != "" {
			return ast.NewIdent(name)
		}
		t := definition(file, name)
		id, ok := t.(*ast.Ident)
		if !ok {
			return t
		}
		name = id.Name
	}
	return nil
}

// definedTypes yields file's type definitions, except aliases and generic types.
func definedTypes(file *ast.File) iter.Seq[*ast.TypeSpec] {
	return func(yield func(*ast.TypeSpec) bool) {
		for _, d := range file.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, sp := range gd.Specs {
				if ts, ok := sp.(*ast.TypeSpec); ok && !ts.Assign.IsValid() && ts.TypeParams == nil && !yield(ts) {
					return
				}
			}
		}
	}
}

// definition returns the type expression file defines name as, or nil.
func definition(file *ast.File, name string) ast.Expr {
	for ts := range definedTypes(file) {
		if ts.Name.Name == name {
			return ts.Type
		}
	}
	return nil
}

// readInto emits a leaf read: reader(data, i) binds the value to v, and assign stores it.
//
// The store is unconditional, so null zeroes a string, bool, number, json.Number or
// time.Time, where encoding/json leaves it alone. This deliberate divergence spares every
// leaf read a null test. Changing it means changing nullAssigns too.
func readInto(v, reader, assign string) string {
	return fmt.Sprintf(`%s, end, err := %s(data, i)
if err != nil {
	return end, err
}
%s
i = end`, v, reader, assign)
}

// scalarAs emits the read of a leaf of the builtin kind name, converted to the defined
// type conv unless that is "".
//
// Unlike encoding/json, numbers are not range-checked, as that would cost a compare and a
// branch per number: integers wrap to the field's width and float32 overflows to ±Inf. A
// negative number in an unsigned field and a literal beyond float64's range are still
// errors.
func (g *gen) scalarAs(dest, name, conv string, nocopy bool) string {
	var v, reader, read string
	switch {
	case name == "string":
		v, reader, read = "s", "unstable.ReadStringOrNull", "string"
		if nocopy {
			reader = "unstable.ReadStringNoCopyOrNull"
			if g.destructive {
				reader = "unstable.ReadStringDestructiveOrNull"
			}
		}
	case name == "bool":
		v, reader, read = "b", "unstable.ReadBoolOrNull", "bool"
	case name == "float32" || name == "float64":
		v, reader, read = "f", "unstable.ReadFloat64OrNull", "float64"
	case intKinds[name]:
		v, reader, read = "n", "unstable.ReadInt64OrNull", "int64"
	case uintKinds[name]:
		v, reader, read = "n", "unstable.ReadUint64OrNull", "uint64"
	default:
		// Unreachable unless isScalar and this switch drift apart.
		return g.unsupportedf("internal: scalar kind %q not handled for %s", name, dest)
	}
	return readInto(v, reader, dest+" = "+convert(conv, convertFrom(read, name, v)))
}

// convert returns v converted to typ, or v itself when typ is "".
func convert(typ, v string) string {
	if typ == "" {
		return v
	}
	return typ + "(" + v + ")"
}

// convertFrom is convert for a v that already has type from.
func convertFrom(from, typ, v string) string {
	if from == typ {
		return v
	}
	return convert(typ, v)
}

// rawMessage emits the read for a json.RawMessage field. As in encoding/json, null is
// stored as the literal "null", which distinguishes it from an absent key. The bytes are
// copied unless nocopy is set, in which case the field aliases the input.
func (g *gen) rawMessage(dest string, nocopy bool) string {
	assign := fmt.Sprintf("%s = append(%s[:0], data[start:end]...)", dest, dest)
	if nocopy {
		assign = fmt.Sprintf("%s = data[start:end]", dest)
	}
	return fmt.Sprintf(`start := i
end, err := unstable.SkipValue(data, i)
if err != nil {
	return end, err
}
%s
i = end`, assign)
}

// numberRead emits the read for a json.Number field, keeping the literal's text. It
// spells the qualified name without typeStr, so it must set needJSON itself.
func (g *gen) numberRead(dest string, nocopy bool) string {
	reader := "unstable.ReadNumberOrNull"
	if nocopy {
		reader = "unstable.ReadNumberNoCopyOrNull"
	}
	g.needJSON = true
	return readInto("s", reader, dest+" = "+g.jsonQual+".Number(s)")
}

func (g *gen) timeRead(dest string, lax bool) string {
	reader := "unstable.ReadTimeOrNull"
	if lax {
		reader = "unstable.ReadTimeLaxOrNull"
	}
	return readInto("t", reader, dest+" = t")
}

// isAny reports whether expr is the empty interface under any spelling.
func (g *gen) isAny(expr ast.Expr) bool {
	switch t := unparen(expr).(type) {
	case *ast.Ident:
		return t.Name == "any"
	case *ast.InterfaceType:
		return isAnyInterface(t)
	}
	return false
}

// anyValueNumber is anyValue for a ",number" field: numbers are kept as json.Number.
func (g *gen) anyValueNumber(dest string) string {
	return g.readAny(dest, "unstable.DecodeValueNumber")
}

// anyReader names the variant of a dynamic slice or map reader for this root.
func (g *gen) anyReader(name string) string {
	if g.compact {
		return name + "Compact"
	}
	return name
}

func (g *gen) anyValue(dest string) string {
	return g.readAny(dest, "unstable.DecodeValue")
}

func (g *gen) readAny(dest, reader string) string {
	assign := dest + " = val"
	if dest == "val" {
		// Inside a map decoder the destination is the local val, which the read itself
		// assigns.
		assign = ""
	}
	return readInto("val", g.anyReader(reader), assign)
}

// customReader emits a call of the function named by a field's reader option. The reader
// takes (data, i), returns a value and the end offset, and owns null handling and
// retention of the input. Only a function name is accepted; the compiler checks its
// signature.
func (g *gen) customReader(dest string, readers []string, lax bool) string {
	if len(readers) != 1 {
		return g.unsupportedf("multiple reader options on %s", dest)
	}
	reader := readers[0]
	expr, err := parser.ParseExpr(reader)
	valid := false
	if err == nil {
		switch e := expr.(type) {
		case *ast.Ident:
			valid = e.Name != "_" && !reservedIdents[e.Name] && e.Name != g.jsonQual && e.Name != g.timeQual && g.foreign[e.Name] == ""
		case *ast.SelectorExpr:
			if id, ok := e.X.(*ast.Ident); ok {
				valid = e.Sel.Name != "_" && !reservedIdents[id.Name] &&
					(id.Name == g.jsonQual || id.Name == g.timeQual || g.foreign[id.Name] != "")
				if id.Name == "unstable" {
					valid = e.Sel.Name != "_" && g.foreign[id.Name] == unstablePkg
				}
			}
		}
	}
	if !valid {
		return g.unsupportedf("invalid reader %q on %s: use a function name that is not reserved, optionally qualified by an imported package", reader, dest)
	}
	// Print the parsed name: the tag's text could contain comments. unstable is always
	// imported, so it must not be claimed through typeStr.
	if sel, ok := expr.(*ast.SelectorExpr); ok && sel.X.(*ast.Ident).Name == "unstable" {
		reader = "unstable." + sel.Sel.Name
	} else {
		reader = g.typeStr(expr)
	}
	if lax {
		// As in laxField, malformed JSON still fails. Null is committed: the reader
		// decides what it means.
		return fmt.Sprintf(`val, end, err := %s(data, i)
if err != nil {
	end, err = unstable.SkipValueStrict(data, i)
	if err != nil {
		return end, err
	}
} else {
	%s = val
}
i = end`, reader, dest)
	}
	return readInto("val", reader, dest+" = val")
}

func (g *gen) skipEmit() string {
	return `end, err := unstable.SkipValue(data, i)
if err != nil {
	return end, err
}
i = end`
}

// unwrapField makes a field's decode, inner, run against the JSON embedded in a string
// value. The closure rebinds data and i to the embedded document, so inner's returns stay
// scoped to it. A null or empty string leaves the field alone.
//
// The body is a whole document, so trailing content is rejected as it is at a root. The
// early return on an all-whitespace body is required: inner assumes a value byte at
// data[i].
func unwrapField(inner string) string {
	return fmt.Sprintf(`body, bend, berr := unstable.Unwrap(data, i)
if berr != nil {
	return bend, berr
}
if len(body) > 0 {
	if _, ierr := func(data []byte, i int) (int, error) {
		i = unstable.SkipWS(data, i)
		if uint(i) >= uint(len(data)) {
			return i, nil
		}
%s
		if unstable.SkipWS(data, i) != len(data) {
			return i, unstable.ErrInvalidJSON
		}
		return i, nil
	}(body, 0); ierr != nil {
		return bend, ierr
	}
}
i = bend`, inner)
}

// arrayDecoder returns the decoder for a fixed-size array. As in encoding/json, missing
// elements are zeroed, extra ones are discarded, and null leaves the array alone.
func (g *gen) arrayDecoder(t *ast.ArrayType, hint string, nocopy, lax bool) string {
	suffix := optSuffix(nocopy, lax)
	arrType := g.typeStr(t)
	fn, isNew := g.reserve("array:"+suffix+":"+arrType, cap1(hint)+suffix+"Array", g.exprThreadsDepth(t.Elt))
	if !isNew {
		return fn
	}
	// Reached for a lax field's scratch value; field calls the batched reader directly.
	if bfn := batchArrayFn(t.Elt); bfn != "" {
		body := fmt.Sprintf(`func %[1]s(out *%[2]s, data []byte, i int%[4]s) (int, error) {
	return %[3]s((*out)[:], data, i)
}`, fn, arrType, bfn, g.depthParam(fn)+g.arenaParam())
		g.decoders = append(g.decoders, body)
		return fn
	}
	countsLevel := g.elemCountsLevel(t.Elt)
	prevDepth := g.enterBody(fn, countsLevel)
	elem := g.field("(*out)[idx]", t.Elt, hint, nocopy, lax)
	g.depthArg = prevDepth
	g.emitContainer(container{
		fn: fn, typ: arrType, param: "out", open: '[', countsLevel: countsLevel,
		init:  "*out = " + arrType + "{}\n\t",
		start: "idx := 0\n\t",
		member: `if idx < len(out) {
			` + elem + `
		} else {
			end, err := unstable.SkipValue(data, i)
			if err != nil {
				return end, err
			}
			i = end
		}
		idx++`,
	})
	return fn
}

// batchSliceFn returns the pkg/unstable reader that decodes a whole []elt in one call, or
// "" when there is none. These readers presize and handle null themselves, and nocopy and
// lax do not affect their element kinds.
func batchSliceFn(elt ast.Expr) string {
	if id, ok := unparen(elt).(*ast.Ident); ok && (id.Name == "byte" || id.Name == "uint8") {
		// Accepts a base64 string or an array of numbers, like encoding/json. [N]byte
		// accepts only the latter.
		return "unstable.DecodeByteSlice"
	}
	if kind := batchKind(elt); kind != "" {
		return "unstable.Decode" + kind + "Slice"
	}
	return ""
}

// batchKind returns the name of the batched readers' family for elt, or "".
func batchKind(elt ast.Expr) string {
	id, ok := unparen(elt).(*ast.Ident)
	switch {
	case !ok:
		return ""
	case id.Name == "float64":
		return "Float64"
	case intKinds[id.Name]:
		return "Int"
	case uintKinds[id.Name]:
		return "Uint"
	}
	return ""
}

// isFloatPoint reports whether elt is [N]float64 with N a literal, which
// DecodeFloat64Points decodes slices of.
func isFloatPoint(elt ast.Expr) bool {
	t, ok := unparen(elt).(*ast.ArrayType)
	if !ok || t.Len == nil {
		return false
	}
	_, literal := t.Len.(*ast.BasicLit)
	return literal && batchKind(t.Elt) == "Float64"
}

// batchArrayFn returns the pkg/unstable reader that fills a fixed-size array of elt,
// passed as a slice, or "" when there is none.
func batchArrayFn(elt ast.Expr) string {
	if kind := batchKind(elt); kind != "" {
		return "unstable.Decode" + kind + "Array"
	}
	return ""
}

// sliceDecoder returns the decoder for a slice of elt. root says that it decodes a whole
// document.
func (g *gen) sliceDecoder(elt ast.Expr, hint string, nocopy, lax, root bool) string {
	if isFloatPoint(elt) && !g.arena {
		// This reader has no arena variant, so arena roots keep the generated loop.
		return g.batchSliceDecoder(elt, "unstable.DecodeFloat64Points")
	}
	if fn := batchSliceFn(elt); fn != "" {
		if g.arena {
			return g.batchSliceDecoder(elt, fn+"Arena")
		}
		return g.batchSliceDecoder(elt, fn)
	}
	if g.isAny(elt) && !g.arena {
		// No arena variant either.
		return g.batchSliceDecoder(elt, g.anyReader("unstable.DecodeAnySlice"))
	}
	suffix := optSuffix(nocopy, lax)
	key := "slice:" + suffix + ":" + g.typeStr(elt)
	if root {
		// A root's decoder grows differently (see below), so it must not be shared with a
		// field.
		key = "root:" + key
	}
	name := g.baseName(elt) + suffix + "Slice"
	if g.structOf(elt) != nil {
		name = cap1(hint) + suffix
	}
	fn, isNew := g.reserve(key, name, g.exprThreadsDepth(elt))
	if !isNew {
		return fn
	}
	eltStr := g.typeStr(elt)
	countsLevel := g.elemCountsLevel(elt)
	prevDepth := g.enterBody(fn, countsLevel)
	inner := g.field("(*out)[len(*out)-1]", elt, singular(hint)+"Entry", nocopy, lax)
	g.depthArg = prevDepth
	presize := g.slicePresize(elt, eltStr)
	grow := fmt.Sprintf(`var zero %[1]s
		*out = append(*out, zero)`, eltStr)
	if presize == "" {
		// No cheap counter sizes this array, so the first append allocates about 256
		// bytes of elements. Empty arrays never get there, so [] still yields a nil
		// slice.
		growCall := "*out = unstable.GrowSlice(*out)"
		if root {
			// A root array spans the rest of the document, so progress through it
			// predicts the final element count.
			presize = "	lightningArrStart := i\n"
			growCall = "*out = unstable.GrowSliceEst(*out, lightningArrStart, i, len(data))"
		} else if g.eltHasPointers(elt) {
			// For a nested array the same estimate needs the position of its ']'.
			// GrowSliceSpan scans for it at most once, caching it in lightningArrEnd. The
			// scan does not pay for pointer-free elements; see eltHasPointers.
			presize = "	lightningArrStart, lightningArrEnd := i, 0\n"
			growCall = `if lightningArrEnd != 0 || unstable.ScanWorth(cap(*out), int(unsafe.Sizeof(zero)), i-lightningArrStart) {
					*out, lightningArrEnd = unstable.GrowSliceSpan(*out, data, lightningArrStart, i, lightningArrEnd)
				} else {
					*out = unstable.GrowSlice(*out)
				}`
		}
		g.needUnsafe = true
		grow = fmt.Sprintf(`var zero %[1]s
		if *out == nil {
			*out = make([]%[1]s, 1, max(4, 256/max(1, int(unsafe.Sizeof(zero)))))
		} else {
			if len(*out) == cap(*out) {
				%[2]s
			}
			*out = append(*out, zero)
		}`, eltStr, growCall)
	}
	// An array replaces a slice's contents, as in encoding/json, and keeps its backing.
	// The reset is guarded because an unconditional slice-header store is measurably
	// slower.
	//
	// The slice grows before the element is decoded, so that the element is decoded in
	// place rather than in an escaping local.
	empty := ""
	if g.emptySlice {
		empty = fmt.Sprintf("if *out == nil { *out = []%s{} }\n", eltStr)
	}
	g.emitContainer(container{
		fn: fn, typ: "[]" + eltStr, param: "out", open: '[', countsLevel: countsLevel, nils: true,
		init: `if len(*out) != 0 {
		*out = (*out)[:0]
	}
` + presize,
		empty:  empty,
		member: grow + "\n\t\t" + inner,
	})
	return fn
}

// batchSliceDecoder returns reader, wrapped when //lightning:emptyslice needs [] to yield
// a non-nil slice. The wrapper takes the same typed arena as the reader.
func (g *gen) batchSliceDecoder(elt ast.Expr, reader string) string {
	if !g.emptySlice {
		return reader
	}
	eltStr := g.typeStr(elt)
	fn, isNew := g.reserve("batchslice:"+eltStr, g.baseName(elt)+"Slice", false)
	if !isNew {
		return fn
	}
	param, arg := "", ""
	if g.arena {
		param = ", a *unstable.Arena[" + eltStr + "]"
		arg = ", a"
	}
	body := fmt.Sprintf(`func %[1]s(out *[]%[2]s, data []byte, i int%[4]s) (int, error) {
	end, err := %[3]s(out, data, i%[5]s)
	if err == nil && *out == nil && data[i] == '[' {
		*out = []%[2]s{}
	}
	return end, err
}`, fn, eltStr, reader, param, arg)
	g.decoders = append(g.decoders, body)
	return fn
}

// slicePresize returns the code that allocates a nil out to the array's element count, or
// "" when counting would cost more than the reallocations it saves. Counts are only
// hints: a wrong one never misdecodes.
func (g *gen) slicePresize(elt ast.Expr, eltStr string) string {
	counter := ""
	switch t := unparen(elt).(type) {
	case *ast.Ident, *ast.StructType:
		id, _ := t.(*ast.Ident)
		st := g.structOf(elt)
		// Counting structs that nest containers would scan whole subtrees that the
		// decoder then scans again.
		switch {
		case id != nil && id.Name == "string":
			counter = "unstable.CountArrayElements"
		case id != nil && isScalar(id.Name):
			counter = "unstable.CountArrayScalars"
		case st == nil:
		case isFlatScalarStringStruct(st):
			// A bracket inside a string can skew this count, but it avoids a skip per
			// element.
			counter = "unstable.CountArrayObjects"
		case g.structSkipIsCheap(st):
			counter = "unstable.CountArrayElements"
		}
	case *ast.MapType:
		counter = "unstable.CountArrayElements"
	case *ast.ArrayType:
		// Counting slices of fixed-size arrays, or of slices of slices, scans every
		// nested value a second time, so those just append.
		if t.Len == nil {
			if _, nested := unparen(t.Elt).(*ast.ArrayType); !nested {
				counter = "unstable.CountArrayElements"
			}
		}
	case *ast.StarExpr:
		return g.slicePresize(t.X, eltStr)
	case *ast.SelectorExpr:
		switch {
		case g.isNumber(t):
			counter = "unstable.CountArrayScalars"
		case g.isTime(t):
			// Neither a timestamp nor a number contains a comma or a bracket, so the
			// cheap counter is exact.
			counter = "unstable.CountArrayScalars"
		case g.isRaw(t):
			counter = "unstable.CountArrayElements"
		}
	}
	if counter == "" {
		return ""
	}
	return fmt.Sprintf(`	if *out == nil {
		if n := %s(data, i); n > 0 {
			*out = make([]%s, 0, n)
		}
	}
`, counter, eltStr)
}

func (g *gen) mapDecoder(keyExpr, valExpr ast.Expr, hint string, nocopy, lax bool) string {
	keyStr := g.typeStr(keyExpr)
	if keyStr == "string" && g.isAny(valExpr) && !nocopy && !g.arena {
		// This reader copies keys, so nocopy keeps the generated loop.
		return g.anyReader("unstable.DecodeAnyMap")
	}
	keyAssign, ok := g.mapKeyAssign(keyStr, nocopy)
	if !ok {
		g.errs = append(g.errs, fmt.Errorf("unsupported map key type %s for %s", keyStr, hint))
		return ""
	}
	suffix := optSuffix(nocopy, lax)
	fn, isNew := g.reserve("map:"+suffix+":"+keyStr+":"+g.typeStr(valExpr), cap1(hint)+suffix+"Map", g.exprThreadsDepth(valExpr))
	if !isNew {
		return fn
	}
	valStr := g.typeStr(valExpr)
	countsLevel := g.elemCountsLevel(valExpr)
	prevDepth := g.enterBody(fn, countsLevel)
	inner := g.field("val", valExpr, hint+"Value", nocopy, lax)
	g.depthArg = prevDepth
	mapType := "map[" + keyStr + "]" + valStr
	g.emitContainer(container{
		fn: fn, typ: mapType, param: "out", open: '{', countsLevel: countsLevel, nils: true,
		start: `m := *out
	if m == nil {
		m = make(` + mapType + `)
	}
	`,
		member: g.memberHead() + `
		var val ` + valStr + `
		` + inner + `
		` + keyAssign,
		done: "*out = m\n\t\t\t",
	})
	return fn
}

// mapKeyAssign returns the statement that stores val under the member name `key` in a map
// keyed by keyStr, and whether that key type is supported. As in encoding/json, keys are
// strings, integers, or types defined over them. A string key is copied unless nocopy is
// set. A name that does not parse as an integer key fails with ErrBadNumber.
func (g *gen) mapKeyAssign(keyStr string, nocopy bool) (string, bool) {
	kind, ok := g.scalarKind(keyStr)
	if !ok {
		return "", false
	}
	conv := func(v string) string { return convertFrom(kind, keyStr, v) }
	var parser, read string
	switch {
	case kind == "string":
		if nocopy {
			return "m[" + conv("key") + "] = val", true
		}
		return "m[" + conv("string([]byte(key))") + "] = val", true
	case intKinds[kind]:
		parser, read = "unstable.ParseInt", "int64"
	case uintKinds[kind]:
		parser, read = "unstable.ParseUint", "uint64"
	default:
		return "", false
	}
	return `kn, kerr := ` + parser + `([]byte(key))
		if kerr != nil {
			return i, unstable.ErrBadNumber
		}
		m[` + conv(convertFrom(read, kind, "kn")) + `] = val`, true
}

// structOf returns the struct type expr is or names, or nil.
func (g *gen) structOf(expr ast.Expr) *ast.StructType {
	switch t := unparen(expr).(type) {
	case *ast.StructType:
		return t
	case *ast.Ident:
		return g.structNamed(t.Name)
	}
	return nil
}

// structSkipIsCheap reports whether skipping a value of type expr is cheap enough to
// presize a slice of them: it contains no slice, array, map or interface literal. Named
// types other than structs count as cheap, `any` included: declining them saves no
// measurable time and allocates more.
func (g *gen) structSkipIsCheap(expr ast.Expr) bool {
	return g.structSkipIsCheapSeen(expr, map[string]bool{})
}

func (g *gen) structSkipIsCheapSeen(expr ast.Expr, seen map[string]bool) bool {
	switch t := unparen(expr).(type) {
	case *ast.ArrayType, *ast.MapType, *ast.InterfaceType:
		return false
	case *ast.StarExpr:
		return g.structSkipIsCheapSeen(t.X, seen)
	case *ast.StructType:
		for _, f := range t.Fields.List {
			if !g.structSkipIsCheapSeen(f.Type, seen) {
				return false
			}
		}
		return true
	case *ast.Ident:
		if seen[t.Name] {
			return true // already being examined
		}
		seen[t.Name] = true
		if st := g.structNamed(t.Name); st != nil {
			return g.structSkipIsCheapSeen(st, seen)
		}
		return true
	}
	return true
}

// eltHasPointers reports whether an element type contains a pointer, directly or nested.
// It only selects how the slice grows: pointer-free backings are cheap to allocate, copy
// and discard, so scanning ahead to size them does not pay. Unknown types are assumed to
// contain pointers.
func (g *gen) eltHasPointers(expr ast.Expr) bool {
	return g.eltHasPointersSeen(expr, map[string]bool{})
}

func (g *gen) eltHasPointersSeen(expr ast.Expr, seen map[string]bool) bool {
	switch t := unparen(expr).(type) {
	case *ast.ArrayType:
		return t.Len == nil || g.eltHasPointersSeen(t.Elt, seen)
	case *ast.StructType:
		return slices.ContainsFunc(t.Fields.List, func(f *ast.Field) bool { return g.eltHasPointersSeen(f.Type, seen) })
	case *ast.Ident:
		if k, ok := g.scalarKind(t.Name); ok {
			return k == "string"
		}
		st := g.structNamed(t.Name)
		if st == nil {
			return true // any, error, a named slice or map, or a name it cannot see
		}
		if seen[t.Name] {
			return false // already being examined
		}
		seen[t.Name] = true
		return g.eltHasPointersSeen(st, seen)
	}
	// Interfaces, maps, pointers and qualified names. The known qualified types do
	// contain pointers: json.Number is a string and time.Time holds a *Location.
	return true
}

func (g *gen) baseName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		return g.baseName(t.X)
	case *ast.Ident:
		return cap1(t.Name)
	case *ast.SelectorExpr:
		return cap1(t.Sel.Name)
	case *ast.StarExpr:
		return "Ptr" + g.baseName(t.X)
	case *ast.ArrayType:
		return "SliceOf" + g.baseName(t.Elt)
	case *ast.MapType:
		return "Map"
	case *ast.InterfaceType:
		return "Any"
	case *ast.StructType:
		return "Struct"
	}
	return "Value"
}

// unstablePkg is the import path of the package the generated decoders call.
const unstablePkg = "github.com/JohanLindvall/lightning/pkg/unstable"

func (g *gen) assemble(inPath string, methods []string) string {
	specs := []string{strconv.Quote(unstablePkg)}
	if g.needJSON {
		specs = append(specs, fmt.Sprintf("%s %q", g.jsonQual, "encoding/json"))
	}
	if g.needTime {
		specs = append(specs, importSpec(g.timeQual, "time"))
	}
	if g.needUnsafe {
		specs = append(specs, `"unsafe"`)
	}
	for _, q := range slices.Sorted(maps.Keys(g.needForeign)) {
		specs = append(specs, importSpec(q, g.foreign[q]))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by the lightning generator from %s; DO NOT EDIT.\n\n", inPath)
	fmt.Fprintf(&b, "package %s\n\n", g.pkg)
	b.WriteString("import (\n")
	for _, im := range specs {
		fmt.Fprintf(&b, "\t%s\n", im)
	}
	b.WriteString(")\n\n")
	for _, fn := range slices.Concat(methods, g.decoders) {
		b.WriteString(fn + "\n\n")
	}
	return b.String()
}

// importSpec returns the import of path under name, omitting a name equal to the path's
// last element.
func importSpec(name, path string) string {
	if name == lastElem(path) {
		return strconv.Quote(path)
	}
	return fmt.Sprintf("%s %q", name, path)
}

// tagInfo is one field's parsed `json:"..."` tag.
type tagInfo struct {
	names   []string
	skip    bool
	nocopy  bool
	lax     bool
	unwrap  bool
	number  bool     // keep an any field's numbers as json.Number
	readers []string // reader=func; duplicates and empty names are kept, to be reported
	unknown []string // unrecognized options, to be reported
}

// jsonTag parses a field's `json:"..."` tag. The name may list several alternatives
// separated by pipes. Options follow, separated by commas:
//
//   - "nocopy": string and raw fields alias the input instead of copying it, so the
//     caller must keep it alive and unchanged.
//   - "lax": a value of the wrong type is skipped and the field left alone.
//   - "unwrap": the value is a string containing the JSON to decode into the field.
//   - "number": an any field preserves numbers as json.Number.
//   - "reader=func": a custom reader supplies the whole field's value.
//
// Other options are returned in unknown, except omitempty and omitzero, which only affect
// encoding.
func jsonTag(tag *ast.BasicLit) tagInfo {
	if tag == nil {
		return tagInfo{}
	}
	s, err := strconv.Unquote(tag.Value)
	if err != nil {
		return tagInfo{}
	}
	v := reflect.StructTag(s).Get("json")
	if v == "" {
		return tagInfo{}
	}
	parts := strings.Split(v, ",")
	if parts[0] == "-" && len(parts) == 1 {
		return tagInfo{skip: true}
	}
	var t tagInfo
	for _, o := range parts[1:] {
		switch o {
		case "nocopy":
			t.nocopy = true
		case "lax":
			t.lax = true
		case "unwrap":
			t.unwrap = true
		case "number":
			t.number = true
		case "", "omitempty", "omitzero":
		default:
			if strings.HasPrefix(o, "reader=") || o == "reader" {
				_, reader, _ := strings.Cut(o, "=")
				t.readers = append(t.readers, reader)
			} else {
				t.unknown = append(t.unknown, o)
			}
		}
	}
	for _, n := range strings.Split(parts[0], "|") {
		if n != "" {
			t.names = append(t.names, n)
		}
	}
	return t
}

// warnTagOptions reports unrecognized json tag options. Unlike an unknown directive they
// are not errors, since a tag may carry options meant for encoding/json.
func (g *gen) warnTagOptions(opts []string, field string) {
	for _, o := range opts {
		if o == "string" {
			g.warnf("json tag option %q on %s is not implemented: the value is decoded with the field's declared Go type (for a whole JSON document embedded in a string, see the unwrap option)", o, field)
			continue
		}
		g.warnf("unrecognized json tag option %q on %s; it is ignored (this generator understands nocopy, lax, unwrap, number and reader=func)", o, field)
	}
}

// invalidTagRune returns the first rune of a json tag name that encoding/json's
// isValidTag, as of Go 1.26, rejects. Later versions reject fewer names, so every name
// that is a problem on some supported toolchain is flagged.
func invalidTagRune(name string) (rune, bool) {
	for _, c := range name {
		switch {
		case strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", c):
			// The punctuation isValidTag allows.
		case !unicode.IsLetter(c) && !unicode.IsDigit(c):
			return c, true
		}
	}
	return 0, false
}

// warnTagNames reports json tag names encoding/json would not use as keys. They are
// honored here, so the two decoders disagree on which key fills the field. Rejecting the
// name or falling back to the Go field name would break existing schemas.
func (g *gen) warnTagNames(names []string, field string) {
	for _, n := range names {
		if c, bad := invalidTagRune(n); bad {
			g.warnf("json tag name %q on %s contains %q, which encoding/json's tag validation rejects: this generator matches the name as written, while encoding/json does not (through Go 1.26 it keys the field by its Go name instead; from Go 1.27 it ignores the field, or accepts the name, by json/v2's rules)", n, field, c)
		}
	}
}

// fieldLabel names a struct field for a diagnostic.
func fieldLabel(f *ast.Field) string {
	if len(f.Names) == 0 {
		if n := embeddedName(f.Type); n != "" {
			return "embedded field " + n
		}
		return "embedded field"
	}
	names := make([]string, len(f.Names))
	for i, n := range f.Names {
		names[i] = n.Name
	}
	return "field " + strings.Join(names, ", ")
}

func cap1(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func singular(s string) string {
	switch {
	case strings.HasSuffix(s, "ies") && len(s) > 3:
		return s[:len(s)-3] + "y"
	case strings.HasSuffix(s, "s") && len(s) > 1:
		return s[:len(s)-1]
	}
	return s
}

// namedRefs returns the registered types that name's definition mentions, itself included
// if it is self-recursive.
func (g *gen) namedRefs(name string) map[string]bool {
	out := map[string]bool{}
	walkNames(g.types[name], func(n string) {
		if g.types[n] != nil {
			out[n] = true
		}
	})
	return out
}

// walkNames calls visit for every type name mentioned in expr, without following names to
// their definitions. Map keys are not visited.
func walkNames(expr ast.Expr, visit func(name string)) {
	switch t := unparen(expr).(type) {
	case *ast.Ident:
		visit(t.Name)
	case *ast.StarExpr:
		walkNames(t.X, visit)
	case *ast.ArrayType:
		walkNames(t.Elt, visit)
	case *ast.MapType:
		walkNames(t.Value, visit)
	case *ast.StructType:
		for _, f := range t.Fields.List {
			walkNames(f.Type, visit)
		}
	}
}

// register records t if it is a struct, slice or map type, and reports whether it is one.
func (g *gen) register(name string, t ast.Expr) bool {
	switch t := t.(type) {
	case *ast.StructType, *ast.MapType:
	case *ast.ArrayType:
		if t.Len != nil {
			return false
		}
	default:
		return false
	}
	g.types[name] = t
	return true
}

// structNamed returns the struct type registered under name, or nil.
func (g *gen) structNamed(name string) *ast.StructType {
	st, _ := g.types[name].(*ast.StructType)
	return st
}

// computeDepthThreading fills g.cyclic with the named types on a reference cycle, and
// g.threadDepth with those that can reach one, whose decoders must pass a recursion depth
// down.
func (g *gen) computeDepthThreading() {
	g.threadDepth, g.cyclic = map[string]bool{}, map[string]bool{}

	names := g.allNamed()
	refs := make(map[string]map[string]bool, len(names))
	for _, n := range names {
		refs[n] = g.namedRefs(n)
	}
	reach := make(map[string]map[string]bool, len(names))
	for _, n := range names {
		reach[n] = reachableFrom(refs, n)
		g.cyclic[n] = reach[n][n]
	}
	for _, n := range names {
		for u := range reach[n] {
			if g.cyclic[u] {
				g.threadDepth[n] = true
				break
			}
		}
	}
}

// exprThreadsDepth reports whether a decoder for expr must carry a depth parameter.
func (g *gen) exprThreadsDepth(expr ast.Expr) bool {
	threads := false
	walkNames(expr, func(n string) { threads = threads || g.threadDepth[n] })
	return threads
}

// depthParam is the depth parameter in fn's signature, and depthArgFor the argument a
// call from the current body passes for it. Both are "" when fn does not thread depth.
func (g *gen) depthParam(fn string) string {
	if g.depthFns[fn] {
		return ", depth int"
	}
	return ""
}

func (g *gen) depthArgFor(fn string) string {
	if !g.depthFns[fn] {
		return ""
	}
	arg := g.depthArg
	if arg == "" {
		arg = "0"
	}
	return ", " + arg
}

// enterBody sets what call sites in fn's body pass as depth, and returns the previous
// value, which the caller must restore: bodies are generated recursively. A decoder that
// counts a level passes depth+1 and carries depthGuard.
func (g *gen) enterBody(fn string, countsLevel bool) string {
	prev := g.depthArg
	switch {
	case !g.depthFns[fn]:
		g.depthArg = "0"
	case countsLevel:
		g.depthArg = "depth+1"
	default:
		g.depthArg = "depth"
	}
	return prev
}

// elemCountsLevel reports whether a slice, array or map decoder with elements of type elt
// counts a recursion level: whether elt, through any pointers, names a slice or map type
// on a reference cycle.
//
// Together with struct decoders, which always count, this bounds every cycle. Each step
// of a cycle enters a named type, either inside a struct decoder or from a container
// whose element is that type. If the type is a struct it counts itself; the remaining
// case, such as `type List []List`, is counted here. The result must depend only on elt,
// which keys the decoder's memo entry.
func (g *gen) elemCountsLevel(elt ast.Expr) bool {
	switch t := unparen(elt).(type) {
	case *ast.StarExpr:
		return g.elemCountsLevel(t.X)
	case *ast.Ident:
		return g.cyclic[t.Name] && g.structNamed(t.Name) == nil
	}
	return false
}

// depthGuard is the depth check at the top of a decoder that counts a level.
func (g *gen) depthGuard(fn string, countsLevel bool) string {
	if !countsLevel || !g.depthFns[fn] {
		return ""
	}
	return `if depth >= unstable.MaxDepth {
		return i, unstable.ErrMaxDepth
	}
	`
}

// entryTypes returns the types that get an UnmarshalJSON method: those reached only by
// types they themselves reach. That covers unreferenced types and every member of a cycle
// that no outside type enters, whatever the declaration order. refs maps a name to the
// other top-level types its definition mentions.
func (g *gen) entryTypes(refs map[string]map[string]bool) map[string]bool {
	reach := make(map[string]map[string]bool, len(g.order))
	for _, n := range g.order {
		reach[n] = reachableFrom(refs, n)
	}
	entry := make(map[string]bool, len(g.order))
	for _, n := range g.order {
		entry[n] = !slices.ContainsFunc(g.order, func(u string) bool {
			return reach[u][n] && !reach[n][u]
		})
	}
	return entry
}

// reachableFrom returns every type reachable from start by following refs. start itself
// is included only if it lies on a cycle.
func reachableFrom(refs map[string]map[string]bool, start string) map[string]bool {
	seen := map[string]bool{}
	var walk func(string)
	walk = func(cur string) {
		for u := range refs[cur] {
			if !seen[u] {
				seen[u] = true
				walk(u)
			}
		}
	}
	walk(start)
	return seen
}

func unparen(expr ast.Expr) ast.Expr {
	for {
		p, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}
		expr = p.X
	}
}

// qualified reports whether expr is pkg.name, with pkg imported by the input file as
// qual. An empty qual means the package is not imported, and matches nothing.
func qualified(expr ast.Expr, qual, name string) bool {
	if qual == "" {
		return false
	}
	sel, ok := unparen(expr).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == qual
}

// isRaw reports whether expr is encoding/json's raw value type; RawValue is its json/v2
// spelling.
func (g *gen) isRaw(expr ast.Expr) bool {
	return qualified(expr, g.jsonQual, "RawMessage") || qualified(expr, g.jsonQual, "RawValue")
}

func (g *gen) isNumber(expr ast.Expr) bool { return qualified(expr, g.jsonQual, "Number") }

func (g *gen) isTime(expr ast.Expr) bool { return qualified(expr, g.timeQual, "Time") }

// isAnyInterface reports whether an interface type is identical to any: empty, or
// embedding only empty interfaces.
func isAnyInterface(t *ast.InterfaceType) bool {
	// Methods also holds embedded elements and type-set terms.
	if t.Methods == nil {
		return true
	}
	for _, f := range t.Methods.List {
		if len(f.Names) != 0 { // a method
			return false
		}
		switch e := unparen(f.Type).(type) {
		case *ast.Ident:
			if e.Name != "any" {
				return false
			}
		case *ast.InterfaceType:
			if !isAnyInterface(e) {
				return false
			}
		default: // a union, ~T, or a qualified interface name
			return false
		}
	}
	return true
}

func isScalar(name string) bool {
	switch name {
	case "string", "bool", "float32", "float64":
		return true
	}
	return intKinds[name] || uintKinds[name]
}

// isFlatScalarStringStruct reports whether every field is a plain number, bool or string,
// so that CountArrayObjects can count an array of them: its values contain no brackets or
// braces outside strings.
func isFlatScalarStringStruct(t *ast.StructType) bool {
	return len(t.Fields.List) > 0 && !slices.ContainsFunc(t.Fields.List, func(f *ast.Field) bool {
		id, ok := unparen(f.Type).(*ast.Ident)
		return !ok || !isScalar(id.Name)
	})
}

var intKinds = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
}

var uintKinds = map[string]bool{
	"uint": true, "uint8": true, "uint16": true, "uint32": true,
	"uint64": true, "uintptr": true, "byte": true,
}
