package uiapp

import "github.com/egoist/mygo/ui"

type palette struct {
	cardBg     ui.Color
	subCardBg  ui.Color
	rowBg      ui.Color
	rowHover   ui.Color
	rowPress   ui.Color
	border     ui.Color
	divider    ui.Color
	imgBorder  ui.Color
	brandPink  ui.Color
	brandBlue  ui.Color
	primary    ui.Color
	primaryHov ui.Color
	primaryPrs ui.Color
	danger     ui.Color
	dangerHov  ui.Color
	dangerPrs  ui.Color
	textMain   ui.Color
	textMuted  ui.Color
	caret      ui.Color
	error      ui.Color
	success    ui.Color
	trackBg    ui.Color
	toggleBg   ui.Color
	toggleHov  ui.Color

	badgeMuxedBg ui.Color
	badgeMuxedFg ui.Color
	badgeVideoBg ui.Color
	badgeVideoFg ui.Color
	badgeAudioBg ui.Color
	badgeAudioFg ui.Color
	countBg      ui.Color

	onAccent ui.Color
}

var darkPalette = palette{
	cardBg:     ui.Hex("#121212"),
	subCardBg:  ui.Hex("#18181b"),
	rowBg:      ui.Hex("#121215"),
	rowHover:   ui.Hex("#1f222d"),
	rowPress:   ui.Hex("#162a4c"),
	border:     ui.Hex("#343030"),
	divider:    ui.Hex("#27272a"),
	imgBorder:  ui.Hex("#3c3a3a"),
	brandPink:  ui.Hex("#ff148d"),
	brandBlue:  ui.Hex("#3f85ff"),
	primary:    ui.Hex("#215cc2"),
	onAccent:   ui.Hex("#ffffff"),
	primaryHov: ui.Hex("#1c4ea6"),
	primaryPrs: ui.Hex("#162a4c"),
	danger:     ui.Hex("#b83232"),
	dangerHov:  ui.Hex("#9c2727"),
	dangerPrs:  ui.Hex("#781c1c"),
	textMain:   ui.Hex("#f3ebeb"),
	textMuted:  ui.Hex("#9aa5ce"),
	caret:      ui.Hex("#f3ebeb"),
	error:      ui.Hex("#e05d5d"),
	success:    ui.Hex("#9ece6a"),
	trackBg:    ui.Hex("#23242e"),
	toggleBg:   ui.Hex("#1f2028"),
	toggleHov:  ui.Hex("#2b2d3a"),

	badgeMuxedBg: ui.Hex("#163022"),
	badgeMuxedFg: ui.Hex("#7ee787"),
	badgeVideoBg: ui.Hex("#332611"),
	badgeVideoFg: ui.Hex("#f5a623"),
	badgeAudioBg: ui.Hex("#132642"),
	badgeAudioFg: ui.Hex("#6cb6ff"),
	countBg:      ui.Hex("#23242e"),
}

var lightPalette = palette{
	cardBg:     ui.Hex("#ffffff"),
	subCardBg:  ui.Hex("#f4f5f8"),
	rowBg:      ui.Hex("#ffffff"),
	rowHover:   ui.Hex("#eaedf5"),
	rowPress:   ui.Hex("#dbe4fb"),
	border:     ui.Hex("#d5d9e3"),
	divider:    ui.Hex("#e2e5ee"),
	imgBorder:  ui.Hex("#cfd4e0"),
	brandPink:  ui.Hex("#d90f76"),
	brandBlue:  ui.Hex("#1f64dc"),
	primary:    ui.Hex("#215cc2"),
	primaryHov: ui.Hex("#1a4ca3"),
	primaryPrs: ui.Hex("#143b80"),
	danger:     ui.Hex("#c93636"),
	onAccent:   ui.Hex("#ffffff"),
	dangerHov:  ui.Hex("#a82929"),
	dangerPrs:  ui.Hex("#821f1f"),
	textMain:   ui.Hex("#171923"),
	textMuted:  ui.Hex("#545b70"),
	caret:      ui.Hex("#171923"),
	error:      ui.Hex("#c53030"),
	success:    ui.Hex("#2f855a"),
	trackBg:    ui.Hex("#e2e5ee"),
	toggleBg:   ui.Hex("#eaedf5"),
	toggleHov:  ui.Hex("#dce1ee"),

	badgeMuxedBg: ui.Hex("#def7e7"),
	badgeMuxedFg: ui.Hex("#1b6b3a"),
	badgeVideoBg: ui.Hex("#fef1d6"),
	badgeVideoFg: ui.Hex("#9c6508"),
	badgeAudioBg: ui.Hex("#dcebff"),
	badgeAudioFg: ui.Hex("#1756a9"),
	countBg:      ui.Hex("#e2e5ee"),
}

func (a *App) pal() *palette {
	if a.darkMode {
		return &darkPalette
	}
	return &lightPalette
}
