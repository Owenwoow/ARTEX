package report

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/db"
)

// OutputLangEnv selects the report rendering language. Unset or "en" keeps
// upstream English templates verbatim; "zh-CN" (or "zh") renders Simplified
// Chinese headings, tables, status labels, and CSV headers.
const OutputLangEnv = "ARTEX_OUTPUT_LANG"

var (
	outputLangMu       sync.RWMutex
	outputLangOverride string
	outputLangSet      bool
)

// SetOutputLang installs an in-process language override ("zh-CN" or "en").
// Passing "" clears the override and falls back to ARTEX_OUTPUT_LANG.
func SetOutputLang(lang string) {
	outputLangMu.Lock()
	trimmed := strings.TrimSpace(lang)
	if trimmed == "" {
		outputLangOverride = ""
		outputLangSet = false
	} else {
		outputLangOverride = normalizeOutputLang(trimmed)
		outputLangSet = true
	}
	outputLangMu.Unlock()
}

// OutputLang returns "zh-CN" when Simplified Chinese output is enabled, or "".
func OutputLang() string {
	outputLangMu.RLock()
	set := outputLangSet
	val := outputLangOverride
	outputLangMu.RUnlock()
	if set {
		return val
	}
	return normalizeOutputLang(os.Getenv(OutputLangEnv))
}

func normalizeOutputLang(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "zh", "zh-cn", "zh_cn", "zh-hans", "zh_hans", "zh-hans-cn", "zh-sg", "chinese", "cn":
		return "zh-CN"
	default:
		return ""
	}
}

type reportStrings struct {
	zh bool

	// report.go
	NoRecord                    string
	LookupFailed                string
	OtherVerification           string
	SeverityTableHeader         string
	SeverityLabels              [len(severities)]string
	SeverityOtherRow            string
	VerificationSummaryFmt      string
	Uncategorized               string
	SingleSummaryHeading        string
	NoSummary                   string
	UnknownTime                 string
	TaskReportTitleFmt          string
	UnnamedTask                 string
	TaskGoalFmt                 string
	Unspecified                 string
	GeneratedAtFmt              string
	SummaryHeading              string
	ConfirmedFindingsFmt        string
	ExcludedFindingsFmt         string
	AssetsPrefix                string
	AssetsUnavailable           string
	AssetsNone                  string
	AssetsSep                   string
	FindingsHeading             string
	NoFindings                  string
	StatusLineFmt               string
	StatusNotRecorded           string
	DetailedReportInlineHeading string
	CoverageGapsHeading         string
	CompletenessFmt             string
	LedgerCountsFmt             string
	MoreGapsFmt                 string

	// findings.go
	SummaryReportTitle          string
	TotalFindingsFmt            string
	NoMatchingFindings          string
	FindingsExportHeading       string
	DetailedReportSingleHeading string
	ClassLineFmt                string
	ExportStatusLineFmt         string
	ReportStageLineFmt          string
	TaskLineFmt                 string
	FoundAtLineFmt              string
	SingleGeneratedAtLineFmt    string
	CSVHeaders                  []string
	TrafficSingleHeading        string
	TrafficInlineHeading        string
	TrafficVersionFmt           string
	TrafficItemFmt              string
	TrafficAttachmentsFmt       string

	// quality.go
	AssessmentHeadingFmt   string
	EvidenceHeadingFmt     string
	QualityUnavailable     string
	QualityMissing         string
	FindingRecordFmt       string
	VerificationLineFmt    string
	PoELevelFmt            string
	ProofTrafficCountFmt   string
	ProofNoTraffic         string
	VerificationNoteFmt    string
	ConfidenceRationaleFmt string
	CounterevidenceFmt     string
	StaleReportNotice      string
	TruncatedNoticeFmt     string
	VerifUnverified        string
	VerifVerified          string
	VerifBlocked           string
	VerifNotAssessed       string
	VerifFalsePositive     string
}

