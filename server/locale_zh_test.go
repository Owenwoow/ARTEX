package server

import (
	"strings"
	"testing"

	"github.com/Autumn-27/artex/agent"
)

func TestServerLocaleHelpers(t *testing.T) {
	t.Cleanup(func() { agent.SetOutputLang("") })

	agent.SetOutputLang("en")
	if got := loc("Planning round", "第 1 轮规划"); got != "Planning round" {
		t.Fatalf("en loc = %q", got)
	}
	if got := effectiveToolCallMessage("reporter", reporterToolCallMessage); got != reporterToolCallMessage {
		t.Fatalf("en trigger message mutated")
	}

	agent.SetOutputLang("zh-CN")
	if got := locf("Planning round %d", "第 %d 轮规划", 3); got != "第 3 轮规划" {
		t.Fatalf("zh locf = %q", got)
	}
	gotMsg := effectiveToolCallMessage("reporter", reporterToolCallMessage)
	if !strings.Contains(gotMsg, "简体中文") || !strings.Contains(gotMsg, "evidence_version") {
		t.Fatalf("zh reporter trigger message missing expected guidance: %q", gotMsg)
	}
	if got := effectiveToolCallMessage("reporter", "custom user trigger"); got != "custom user trigger" {
		t.Fatalf("custom trigger should not be overwritten, got %q", got)
	}
}
