package report

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
)

func TestChineseMarkdownAndExports(t *testing.T) {
	t.Cleanup(func() { SetOutputLang("") })
	SetOutputLang("zh-CN")

	now := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)
	payload, err := json.Marshal(map[string]any{
		"vulnclass": "sqli",
		"name":      "搜索接口 SQL 注入",
		"severity":  "high",
		"summary":   "参数 q 存在报错注入。",
		"status":    "confirmed",
		"evidence":  map[string]string{"poc": "GET /search?q=1'"},
	})
	if err != nil {
		t.Fatal(err)
	}

	quality := map[int64]db.FindingQuality{
		10: {
			FindingMeta:           db.FindingMeta{ID: 101, Status: "confirmed", TrafficCount: 1},
			PoeLevel:              3,
			VerificationStatus:    db.VerificationVerified,
			VerificationNote:      "响应原文核验通过",
			EvidenceVersion:       2,
			ReportEvidenceVersion: 1,
			Report:                "# [HIGH] 搜索接口 SQL 注入\n\n## 概述\n\n搜索参数未参数化。",
		},
	}

	taskMD := Markdown(Input{
		Title:       "目标站点安全测试",
		Goal:        "验证核心业务接口风险",
		GeneratedAt: now,
		AssetCounts: map[string]int{"root_domain": 1, "site": 2, "endpoint": 5},
		Findings:    []*db.Node{{ID: 10, Payload: payload}},
		Coverage: &db.CoverageLedger{
			Entries:      []db.CoverageEntry{{Surface: "/api/search", RiskArea: "sqli", Outcome: db.OutcomeNeedsFollowUp}},
			Gaps:         []db.CoverageGap{{Kind: db.GapUnrecordedRiskClass, RiskArea: "ssrf"}, {Kind: db.GapNeedsFollowUp, Surface: "/api/search", RiskArea: "sqli", Vector: "http:get"}},
			Completeness: &db.CoverageCompleteness{Complete: false, State: "timeout", Caveat: "Incomplete scan"},
		},
		Quality: quality,
	})
	for _, want := range []string{
		"# 渗透测试报告 — 目标站点安全测试",
		"- **任务目标**：验证核心业务接口风险",
		"## 摘要",
		"- 确认发现：**1** 个",
		"根域名 1",
		"站点 2",
		"接口端点 5",
		"| 严重等级 | 数量 |",
		"| 高危 | 1 |",
		"## 漏洞发现",
		"### 1. [高危] 搜索接口 SQL 注入",
		"- **状态**：已确认",
		"#### 验证与置信度",
		"- **验证状态**：已验证",
		"- **PoE 等级**：3",
		"- **流量证明**：已绑定 1 条流量记录",
		"> **报告已过期**",
		"**详细报告：**",
		"#### 概述",
		"## 覆盖率缺口",
		"- **覆盖完整性**：已超时。",
		"- 未检查必测风险类别：ssrf",
		"- 待跟进：/api/search（sqli） [vector=http:get]",
	} {
		if !strings.Contains(taskMD, want) {
			t.Errorf("zh-CN task Markdown missing %q:\n%s", want, taskMD)
		}
	}
	if strings.Contains(taskMD, "# Penetration Test Report") || strings.Contains(taskMD, "## Summary") {
		t.Errorf("zh-CN task Markdown leaked English scaffold:\n%s", taskMD)
	}

	snap := db.TrafficEvidenceSnapshot{
		Method: "GET",
		URL:    "https://example.test/search?q=1'",
		Status: 500,
	}
	bindings := []db.FindingTrafficBinding{
		{
			ID:       9,
			Role:     "proof",
			Note:     "报错回显证据",
			Snapshot: snap,
		},
	}
	dbf := &db.DBFinding{
		ID:                    101,
		Name:                  "搜索接口 SQL 注入",
		VulnClass:             "sqli",
		Severity:              "high",
		Status:                "confirmed",
		ReportState:           "submitted",
		Summary:               "参数 q 存在报错注入。",
		Evidence:              "GET /search?q=1'",
		TaskDescription:       "目标站点安全测试",
		CreatedAt:             now,
		PoELevel:              3,
		VerificationStatus:    db.VerificationVerified,
		EvidenceVersion:       1,
		ReportEvidenceVersion: 1,
		Report:                "## 概述\n\n搜索参数未参数化。",
		TrafficBindings:       bindings,
	}

	summaryMD := FindingsMarkdown([]*db.DBFinding{dbf}, now)
	for _, want := range []string{
		"# 漏洞发现汇总报告",
		"- **漏洞总数**：1 个",
		"## 漏洞明细",
		"- **报告阶段**：已提交",
		"#### 关联流量证据",
		"证据 #9 · 证明",
	} {
		if !strings.Contains(summaryMD, want) {
			t.Errorf("zh-CN FindingsMarkdown missing %q:\n%s", want, summaryMD)
		}
	}

	singleMD := SingleFindingMarkdown(dbf, now)
	for _, want := range []string{
		"# [高危] 搜索接口 SQL 注入",
		"## 概述",
		"## 验证与置信度",
		"## 关联流量证据",
		"[请求报文](evidence/101/9/request.http)",
		"## 详细报告",
	} {
		if !strings.Contains(singleMD, want) {
			t.Errorf("zh-CN SingleFindingMarkdown missing %q:\n%s", want, singleMD)
		}
	}

	csvBytes := FindingsCSV([]*db.DBFinding{dbf})
	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvBytes, []byte("\xEF\xBB\xBF")))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][1] != "名称" || rows[0][3] != "严重等级" || rows[1][3] != "高危" || rows[1][4] != "已确认" || rows[1][5] != "已提交" {
		t.Fatalf("unexpected zh-CN CSV rows: %#v", rows)
	}
}
