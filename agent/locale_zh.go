package agent

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// OutputLangEnv selects the runtime output language overlay for agent prompts,
// wrap-up instructions, and auxiliary LLM calls. Unset or "en" keeps upstream
// English behavior byte-for-byte so default tests remain untouched; "zh-CN"
// (or "zh") activates the Simplified Chinese output contract.
const OutputLangEnv = "ARTEX_OUTPUT_LANG"

var (
	outputLangMu       sync.RWMutex
	outputLangOverride string
	outputLangSet      bool
)

// SetOutputLang installs an in-process language override (e.g. "zh-CN" or "en").
// Passing an empty string clears the override and falls back to ARTEX_OUTPUT_LANG.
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

// OutputLang returns the normalized active output language ("zh-CN" or "").
// An empty string means the upstream English default is active.
func OutputLang() string {
	outputLangMu.RLock()
	overrideSet := outputLangSet
	overrideVal := outputLangOverride
	outputLangMu.RUnlock()
	if overrideSet {
		return overrideVal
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

func isChineseOutput() bool {
	return OutputLang() == "zh-CN"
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

func planningStateLabel(state string) string {
	if !isChineseOutput() {
		return state
	}
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "active":
		return "运行中"
	case "retrying":
		return "重试中"
	case "stalled":
		return "已停滞"
	case "needs_attention":
		return "需人工关注"
	default:
		return state
	}
}

// applyLanguageOverride neutralizes explicit English-only clauses in upstream
// default (or DB-seeded) prompt bodies when Simplified Chinese output is active,
// without mutating the upstream seed constants or breaking upstream seed tests.
func applyLanguageOverride(agentKey, rendered string) string {
	if !isChineseOutput() || rendered == "" {
		return rendered
	}
	out := rendered
	switch agentKey {
	case "reporter":
		out = strings.ReplaceAll(out, "- Write in English.", "- Write directly in Simplified Chinese (简体中文).")
		out = strings.ReplaceAll(out, "Write in English.", "Write directly in Simplified Chinese (简体中文).")
	case "retester":
		out = strings.ReplaceAll(out, "Reply concisely in English.", "Reply concisely in Simplified Chinese (简体中文).")
	default:
		out = strings.ReplaceAll(out, "concisely and accurately in English;", "concisely and accurately in Simplified Chinese (简体中文);")
		out = strings.ReplaceAll(out, "Reply concisely in English.", "Reply concisely in Simplified Chinese (简体中文).")
		out = strings.ReplaceAll(out, "- Write in English.", "- Write directly in Simplified Chinese (简体中文).")
	}
	return out
}

// languageSystemBlock returns the code-owned Simplified Chinese output contract
// appended to the cached static system prompt. It is empty unless zh-CN is active.
func languageSystemBlock(agentKey string) string {
	if !isChineseOutput() {
		return ""
	}
	if agentKey == "reporter" {
		return zhCommonLanguageBlock + zhReporterLanguageBlock
	}
	return zhCommonLanguageBlock
}

func languageWrapupSuffix() string {
	if !isChineseOutput() {
		return ""
	}
	return "\n\n【输出语言要求】请直接使用简体中文写回尚未持久化的结论，并用简体中文输出最后的单句总结（工具名、JSON 字段名、枚举值以及 DEBRIEF 结构头与键名保持英文原样）。"
}

func languageCompactionSuffix() string {
	if !isChineseOutput() {
		return ""
	}
	return "\n\n【输出语言要求】请直接使用简体中文撰写综合结论 body（禁止先写英文再翻译）；保留源节点编号（如 #12）、URL、命令、代码以及 observed/inferred 证据强度标注。"
}

func languageDreamerSuffix() string {
	if !isChineseOutput() {
		return ""
	}
	return "\n\nOutput language: write every proposal's \"text\" field directly in Simplified Chinese (简体中文). Keep all JSON keys, \"kind\"/\"relation\" enum values, and exact verbatim \"quote\" substrings untouched."
}

const zhCommonLanguageBlock = "\n\n**输出语言规范（最高优先级 · 代码内置）**：\n" +
	"- 全程**直接使用简体中文**进行思考说明、过程汇报与结论撰写（禁止先生成英文再翻译）。面向操作员的回复、推理与过程输出、目标拆解（`set_goals`）、约束描述（`set_constraints`）、规划意图（`add_intent` 的 `summary`）、探索事实（`record_fact` 的 `summary`/`detail`）、漏洞记录（`report_finding` 的 `name`/`summary`/`confidence_rationale`/`counterevidence`）、复测结论与证据叙述、对话回复及收尾总结，一律使用简洁准确的简体中文。\n" +
	"- **读取英文指令或英文 Skill 时**：即使系统规则、工具说明或通过 `Skill` 工具加载的技能手册为英文，仍严格遵守其中的安全方法论、命令与取证门槛，但你的分析、记录与最终输出一律使用简体中文。\n" +
	"- **必须保持英文/原样（严禁翻译，避免破坏程序解析与自动核验）**：\n" +
	"  1. 所有工具名、参数名、JSON 键名、模板占位符与枚举值（如 `critical`/`high`/`medium`/`low`、`observed`/`inferred`、`target_response`/`tool_output`/`third_party_intel`/`operator_input`/`inference`、`reproduced`/`fixed`/`inconclusive`、`baseline`/`proof`/`verification`/`supporting`、`grants` 能力动词与 `chain_id`）。\n" +
	"  2. Worker 结尾 `DEBRIEF` 块的结构头与字段键名必须严格保留英文：`DEBRIEF`、`FALSIFIED_CLAIMS:`、`OBSERVED_DELTAS:`、`ADJACENT_PIVOTS:`、键名 `claim:`/`evidence:`/`exchange_ids:`/`delta:`/`field:`/`pivot:`/`reason:` 以及空标记 `[]`/`- none`；各字段的说明内容用简体中文填写。\n" +
	"  3. 命令、URL、代码、Payload、HTTP 请求/响应原文、日志摘录、`[REDACTED]` 脱敏标记，以及 `update_finding_report` 的 `evidence_quotes`（必须逐字复制绑定流量的原始响应行，绝不可翻译）。\n" +
	"  4. 通用安全术语缩写可自然保留英文（如 SQLi、XSS、SSRF、IDOR、RCE、CSRF、XXE、JWT、WAF、PoC、CVE、CWE）。"

const zhReporterLanguageBlock = "\n\n**中文漏洞报告结构规范（覆盖上方英文标题与 Write in English 要求）**：\n" +
	"- 本漏洞报告**直接用简体中文撰写**，禁止先写英文再翻译。\n" +
	"- 请将 Markdown 二级标题直接写为中文（空的可选章节可省略，不要重复漏洞主标题）：\n" +
	"  - `## 概述`（对应 Overview：首句点明受影响组件与观察到的异常，对比预期与实际行为并标注来源）\n" +
	"  - `## 影响与危害`（对应 Impact：说明实际危害与严重等级依据；扩展影响须标注前提条件）\n" +
	"  - `## 量化影响`（对应 Measured impact：引用已记录的分母/计数与来源，无法量化则如实说明缺口）\n" +
	"  - `## 受影响范围`（对应 Affected scope：仅列有证据支撑的组件、版本与受影响对象，说明样本边界）\n" +
	"  - `## 复现步骤`（对应 Reproduction steps：严格基于已有证据、流量与执行轨迹给出可照做的分步操作，凭据/Token/Cookie 用 `[REDACTED]` 脱敏）\n" +
	"  - `## 证据`（对应 Evidence：关联稳定证据编号与产物，仅摘录关键原文片段，保留矛盾观测与未决问题）\n" +
	"  - `## PoC`（对应 PoC：代码块给出具体请求/命令/Payload 并脱敏；无独立产物时说明复现步骤即为 PoC）\n" +
	"  - `## 根因分析`（对应 Root cause analysis：区分已证实原因与推断，未知可省略）\n" +
	"  - `## 修复建议`（对应 Remediation：指明需修改组件、防护措施与修复后预期行为，区分临时缓解与根治方案，说明残余风险）\n" +
	"- 调用 `update_finding_report` 时，`evidence_quotes` 参数**必须保持抓包响应体原文逐字引用（不可翻译）**，以免触发 S1 自动核验降级。"
