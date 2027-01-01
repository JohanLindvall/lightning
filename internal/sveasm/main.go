// Command sveasm checks the hand-encoded instructions in the arm64 assembly against the
// mnemonics in their comments.
//
// The Go assembler has no SVE mnemonics, so pkg/unstable's SVE2 scanners spell those
// instructions as WORD constants. The mnemonic in the comment is the source of truth:
//
//	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
//	WORD $0x25211c41 // whilelo p1.b, x2, x1 // active lanes = min(VL, len-x2)
//
// The command assembles the mnemonics with the GNU assembler and reports the constants
// that disagree, or rewrites them with -w. Anything after a second "//" is prose.
//
// Inside a #define the mnemonic must be in a block comment, since a "//" would swallow
// the line continuation:
//
//	WORD $0x4e289ed6 /* mul v22.16b, v22.16b, v8.16b */ \
//
// Usage:
//
//	sveasm [-w] file.s...
//
// The assembler is $SVEAS if set (with $SVEOBJDUMP, default objdump, as the
// disassembler), then aarch64-linux-gnu-as, then "as" if it accepts aarch64. Ubuntu has
// the cross-assembler in binutils-aarch64-linux-gnu and the native one in binutils.
//
// This validates the encodings, not the algorithms: differential tests such as
// TestIndexVariantsFlip cover those.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// wordLine matches a WORD constant and the line comment after it. splitComment divides
// the comment, as mnemonics contain single slashes of their own ("p1/z").
var wordLine = regexp.MustCompile(`^(\s*WORD\s+\$0x)([0-9a-fA-F]{8})(\s*//\s*)(.*)$`)

// macroWordLine matches the block-comment form: prefix, constant, comment opener,
// mnemonic, and the rest of the line from the comment's close.
var macroWordLine = regexp.MustCompile(`^(\s*WORD\s+\$0x)([0-9a-fA-F]{8})(\s*/\*\s*)(.*?)(\s*\*/.*)$`)

// parseWord splits a WORD line of either form around its constant and its mnemonic. ok is
// false for any other line.
func parseWord(line string) (prefix, hex, mid, mnemonic, suffix string, ok bool) {
	if m := wordLine.FindStringSubmatch(line); m != nil {
		mn, prose := splitComment(m[4])
		if prose != "" {
			prose = " " + prose
		}
		return m[1], m[2], m[3], mn, prose, true
	}
	if m := macroWordLine.FindStringSubmatch(line); m != nil {
		return m[1], m[2], m[3], strings.TrimSpace(m[4]), m[5], true
	}
	return "", "", "", "", "", false
}

// splitComment divides a WORD line's comment into the mnemonic and the prose starting at
// "//".
func splitComment(comment string) (mnemonic, prose string) {
	if i := strings.Index(comment, "//"); i >= 0 {
		return strings.TrimSpace(comment[:i]), comment[i:]
	}
	return strings.TrimSpace(comment), ""
}

// objdumpLine matches one disassembled instruction: "   4:\t2538cb82 \tmov\tz2.b, #92".
var objdumpLine = regexp.MustCompile(`^\s*[0-9a-f]+:\s+([0-9a-f]{8})\s+(.*)$`)

// arch is the .arch directive to assemble under. MATCH needs SVE2.
const arch = "armv8.6-a+sve2"

func main() {
	write := flag.Bool("w", false, "rewrite the WORD constants from their mnemonics instead of checking them")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: sveasm [-w] file.s...")
		os.Exit(2)
	}

	as, objdump, err := findTools()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sveasm: %v\n", err)
		os.Exit(1)
	}

	bad := 0
	for _, path := range flag.Args() {
		n, err := process(path, as, objdump, *write)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sveasm: %s: %v\n", path, err)
			os.Exit(1)
		}
		bad += n
	}
	if bad > 0 {
		fmt.Fprintf(os.Stderr, "\nsveasm: %d encoding(s) disagree with their mnemonic; run `make sveasm` to regenerate\n", bad)
		os.Exit(1)
	}
}

// process checks or rewrites one file, returning how many constants disagree with their
// mnemonic. With write set it returns 0.
func process(path, as, objdump string, write bool) (int, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	lines := strings.Split(string(src), "\n")

	type site struct {
		line     int    // index into lines
		hex      string // as written in the file
		mnemonic string
	}
	var sites []site
	for i, line := range lines {
		_, hex, _, mn, _, ok := parseWord(line)
		if !ok {
			continue
		}
		if mn == "" {
			return 0, fmt.Errorf("line %d: WORD constant has no mnemonic in its comment", i+1)
		}
		sites = append(sites, site{line: i, hex: strings.ToLower(hex), mnemonic: mn})
	}
	if len(sites) == 0 {
		fmt.Printf("%s: no WORD constants\n", path)
		return 0, nil
	}

	mnemonics := make([]string, len(sites))
	for i, s := range sites {
		mnemonics[i] = s.mnemonic
	}
	encs, err := assemble(as, objdump, mnemonics)
	if err != nil {
		return 0, err
	}
	// Encodings map back to the WORD lines by position.
	if len(encs) != len(sites) {
		return 0, fmt.Errorf("assembled %d instructions from %d mnemonics: a mnemonic expanded to more than one instruction", len(encs), len(sites))
	}

	// Decode the stale constants, to report what they actually mean.
	var stale []string
	for i, s := range sites {
		if s.hex != encs[i] {
			stale = append(stale, s.hex)
		}
	}
	staleText := map[string]string{}
	if len(stale) > 0 && !write {
		if texts, err := disassemble(as, objdump, stale); err == nil {
			for i, h := range stale {
				staleText[h] = texts[i]
			}
		}
	}

	bad := 0
	for i, s := range sites {
		if s.hex == encs[i] {
			continue
		}
		bad++
		if write {
			prefix, _, mid, mn, suffix, _ := parseWord(lines[s.line])
			lines[s.line] = prefix + encs[i] + mid + mn + suffix
			fmt.Printf("%s:%d: %s -> %s  (%s)\n", path, s.line+1, s.hex, encs[i], s.mnemonic)
		} else {
			actual := staleText[s.hex]
			if actual == "" {
				actual = "(not a valid instruction)"
			}
			fmt.Fprintf(os.Stderr, "%s:%d: 0x%s encodes %q, but the comment says %q (which is 0x%s)\n",
				path, s.line+1, s.hex, actual, s.mnemonic, encs[i])
		}
	}
	if write {
		if bad > 0 {
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				return 0, err
			}
			fmt.Printf("%s: rewrote %d of %d encodings\n", path, bad, len(sites))
		} else {
			fmt.Printf("%s: %d encodings already up to date\n", path, len(sites))
		}
		return 0, nil
	}
	if bad == 0 {
		fmt.Printf("%s: %d encodings match their mnemonics\n", path, len(sites))
	}
	return bad, nil
}

