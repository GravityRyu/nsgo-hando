package main

import "github.com/nsgo-dev/nsgo/core"

// appTheme is Hando's look: a calm green page, white cards and a
// teal accent, in light and dark.
func appTheme(cx *core.Scope) *core.Theme {
	t := core.DefaultTheme()
	if cx.Env().OS() == core.OSAndroid {
		t.Radius = 16
		materialPalette(&t.Light, handoColors.Light, false)
		materialPalette(&t.Dark, handoColors.Dark, true)
		return t
	}
	t.Radius = 10
	light, dark := &t.Light, &t.Dark

	ink := core.RGB(0x14201b)
	light.Background = core.RGB(0xf5f7f6)
	light.Surface = core.RGB(0xffffff)
	light.SurfaceHover = ink.Faded(0.05)
	light.SurfacePressed = ink.Faded(0.09)
	light.Border = ink.Faded(0.13)
	light.Text = ink
	light.TextMuted = core.RGB(0x62736b)
	light.Accent = core.RGB(0x0e9f7c)
	light.AccentHover = core.RGB(0x0b8a6b)
	light.AccentPressed = core.RGB(0x09765b)
	light.AccentText = core.RGB(0xffffff)
	light.Danger = core.RGB(0xc4434b)
	light.Warning = core.RGB(0x9a5a00)
	light.Success = core.RGB(0x0e9f7c)
	light.Selection = core.RGBA(0x0e9f7c, 0.22)
	light.Focus = core.RGBA(0x0e9f7c, 0.55)
	light.Scrollbar = ink.Faded(0.28)
	light.SetColor("inset", core.RGB(0xedf2ef))
	light.SetColor("raised", core.RGB(0xffffff))
	light.SetColor("field", core.RGB(0xffffff))
	light.SetColor("fieldBorder", ink.Faded(0.16))
	light.SetColor("line", ink.Faded(0.10))
	light.SetColor("faint", ink.Faded(0.40))
	light.SetColor("accentFill", light.Accent)
	light.SetColor("light", ink)
	light.SetColor("onLight", core.RGB(0xffffff))
	light.SetColor("track", ink.Faded(0.22))
	light.SetColor("knob", core.RGB(0xffffff))
	light.SetColor("code", core.RGB(0x24352d))
	light.SetColor("info", core.RGB(0x0b7a9b))
	light.SetColor("down", light.Danger)

	mint := core.RGB(0xe8f0ec)
	dark.Background = core.RGB(0x0f1512)
	dark.Surface = core.RGB(0x17201c)
	dark.SurfaceHover = mint.Faded(0.06)
	dark.SurfacePressed = mint.Faded(0.10)
	dark.Border = mint.Faded(0.12)
	dark.Text = mint
	dark.TextMuted = mint.Faded(0.58)
	dark.Accent = core.RGB(0x2dd4a7)
	dark.AccentHover = core.RGB(0x4ce0b4)
	dark.AccentPressed = core.RGB(0x28c296)
	dark.AccentText = core.RGB(0x06231a)
	dark.Danger = core.RGB(0xf07e86)
	dark.Warning = core.RGB(0xe6b567)
	dark.Success = core.RGB(0x2dd4a7)
	dark.Selection = core.RGBA(0x2dd4a7, 0.24)
	dark.Focus = core.RGBA(0x2dd4a7, 0.80)
	dark.Scrollbar = mint.Faded(0.32)
	dark.SetColor("inset", core.RGB(0x1b2621))
	dark.SetColor("raised", core.RGB(0x223029))
	dark.SetColor("field", core.RGB(0x141d19))
	dark.SetColor("fieldBorder", mint.Faded(0.16))
	dark.SetColor("line", mint.Faded(0.08))
	dark.SetColor("faint", mint.Faded(0.40))
	dark.SetColor("accentFill", dark.Accent)
	dark.SetColor("light", mint)
	dark.SetColor("onLight", dark.Background)
	dark.SetColor("track", mint.Faded(0.26))
	dark.SetColor("knob", core.RGB(0xf5f5f5))
	dark.SetColor("code", core.RGB(0xd9e8e0))
	dark.SetColor("info", core.RGB(0x64d2ff))
	dark.SetColor("down", dark.Danger)
	return t
}

// materialColors exposes the same scheme as Theme.Dynamic, including
// container/foreground pairs the general UI palette doesn't carry.
func materialColors(cx *core.Scope) core.ColorScheme {
	colors := handoColors
	if cx.Theme().Dynamic {
		if system, ok := cx.Env().DynamicColors(); ok {
			colors = system
		}
	}
	if cx.Dark() {
		return colors.Dark
	}
	return colors.Light
}

