package agent

import (
	"slices"
	"strings"
	"testing"
)

func TestOutputLangDefaultAndNormalization(t *testing.T) {
	t.Cleanup(func() { SetOutputLang("") })
	SetOutputLang("")
	t.Setenv(OutputLangEnv, "")

	if got := OutputLang(); got != "" {
		t.Fatalf("default OutputLang() = %q, want empty", got)
	}
	if got := languageSystemBlock("worker"); got != "" {
		t.Fatalf("default languageSystemBlock = %q, want empty", got)
	}
	if got := languageWrapupSuffix(); got != "" {
		t.Fatalf("default languageWrapupSuffix = %q, want empty", got)
	}

	for _, raw := range []string{"zh", "zh-CN", "zh_cn", "zh-Hans", "chinese", "CN"} {
		t.Setenv(OutputLangEnv, raw)
		if got := OutputLang(); got != "zh-CN" {
			t.Errorf("OutputLang(%q) = %q, want zh-CN", raw, got)
		}
	}
	for _, raw := range []string{"", "en", "en-US", "off", "false", "0"} {
		t.Setenv(OutputLangEnv, raw)
		if got := OutputLang(); got != "" {
			t.Errorf("OutputLang(%q) = %q, want empty", raw, got)
		}
	}
}

func TestChineseOverlayNeutralizesEnglishLocksAndPreservesContracts(t *testing.T) {
	t.Cleanup(func() {
		SetOutputLang("")
		SetPromptOverride(nil)
	})
	SetOutputLang("zh-CN")
	SetPromptOverride(nil)

	// Reporter: English lock stripped + Chinese headings injected.
	SetPromptOverride(func(key string) (string, bool) {
		switch key {
		case "reporter":
			return ReporterDefaultPrompt, true
		case "retester":
			return RetesterDefaultPrompt, true
		default:
			return "", false
		}
	})
	repSys := chatSystem("reporter", "/data", "/work")
	if strings.Contains(repSys, "- Write in English.") {
		t.Fatalf("reporter system prompt still contains English lock")
	}
	for _, want := range []string{"## 概述", "## 量化影响", "## 复现步骤", "## 修复建议", "evidence_quotes", "[REDACTED]"} {
		if !strings.Contains(repSys, want) {
			t.Errorf("reporter system prompt missing %q", want)
		}
	}

	// Retester: English lock stripped.
	retSys := chatSystem("retester", "/data", "/work")
	if strings.Contains(retSys, "Reply concisely in English.") {
		t.Fatalf("retester system prompt still contains English lock")
	}
	if !strings.Contains(retSys, "输出语言规范") {
		t.Fatalf("retester system prompt missing Chinese contract")
	}

	// Default custom assistant fallback: English lock stripped.
	customSys := chatSystem("custom-assistant", "/data", "/work")
	if strings.Contains(customSys, "concisely and accurately in English;") {
		t.Fatalf("custom assistant system prompt still contains English lock")
	}
	if !strings.Contains(customSys, "输出语言规范") {
		t.Fatalf("custom assistant system prompt missing Chinese contract")
	}

	// Planner & MainAgent & Auto carry Chinese contract.
	for name, sys := range map[string]string{
		"planner":   plannerSystem("test goal", "/data", "/work"),
		"mainagent": mainAgentSystem("test goal", "/data", "/work"),
		"auto":      chatSystem("auto", "/data", "/work"),
	} {
		if !strings.Contains(sys, "输出语言规范") {
			t.Errorf("%s system prompt missing Chinese contract", name)
		}
	}

	// Wrap-up preserves empty task-timeout semantics for non-worker/planner agents.
	if got := resolveTaskTimeoutWrapup("mainagent"); got != "" {
		t.Fatalf("mainagent task-timeout wrapup = %q, want empty", got)
	}
	if got := resolveTaskTimeoutWrapup("worker"); !strings.Contains(got, "简体中文") {
		t.Fatalf("worker task-timeout wrapup missing Chinese requirement: %q", got)
	}
	if got := resolveWrapup("worker"); !strings.Contains(got, "简体中文") {
		t.Fatalf("worker wrapup missing Chinese requirement: %q", got)
	}
}

func TestWorkerCachePrefixPreservedWithChineseOverlay(t *testing.T) {
	t.Cleanup(func() { SetOutputLang("") })
	SetOutputLang("zh-CN")

	def := DeferredInfo{GlobalNames: []string{"mcp__demo__ping"}}
	s1, d1 := workerSystemParts("127.0.0.1:8788", "/ca.pem", "/data", "/data/tasks/1/i1")
	s2, d2 := workerSystemParts("127.0.0.1:8788", "/ca.pem", "/data", "/data/tasks/1/i2")

	if !strings.Contains(s1, "输出语言规范") {
		t.Fatalf("worker staticPart missing Chinese contract")
	}
	if !strings.Contains(s1, "FALSIFIED_CLAIMS:") {
		t.Fatalf("worker staticPart missing DEBRIEF contract")
	}
	if s1 != s2 {
		t.Fatalf("worker staticPart differs across sibling intents")
	}
	if d1 == d2 {
		t.Fatalf("worker dynamicHead unexpectedly identical across sibling intents")
	}

	on1, bound1 := assembleWorkerSystem(s1, d1, def, true)
	off1, _ := assembleWorkerSystem(s1, d1, def, false)
	if bound1 != 1 || len(on1) != 2 {
		t.Fatalf("split shape = (%d, %d), want (1, 2)", bound1, len(on1))
	}
	if strings.Join(on1, "\n\n") != strings.Join(off1, "\n\n") {
		t.Fatalf("split and unsplit worker prompts diverged under zh-CN")
	}
	// Verify default English mode returns to identical unsplit output.
	SetOutputLang("")
	en1, enBound1 := assembleWorkerSystem(s1, d1, def, false)
	en2, enBound2 := deferredSystem(s1+d1, def)
	if enBound1 != enBound2 || !slices.Equal(en1, en2) {
		t.Fatalf("unsplit assembly mismatch")
	}
}
