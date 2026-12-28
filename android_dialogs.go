package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Keep the actions in reach while the body scrolls above the keyboard.
func materialDialog(cx *core.Scope, d ui.Dialog) core.Node {
	d.ContentStyle = core.Style{Gap: 12, Padding: core.Edges{Top: 12, Right: 16, Bottom: 16, Left: 16}}
	d.StyleFunc = func() core.Style {
		fill := materialColors(cx).SurfaceContainerLow
		if cx.Env().Window().Width < ui.CompactWidth {
			return core.Style{Background: fill, CornerRadii: core.Corners{TopLeft: 28, TopRight: 28}}
		}
		return core.Style{Background: fill, BorderColor: fill, CornerRadius: 28, Padding: core.All(24)}
	}
	d.NoGrabber = d.NoCloseOnBackdropPress
	d.TitleStyle = core.Style{FontSize: 22, LineHeight: 28, FontWeight: ui.Medium}
	// A focused native field inside a field-sized Scroll pans its top rim
	// out of view when the IME opens. Only lists and longer forms scroll.
	if len(d.Children) > 0 {
		if _, editor := d.Children[0].(ui.Input); !editor {
			body := core.View{Style: core.Style{Gap: 12}, Children: d.Children}
			d.Children = []core.Node{core.Scroll{Style: core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)}, Children: []core.Node{body}}}
		}
	}
	if len(d.Footer) > 0 {
		for i, n := range d.Footer {
			if button, ok := n.(ui.Button); ok {
				if button.Variant == ui.ButtonSecondary {
					button.Variant = ui.ButtonGhost
				}
				d.Footer[i] = materialAction(button)
			}
		}
		d.Children = append(d.Children, core.View{Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap,
			JustifyContent: core.JustifyEnd, FlexShrink: core.NoShrink}, Children: d.Footer})
		d.Footer = nil
	}
	// A tab removes the navigation inset from its page. The sheet covers
	// the full window, so let ui.Dialog apply the original insets and
	// subtract the keyboard from them as it rises.
	return core.Func(func(cx *core.Scope) core.Node {
		core.ProvideInsets(cx, cx.Env().SafeArea)
		return d
	})
}

func materialAction(b ui.Button) core.Node {
	b.Size, b.IconSize = ui.SizeDefault, 18
	b.TextStyle = core.Style{FontSize: 14, LineHeight: 20, FontWeight: ui.Medium}
	b.Style = core.Style{Height: core.Pt(48), MinWidth: core.Pt(48), CornerRadius: 24}.Merge(b.Style)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if cx.Env().ReduceMotion() {
			return b
		}
		animated := b
		animated.Style.Transition = core.Transition{Duration: 140 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionTransform}
		animated.Style.Active = &core.Style{Transform: core.Transform{Scale: 0.97}}
		return animated
	})
}

func materialInput(in ui.Input) ui.Input {
	style := core.Style{FontSize: 16, CornerRadius: 12, Padding: core.Symmetric(12, 16)}
	if in.Multiline {
		style.MinHeight = core.Pt(88)
	} else {
		style.Height = core.Pt(56)
	}
	in.Style = style.Merge(in.Style)
	return in
}

func materialFileLabel(cx *core.Scope, name, detail string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: []core.Node{
		core.Text{Content: name, Style: core.Style{FontSize: 16, LineHeight: 24}, MaxLines: 1, StyleFunc: ui.Colored(colors.Text)},
		core.Text{Content: detail, Style: core.Style{FontSize: 14, LineHeight: 20}, MaxLines: 2, StyleFunc: ui.Colored(colors.Muted)},
	}}
}