var enReportStrings = reportStrings{
	zh: false,

	NoRecord:                    "No record",
	LookupFailed:                "Lookup failed",
	OtherVerification:           "Other",
	SeverityTableHeader:         "| Severity | Count |\n| --- | ---: |\n",
	SeverityLabels:              [len(severities)]string{"Critical", "High", "Medium", "Low"},
	SeverityOtherRow:            "| Other / unrated | %d |\n",
	VerificationSummaryFmt:      "**Verification**: %s\n\n",
	Uncategorized:               "Uncategorized",
	SingleSummaryHeading:        "## Summary\n\n",
	NoSummary:                   "_No summary provided._",
	UnknownTime:                 "Unknown",
	TaskReportTitleFmt:          "# Penetration Test Report — %s\n\n",
	UnnamedTask:                 "Unnamed task",
	TaskGoalFmt:                 "- **Task goal**: %s\n",
	Unspecified:                 "(unspecified)",
	GeneratedAtFmt:              "- **Generated at**: %s\n\n",
	SummaryHeading:              "## Summary\n\n",
	ConfirmedFindingsFmt:        "- Confirmed findings: **%d**\n",
	ExcludedFindingsFmt:         "- Left out after triage (false positive, duplicate or ignored): %d\n",
	AssetsPrefix:                "- Assets: ",
	AssetsUnavailable:           "counts unavailable",
	AssetsNone:                  "none recorded",
	AssetsSep:                   ", ",
	FindingsHeading:             "## Findings\n\n",
	NoFindings:                  "_No vulnerabilities confirmed this time._\n\n",
	StatusLineFmt:               "- **Status**: %s\n\n",
	StatusNotRecorded:           "Not recorded",
	DetailedReportInlineHeading: "**Detailed report:**",
	CoverageGapsHeading:         "## Coverage gaps\n\n",
	CompletenessFmt:             "- **Completeness**: %s. %s\n",
	LedgerCountsFmt:             "- Ledger entries: %d, open gaps: %d\n",
	MoreGapsFmt:                 "- and %d more (see the coverage API)\n",

	SummaryReportTitle:          "# Vulnerability Findings Summary Report\n\n",
	TotalFindingsFmt:            "- **Total findings**: %d\n\n",
	NoMatchingFindings:          "_No matching vulnerabilities._\n",
	FindingsExportHeading:       "## Findings\n\n",
	DetailedReportSingleHeading: "## Detailed Report",
	ClassLineFmt:                "- **Class**: %s\n",
	ExportStatusLineFmt:         "- **Status**: %s\n",
	ReportStageLineFmt:          "- **Report stage**: %s\n",
	TaskLineFmt:                 "- **Task**: %s\n",
	FoundAtLineFmt:              "- **Found at**: %s\n",
	SingleGeneratedAtLineFmt:    "- **Generated at**: %s\n",
	CSVHeaders:                  []string{"ID", "Name", "Class", "Severity", "Status", "Report Stage", "Task", "Found At", "Summary", "Traffic Evidence Count", "Traffic Evidence IDs"},
	TrafficSingleHeading:        "## Related Traffic Evidence\n\n",
	TrafficInlineHeading:        "#### Related Traffic Evidence\n\n",
	TrafficVersionFmt:           "Evidence version: %d · bindings: %d\n\n",
	TrafficItemFmt:              "%d. **Evidence #%d · %s** — `%s %s`, status %d\n",
	TrafficAttachmentsFmt:       "   [Request message](evidence/%d/%d/request.http) · [Response message](evidence/%d/%d/response.http)\n",

	AssessmentHeadingFmt:   "%s Verification and confidence\n\n",
	EvidenceHeadingFmt:     "%s Evidence\n\n%s\n",
	QualityUnavailable:     "- **Verification**: unknown (quality lookup failed — proof strength unavailable)\n\n",
	QualityMissing:         "- **Verification**: not assessed (no finding record — quality fields unavailable)\n\n",
	FindingRecordFmt:       "- **Finding record**: #%d\n",
	VerificationLineFmt:    "- **Verification**: %s\n",
	PoELevelFmt:            "- **PoE level**: %d\n",
	ProofTrafficCountFmt:   "- **Proof**: %d bound traffic exchange(s)\n",
	ProofNoTraffic:         "- **Proof**: no bound traffic evidence\n",
	VerificationNoteFmt:    "- **Verification note**: %s\n",
	ConfidenceRationaleFmt: "**Confidence rationale**:\n\n%s\n\n",
	CounterevidenceFmt:     "**Counterevidence**:\n\n%s\n\n",
	StaleReportNotice:      "> **Outdated report** — The evidence has changed; the detailed report needs updating.\n\n",
	TruncatedNoticeFmt:     "\n\n_Detailed report truncated at %d KiB; read the full text from the finding record._\n\n",
	VerifUnverified:        "Unverified",
	VerifVerified:          "Verified",
	VerifBlocked:           "Blocked",
	VerifNotAssessed:       "Not assessed",
	VerifFalsePositive:     "False positive",
}

