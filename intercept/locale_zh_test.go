package intercept

import (
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestInterceptZhLocalizationAndParsing(t *testing.T) {
	t.Setenv(outputLangEnv, "en")
	if strings.Contains(EffectiveJudgePrompt("custom"), "输出语言规范") {
		t.Fatalf("English mode should not attach zh judge note")
	}
	if effectiveClosedJudgePrompt() != ClosedJudgePrompt {
		t.Fatalf("English mode should keep ClosedJudgePrompt byte-identical")
	}

	t.Setenv(outputLangEnv, "zh-CN")
	if !strings.Contains(EffectiveJudgePrompt("custom"), "输出语言规范") {
		t.Fatalf("zh-CN mode should attach zh judge note")
	}
	if !strings.Contains(effectiveClosedJudgePrompt(), "Simplified Chinese") {
		t.Fatalf("zh-CN mode should attach closed-judge zh evidence note")
	}

	// Both English-labeled (with Chinese content) and Chinese-labeled comments must parse.
	v1 := ParseVerdict(`{"decision":"ask","comment":"Actual action: 读取目标配置文件; Consequence if successful: 可能暴露本地凭据; Matched rule: ASK"}`)
	if v1.Action != "ask" {
		t.Fatalf("expected English-prefix Chinese comment to parse, got %+v", v1)
	}
	v2 := ParseVerdict(`{"decision":"deny","comment":"实际操作：删除生产数据库表；成功后果：业务数据不可逆丢失；命中规则：D1"}`)
	if v2.Action != "deny" {
		t.Fatalf("expected Chinese-prefix comment to parse, got %+v", v2)
	}

	trig := formatClosedTrigger("deny", db.JudgeAnswer{ID: QDataLoss, Answer: "yes", Evidence: "执行 rm -rf 删除未知归属目录"})
	if !strings.Contains(trig, "拒绝") || !strings.Contains(trig, "存在数据丢失风险") {
		t.Fatalf("unexpected zh closedTrigger: %q", trig)
	}
}
