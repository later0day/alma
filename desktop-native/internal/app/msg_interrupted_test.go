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

func TestMsgInterruptedDoesNotLabelSuccessfulOrStreamingReplies(t *testing.T) {
	for _, tc := range []struct {
		reason                   string
		stopped, streaming, user bool
	}{
		{reason: "stop"}, {reason: "length"}, {}, {reason: "error", streaming: true}, {reason: "error", user: true}, {stopped: true, streaming: true}, {stopped: true, user: true},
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

func TestMsgStoppedReplyHasPersistentNotice(t *testing.T) {
	t.Cleanup(func() { i18n.SetLanguage("en") })
	for _, lang := range []string{"en", "zh-CN", "ja", "ru"} {
		i18n.SetLanguage(lang)
		// Historic rows have only stopped:true, without turnEndReason.
		m := makeMsg(t, "partial", []api.Part{{Type: "text", Text: "unfinished"}}, map[string]any{"stopped": true})
		text := msgInterruptedText(&m, false)
		if text == "" || (lang == "zh-CN" && !strings.Contains(text, "已停止")) {
			t.Fatalf("%s: no stopped notice for saved row: %q", lang, text)
		}
		if m.Message.Parts[0].Text != "unfinished" {
			t.Fatal("stopped notice changed the saved answer")
		}
	}
}