var zhCNReportStrings = reportStrings{
	zh: true,

	NoRecord:                    "无独立记录",
	LookupFailed:                "查询失败",
	OtherVerification:           "其他",
	SeverityTableHeader:         "| 严重等级 | 数量 |\n| --- | ---: |\n",
	SeverityLabels:              [len(severities)]string{"严重", "高危", "中危", "低危"},
	SeverityOtherRow:            "| 其他 / 未评级 | %d |\n",
	VerificationSummaryFmt:      "**验证状态**：%s\n\n",
	Uncategorized:               "未分类",
	SingleSummaryHeading:        "## 概述\n\n",
	NoSummary:                   "_未提供摘要。_",
	UnknownTime:                 "未知",
	TaskReportTitleFmt:          "# 渗透测试报告 — %s\n\n",
	UnnamedTask:                 "未命名任务",
	TaskGoalFmt:                 "- **任务目标**：%s\n",
	Unspecified:                 "（未指定）",
	GeneratedAtFmt:              "- **生成时间**：%s\n\n",
	SummaryHeading:              "## 摘要\n\n",
	ConfirmedFindingsFmt:        "- 确认发现：**%d** 个\n",
	ExcludedFindingsFmt:         "- 分诊排除（误报、重复或忽略）：%d 个\n",
	AssetsPrefix:                "- 资产：",
	AssetsUnavailable:           "统计不可用",
	AssetsNone:                  "暂无记录",
	AssetsSep:                   "、",
	FindingsHeading:             "## 漏洞发现\n\n",
	NoFindings:                  "_本次未确认漏洞。_\n\n",
	StatusLineFmt:               "- **状态**：%s\n\n",
	StatusNotRecorded:           "未记录",
	DetailedReportInlineHeading: "**详细报告：**",
	CoverageGapsHeading:         "## 覆盖率缺口\n\n",
	CompletenessFmt:             "- **覆盖完整性**：%s。%s\n",
	LedgerCountsFmt:             "- 覆盖台账条目：%d，未覆盖缺口：%d\n",
	MoreGapsFmt:                 "- 以及其余 %d 项（详见覆盖率 API）\n",

	SummaryReportTitle:          "# 漏洞发现汇总报告\n\n",
	TotalFindingsFmt:            "- **漏洞总数**：%d 个\n\n",
	NoMatchingFindings:          "_无匹配的漏洞。_\n",
	FindingsExportHeading:       "## 漏洞明细\n\n",
	DetailedReportSingleHeading: "## 详细报告",
	ClassLineFmt:                "- **类别**：%s\n",
	ExportStatusLineFmt:         "- **状态**：%s\n",
	ReportStageLineFmt:          "- **报告阶段**：%s\n",
	TaskLineFmt:                 "- **所属任务**：%s\n",
	FoundAtLineFmt:              "- **发现时间**：%s\n",
	SingleGeneratedAtLineFmt:    "- **生成时间**：%s\n",
	CSVHeaders:                  []string{"ID", "名称", "类别", "严重等级", "状态", "报告阶段", "所属任务", "发现时间", "概述", "流量证据数量", "流量证据ID"},
	TrafficSingleHeading:        "## 关联流量证据\n\n",
	TrafficInlineHeading:        "#### 关联流量证据\n\n",
	TrafficVersionFmt:           "证据版本：%d · 绑定数量：%d\n\n",
	TrafficItemFmt:              "%d. **证据 #%d · %s** — `%s %s`，状态码 %d\n",
	TrafficAttachmentsFmt:       "   [请求报文](evidence/%d/%d/request.http) · [响应报文](evidence/%d/%d/response.http)\n",

	AssessmentHeadingFmt:   "%s 验证与置信度\n\n",
	EvidenceHeadingFmt:     "%s 证据\n\n%s\n",
	QualityUnavailable:     "- **验证状态**：未知（质量查询失败，无法获取证明强度）\n\n",
	QualityMissing:         "- **验证状态**：未评估（无独立漏洞记录，质量字段不可用）\n\n",
	FindingRecordFmt:       "- **漏洞记录**：#%d\n",
	VerificationLineFmt:    "- **验证状态**：%s\n",
	PoELevelFmt:            "- **PoE 等级**：%d\n",
	ProofTrafficCountFmt:   "- **流量证明**：已绑定 %d 条流量记录\n",
	ProofNoTraffic:         "- **流量证明**：无绑定流量证据\n",
	VerificationNoteFmt:    "- **验证说明**：%s\n",
	ConfidenceRationaleFmt: "**置信度依据**：\n\n%s\n\n",
	CounterevidenceFmt:     "**反证记录**：\n\n%s\n\n",
	StaleReportNotice:      "> **报告已过期** — 关联证据已发生变更，详细报告需要更新。\n\n",
	TruncatedNoticeFmt:     "\n\n_详细报告已在 %d KiB 处截断；完整内容请从漏洞记录中查看。_\n\n",
	VerifUnverified:        "未验证",
	VerifVerified:          "已验证",
	VerifBlocked:           "受阻",
	VerifNotAssessed:       "未评估",
	VerifFalsePositive:     "误报",
}

