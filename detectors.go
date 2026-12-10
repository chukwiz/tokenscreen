package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Finding is one flag raised by a detector. Every finding names the
// function responsible and the SEC Nigeria criterion it relates to.
type Finding struct {
	RuleID    string `json:"rule_id"`
	Criterion string `json:"sec_criterion"`
	Function  string `json:"function"`
	Evidence  string `json:"evidence"`
}

// Detector is implemented once per detection rule.
type Detector interface {
	Name() string
	Detect(pc *ParsedContract) []Finding
}

// ---------- R1: hidden or unlimited minting ----------

type HiddenMintDetector struct{}

var (
	reSupplyUp   = regexp.MustCompile(`\b(_?\w*[tT]otal\w*)\s*(\+=|=\s*_?\w*[tT]otal\w*\s*\+)`)
	reBalCredit  = regexp.MustCompile(`\b(_balances|balanceOf|balances|_rOwned|_tOwned)\s*\[[^\]]+\]\s*(\+=|=[^=])`)
	reBalDebit   = regexp.MustCompile(`\b(_balances|balanceOf|balances|_rOwned|_tOwned)\s*\[[^\]]+\]\s*-=`)
	reCapRequire = regexp.MustCompile(`require\s*\([^;]*[tT]otal[sS]upply[^;]*(<=|<)[^;]*(cap|Cap|CAP|MAX|max|Max)`)
)

func (HiddenMintDetector) Name() string { return "R1 HiddenMintDetector" }

// mintsDirect reports how f creates tokens, or "" if it does not.
func mintsDirect(f *Function) string {
	if reSupplyUp.MatchString(f.Body) {
		return "increases total supply"
	}
	if reBalCredit.MatchString(f.Body) && !reBalDebit.MatchString(f.Body) {
		return "credits a balance with no matching debit"
	}
	return ""
}

func (d HiddenMintDetector) Detect(pc *ParsedContract) []Finding {
	var out []Finding
	for _, f := range pc.Functions {
		if !f.IsEntry || !f.Privileged || f.IsCtor {
			continue
		}
		path := []*Function{f}
		how, via := mintsDirect(f), ""
		if how == "" {
			for _, g := range pc.callees(f) {
				if h := mintsDirect(g); h != "" {
					how, via = h, g.Name
					path = append(path, g)
					break
				}
			}
		}
		if how == "" {
			continue
		}
		capped := false
		for _, p := range path {
			if reCapRequire.MatchString(p.Body) {
				capped = true
			}
		}
		if capped {
			continue
		}
		ev := fmt.Sprintf("privileged (%s); %s", f.PrivilegeBy, how)
		if via != "" {
			ev += " via " + via + "()"
		}
		out = append(out, Finding{"R1", "Supply", f.Name, ev + "; no supply cap found"})
	}
	return out
}

// ---------- R2: adjustable fees ----------

type MutableFeeDetector struct{}

var reFeeAssign = regexp.MustCompile(`\b(\w*(?i:fee|tax)\w*)((\.\w+)|(\[[^\]]*\]))?\s*=\s*([^=;][^;]*);`)

func (MutableFeeDetector) Name() string { return "R2 MutableFeeDetector" }

func boundedParam(body, p string) bool {
	q := regexp.QuoteMeta(p)
	req := regexp.MustCompile(`require\s*\([^;]*\b` + q + `\b[^;]*(<=|<)|require\s*\([^;]*(>=|>)[^;]*\b` + q + `\b`)
	ifRevert := regexp.MustCompile(`if\s*\([^)]*\b` + q + `\b\s*(>|>=)[^)]*\)\s*(\{\s*)?revert`)
	return req.MatchString(body) || ifRevert.MatchString(body)
}

func (d MutableFeeDetector) Detect(pc *ParsedContract) []Finding {
	var out []Finding
	for _, f := range pc.Functions {
		if !f.IsEntry || !f.Privileged || f.IsCtor {
			continue
		}
		for _, m := range reFeeAssign.FindAllStringSubmatch(f.Body, -1) {
			v, rhs := m[1], m[5]
			for _, p := range f.Params {
				if !regexp.MustCompile(`\b` + regexp.QuoteMeta(p) + `\b`).MatchString(rhs) {
					continue
				}
				if boundedParam(f.Body, p) {
					continue
				}
				// the fee variable must be read somewhere else, e.g. in the transfer path
				usedElsewhere := false
				for _, g := range pc.Functions {
					if g != f && strings.Contains(g.Body, v) {
						usedElsewhere = true
					}
				}
				if !usedElsewhere {
					continue
				}
				out = append(out, Finding{"R2", "Fees", f.Name,
					fmt.Sprintf("privileged (%s); sets %s from parameter %s with no upper bound", f.PrivilegeBy, v, p)})
			}
		}
	}
	return out
}
