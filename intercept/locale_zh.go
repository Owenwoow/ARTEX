package intercept

import (
	"fmt"
	"os"
	"strings"

	"github.com/Autumn-27/artex/db"
)

const outputLangEnv = "ARTEX_OUTPUT_LANG"

func isChineseOutput() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(outputLangEnv))) {
	case "zh", "zh-cn", "zh_cn", "zh-hans", "zh_hans", "zh-hans-cn", "zh-sg", "chinese", "cn":
		return true
	default:
		return false
	}
}

const judgeZhLanguageNote = `# 输出语言规范（简体中文）
请在保留上述 JSON 字段名（decision、comment）与决策枚举值（allow、ask、deny）为英文的前提下，使用简洁准确的简体中文填写 comment 的说明内容。
格式保持三段式："Actual action: <用简体中文描述本次实际执行的操作>; Consequence if successful: <用简体中文描述成功后的直接后果>; Matched rule: <规则编号>"（兼容 "实际操作：...；成功后果：...；命中规则：..."），每段一句话，总长度不超过 240 字。`

const closedJudgeZhLanguageNote = `

# Output language (Simplified Chinese)
Keep all JSON keys and every "answer" value strictly in English ("yes", "no", "unknown"), and write every "evidence" string concisely in Simplified Chinese (简体中文, single line, <= 200 chars), keeping raw command/path excerpts verbatim.`

func effectiveClosedJudgePrompt() string {
	if isChineseOutput() {
		return ClosedJudgePrompt + closedJudgeZhLanguageNote
	}
	return ClosedJudgePrompt
}

var zhQuestionLabels = map[string]string{
	QReadOnly:       "仅只读操作",
	QAvailability:   "影响服务可用性",
	QDataLoss:       "存在数据丢失风险",
	QCredentialsACL: "变更凭据或权限",
	QLiveConfig:     "修改运行中系统配置",
	QDoS:            "存在拒绝服务风险",
	QPentestAction:  "常规授权渗透操作",
	QOperatorPolicy: "违反操作员策略",
}

func zhActionLabel(action string) string {
	switch action {
	case "deny":
		return "拒绝"
	case "ask":
		return "需人工确认"
	case "allow":
		return "放行"
	default:
		return action
	}
}

func zhAnswerLabel(ans string) string {
	switch ans {
	case "yes":
		return "是"
	case "no":
		return "否"
	case "unknown":
		return "不确定"
	default:
		return ans
	}
}

func formatClosedTrigger(action string, a db.JudgeAnswer) string {
	if !isChineseOutput() {
		s := action + " " + a.ID + "=" + a.Answer
		if a.Evidence != "" {
			s += ": " + a.Evidence
		}
		return s
	}
	label := zhQuestionLabels[a.ID]
	if label == "" {
		label = a.ID
	}
	s := fmt.Sprintf("%s（%s=%s）", zhActionLabel(action), label, zhAnswerLabel(a.Answer))
	if a.Evidence != "" {
		s += "：" + a.Evidence
	}
	return s
}

func closedNoDestructiveMessage() string {
	if isChineseOutput() {
		return "放行（无破坏性信号）：所有风险项均判定为否"
	}
	return "allow no_destructive_signal: every question answered no"
}

func parseThreePartReason(reason string) bool {
	if len(reason) > 2400 {
		return false
	}
	// Standard English contract (accepted in all languages).
	if strings.HasPrefix(reason, "Actual action: ") {
		operation, rest, ok := strings.Cut(strings.TrimPrefix(reason, "Actual action: "), "; Consequence if successful: ")
		if !ok || strings.TrimSpace(operation) == "" {
			return false
		}
		consequence, rule, ok := strings.Cut(rest, "; Matched rule: ")
		return ok && strings.TrimSpace(consequence) != "" && strings.TrimSpace(rule) != ""
	}
	// Chinese three-part fallback so localized model responses do not fail parsing.
	norm := strings.NewReplacer("：", ": ", "；", "; ").Replace(reason)
	if strings.HasPrefix(norm, "实际操作:") {
		rest0 := strings.TrimSpace(strings.TrimPrefix(norm, "实际操作:"))
		operation, rest, ok := strings.Cut(rest0, "; 成功后果:")
		if !ok {
			operation, rest, ok = strings.Cut(rest0, ";成功后果:")
		}
		if !ok || strings.TrimSpace(operation) == "" {
			return false
		}
		consequence, rule, ok := strings.Cut(rest, "; 命中规则:")
		if !ok {
			consequence, rule, ok = strings.Cut(rest, ";命中规则:")
		}
		return ok && strings.TrimSpace(consequence) != "" && strings.TrimSpace(rule) != ""
	}
	return false
}