func activeReportStrings() reportStrings {
	if OutputLang() == "zh-CN" {
		return zhCNReportStrings
	}
	return enReportStrings
}

func (s reportStrings) formatSeverityBadge(severity string) string {
	clean := severityLabel(severity)
	if !s.zh {
		return strings.ToUpper(nz(clean, "unrated"))
	}
	switch strings.ToLower(clean) {
	case "":
		return "未评级"
	case "critical":
		return "严重"
	case "high":
		return "高危"
	case "medium":
		return "中危"
	case "low":
		return "低危"
	case "info", "informational":
		return "信息"
	default:
		return strings.ToUpper(clean)
	}
}

func (s reportStrings) formatSeverityCell(severity string) string {
	if !s.zh {
		return nz(severity, "info")
	}
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "", "info", "informational":
		return "信息"
	case "critical":
		return "严重"
	case "high":
		return "高危"
	case "medium":
		return "中危"
	case "low":
		return "低危"
	default:
		return strings.TrimSpace(severity)
	}
}

func (s reportStrings) formatStatus(status, fallback string) string {
	val := strings.TrimSpace(status)
	if val == "" {
		return fallback
	}
	if !s.zh {
		return val
	}
	switch strings.ToLower(val) {
	case "pending":
		return "待处理"
	case "in_progress":
		return "处理中"
	case "confirmed":
		return "已确认"
	case "resolved":
		return "已解决"
	case "fixed":
		return "已修复"
	case "false_positive":
		return "误报"
	case "ignored":
		return "已忽略"
	case "duplicate":
		return "重复"
	case "risk_accepted":
		return "风险已接受"
	default:
		return val
	}
}

