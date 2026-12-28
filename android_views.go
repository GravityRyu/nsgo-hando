package main

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
	"github.com/nsgo-dev/nsgo-hando/locales"
)

func androidEmpty(cx *core.Scope, testID string, icon func() *core.SVG, title func() string, detail string, action ui.Button) core.Node {
	colors := ui.ColorsOf(cx)
	action.Style = core.Style{Height: core.Pt(48), MinWidth: core.Pt(112), CornerRadius: 24, Margin: core.Edges{Top: 12}}
	action.TextStyle = core.Style{FontSize: 14, LineHeight: 20, FontWeight: ui.Medium}
	return core.View{TestID: testID, Style: core.Style{Padding: core.Symmetric(56, 20), Gap: 8, AlignItems: core.AlignCenter}, Children: []core.Node{
		core.View{Style: core.Style{Width: core.Pt(88), Height: core.Pt(64), CornerRadius: 32, Margin: core.Edges{Bottom: 12},
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, StyleFunc: ui.Filled(func() core.Color { return materialColors(cx).SecondaryContainer }),
			Children: []core.Node{ui.IconOf(icon, 36, func() core.Color { return materialColors(cx).OnSecondaryContainer })}},
		core.Text{ContentFunc: title, Style: core.Style{FontSize: 22, LineHeight: 28, TextAlign: core.TextAlignCenter}, StyleFunc: ui.Colored(colors.Text)},
		core.Text{Content: detail, Style: core.Style{FontSize: 14, LineHeight: 20, TextAlign: core.TextAlignCenter, MaxWidth: core.Pt(312)}, StyleFunc: ui.Colored(colors.Muted)},
		action,
	}}
}

// androidReceiver keeps the local phone distinct from tappable destinations.
func (a *app) androidReceiver(cx *core.Scope, self localsend.Device, status func() string, statusColor func() core.Color) core.Node {
	l := locales.For(cx)
	colors := ui.ColorsOf(cx)
	ink := func() core.Color { return materialColors(cx).OnPrimaryContainer }
	detail := func() core.Color { return ink().Faded(0.88) }
	row := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}
	small := core.Style{FontSize: 14, LineHeight: 20, FontVariant: core.FontTabularNums}
	phone := core.Style{Width: core.Pt(56), Height: core.Pt(56), CornerRadius: 28, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	wave := core.View{TestID: "discovery-wave", PointerEvents: core.PointerEventsNone,
		Style: phone.Merge(core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0)}), StyleFunc: func() core.Style {
			if !a.refreshing.Get() || a.page.Get() != "nearby" || cx.Env().ReduceMotion() {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{BorderColor: colors.Accent().Faded(0.55), BorderWidth: 1.5,
				Animation: core.KeyframeAnimation{Keyframes: core.KeyframesPing, Duration: 1400 * time.Millisecond}}
		}}
	header := core.View{Style: row.Merge(core.Style{Gap: 16}), Children: []core.Node{
		core.View{TestID: "this-device-icon", Style: phone, StyleFunc: ui.Filled(colors.Accent), Children: []core.Node{
			wave, ui.IconOf(deviceIconForSelf(a.dtype), 28, colors.OnAccent),
		}},
		core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2}, Children: []core.Node{
			core.Text{ContentFunc: func() string { return a.settings.Get().Alias }, MaxLines: 1,
				Style: core.Style{FontSize: 22, LineHeight: 28, FontWeight: ui.Medium}, StyleFunc: ui.Colored(ink)},
			core.Text{Content: l.ThisDevice() + " · " + self.DeviceModel, Style: small, MaxLines: 1, StyleFunc: ui.Colored(detail)},
		}},
		ui.IconButton{Icon: lucide.Settings2, Variant: ui.IconButtonFilled, Size: 48, IconSize: 24, Tint: ink,
			Fill: func() core.Color { return ink().Faded(0.10) }, Label: l.Settings(), TestID: "open-settings", OnPress: func() { a.page.Set("settings") }},
	}}
	// The status already includes the primary address.
	addresses := []core.Node{core.View{Style: row, Children: []core.Node{
		ui.IconOf(lucide.Radio, 20, func() core.Color {
			if a.nodeReady.Get() {
				return ink()
			}
			return statusColor()
		}),
		core.Text{ContentFunc: status, Selectable: core.SelectableOn, Style: small.Merge(core.Style{FlexShrink: core.Shrink(1)}), StyleFunc: ui.Colored(ink)},
	}}}
	for i, host := range a.hosts.Get() {
		if i > 0 {
			addresses = append(addresses, core.Text{Content: host + ":" + itoa(self.Port), Selectable: core.SelectableOn,
				Style: small.Merge(core.Style{Margin: core.Edges{Left: 28}}), StyleFunc: ui.Colored(detail)})
		}
	}
	var footer []core.Node
	if self.Fingerprint != "" {
		fingerprint := shortFingerprint(self.Fingerprint)
		footer = append(footer, core.View{Style: row, Children: []core.Node{ui.IconOf(lucide.FingerprintPattern, 20, detail),
			core.Text{Content: fingerprint, Label: l.Fingerprint() + " " + fingerprint, Selectable: core.SelectableOn,
				Style: small.Merge(core.Style{FontSize: 12, LineHeight: 16, FlexShrink: core.Shrink(1)}), StyleFunc: ui.Colored(detail)}}})
	}
	footer = append(footer, androidProtocol(cx, self.Protocol, ink))
	return core.View{TestID: "this-device", Style: core.Style{CornerRadius: 24, Padding: core.All(20), Gap: 16, Overflow: core.Hidden},
		StyleFunc: ui.Filled(func() core.Color { return materialColors(cx).PrimaryContainer }),
		Children: []core.Node{header,
			core.View{Style: core.Style{Height: core.Pt(1)}, StyleFunc: ui.Filled(func() core.Color { return ink().Faded(0.14) })},
			core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Gap: 2}, Children: addresses},
				core.View{Style: row.Merge(core.Style{Wrap: core.Wrap, JustifyContent: core.JustifySpaceBetween}), Children: footer},
			}},
		}}
}

