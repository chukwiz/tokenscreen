package main

import (
	"regexp"
	"strings"
)

// Function is one Solidity function (or modifier) extracted from source.
type Function struct {
	Name        string
	Header      string // text between the name and the opening brace
	Params      []string
	Body        string
	IsEntry     bool // public or external
	Privileged  bool
	PrivilegeBy string
	IsCtor      bool
}

// ParsedContract holds everything the detectors need from one source file.
type ParsedContract struct {
	File      string
	Source    string
	Functions []*Function
	byName    map[string]*Function
	privMods  map[string]bool
}

var (
	reFunc       = regexp.MustCompile(`\b(function\s+(\w+)|constructor|modifier\s+(\w+))\s*\(`)
	reSenderEq   = regexp.MustCompile(`(require\s*\(\s*(msg\.sender|_msgSender\(\))\s*==)|(if\s*\(\s*(msg\.sender|_msgSender\(\))\s*!=)|(require\s*\(\s*\w+\s*\[\s*(msg\.sender|_msgSender\(\))\s*\]\s*[,)])|_checkOwner\s*\(|_checkRole\s*\(`)
	knownPrivMod = []string{"onlyOwner", "onlyRole", "onlyAdmin", "onlyMinter", "onlyOperator"}
	reIdent      = regexp.MustCompile(`\b[A-Za-z_]\w*\b`)
)

// stripComments removes // and /* */ comments and blanks string literals.
func stripComments(src string) string {
	var b strings.Builder
	n := len(src)
	for i := 0; i < n; i++ {
		c := src[i]
		if c == '/' && i+1 < n && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		if c == '"' || c == '\'' {
			q := c
			b.WriteByte(q)
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' {
					i++
				}
				i++
			}
			b.WriteByte(q)
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// matchClose returns the index of the bracket closing the one at open.
func matchClose(s string, open int, oc, cc byte) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case oc:
			depth++
		case cc:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func parseParams(list string) []string {
	var out []string
	for _, p := range strings.Split(list, ",") {
		f := strings.Fields(strings.TrimSpace(p))
		if len(f) >= 2 {
			out = append(out, f[len(f)-1])
		}
	}
	return out
}

// Parse extracts functions and modifiers and marks privileged entry points.
func Parse(file, raw string) *ParsedContract {
	src := stripComments(raw)
	pc := &ParsedContract{File: file, Source: src, byName: map[string]*Function{}, privMods: map[string]bool{}}
	var mods []*Function
	for _, m := range reFunc.FindAllStringSubmatchIndex(src, -1) {
		parenOpen := m[1] - 1
		parenClose := matchClose(src, parenOpen, '(', ')')
		if parenClose < 0 {
			continue
		}
		// header runs to the first '{' or ';'
		j := parenClose + 1
		for j < len(src) && src[j] != '{' && src[j] != ';' {
			if src[j] == '(' {
				if k := matchClose(src, j, '(', ')'); k > 0 {
					j = k
				}
			}
			j++
		}
		if j >= len(src) || src[j] == ';' {
			continue // declaration without body
		}
		end := matchClose(src, j, '{', '}')
		if end < 0 {
			continue
		}
		f := &Function{
			Header: src[parenClose+1 : j],
			Params: parseParams(src[parenOpen+1 : parenClose]),
			Body:   src[j+1 : end],
		}
		switch {
		case m[4] >= 0:
			f.Name = src[m[4]:m[5]]
		case m[6] >= 0:
			f.Name = src[m[6]:m[7]]
			mods = append(mods, f)
			continue
		default:
			f.Name = "constructor"
			f.IsCtor = true
		}
		f.IsEntry = strings.Contains(f.Header, "public") || strings.Contains(f.Header, "external")
		pc.Functions = append(pc.Functions, f)
		pc.byName[f.Name] = f
	}
	// a custom modifier is privileged if it compares the caller against a stored identity
	for _, md := range mods {
		if reSenderEq.MatchString(md.Body) {
			pc.privMods[md.Name] = true
		}
	}
	for _, f := range pc.Functions {
		if f.IsCtor {
			continue
		}
		for _, id := range reIdent.FindAllString(f.Header, -1) {
			if pc.privMods[id] || contains(knownPrivMod, id) {
				f.Privileged, f.PrivilegeBy = true, "modifier "+id
				break
			}
		}
		if !f.Privileged && reSenderEq.MatchString(f.Body) {
			f.Privileged, f.PrivilegeBy = true, "caller check in body"
		}
	}
	return pc
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// callees returns functions in this contract called from f's body.
func (pc *ParsedContract) callees(f *Function) []*Function {
	var out []*Function
	for name, g := range pc.byName {
		if g == f {
			continue
		}
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\s*\(`).MatchString(f.Body) {
			out = append(out, g)
		}
	}
	return out
}
