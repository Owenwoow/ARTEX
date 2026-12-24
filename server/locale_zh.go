package server

import (
	"fmt"

	"github.com/Autumn-27/artex/agent"
)

func isChineseOutput() bool {
	return agent.OutputLang() == "zh-CN"
}

func loc(en, zh string) string {
	if isChineseOutput() {
		return zh
	}
	return en
}

func locf(enFmt, zhFmt string, args ...any) string {
	if isChineseOutput() {
		return fmt.Sprintf(zhFmt, args...)
	}
	return fmt.Sprintf(enFmt, args...)
}

const reporterToolCallMessageZh = "刚刚通过 report_finding 登记了一条漏洞。请先从返回 JSON 中读取 finding_id（独立漏洞记录 ID）和 finding_node_id（探索图节点 ID），" +
	"然后先调用 get_finding_traffic(finding_id) 获取当前流量证据列表及其 evidence_version（空列表属于正常情况，照常撰写报告）；" +
	"如果运行指令启用了自动绑定，请先核验并关联该漏洞的流量后再读取。查询节点详情请使用 finding_node_id。" +
	"最后请直接用简体中文撰写详细的 Markdown 漏洞报告，并调用 update_finding_report(finding_id=finding_node_id, report, evidence_version=实际读取到的版本号) 保存；" +
	"必须传入 evidence_version，否则报告会被永久标记为需要更新。切勿混淆这两个 ID。"

// effectiveToolCallMessage returns a Simplified Chinese trigger instruction for
// the built-in reporter trigger when zh-CN output is active, without mutating
// the upstream English trigger seed stored in PostgreSQL.
func effectiveToolCallMessage(agentKey, msg string) string {
	if isChineseOutput() && agentKey == "reporter" && msg == reporterToolCallMessage {
		return reporterToolCallMessageZh
	}
	return msg
}
