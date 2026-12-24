// Package report renders a deliverable Markdown report from the exploration
// graph: confirmed findings (with severity/evidence) (docs §15 P5).
package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

// Input bundles what the report needs.
type Input struct {
	Title       string
	Goal        string
	GeneratedAt time.Time
	AssetCounts map[string]int
	Findings    []*db.Node
	Coverage    *db.CoverageLedger // nil when the task's coverage feature is off

	// Quality carries the standalone findings-row data (poe level, verification
	// state, the two attestations, both evidence versions and the reporter-written
	// body) keyed by finding node id, from the report's single quality lookup. The
	// exploration node payload has none of it; without this map every finding would
	// render as an unqualified claim.
	//
	// Three states, deliberately distinct: an empty but non-nil map means the task
	// has no standalone rows (nothing was assessed); a nil map means the lookup
	// failed, which says nothing about the findings themselves; an entry means the
	// row exists. Collapsing failure into absence would turn a database error into a
	// statement about the finding.
	Quality map[int64]db.FindingQuality
}

// reportMaxGaps caps the coverage gap list of the report; the rest is counted.
const reportMaxGaps = 200

type findingView struct {
	VulnClass string
	Name      string
	Severity  string
	Summary   string
	PoC       string
	Status    string  // triage label mirrored onto the node ("" when never triaged)
	Q         Quality // proof-strength fields grafted from the standalone row
}

func parseFinding(n *db.Node) findingView {
	var p struct {
		VulnClass string `json:"vulnclass"`
		Name      string `json:"name"`
		Severity  string `json:"severity"`
		Summary   string `json:"summary"`
		Status    string `json:"status"`
		Evidence  struct {
			PoC string `json:"poc"`
		} `json:"evidence"`
	}
	_ = json.Unmarshal(n.Payload, &p)
	return findingView{VulnClass: p.VulnClass, Name: p.Name, Severity: p.Severity, Summary: p.Summary, PoC: p.Evidence.PoC, Status: p.Status}
}

var severities = [...]string{"Critical", "High", "Medium", "Low"}

// severityRank orders a severity for the report and the exports: critical
// first, then high, medium and low. Anything else (empty, "info", a free-text
// label the model wrote) goes after low, as the findings list orders it in SQL.
func severityRank(s string) int {
	s = strings.TrimSpace(s)
	for rank, label := range severities {
		if strings.EqualFold(s, label) {
			return rank
		}
	}
	return len(severities)
}

// Count the same rows that appear in the detail section. Severity, machine
// verification and the operator's triage decision are independent.
type findingCounts struct {
	severity     [len(severities) + 1]int
	verification map[string]int
}

func (c *findingCounts) add(severity string, q Quality) {
	s := activeReportStrings()
	c.severity[severityRank(severity)]++
	if c.verification == nil {
		c.verification = make(map[string]int)
	}
	label := verificationLabel(q.Verification)
	switch {
	case q.Missing:
		label = s.NoRecord
	case q.Unavailable:
		label = s.LookupFailed
	case q.Verification != "" && !db.ValidVerificationStatus(q.Verification):
		label = s.OtherVerification
	}
	c.verification[label]++
}

func (c *findingCounts) writeSummary(b *strings.Builder) {
	s := activeReportStrings()
	b.WriteString(s.SeverityTableHeader)
	for i, label := range s.SeverityLabels {
		fmt.Fprintf(b, "| %s | %d |\n", label, c.severity[i])
	}
	if other := c.severity[len(severities)]; other > 0 {
		fmt.Fprintf(b, s.SeverityOtherRow, other)
	}
	b.WriteString("\n")
	if len(c.verification) > 0 {
		var counts []string
		for label, count := range c.verification {
			counts = append(counts, fmt.Sprintf("%s %d", label, count))
		}
		sort.Strings(counts)
		fmt.Fprintf(b, s.VerificationSummaryFmt, strings.Join(counts, " · "))
	}
}

func findingHeading(severity, name string) string {
	s := activeReportStrings()
	return fmt.Sprintf("[%s] %s", s.formatSeverityBadge(severity), headingName(name))
}

// severityLabel makes a finding's severity safe inside the heading's brackets.
// It comes from the agent, so an embedded newline ("low\n\n## Fake section")
// would otherwise end the heading and start a block of its own.
func severityLabel(severity string) string {
	return strings.Join(strings.Fields(severity), " ")
}

// headingName makes a finding's name safe to put in a Markdown heading. The name
// comes from the agent, which derives it from what the target returned, so a
// newline in it would end the heading and start a new block: a title of
// "Reflected XSS\n\n## Confirmed by operator" would add a real heading to the
// exported report above the same finding's "Verification: Unverified" line.
// Whitespace collapses to single spaces, leading heading and quote markers are
// dropped, and an overlong name is cut, since a heading is a label and not the
// place for a paragraph.
func headingName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	name = strings.TrimLeft(name, "#> ")
	if name == "" {
		return activeReportStrings().Uncategorized
	}
	if r := []rune(name); len(r) > headingNameMaxRunes {
		name = strings.TrimSpace(string(r[:headingNameMaxRunes])) + "…"
	}
	return name
}

// headingNameMaxRunes bounds a finding name in a heading.
const headingNameMaxRunes = 160

