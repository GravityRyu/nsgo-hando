package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-hando/locales"
)

// Keep progress bars and cancel buttons mounted as the byte counts change.
func (a *app) materialTransfers(cx *core.Scope) core.Node {
	l := locales.For(cx)
	active := core.NewMemoFunc(cx, a.activeTransfers, nil)
	done := core.NewMemoFunc(cx, a.finishedTransfers, nil)
	section := func(title string, items func() []*transfer, live bool) core.Node {
		return core.Show{When: func() bool { return len(items()) > 0 }, Then: func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				core.Text{ContentFunc: func() string { return title + " · " + itoa(len(items())) }, Role: core.RoleHeader,
					Style: core.Style{FontSize: 16, LineHeight: 24, FontWeight: ui.Medium}, StyleFunc: ui.Colored(ui.ColorsOf(cx).Text)},
				core.Each(items, func(t *transfer) string { return t.ID },
					func(cx *core.Scope, item func() *transfer, _ func() int) core.Node {
						return a.materialTransfer(cx, item, live)
					}),
			}}
		}}
	}
	return core.View{Style: core.Style{Gap: 20, Padding: core.All(16)}, Children: []core.Node{
		core.Show{When: func() bool { return len(active.Get())+len(done.Get()) == 0 }, Then: a.emptyTransfers},
		section(l.ActiveTransfers(), active.Get, true), section(l.History(), done.Get, false), bottomGap(cx),
	}}
}

func (a *app) materialTransfer(cx *core.Scope, item func() *transfer, live bool) core.Node {
	l, colors, t := locales.For(cx), ui.ColorsOf(cx), item()
	icon, title := lucide.ArrowUpRight, l.TransferSent(t.Peer.Alias)
	if t.Direction == "receive" {
		icon, title = lucide.ArrowDownLeft, l.TransferReceived(t.Peer.Alias)
	}
	name := l.FilesSelected(len(t.Files))
	if len(t.Files) == 1 {
		name = t.Files[0].Name
		if preview := t.Files[0].Preview; preview != "" {
			name = oneLine(preview, 80)
		}
	}
	if !live {
		name += " · " + formatBytes(t.Total)
	}
	mark := core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 20,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexShrink: core.NoShrink},
		StyleFunc: ui.Filled(func() core.Color {
			if t.Direction == "receive" {
				return materialColors(cx).PrimaryContainer
			}
			return materialColors(cx).TertiaryContainer
		}), Children: []core.Node{ui.IconOf(icon, 24, func() core.Color {
			if t.Direction == "receive" {
				return materialColors(cx).OnPrimaryContainer
			}
			return materialColors(cx).OnTertiaryContainer
		})}}
	row := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}
	header := core.View{Style: row, Children: []core.Node{mark, materialFileLabel(cx, title, name)}}
	if live {
		header.Children = append(header.Children, core.Show{When: func() bool { return !item().CancelRequested && item().Status != statusArchiving },
			Then: func(cx *core.Scope) core.Node {
				return ui.IconButton{Icon: lucide.X, Label: l.Cancel(), Size: 48, IconSize: 22, Variant: ui.IconButtonFilled, Tint: colors.Muted,
					OnPress: func() { a.cancelTransfer(item()) }, TestID: "cancel-transfer"}
			}})
	}
	body := []core.Node{header}
	caption := core.Style{FontSize: 13, LineHeight: 18, FontVariant: core.FontTabularNums, FlexShrink: core.Shrink(1)}
	status := core.Text{ContentFunc: func() string { return statusLabel(cx, item()) }, Style: caption.Merge(core.Style{FontWeight: ui.Medium}),
		StyleFunc: ui.Colored(func() core.Color {
			switch item().Status {
			case statusFailed, statusDeclined:
				return colors.Danger()
			case statusCancelled:
				return colors.Muted()
			}
			return colors.Accent()
		})}
	if live {
		body = append(body, base.Progress{Value: func() float32 { return percent(item().Done, item().Total) },
			Label: title, TestID: "transfer-progress", TrackStyle: core.Style{Height: core.Pt(6), CornerRadius: 3},
			TrackStyleFunc: ui.Filled(func() core.Color { return materialColors(cx).SurfaceContainerHighest }),
			IndicatorStyleFunc: func() core.Style {
				indicator := core.Style{Height: core.Pt(6), CornerRadius: 3, Background: colors.Accent()}
				if !cx.Env().ReduceMotion() {
					indicator.Transition = core.Transition{Duration: 180 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionLayout}
				}
				return indicator
			}},
			core.View{Style: row.Merge(core.Style{Wrap: core.Wrap, JustifyContent: core.JustifySpaceBetween}), Children: []core.Node{
				status, core.Text{ContentFunc: func() string {
					x := item()
					s := formatBytes(x.Done) + " / " + formatBytes(x.Total)
					if speed := formatSpeed(x.Speed); speed != "" {
						s += " · " + speed
					}
					return s
				}, Style: caption, StyleFunc: ui.Colored(colors.Muted)},
			}})
	} else {
		if t.Status == statusCompleted && t.Direction == "receive" && t.SavedDir != "" {
			dir := t.SavedDir
			if dir == defaultReceiveDir(cx) {
				dir = l.ReceiveFolderDefault()
			}
			body = append(body, core.Text{Content: l.SavedTo(dir), MaxLines: 2, Style: caption, StyleFunc: ui.Colored(colors.Muted)})
		} else if reason := reasonText(cx, t); reason != "" && t.Status != statusCompleted {
			body = append(body, core.Text{Content: reason, MaxLines: 2, Style: caption, StyleFunc: ui.Colored(colors.Danger)})
		}
		body = append(body, core.View{Style: row.Merge(core.Style{Wrap: core.Wrap}), Children: []core.Node{
			status, core.Text{Content: timestamp(t.Ended, t.Started), Style: caption.Merge(core.Style{FlexGrow: 1}), StyleFunc: ui.Colored(colors.Muted)},
			a.receivedAction(cx, t),
		}})
	}
	return core.View{TestID: "transfer-" + t.ID, Style: core.Style{Padding: core.All(16), Gap: 12, CornerRadius: 20},
		StyleFunc: ui.Filled(colors.Surface), Children: body}
}
