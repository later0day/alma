package app

// A saved partial answer must still show why it ended after navigation or a
// restart: generation_error is transient, turnEndReason lives with the reply.

import (
	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/api"
	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

func msgInterruptedText(m *api.Message, streaming bool) string {
	if streaming || m.Role() != "assistant" || msgMetaBool(m, "stopped") || metaString(m, "turnEndReason") != "error" {
		return ""
	}
	return i18n.T("chat.responseInterrupted", "Response interrupted. The content above may be incomplete; send another message to continue.")
}

func msgInterrupted(c *ui.Context, p *theme.Palette, m *api.Message, streaming bool) {
	text := msgInterruptedText(m, streaming)
	if text == "" {
		return
	}
	ui.Row(c.Key("msg-interrupted")).Margin(8, 0).Padding(8, 10).Gap(6).Radius(radiusMd).Role(ui.RoleStatus).
		Background(p.Destructive.Alpha(.06)).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, luCircleAlert).Size(13, 13).TextColor(p.Destructive).Shrink(0)
		ui.Text(c, text).FontSize(textSm).LineHeight(1.5).TextColor(p.Destructive).Grow(1)
	})
}
