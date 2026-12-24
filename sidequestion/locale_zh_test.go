package sidequestion

import (
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func TestSideQuestionChineseOutputOverlay(t *testing.T) {
	t.Cleanup(func() { SetOutputLang("") })
	SetOutputLang("")
	t.Setenv(OutputLangEnv, "")

	if got := effectiveInstruction(); got != instruction {
		t.Fatalf("default instruction changed: %q", got)
	}
	if got := effectiveSummaryInstruction(); got != summaryInstruction {
		t.Fatalf("default summaryInstruction changed: %q", got)
	}

	SetOutputLang("zh-CN")
	if got := effectiveInstruction(); !strings.Contains(got, "简体中文") {
		t.Fatalf("zh-CN instruction missing Chinese directive: %q", got)
	}
	sumSys := effectiveSummaryInstruction()
	if !strings.Contains(sumSys, "简体中文") {
		t.Fatalf("zh-CN summaryInstruction missing Chinese directive: %q", sumSys)
	}
	if !IsSummaryRequest(llm.CompletionRequest{System: []string{sumSys}}) {
		t.Fatalf("IsSummaryRequest returned false for zh-CN summary prompt")
	}
	req := assemble(llm.CompletionRequest{}, nil, "", nil, "当前进展如何？")
	if len(req.Messages) == 0 || !strings.Contains(req.Messages[len(req.Messages)-1].Text(), "简体中文") {
		t.Fatalf("assembled side question missing Chinese directive")
	}
}
