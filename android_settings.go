package main

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
	"github.com/nsgo-dev/nsgo-hando/locales"
)

func (a *app) androidSettingsPage(cx *core.Scope) core.Node {
	l := locales.For(cx)
	heading := func(title string) core.Node {
		return core.Text{Content: title, Role: core.RoleHeader,
			Style: core.Style{FontSize: 14, LineHeight: 20, FontWeight: ui.Medium,
				Padding: core.Edges{Top: 16, Left: 56, Right: 16, Bottom: 4}},
			StyleFunc: ui.Colored(func() core.Color { return materialColors(cx).Primary })}
	}
	rows := []core.Node{
		heading(l.SettingsIdentity()),
		androidEdit(cx, lucide.PencilLine, l.SettingsIdentityDetail(), ui.Input{
			Label: l.Alias(), TestID: "settings-alias", Placeholder: l.AliasPlaceholder(), MaxLength: 64,
			Value: func() string { return a.settings.Get().Alias },
		}, nil, func(value string) {
			if strings.TrimSpace(value) == "" {
				value = defaultAlias(cx)
			}
			a.settings.Update(func(s settings) settings { s.Alias = value; return s })
		}),
		androidSetting(cx, lucide.Smartphone, l.DeviceType(), func() string { return deviceTypeLabel(cx, a.dtype) }, "", nil),

		heading(l.SettingsFolders()),
		a.androidSendFolder(cx),
		a.androidReceiveFolder(cx),

		heading(l.SettingsAppearance()),
		core.Show{When: func() bool { _, ok := cx.Env().DynamicColors(); return ok }, Then: func(cx *core.Scope) core.Node {
			return androidToggle(cx, lucide.Palette, l.DynamicColor(), l.DynamicColorDetail(), "settings-dynamic-color",
				func() bool { return !a.settings.Get().DynamicColorOff }, func(on bool) {
					a.settings.Update(func(s settings) settings { s.DynamicColorOff = !on; return s })
				})
		}},
		androidChoice(cx, lucide.SunMoon, l.ColorMode(), "", "settings-theme", []ui.Option[string]{
			{Value: "", Label: l.ThemeSystem()}, {Value: "light", Label: l.ThemeLight()}, {Value: "dark", Label: l.ThemeDark()},
		}, func() string { return a.settings.Get().Appearance }, func(v string) {
			a.settings.Update(func(s settings) settings { s.Appearance = v; return s })
		}),
		androidChoice(cx, lucide.Languages, l.Language(), "", "settings-language", []ui.Option[string]{
			{Value: "", Label: l.LanguageSystem()}, {Value: "en", Label: l.LanguageEnglish()}, {Value: "zh-Hans", Label: l.LanguageChinese()},
		}, func() string { return a.settings.Get().Locale }, func(v string) {
			a.settings.Update(func(s settings) settings { s.Locale = v; return s })
		}),

		heading(l.SettingsReceiving()),
		androidToggle(cx, lucide.Download, l.QuickSave(), l.QuickSaveDetail(), "settings-quick-save",
			func() bool { return a.settings.Get().QuickSave }, func(on bool) {
				a.settings.Update(func(s settings) settings { s.QuickSave = on; return s })
			}),
		androidToggle(cx, lucide.ShieldCheck, l.VerifyChecksums(), l.VerifyChecksumsDetail(), "settings-verify-checksums",
			func() bool { return a.settings.Get().VerifyChecksums }, a.setVerifyChecksums),

		heading(l.SettingsNetwork()),
		core.Dynamic(func(cx *core.Scope) core.Node {
			if a.serverErr.Get() != "" {
				return androidSetting(cx, lucide.RefreshCw, l.ServerErrorTitle(), l.Retry, "retry-server", a.restartNode)
			}
			return androidSetting(cx, lucide.RadioTower, l.LinkLocal(), func() string { return a.receiverStatus(cx, true) }, "settings-server", nil)
		}),
		androidEdit(cx, lucide.EthernetPort, l.PortDetail(), ui.Input{
			Label: l.Port(), TestID: "settings-port", MaxLength: 5, KeyboardType: core.KeyboardNumber,
			Value: func() string { return itoa(a.settings.Get().Port) },
		}, func(value string) string {
			if parsePort(value) == 0 {
				return l.PortInvalid()
			}
			return ""
		}, a.applyPort),
		androidChoice(cx, lucide.LockKeyhole, l.Encryption(), l.EncryptionDetail(), "settings-protocol", []ui.Option[localsend.Protocol]{
			{Value: localsend.ProtocolHTTPS, Label: l.EncryptionOn()}, {Value: localsend.ProtocolHTTP, Label: l.EncryptionOff()},
		}, func() localsend.Protocol { return a.settings.Get().Protocol }, a.setProtocol),
		androidEdit(cx, lucide.KeyRound, l.PinDetail(), ui.Input{
			Label: l.Pin(), TestID: "settings-pin", Placeholder: l.ReceivePinPlaceholder(), MaxLength: 12,
			Value: func() string { return a.settings.Get().ReceivePIN }, Masked: true, KeyboardType: core.KeyboardNumber,
		}, nil, func(value string) {
			a.settings.Update(func(s settings) settings { s.ReceivePIN = sanitizePIN(value); return s })
		}),

		heading(l.SettingsPrivacy()),
		androidToggle(cx, lucide.ChartNoAxesColumn, l.UsageStats(), l.UsageStatsDetail(), "settings-usage-stats",
			func() bool { return !a.settings.Get().StatsOff }, func(on bool) {
				a.settings.Update(func(s settings) settings { s.StatsOff = !on; return s })
			}),
		heading(l.SettingsAbout()),
		androidSetting(cx, lucide.Info, l.Version(), versionString, "", nil),
		androidSetting(cx, lucide.Network, l.Protocol(), func() string { return localsend.Version }, "", nil),
		core.Show{When: a.nodeReady.Get, Then: func(cx *core.Scope) core.Node {
			return androidSetting(cx, lucide.FingerprintPattern, l.Fingerprint(), func() string {
				return shortFingerprint(a.selfDevice().Fingerprint)
			}, "settings-fingerprint", nil)
		}},
	}
	if updatesShown(cx) {
		rows = append(rows, androidSetting(cx, lucide.RefreshCw, l.CheckForUpdates(), nil, "settings-check-updates", func() { updater.Check(cx) }))
	}
	rows = append(rows, bottomGap(cx))
	return a.pageScroll(cx, "settings", "settings-page", core.View{
		Style: core.Style{MaxWidth: core.Pt(760), Padding: core.Edges{Bottom: 24}}, Children: rows})
}

