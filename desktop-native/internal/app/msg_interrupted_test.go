package app

import (
	"strings"
	"testing"

	"github.com/yetone/alma/desktop-native/internal/api"
	"github.com/yetone/alma/desktop-native/internal/i18n"
)

func TestMsgInterruptedPersistsWithPartialReply(t *testing.T) {
	t.Cleanup(func() { i18n.SetLanguage("en") })
	for _, lang := range []string{"en", "zh-CN", "ja", "ru"} {
		i18n.SetLanguage(lang)
		m := makeMsg(t, "partial", []api.Part{{Type: "text", Text: "partial reply"}}, map[string]any{"turnEndReason": "error"})
		if text := msgInterruptedText(&m, false); text == "" || (lang == "zh-CN" && !strings.Contains(text, "回复已中断")) {
			t.Fatalf("%s: missing interruption notice: %q", lang, text)
		}
		if m.Message.Parts[0].Text != "partial reply" {
			t.Fatal("notice changed the saved answer")
		}
	}
}

func TestMsgInterruptedDoesNotLabelStopsSuccessfulOrStreamingReplies(t *testing.T) {
	for _, tc := range []struct {
		reason                   string
		stopped, streaming, user bool
	}{
		{reason: "stop"}, {reason: "length"}, {}, {reason: "error", stopped: true}, {reason: "error", streaming: true}, {reason: "error", user: true},
	} {
		m := makeMsg(t, "m", nil, map[string]any{"turnEndReason": tc.reason, "stopped": tc.stopped})
		if tc.user {
			m.Message.Role = "user"
		}
		if got := msgInterruptedText(&m, tc.streaming); got != "" {
			t.Errorf("%+v: unwanted interruption: %s", tc, got)
		}
	}
}