func (s reportStrings) formatReportState(state string) string {
	val := strings.TrimSpace(state)
	if !s.zh {
		return nz(val, "none")
	}
	switch strings.ToLower(val) {
	case "", "none":
		return "未提交"
	case "submitted":
		return "已提交"
	case "accepted":
		return "已接受"
	case "rejected":
		return "已驳回"
	case "duplicate":
		return "重复"
	case "risk_accepted":
		return "风险已接受"
	default:
		return val
	}
}

func (s reportStrings) formatTrafficRole(role string) string {
	val := strings.TrimSpace(role)
	if !s.zh {
		return val
	}
	switch strings.ToLower(val) {
	case "baseline":
		return "基线"
	case "proof":
		return "证明"
	case "verification":
		return "验证"
	case "supporting":
		return "佐证"
	default:
		return val
	}
}

func (s reportStrings) formatAssetType(kind string) string {
	val := strings.TrimSpace(kind)
	if !s.zh {
		return val
	}
	switch strings.ToLower(val) {
	case "root_domain":
		return "根域名"
	case "subdomain":
		return "子域名"
	case "ip":
		return "IP"
	case "service":
		return "服务"
	case "app":
		return "应用"
	case "site":
		return "站点"
	case "host":
		return "主机"
	case "endpoint":
		return "接口端点"
	case "url":
		return "URL"
	default:
		return val
	}
}

func (s reportStrings) formatCompleteness(c *db.CoverageCompleteness) (state, caveat string) {
	if c == nil {
		return "", ""
	}
	if !s.zh {
		return c.State, c.Caveat
	}
	switch strings.ToLower(strings.TrimSpace(c.State)) {
	case "complete":
		return "完整", "任务正常结束。列出为未检查的风险类别并未实际测试，不代表目标安全。"
	case "in_progress":
		return "进行中", "扫描未完成（进行中）：未发现漏洞不代表目标安全，未检查类别与待补缺口尚未覆盖。"
	case "paused":
		return "已暂停", "扫描未完成（已暂停）：未发现漏洞不代表目标安全，未检查类别与待补缺口尚未覆盖。"
	case "timeout":
		return "已超时", "扫描未完成（已超时）：未发现漏洞不代表目标安全，未检查类别与待补缺口尚未覆盖。"
	case "budget":
		return "预算耗尽", "扫描未完成（预算耗尽）：未发现漏洞不代表目标安全，未检查类别与待补缺口尚未覆盖。"
	case "aborted":
		return "已中止", "扫描未完成（已中止）：未发现漏洞不代表目标安全，未检查类别与待补缺口尚未覆盖。"
	default:
		return c.State, c.Caveat
	}
}

func (s reportStrings) formatCoverageGap(g db.CoverageGap) string {
	if !s.zh {
		return g.String()
	}
	var base string
	switch g.Kind {
	case db.GapUnrecordedRiskClass:
		base = fmt.Sprintf("未检查必测风险类别：%s", g.RiskArea)
	case db.GapNeedsFollowUp:
		base = fmt.Sprintf("待跟进：%s（%s）", g.Surface, g.RiskArea)
	case db.GapMissingEvidence:
		base = fmt.Sprintf("缺少证据：%s（%s）", g.Surface, g.RiskArea)
	case db.GapMissingReason:
		base = fmt.Sprintf("缺少排除理由：%s（%s）", g.Surface, g.RiskArea)
	default:
		base = g.String()
	}
	if g.Vector != "" && g.Kind != db.GapUnrecordedRiskClass && !strings.Contains(base, "[vector=") {
		base += " [vector=" + g.Vector + "]"
	}
	return base
}

func enFindingHeading(severity, name string) string {
	return "[" + strings.ToUpper(nz(severityLabel(severity), "unrated")) + "] " + headingName(name)
}