// Secondary actions are siblings so resetting a folder never opens its picker.
func androidSetting(cx *core.Scope, icon func() *core.SVG, title string, detail func() string, id string, press func(), trailing ...core.Node) core.Node {
	colors := ui.ColorsOf(cx)
	text := []core.Node{core.Text{Content: title, Style: core.Style{FontSize: 16, LineHeight: 24}, StyleFunc: ui.Colored(colors.Text)}}
	if detail != nil {
		text = append(text, core.Text{ContentFunc: detail, Style: core.Style{FontSize: 14, LineHeight: 20}, StyleFunc: ui.Colored(colors.Muted)})
	}
	row := core.View{TestID: id, Style: core.Style{
		Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Symmetric(12, 16), Gap: 16, MinHeight: core.Pt(56),
	}, Children: []core.Node{
		ui.IconOf(icon, 24, colors.Muted),
		core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: text},
	}}
	if press != nil {
		row.Role, row.Label, row.AccessibilityDescriptionFunc = core.RoleButton, title, detail
		row.OnPress = func(core.PressEvent) { press() }
		row.StyleFunc = func() core.Style {
			style := core.Style{Active: &core.Style{Background: colors.Pressed()}, FocusVisible: ui.FocusRing(cx, -2)}
			if !cx.Env().ReduceMotion() {
				style.Transition = core.Transition{Duration: 160 * time.Millisecond, Properties: core.TransitionBackground, Easing: core.EaseOut}
			}
			return style
		}
	}
	if len(trailing) == 0 {
		return row
	}
	row.Style.FlexGrow, row.Style.FlexShrink, row.Style.MinWidth = 1, core.Shrink(1), core.Pt(0)
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Right: 16}},
		Children: append([]core.Node{row}, trailing...)}
}

func androidToggle(cx *core.Scope, icon func() *core.SVG, title, detail, id string, checked func() bool, change func(bool)) core.Node {
	control := core.SystemSwitch{Label: title, TestID: id, Checked: checked, OnChange: change,
		Style: core.Style{Width: core.Pt(52), Height: core.Pt(48), FlexShrink: core.NoShrink}}
	return androidSetting(cx, icon, title, func() string { return detail }, id+"-row", func() { change(!checked()) }, control)
}

func (a *app) androidSendFolder(cx *core.Scope) core.Node {
	l := locales.For(cx)
	return androidSetting(cx, lucide.FolderUp, l.SendFolder(), func() string {
		if s := a.settings.Get(); s.SendFolder != "" {
			return s.SendFolderName
		}
		return l.SendFolderDefault()
	}, "settings-send-dir", a.chooseSendFolder, core.Show{
		When: func() bool { return a.settings.Get().SendFolder != "" },
		Then: func(cx *core.Scope) core.Node {
			return ui.IconButton{Label: l.ResetSendFolder(), TestID: "settings-reset-send-folder", Icon: lucide.RotateCcw,
				Size: 48, IconSize: 22, Tint: ui.ColorsOf(cx).Muted, OnPress: func() { a.setSendFolder(core.Directory{}) }}
		},
	})
}