// assemble returns the 8-hex-digit encoding of each mnemonic.
func assemble(as, objdump string, mnemonics []string) (encs []string, err error) {
	dir, err := os.MkdirTemp("", "sveasm")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "\t.arch %s\n\t.text\n", arch)
	for _, m := range mnemonics {
		fmt.Fprintf(&buf, "\t%s\n", m)
	}
	srcPath := filepath.Join(dir, "sve.s")
	objPath := filepath.Join(dir, "sve.o")
	if err := os.WriteFile(srcPath, buf.Bytes(), 0o644); err != nil {
		return nil, err
	}

	var stderr bytes.Buffer
	cmd := exec.Command(as, "-o", objPath, srcPath)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s failed: %v\n%s", as, err, cleanAsErrors(stderr.String(), srcPath, mnemonics))
	}

	out, err := exec.Command(objdump, "-d", objPath).Output()
	if err != nil {
		return nil, fmt.Errorf("%s failed: %v", objdump, err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		m := objdumpLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		encs = append(encs, m[1])
	}
	return encs, nil
}

// disassemble decodes raw 32-bit words back into mnemonics.
func disassemble(as, objdump string, hexes []string) ([]string, error) {
	dir, err := os.MkdirTemp("", "svedis")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "\t.arch %s\n\t.text\n", arch)
	for _, h := range hexes {
		fmt.Fprintf(&buf, "\t.inst 0x%s\n", h)
	}
	src := filepath.Join(dir, "d.s")
	obj := filepath.Join(dir, "d.o")
	if err := os.WriteFile(src, buf.Bytes(), 0o644); err != nil {
		return nil, err
	}
	if err := exec.Command(as, "-o", obj, src).Run(); err != nil {
		return nil, err
	}
	out, err := exec.Command(objdump, "-d", obj).Output()
	if err != nil {
		return nil, err
	}
	var texts []string
	for _, line := range strings.Split(string(out), "\n") {
		if m := objdumpLine.FindStringSubmatch(line); m != nil {
			texts = append(texts, strings.Join(strings.Fields(strings.ReplaceAll(m[2], "\t", " ")), " "))
		}
	}
	if len(texts) != len(hexes) {
		return nil, fmt.Errorf("disassembled %d of %d words", len(texts), len(hexes))
	}
	return texts, nil
}

// cleanAsErrors replaces the line references in the assembler's errors with the mnemonic
// that failed, since the temporary file is deleted.
func cleanAsErrors(msg, srcPath string, mnemonics []string) string {
	re := regexp.MustCompile(regexp.QuoteMeta(srcPath) + `:(\d+):`)
	return re.ReplaceAllStringFunc(msg, func(s string) string {
		var n int
		if _, err := fmt.Sscanf(re.FindStringSubmatch(s)[1], "%d", &n); err != nil {
			return s
		}
		// Line 1 is .arch, line 2 is .text, so mnemonic i is on line i+3.
		if i := n - 3; i >= 0 && i < len(mnemonics) {
			return fmt.Sprintf("%q:", mnemonics[i])
		}
		return s
	})
}

// findTools locates an assembler and disassembler for aarch64, preferring the
// cross-tools.
func findTools() (as, objdump string, err error) {
	if v := os.Getenv("SVEAS"); v != "" {
		return v, envOr("SVEOBJDUMP", "objdump"), nil
	}
	for _, pair := range [][2]string{
		{"aarch64-linux-gnu-as", "aarch64-linux-gnu-objdump"},
		{"as", "objdump"},
	} {
		asPath, err1 := exec.LookPath(pair[0])
		odPath, err2 := exec.LookPath(pair[1])
		if err1 != nil || err2 != nil {
			continue
		}
		if !acceptsAArch64(asPath) {
			continue
		}
		return asPath, odPath, nil
	}
	return "", "", fmt.Errorf("no aarch64 assembler found: install binutils-aarch64-linux-gnu (any host) " +
		"or binutils (on an arm64 host), or set $SVEAS to one")
}

// acceptsAArch64 reports whether this assembler can assemble an SVE2 instruction.
func acceptsAArch64(as string) bool {
	dir, err := os.MkdirTemp("", "sveprobe")
	if err != nil {
		return false
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(dir, "p.s")
	if err := os.WriteFile(src, []byte("\t.arch "+arch+"\n\t.text\n\tmatch p2.b, p1/z, z0.b, z1.b\n"), 0o644); err != nil {
		return false
	}
	cmd := exec.Command(as, "-o", filepath.Join(dir, "p.o"), src)
	cmd.Stderr = nil
	return cmd.Run() == nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