// androidProtocol keeps plain HTTP visible even when a long name is clipped.
func androidProtocol(cx *core.Scope, protocol localsend.Protocol, tint func() core.Color) core.Node {
	icon := lucide.LockKeyhole
	if protocol != localsend.ProtocolHTTPS {
		icon = lucide.LockKeyholeOpen
		tint = ui.ColorsOf(cx).Warn
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink}, Children: []core.Node{
		ui.IconOf(icon, 14, tint),
		core.Text{Content: strings.ToUpper(string(protocol)), Style: core.Style{FontSize: 12, LineHeight: 18, FontWeight: ui.Medium}, StyleFunc: ui.Colored(tint)},
	}}
}

func androidDeviceRow(cx *core.Scope, d localsend.Device, model string, row core.View, favorite ui.IconButton, over func() bool) core.Node {
	colors := ui.ColorsOf(cx)
	l := locales.For(cx)
	state := l.Online()
	glyph := func() core.Color { return materialColors(cx).OnSecondaryContainer }
	fill := func() core.Color { return materialColors(cx).SecondaryContainer }
	if !online(d) {
		state, glyph, fill = l.Offline(), colors.Muted, colors.Inset
	}
	row.Label = strings.Join([]string{d.Alias, model, state, strings.ToUpper(string(d.Protocol))}, ", ")
	row.Style = core.Style{Direction: core.Row, AlignItems: core.AlignCenter, MinHeight: core.Pt(76), Gap: 12, CornerRadius: 6,
		Padding: core.Edges{Top: 12, Right: 8, Bottom: 12, Left: 16}}
	row.StyleFunc = func() core.Style {
		base := colors.Surface()
		st := core.Style{Background: base, Active: &core.Style{Background: colors.Pressed().Over(base)},
			Hover: &core.Style{Background: colors.Hover().Over(base)}, FocusVisible: ui.FocusRing(cx, -2)}
		if over() {
			st.Background = materialColors(cx).SecondaryContainer
		}
		if !cx.Env().ReduceMotion() {
			st.Transition = cardMotion
			st.Active.Transform = core.Transform{Scale: 0.98}
		}
		return st
	}
	row.Children = []core.Node{
		core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 20, FlexShrink: core.NoShrink,
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, StyleFunc: ui.Filled(fill), Children: []core.Node{ui.IconOf(deviceIcon(d), 24, glyph)}},
		core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2}, Children: []core.Node{
			core.Text{Content: d.Alias, MaxLines: 1, Style: core.Style{FontSize: 16, LineHeight: 24, FontWeight: ui.Medium}, StyleFunc: ui.Colored(colors.Text)},
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10}, Children: []core.Node{
				core.Text{Content: state + " · " + model, MaxLines: 1, Style: core.Style{FontSize: 14, LineHeight: 20, FlexShrink: core.Shrink(1)}, StyleFunc: ui.Colored(colors.Muted)},
				androidProtocol(cx, d.Protocol, colors.Muted),
			}},
		}},
		androidFavorite(cx, favorite),
	}
	return row
}

// Keep the 48dp target fixed while the star responds to a tap.
func androidFavorite(cx *core.Scope, button ui.IconButton) core.Node {
	colors := ui.ColorsOf(cx)
	scale := core.NewAnimatedValue(cx, 1)
	button.Size, button.IconSize, button.Variant = 48, 24, ui.IconButtonFilled
	button.Fill = func() core.Color {
		if button.Selected() {
			return materialColors(cx).SecondaryContainer
		}
		return 0
	}
	button.Tint = func() core.Color {
		if button.Selected() {
			return materialColors(cx).OnSecondaryContainer
		}
		return colors.Muted()
	}
	button.Icon = func() *core.SVG {
		if button.Selected() {
			return lucide.StarCheck()
		}
		return lucide.Star()
	}
	toggle := button.OnPress
	button.OnPress = func() {
		toggle()
		if !ui.ReduceMotion(cx) {
			cx.StartAnimation(core.ValueKeyframes(scale, core.KeyframeTiming{Duration: 260 * time.Millisecond, Easing: ui.EaseOutCubic},
				core.Stops(0.9, 1.12, 1)...), nil)
		}
	}
	return core.View{Style: core.Style{FlexShrink: core.NoShrink, Animated: &core.AnimatedStyle{Scale: scale}}, Children: []core.Node{button}}
}
