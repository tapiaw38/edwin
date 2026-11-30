package config

const (
	RadiusSmall  = 6
	RadiusMedium = 8

	SpacingTiny   = 4
	SpacingSmall  = 6
	SpacingMedium = 8
	SpacingLarge  = 12

	FontSizeSmall  = 11
	FontSizeBody   = 12
	FontSizeMedium = 13
	FontSizeTitle  = 14
	FontSizeLarge  = 16
	FontSizeIcon   = 22

	SpotifyControlSize = 36
)

type ColorPreset struct {
	BackgroundColor  string
	BackgroundAlpha  float64
	TextColor        string
	SelectionColor   string
	FocusBorderColor string
	EntryBackground  string
	DescColor        string

	BorderRadius      int
	InputBorderRadius *int
	RowBorderRadius   *int
	InputBorderWidth  *int
	FontFamily        string
	Expressive        bool
}

func intPtr(v int) *int {
	return &v
}

func (p ColorPreset) apply(c *Config) {
	c.BackgroundColor = p.BackgroundColor
	c.BackgroundAlpha = p.BackgroundAlpha
	c.TextColor = p.TextColor
	c.SelectionColor = p.SelectionColor
	c.FocusBorderColor = p.FocusBorderColor
	c.EntryBackground = p.EntryBackground
	c.DescColor = p.DescColor
	if p.BorderRadius > 0 {
		c.BorderRadius = p.BorderRadius
	}
	if p.InputBorderRadius != nil {
		c.InputBorderRadius = intPtr(*p.InputBorderRadius)
	}
	if p.RowBorderRadius != nil {
		c.RowBorderRadius = intPtr(*p.RowBorderRadius)
	}
	if p.InputBorderWidth != nil {
		c.InputBorderWidth = *p.InputBorderWidth
	}
	if p.FontFamily != "" {
		c.FontFamily = p.FontFamily
	}
}

func Expressive() bool {
	return ColorPresets[Current.Theme].Expressive
}

var ColorPresets = map[string]ColorPreset{
	"dark": {
		BackgroundColor:  "30, 30, 40",
		BackgroundAlpha:  0.95,
		TextColor:        "white",
		SelectionColor:   "100, 150, 255",
		FocusBorderColor: "100, 150, 255",
		EntryBackground:  "rgba(255, 255, 255, 0.1)",
		DescColor:        "rgba(255, 255, 255, 0.6)",
	},
	"midnight": {
		BackgroundColor:  "8, 8, 12",
		BackgroundAlpha:  0.97,
		TextColor:        "white",
		SelectionColor:   "40, 55, 95",
		FocusBorderColor: "40, 55, 95",
		EntryBackground:  "rgba(255, 255, 255, 0.07)",
		DescColor:        "rgba(255, 255, 255, 0.5)",
	},
	"light": {
		BackgroundColor:  "245, 245, 248",
		BackgroundAlpha:  0.97,
		TextColor:        "#1c1c1e",
		SelectionColor:   "90, 140, 255",
		FocusBorderColor: "90, 140, 255",
		EntryBackground:  "rgba(0, 0, 0, 0.06)",
		DescColor:        "rgba(0, 0, 0, 0.55)",
	},
	"classic": {
		BackgroundColor:  "238, 232, 213",
		BackgroundAlpha:  0.97,
		TextColor:        "#073642",
		SelectionColor:   "38, 139, 210",
		FocusBorderColor: "38, 139, 210",
		EntryBackground:  "rgba(0, 0, 0, 0.05)",
		DescColor:        "rgba(7, 54, 66, 0.6)",
	},
	"edwin": {
		BackgroundColor:  "28, 25, 22",
		BackgroundAlpha:  0.97,
		TextColor:        "#fdf2d6",
		SelectionColor:   "208, 193, 180",
		FocusBorderColor: "245, 215, 140",
		EntryBackground:  "rgba(208, 193, 180, 0.2)",
		DescColor:        "rgba(253, 242, 214, 0.62)",
	},
	"paper": {
		BackgroundColor:  "245, 244, 239",
		BackgroundAlpha:  0.98,
		TextColor:        "#24211d",
		SelectionColor:   "190, 137, 87",
		FocusBorderColor: "126, 76, 40",
		EntryBackground:  "rgba(69, 57, 45, 0.08)",
		DescColor:        "rgba(69, 57, 45, 0.68)",
	},
	"lilac": {
		BackgroundColor:  "20, 18, 24",
		BackgroundAlpha:  0.97,
		TextColor:        "#e6e0e9",
		SelectionColor:   "207, 189, 254",
		FocusBorderColor: "207, 189, 254",
		EntryBackground:  "rgba(43, 41, 47, 0.92)",
		DescColor:        "rgba(202, 196, 207, 0.65)",
	},
	"shoji": {
		BackgroundColor:   "33, 31, 38",
		BackgroundAlpha:   0.98,
		TextColor:         "#e6e0e9",
		SelectionColor:    "208, 188, 255",
		FocusBorderColor:  "208, 188, 255",
		EntryBackground:   "#36343b",
		DescColor:         "#cac4d0",
		BorderRadius:      32,
		InputBorderRadius: intPtr(999),
		RowBorderRadius:   intPtr(18),
		InputBorderWidth:  intPtr(0),
		FontFamily:        `"Roboto Flex", "Roboto", "Google Sans", "Inter", sans-serif`,
		Expressive:        true,
	},
}