// A legacy record's entire summary can also be its derived display name.
// Only omit it when the heading already contains the full text.
func writeFindingSummary(b *strings.Builder, name, summary string, single bool) {
	// The heading shows headingName(name), which collapses whitespace, drops
	// markers and cuts an overlong name, so only that text is already in the
	// heading. Comparing against the raw name dropped a summary whose text the
	// heading had been forced to truncate.
	if summary == headingName(name) {
		return
	}
	if summary == name {
		// The heading shows this text with the markers headingName drops and any
		// part it had to cut, so the full text is kept here. Render its markers
		// literally: a name like "## Confirmed by operator" must not start a
		// heading of its own in the exported report.
		summary = escapeHeadingMarkers(summary)
	}
	s := activeReportStrings()
	if single {
		b.WriteString(s.SingleSummaryHeading)
	}
	fmt.Fprintf(b, "%s\n\n", nz(summary, s.NoSummary))
}

// escapeHeadingMarkers escapes the heading and quote markers at the start of
// each line, so text that repeats a finding's name cannot add structure to the
// report.
func escapeHeadingMarkers(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		if trimmed == "" {
			continue
		}
		if c := trimmed[0]; c == '#' || c == '>' {
			escaped := strings.ReplaceAll(trimmed, string(c), `\`+string(c))
			lines[i] = line[:len(line)-len(trimmed)] + escaped
		}
	}
	return strings.Join(lines, "\n")
}

func reportTime(t time.Time) string {
	if t.IsZero() {
		return activeReportStrings().UnknownTime
	}
	return t.Format("2006-01-02 15:04:05 -07:00")
}

// Markdown renders the report.
func Markdown(in Input) string {
	s := activeReportStrings()
	var b strings.Builder
	fmt.Fprintf(&b, s.TaskReportTitleFmt, nz(in.Title, s.UnnamedTask))
	fmt.Fprintf(&b, s.TaskGoalFmt, nz(in.Goal, s.Unspecified))
	fmt.Fprintf(&b, s.GeneratedAtFmt, reportTime(in.GeneratedAt))

	// A finding triaged as false positive, duplicate or ignored is not a
	// vulnerability of this task (the same rule as findings_total and goal
	// proof), so the deliverable neither counts nor lists it.
	fs := make([]findingView, 0, len(in.Findings))
	var counts findingCounts
	excluded := 0
	for _, n := range in.Findings {
		v := parseFinding(n)
		v.Q = qualityFromRows(n.ID, in.Quality)
		// getReport reads the standalone rows after the nodes. A triage edit
		// between those reads leaves the node snapshot's status out of date.
		if row, ok := in.Quality[n.ID]; ok && strings.TrimSpace(row.Status) != "" {
			v.Status = row.Status
		}
		if db.FindingStatusInvalidatesGoal(v.Status) {
			excluded++
			continue
		}
		fs = append(fs, v)
		counts.add(v.Severity, v.Q)
	}

	// summary
	b.WriteString(s.SummaryHeading)
	fmt.Fprintf(&b, s.ConfirmedFindingsFmt, len(fs))
	if excluded > 0 {
		fmt.Fprintf(&b, s.ExcludedFindingsFmt, excluded)
	}
	b.WriteString(s.AssetsPrefix)
	if in.AssetCounts == nil {
		b.WriteString(s.AssetsUnavailable)
	} else if len(in.AssetCounts) == 0 {
		b.WriteString(s.AssetsNone)
	}
	var types []string
	for t := range in.AssetCounts {
		types = append(types, t)
	}
	sort.Strings(types)
	for i, t := range types {
		if i > 0 {
			b.WriteString(s.AssetsSep)
		}
		fmt.Fprintf(&b, "%s %d", s.formatAssetType(t), in.AssetCounts[t])
	}
	b.WriteString("\n\n")
	if len(fs) > 0 {
		counts.writeSummary(&b)
	}

	// findings
	b.WriteString(s.FindingsHeading)
	if len(fs) == 0 {
		b.WriteString(s.NoFindings)
	} else {
		sort.SliceStable(fs, func(i, j int) bool { return severityRank(fs[i].Severity) < severityRank(fs[j].Severity) })
		for i, f := range fs {
			if i > 0 {
				b.WriteString("---\n\n")
			}
			name := nz(f.Name, nz(f.VulnClass, s.Uncategorized))
			fmt.Fprintf(&b, "### %d. %s\n\n", i+1, findingHeading(f.Severity, name))
			writeFindingSummary(&b, name, f.Summary, false)
			fmt.Fprintf(&b, s.StatusLineFmt, s.formatStatus(f.Status, s.StatusNotRecorded))
			writeAssessment(&b, f.Q, f.PoC, "####", true)
			b.WriteString(staleReportNotice(f.Q.ReportStale()))
			// Reindent after the cap so the parse is bounded by reportMaxReportBytes.
			b.WriteString(detailedReportShaped(reportBody(f.Q.Report, name, f.Severity), s.DetailedReportInlineHeading,
				reportMaxReportBytes, func(s string) string { return reindentMarkdownHeadings(s, 4) }))
		}
	}

	if c := in.Coverage; c != nil {
		b.WriteString(s.CoverageGapsHeading)
		if c.Completeness != nil {
			state, caveat := s.formatCompleteness(c.Completeness)
			fmt.Fprintf(&b, s.CompletenessFmt, state, caveat)
		}
		fmt.Fprintf(&b, s.LedgerCountsFmt, len(c.Entries), len(c.Gaps))
		for i, g := range c.Gaps {
			if i == reportMaxGaps {
				fmt.Fprintf(&b, s.MoreGapsFmt, len(c.Gaps)-reportMaxGaps)
				break
			}
			fmt.Fprintf(&b, "- %s\n", s.formatCoverageGap(g))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func nz(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