func (a *app) androidReceiveFolder(cx *core.Scope) core.Node {
	l := locales.For(cx)
	return androidSetting(cx, lucide.FolderDown, l.ReceiveFolder(), func() string {
		s := a.settings.Get()
		if s.ReceiveFolder != "" {
			return s.ReceiveFolderName
		}
		if s.ReceiveDir != "" {
			return s.ReceiveDir
		}
		return l.ReceiveFolderDefault()
	}, "settings-receive-dir", a.chooseReceiveDir, core.Show{
		When: func() bool { s := a.settings.Get(); return s.ReceiveFolder != "" || s.ReceiveDir != "" },
		Then: func(cx *core.Scope) core.Node {
			return ui.IconButton{Label: l.ResetReceiveFolder(), TestID: "settings-reset-folder", Icon: lucide.RotateCcw,
				Size: 48, IconSize: 22, Tint: ui.ColorsOf(cx).Muted, OnPress: func() { a.setReceiveDir("", core.Directory{}) }}
		},
	})
}

func androidChoice[T comparable](cx *core.Scope, icon func() *core.SVG, title, detail, id string, options []ui.Option[T], value func() T, set func(T)) core.Node {
	open := core.NewSignal(cx, false)
	group := ui.RadioGroup{Label: title}
	for i, option := range options {
		group.Children = append(group.Children, ui.Radio{
			TestID: id + "-" + itoa(i), Label: option.Label, Checked: func() bool { return value() == option.Value },
			OnChange: func(bool) { open.Set(false); set(option.Value) },
			Style:    core.Style{MinHeight: core.Pt(52), Padding: core.Symmetric(8, 12), Gap: 16},
			Children: []core.Node{core.Text{Content: option.Label, StyleFunc: ui.Colored(ui.ColorsOf(cx).Text),
				Style: core.Style{FontSize: 16, LineHeight: 24, FlexShrink: core.Shrink(1)}}},
		})
	}
	current := func() string {
		for _, option := range options {
			if option.Value == value() {
				return option.Label
			}
		}
		return ""
	}
	return core.Group{
		androidSetting(cx, icon, title, current, id, func() { open.Set(true) }),
		materialDialog(cx, ui.Dialog{Open: open.Get, OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
			Title: title, Description: detail, TestID: id + "-dialog", Children: []core.Node{group},
			Footer: []core.Node{ui.Button{Text: locales.Cancel(cx), Variant: ui.ButtonGhost, TestID: id + "-cancel", OnPress: func() { open.Set(false) }}}}),
	}
}

func androidEdit(cx *core.Scope, icon func() *core.SVG, detail string, field ui.Input, validate func(string) string, save func(string)) core.Node {
	l := locales.For(cx)
	id, current := field.TestID, field.Value
	open := core.NewSignal(cx, false)
	draft := core.NewSignal(cx, "")
	display := current
	if field.Masked {
		display = func() string {
			if current() == "" {
				return l.ReceivePinPlaceholder()
			}
			return l.PinEnabled()
		}
	}
	field.TestID, field.Value, field.OnChange = id+"-input", draft.Get, draft.Set
	field.AutoFocus, field.ReturnKeyType = true, core.ReturnKeyDone
	if validate != nil {
		field.Invalid = func() bool { return validate(draft.Get()) != "" }
	}
	apply := func() {
		if field.Invalid == nil || !field.Invalid() {
			open.Set(false)
			save(draft.Get())
		}
	}
	field.OnSubmit = func(string) { apply() }
	body := []core.Node{materialInput(field)}
	if field.Invalid != nil {
		body = append(body, core.Show{When: field.Invalid, Then: func(cx *core.Scope) core.Node {
			return core.Text{ContentFunc: func() string { return validate(draft.Get()) }, Style: core.Style{FontSize: 14, LineHeight: 20}, StyleFunc: ui.Colored(ui.ColorsOf(cx).Danger)}
		}})
	}
	return core.Group{
		androidSetting(cx, icon, field.Label, display, id, func() { draft.Set(current()); open.Set(true) }),
		materialDialog(cx, ui.Dialog{Open: open.Get, OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
			Title: field.Label, Description: detail, TestID: id + "-dialog", Children: body,
			Footer: []core.Node{
				ui.Button{Text: l.Cancel(), Variant: ui.ButtonGhost, TestID: id + "-cancel", OnPress: func() { open.Set(false) }},
				ui.Button{Text: l.Apply(), TestID: id + "-apply", Disabled: field.Invalid, OnPress: apply},
			}}),
	}
}