const ExpressiveCSS = `
	@define-color edwin-state-layer @edwin-text;
	@define-color edwin-secondary-container mix(@edwin-bg, @edwin-focus-border, 0.24);
	@define-color edwin-surface-high mix(@edwin-bg, @edwin-text, 0.06);
	@define-color edwin-on-primary mix(@edwin-focus-border, black, 0.72);

	@keyframes edwin-row-in {
		from { opacity: 0; margin-top: 14px; }
		to { opacity: 1; margin-top: 0; }
	}
	@keyframes edwin-badge-in {
		from { opacity: 0; }
		to { opacity: 1; }
	}

	#edwin-entry {
		min-height: 46px;
		padding-left: 20px;
		padding-right: 20px;
		caret-color: @edwin-focus-border;
		transition: background-color 200ms cubic-bezier(0.2, 0, 0, 1),
			box-shadow 300ms cubic-bezier(0.2, 0, 0, 1);
	}
	#edwin-entry:focus {
		border-color: transparent;
		box-shadow: none;
	}
	#edwin-entry:hover {
		background: mix(@edwin-entry-bg, @edwin-text, 0.04);
	}
	#edwin-entry selection {
		background: alpha(@edwin-focus-border, 0.35);
		color: @edwin-text;
	}
	#edwin-entry image {
		color: @edwin-desc-color;
		opacity: 1;
	}

	#edwin-row {
		margin: 1px 0;
		transition: background-color 180ms cubic-bezier(0.2, 0, 0, 1),
			border-radius 420ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	#edwin-row:hover,
	#edwin-row:focus {
		background: alpha(@edwin-state-layer, 0.08);
	}
	#edwin-row:active {
		background: alpha(@edwin-state-layer, 0.12);
	}
	#edwin-row:selected,
	#edwin-row:selected:hover,
	#edwin-row:selected:focus {
		background: @edwin-secondary-container;
		border-radius: 28px;
	}
	#edwin-row:selected:active {
		background: mix(@edwin-secondary-container, @edwin-text, 0.1);
	}
	#edwin-row:selected #edwin-title {
		font-weight: 600;
	}
	#edwin-row.edwin-enter {
		animation: edwin-row-in 360ms cubic-bezier(0.05, 0.7, 0.1, 1) both;
	}
	#edwin-row.edwin-enter-1 { animation-delay: 18ms; }
	#edwin-row.edwin-enter-2 { animation-delay: 36ms; }
	#edwin-row.edwin-enter-3 { animation-delay: 54ms; }
	#edwin-row.edwin-enter-4 { animation-delay: 72ms; }
	#edwin-row.edwin-enter-5 { animation-delay: 90ms; }
	#edwin-row.edwin-enter-6 { animation-delay: 108ms; }
	#edwin-row.edwin-enter-7 { animation-delay: 126ms; }

	#edwin-shortcut-badge {
		background: @edwin-surface-high;
		min-height: 22px;
		font-weight: 600;
		animation: edwin-badge-in 240ms cubic-bezier(0.2, 0, 0, 1);
		transition: background-color 200ms cubic-bezier(0.2, 0, 0, 1),
			color 200ms cubic-bezier(0.2, 0, 0, 1);
	}
	#edwin-row:selected #edwin-shortcut-badge {
		background: @edwin-focus-border;
		color: @edwin-on-primary;
	}

	scrollbar, scrollbar trough {
		background: transparent;
		border: none;
	}
	scrollbar slider {
		min-width: 4px;
		min-height: 4px;
		border-radius: 999px;
		border: none;
		background: alpha(@edwin-text, 0.24);
		transition: background-color 200ms cubic-bezier(0.2, 0, 0, 1),
			min-width 200ms cubic-bezier(0.2, 0, 0, 1);
	}
	scrollbar slider:hover {
		min-width: 6px;
		background: alpha(@edwin-text, 0.4);
	}

	#edwin-preview,
	#spotify-view {
		background: @edwin-surface-high;
		border-radius: 24px;
		padding: 16px;
	}
	#spotify-header {
		background: @edwin-secondary-container;
		border-radius: 20px;
	}
	#edwin-preview-image {
		border: none;
		border-radius: 16px;
		background: alpha(@edwin-text, 0.05);
	}
	#edwin-preview-toolbar button {
		background: @edwin-secondary-container;
		color: @edwin-text;
		border: none;
		box-shadow: none;
		border-radius: 999px;
		min-width: 32px;
		min-height: 32px;
		transition: background-color 160ms cubic-bezier(0.2, 0, 0, 1),
			border-radius 360ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	#edwin-preview-toolbar button:hover {
		background: mix(@edwin-secondary-container, @edwin-text, 0.08);
	}
	#edwin-preview-toolbar button:active {
		border-radius: 10px;
	}
	#spotify-title {
		color: @edwin-text;
	}
	#spotify-artist,
	#spotify-album {
		color: @edwin-desc-color;
	}
	#spotify-status {
		color: @edwin-focus-border;
	}
	#spotify-control {
		background: @edwin-secondary-container;
		color: @edwin-text;
		transition: background-color 160ms cubic-bezier(0.2, 0, 0, 1),
			border-radius 360ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	#spotify-control:hover {
		background: @edwin-focus-border;
		color: @edwin-on-primary;
	}
	#spotify-control:active {
		border-radius: 12px;
	}
	#spotify-list row {
		border-radius: 18px;
		transition: background-color 180ms cubic-bezier(0.2, 0, 0, 1),
			border-radius 420ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	#spotify-list row:hover {
		background: alpha(@edwin-state-layer, 0.08);
	}
	#spotify-list row:selected {
		background: @edwin-secondary-container;
		border-radius: 28px;
	}
`

const StaticThemeCSS = `
	@define-color edwin-white rgba(255, 255, 255, 1);
	@define-color edwin-white-08 rgba(255, 255, 255, 0.08);
	@define-color edwin-white-10 rgba(255, 255, 255, 0.1);
	@define-color edwin-white-14 rgba(255, 255, 255, 0.14);
	@define-color edwin-white-20 rgba(255, 255, 255, 0.2);
	@define-color edwin-white-50 rgba(255, 255, 255, 0.5);
	@define-color edwin-white-60 rgba(255, 255, 255, 0.6);
	@define-color edwin-white-70 rgba(255, 255, 255, 0.7);
	@define-color edwin-white-80 rgba(255, 255, 255, 0.8);
	@define-color edwin-black-20 rgba(0, 0, 0, 0.2);
	@define-color edwin-black-30 rgba(0, 0, 0, 0.3);
	@define-color edwin-black-92 rgba(0, 0, 0, 0.92);
	@define-color edwin-spotify-green #1DB954;
`
