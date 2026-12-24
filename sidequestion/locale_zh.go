package sidequestion

import (
	"os"
	"strings"
	"sync"
)

// OutputLangEnv matches agent.OutputLangEnv so one environment variable
// controls agent, report, and side-question output language together.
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

func effectiveInstruction() string {
	if OutputLang() == "zh-CN" {
		return instruction + " 请直接使用简体中文简洁回答当前问题（保留工具名、代码、命令与原文引用不变）。"
	}
	return instruction
}

func effectiveSummaryInstruction() string {
	if OutputLang() == "zh-CN" {
		return summaryInstruction + " 请直接使用简体中文撰写摘要（禁止先写英文再翻译；保留目标、约束、关键证据原文、时间与编号）。"
	}
	return summaryInstruction
}
