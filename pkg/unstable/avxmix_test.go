package unstable

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// avxMixViolations scans amd64 assembly for the SSE/AVX transition penalty: a non-VEX
// instruction on an X register after a write to a Y or Z register and before the next
// VZEROUPPER, or a RET or tail JMP in that state. Intel cores pay for each transition and AMD
// ones do not, so benchmarks on AMD never show it.
//
// It follows program order with macros expanded in place, so it would miss a backward jump
// from YMM code into SSE code.
func avxMixViolations(src string) []string {
	lines := strings.Split(src, "\n")
	type macro struct {
		params []string
		lines  []string
	}
	macros := map[string]macro{}
	var body []string
	for k := 0; k < len(lines); k++ {
		l := lines[k]
		m := regexp.MustCompile(`^#define\s+(\w+)`).FindStringSubmatch(l)
		if m == nil {
			body = append(body, l)
			continue
		}
		var def []string
		for {
			code := strings.TrimSuffix(strings.TrimSpace(stripAsmComment(lines[k])), `\`)
			def = append(def, code)
			if !strings.HasSuffix(strings.TrimSpace(stripAsmComment(lines[k])), `\`) || k+1 >= len(lines) {
				break
			}
			k++
		}
		def[0] = strings.TrimSpace(strings.TrimPrefix(def[0], m[0]))
		var params []string
		if i := strings.Index(def[0], ")"); strings.HasPrefix(def[0], "(") && i >= 0 {
			params = asmMacroArgs(def[0][1:i])
			def[0] = def[0][i+1:]
		}
		macros[m[1]] = macro{params, def}
	}
	var expand func(string, int) []string
	expand = func(l string, depth int) []string {
		code := strings.TrimSpace(stripAsmComment(l))
		name := regexp.MustCompile(`^(\w+)\b`).FindString(code)
		if def, ok := macros[name]; ok && depth < 8 {
			args := map[string]string{}
			if call := strings.TrimSpace(code[len(name):]); len(def.params) > 0 && strings.HasPrefix(call, "(") {
				for k, a := range asmMacroArgs(call[1:strings.LastIndex(call, ")")]) {
					args[def.params[k]] = a
				}
			}
			var out []string
			for _, d := range def.lines {
				d = regexp.MustCompile(`\w+`).ReplaceAllStringFunc(d, func(w string) string {
					if a, ok := args[w]; ok {
						return a
					}
					return w
				})
				for _, s := range strings.Split(d, ";") {
					out = append(out, expand(s, depth+1)...)
				}
			}
			return out
		}
		return []string{code}
	}
	// Only registers 0-15 carry the state, as legacy SSE cannot address 16-31; a body confined
	// to those needs no VZEROUPPER.
	yz := regexp.MustCompile(`\b[YZ]([0-9]|1[0-5])\b`)
	xreg := regexp.MustCompile(`\bX\d+\b`)
	var bad []string
	fn, dirty := "", false
	for _, l := range body {
		if m := regexp.MustCompile(`^TEXT\s+·(\w+)`).FindStringSubmatch(l); m != nil {
			fn, dirty = m[1], false
			continue
		}
		for _, code := range expand(l, 0) {
			op := regexp.MustCompile(`^(\w+)\s*(.*)$`).FindStringSubmatch(code)
			if op == nil || strings.HasSuffix(op[1], ":") {
				continue
			}
			mn, args := op[1], op[2]
			switch {
			case mn == "VZEROUPPER" || mn == "VZEROALL":
				dirty = false
			case strings.HasPrefix(mn, "V") && yz.MatchString(args):
				dirty = true
			case dirty && (mn == "RET" || mn == "JMP" && strings.Contains(args, "(SB)")):
				// The caller pays: its first SSE instruction is often the ABI wrapper's
				// XORPS X15, X15.
				bad = append(bad, fn+": "+code+" with the upper state dirty")
			case dirty && !strings.HasPrefix(mn, "V") && !strings.HasPrefix(mn, "K") && xreg.MatchString(args):
				bad = append(bad, fn+": "+code)
			}
		}
	}
	return bad
}

// asmMacroArgs splits a macro's argument list at its top-level commas.
func asmMacroArgs(s string) []string {
	var args []string
	depth, start := 0, 0
	for i, c := range s {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == ',' && depth == 0:
			args = append(args, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	return append(args, strings.TrimSpace(s[start:]))
}

func stripAsmComment(l string) string {
	if i := strings.Index(l, "//"); i >= 0 {
		l = l[:i]
	}
	if i := strings.Index(l, "/*"); i >= 0 {
		l = l[:i]
	}
	return l
}

// TestNoSSEAfterAVX reads the source, so it runs on every host.
func TestNoSSEAfterAVX(t *testing.T) {
	files, err := filepath.Glob("*_amd64.s")
	if err != nil || len(files) == 0 {
		t.Fatalf("no amd64 assembly found: %v", err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range avxMixViolations(string(src)) {
			t.Errorf("%s: legacy SSE with dirty upper vector state: %s", f, v)
		}
	}
}

// TestAVXMixCheckFindsTheBug checks the scanner on shapes it must reject and accept.
func TestAVXMixCheckFindsTheBug(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int
	}{
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU cbcClose<>(SB), Y0\n\tMOVQ    R11, X1\n\tVPBROADCASTB X1, Y1\n\tVZEROUPPER\n\tRET\n", 1},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tMOVQ    R11, X1\n\tVMOVDQU cbcClose<>(SB), Y0\n\tVZEROUPPER\n\tRET\n", 0},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tVZEROUPPER\n\tMOVOU (SI), X2\n\tRET\n", 0},
		{"#define M \\\n\tVPCMPEQB Y1, Y2, Y3 \\\n\tVPMOVMSKB Y3, AX\n\nTEXT ·f(SB), NOSPLIT, $0\n\tM\n\tPCMPEQB X1, X2\n\tVZEROUPPER\n\tRET\n", 1},
		// A macro passed to a macro, and a register that is clean only by its argument.
		{"#define M(a, r) \\\n\tPCMPEQB a, r\n\n#define N(F) \\\n\tF((SI)(DI*1), X2)\n\nTEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tN(M)\n\tVZEROUPPER\n\tRET\n", 1},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tVMOVQ R11, X1\n\tVZEROUPPER\n\tRET\n", 0},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tRET\n", 1},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tJMP ·g(SB)\n", 1},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU (SI), Y0\n\tJMP loop\n", 0},
		{"TEXT ·f(SB), NOSPLIT, $0\n\tVMOVDQU64 (SI), Z16\n\tVPCMPEQB Z17, Z16, K1\n\tRET\n", 0},
	} {
		if got := len(avxMixViolations(c.src)); got != c.want {
			t.Errorf("%d violations, want %d, in:\n%s", got, c.want, c.src)
		}
	}
}
