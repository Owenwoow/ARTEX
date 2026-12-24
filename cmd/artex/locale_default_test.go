package main

import (
	"testing"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/report"
	"github.com/Autumn-27/artex/sidequestion"
)

func TestInitDefaultOutputLangDefaultsToZhCN(t *testing.T) {
	t.Setenv(agent.OutputLangEnv, "")
	agent.SetOutputLang("")
	report.SetOutputLang("")
	sidequestion.SetOutputLang("")

	initDefaultOutputLang()

	if got := agent.OutputLang(); got != "zh-CN" {
		t.Fatalf("agent.OutputLang() = %q, want zh-CN", got)
	}
	if got := report.OutputLang(); got != "zh-CN" {
		t.Fatalf("report.OutputLang() = %q, want zh-CN", got)
	}
	if got := sidequestion.OutputLang(); got != "zh-CN" {
		t.Fatalf("sidequestion.OutputLang() = %q, want zh-CN", got)
	}
}

func TestInitDefaultOutputLangRespectsExplicitEnglish(t *testing.T) {
	t.Setenv(agent.OutputLangEnv, "en")
	agent.SetOutputLang("")
	report.SetOutputLang("")
	sidequestion.SetOutputLang("")

	initDefaultOutputLang()

	if got := agent.OutputLang(); got != "" {
		t.Fatalf("agent.OutputLang() = %q, want empty (English)", got)
	}
	if got := report.OutputLang(); got != "" {
		t.Fatalf("report.OutputLang() = %q, want empty (English)", got)
	}
	if got := sidequestion.OutputLang(); got != "" {
		t.Fatalf("sidequestion.OutputLang() = %q, want empty (English)", got)
	}
}