// handoColors is the teal scheme on older phones and when dynamic color is off.
var handoColors = core.DynamicColors{
	Light: core.ColorScheme{
		Primary: core.RGB(0x006b55), OnPrimary: core.RGB(0xffffff),
		PrimaryContainer: core.RGB(0x9ef4d6), OnPrimaryContainer: core.RGB(0x002117),
		Secondary: core.RGB(0x4b635a), OnSecondary: core.RGB(0xffffff),
		SecondaryContainer: core.RGB(0xcde9dc), OnSecondaryContainer: core.RGB(0x062019),
		Tertiary: core.RGB(0x3f6374), OnTertiary: core.RGB(0xffffff),
		TertiaryContainer: core.RGB(0xc3e9ff), OnTertiaryContainer: core.RGB(0x001e2b),
		Surface: core.RGB(0xf5fbf7), OnSurface: core.RGB(0x171d1a),
		SurfaceVariant: core.RGB(0xdbe5df), OnSurfaceVariant: core.RGB(0x404944),
		SurfaceDim: core.RGB(0xd6dcd8), SurfaceBright: core.RGB(0xf5fbf7),
		SurfaceContainerLowest: core.RGB(0xffffff), SurfaceContainerLow: core.RGB(0xeff5f1),
		SurfaceContainer: core.RGB(0xe9efeb), SurfaceContainerHigh: core.RGB(0xe3eae5), SurfaceContainerHighest: core.RGB(0xdde4df),
		Outline: core.RGB(0x707973), OutlineVariant: core.RGB(0xbfc9c2),
	},
	Dark: core.ColorScheme{
		Primary: core.RGB(0x82d8bb), OnPrimary: core.RGB(0x003829),
		PrimaryContainer: core.RGB(0x00513e), OnPrimaryContainer: core.RGB(0x9ef4d6),
		Secondary: core.RGB(0xb1ccc0), OnSecondary: core.RGB(0x1e352d),
		SecondaryContainer: core.RGB(0x344c43), OnSecondaryContainer: core.RGB(0xcde9dc),
		Tertiary: core.RGB(0xa7cde1), OnTertiary: core.RGB(0x0b3444),
		TertiaryContainer: core.RGB(0x264b5c), OnTertiaryContainer: core.RGB(0xc3e9ff),
		Surface: core.RGB(0x0f1512), OnSurface: core.RGB(0xdde4df),
		SurfaceVariant: core.RGB(0x404944), OnSurfaceVariant: core.RGB(0xbfc9c2),
		SurfaceDim: core.RGB(0x0f1512), SurfaceBright: core.RGB(0x353b38),
		SurfaceContainerLowest: core.RGB(0x0a100d), SurfaceContainerLow: core.RGB(0x171d1a),
		SurfaceContainer: core.RGB(0x1b211e), SurfaceContainerHigh: core.RGB(0x252b28), SurfaceContainerHighest: core.RGB(0x303633),
		Outline: core.RGB(0x89938d), OutlineVariant: core.RGB(0x404944),
	},
}

// The fallback gives NSGo controls the same roles as the system scheme.
func materialPalette(p *core.Palette, s core.ColorScheme, dark bool) {
	p.Background, p.Surface, p.Border = s.Surface, s.SurfaceContainerLow, s.OutlineVariant
	p.Text, p.TextMuted = s.OnSurface, s.OnSurfaceVariant
	p.SurfaceHover, p.SurfacePressed = s.OnSurface.Faded(0.08), s.OnSurface.Faded(0.12)
	p.Accent, p.AccentText = s.Primary, s.OnPrimary
	p.AccentHover, p.AccentPressed = s.OnPrimary.Faded(0.08).Over(s.Primary), s.OnPrimary.Faded(0.12).Over(s.Primary)
	p.Selection, p.Focus, p.Scrollbar = s.Primary.Faded(0.24), s.Primary, s.OnSurface.Faded(0.28)
	raised, field := s.SurfaceContainerLowest, s.SurfaceContainerLowest
	p.Danger, p.Warning = core.RGB(0xba1a1a), core.RGB(0x804500)
	if dark {
		raised, field = s.SurfaceContainerHigh, s.SurfaceContainerLow
		p.Danger, p.Warning = core.RGB(0xffb4ab), core.RGB(0xffc37e)
	}
	for name, c := range map[string]core.Color{
		"inset": s.SurfaceContainer, "raised": raised, "field": field, "fieldBorder": s.Outline,
		"line": s.OnSurface.Faded(0.12), "faint": s.OnSurface.Faded(0.38), "track": s.OnSurface.Faded(0.24),
		"accentFill": s.Primary, "accentContainer": s.PrimaryContainer, "light": s.OnSurface, "onLight": s.Surface, "code": s.OnSurface,
		"down": p.Danger, "tabBarBackground": s.SurfaceContainer, "tabBarIdle": s.OnSurfaceVariant,
		"tabBarSelected": s.OnSecondaryContainer, "tabBarIndicator": s.SecondaryContainer,
		"switchTrackOff": s.SurfaceContainerHighest, "switchThumbOff": s.Outline,
	} {
		p.SetColor(name, c)
	}
}
