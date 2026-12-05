package theme

import "github.com/egoist/mygo/ui"

// Built-in theme IDs.
const (
	IDDefault    = ""
	IDMatrix     = "matrix"
	IDClaude     = "claude"
	IDQoder      = "qoder"
	IDGrokBot    = "grokbot"
	IDCursor     = "cursor"
	IDPurpleGold = "purple-gold"
	IDPumpkin    = "pumpkin"
	IDWitchsBrew = "witchsbrew"
	IDBloodMoon  = "bloodmoon"
	IDGTAVI      = "gtavi"
	IDOneDarkPro = "one-dark-pro"
)

var (
	defaultLightPal = defaultLightPalette().derive()
	defaultDarkPal  = defaultDarkPalette().derive()
	matrixPal       = matrixPalette().derive()
	claudeLightPal  = claudeLightPalette().derive()
	claudeDarkPal   = claudeDarkPalette().derive()
	qoderLightPal   = qoderLightPalette().derive()
	qoderDarkPal    = qoderDarkPalette().derive()
	grokBotLightPal = grokBotLightPalette().derive()
	grokBotDarkPal  = grokBotDarkPalette().derive()
	cursorLightPal  = cursorLightPalette().derive()
	cursorDarkPal   = cursorDarkPalette().derive()
	purpleGoldPal   = purpleGoldPalette().derive()
	pumpkinPal      = pumpkinPalette().derive()
	witchsBrewPal   = witchsBrewPalette().derive()
	bloodMoonPal    = bloodMoonPalette().derive()
	gtaVIPal        = gtaVIPalette().derive()
	oneDarkProPal   = oneDarkProPalette().derive()
	oneLightPal     = oneLightPalette().derive()
)

func builtinInfos() []Info {
	return []Info{
		{ID: IDDefault, Name: "Duckcat", Description: "Default light and dark theme"},
		{ID: IDMatrix, Name: "The Matrix", Description: "Gunmetal chrome with phosphor green code", FixedAppearance: "dark"},
		{ID: IDClaude, Name: "Claude", Description: "Warm stone surfaces with terracotta accent"},
		{ID: IDQoder, Name: "Qoder", Description: "Forest green accents on crisp surfaces"},
		{ID: IDGrokBot, Name: "Grok Bot", Description: "Crisp monochrome with warm terminal code"},
		{ID: IDCursor, Name: "Cursor", Description: "Minimal monochrome with Nord blue accent"},
		{ID: IDPurpleGold, Name: "Purple Gold", Description: "Imperial deep purple set with gold leaf", FixedAppearance: "dark"},
		{ID: IDPumpkin, Name: "Jack-o'-Lantern", Description: "Candlelight orange over warm soot-black", FixedAppearance: "dark"},
		{ID: IDWitchsBrew, Name: "Witch's Brew", Description: "Plum-dark chrome with glowing potion green", FixedAppearance: "dark"},
		{ID: IDBloodMoon, Name: "Blood Moon", Description: "Crimson accents over deep velvet dark", FixedAppearance: "dark"},
		{ID: IDGTAVI, Name: "GTA VI", Description: "Graphite HUD with mission gold accents", FixedAppearance: "dark"},
		{ID: IDOneDarkPro, Name: "One Dark Pro", Description: "One Dark Pro and One Light companion theme"},
	}
}

func builtinFixedAppearance(id string) string {
	switch id {
	case IDMatrix, IDPurpleGold, "purplegold", IDPumpkin, IDWitchsBrew, IDBloodMoon, IDGTAVI:
		return "dark"
	}
	return ""
}

func builtinPalette(id string, dark bool) (*Palette, bool) {
	switch id {
	case IDDefault, "duckcat", "mayoi":
		if dark {
			return defaultDarkPal, true
		}
		return defaultLightPal, true
	case IDMatrix:
		return matrixPal, true
	case IDClaude:
		if dark {
			return claudeDarkPal, true
		}
		return claudeLightPal, true
	case IDQoder:
		if dark {
			return qoderDarkPal, true
		}
		return qoderLightPal, true
	case IDGrokBot:
		if dark {
			return grokBotDarkPal, true
		}
		return grokBotLightPal, true
	case IDCursor:
		if dark {
			return cursorDarkPal, true
		}
		return cursorLightPal, true
	case IDPurpleGold, "purplegold":
		return purpleGoldPal, true
	case IDPumpkin:
		return pumpkinPal, true
	case IDWitchsBrew:
		return witchsBrewPal, true
	case IDBloodMoon:
		return bloodMoonPal, true
	case IDGTAVI:
		return gtaVIPal, true
	case IDOneDarkPro:
		if dark {
			return oneDarkProPal, true
		}
		return oneLightPal, true
	case "one-light":
		return oneLightPal, true
	}
	return nil, false
}

func defaultDarkPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#18181d"),
		Chrome:         ui.Hex("#131317"),
		Panel:          ui.Hex("#151519"),
		Border:         ui.Hex("#26262e"),
		Hover:          ui.RGBA(255, 255, 255, 0.045),
		Active:         ui.RGBA(139, 124, 246, 0.16),
		Text:           ui.Hex("#d6d6de"),
		Muted:          ui.Hex("#8c8c99"),
		Faint:          ui.Hex("#666672"),
		Accent:         ui.Hex("#8b7cf6"),
		AccentDim:      ui.RGBA(139, 124, 246, 0.55),
		Line:           ui.RGBA(255, 255, 255, 0.035),
		Selection:      ui.RGBA(139, 124, 246, 0.30),
		Gutter:         ui.Hex("#62626e"),
		GutterNow:      ui.Hex("#b9b9c6"),
		Status:         ui.Hex("#131317"),
		StatusFg:       ui.Hex("#8c8c99"),
		Modified:       ui.Hex("#e8b86d"),
		Danger:         ui.Hex("#f0718b"),
		Match:          ui.RGBA(232, 184, 109, 0.20),
		MatchNow:       ui.RGBA(232, 184, 109, 0.38),
		MatchRing:      ui.RGBA(232, 184, 109, 0.85),
		Guide:          ui.RGBA(255, 255, 255, 0.065),
		GuideNow:       ui.RGBA(255, 255, 255, 0.22),
		Bracket:        ui.RGBA(255, 255, 255, 0.30),
		Word:           ui.RGBA(255, 255, 255, 0.075),
		Shadow:         ui.RGBA(0, 0, 0, 0.35),
		Added:          ui.Hex("#4fa86d"),
		Changed:        ui.Hex("#5a8ee0"),
		Removed:        ui.Hex("#e0607e"),
		Fill:           ui.Hex("#7260e3"),
		FillText:       ui.Hex("#ffffff"),
		DangerFill:     ui.Hex("#bb3253"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#202027"),
		SurfaceHover:   ui.Hex("#272730"),
		SurfacePressed: ui.Hex("#2e2e38"),
		Scrollbar:      ui.RGBA(255, 255, 255, 0.16),
		Inverse:        ui.Hex("#2b2b34"),
		InverseText:    ui.Hex("#e6e6ee"),
		Ansi: [16]ui.Color{
			ui.Hex("#2a2a33"), ui.Hex("#f0718b"), ui.Hex("#a9d48f"), ui.Hex("#e8c482"),
			ui.Hex("#8fb4ff"), ui.Hex("#b99cf7"), ui.Hex("#7dcfe0"), ui.Hex("#d6d6de"),
			ui.Hex("#5a5a66"), ui.Hex("#ff8fa5"), ui.Hex("#bfe6a5"), ui.Hex("#f5d699"),
			ui.Hex("#a9c6ff"), ui.Hex("#cdb5fa"), ui.Hex("#9ee0ee"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#b99cf7")
	p.Syntax[SyntaxType] = ui.Hex("#7dcfe0")
	p.Syntax[SyntaxFunction] = ui.Hex("#8fb4ff")
	p.Syntax[SyntaxString] = ui.Hex("#a9d48f")
	p.Syntax[SyntaxNumber] = ui.Hex("#f2a679")
	p.Syntax[SyntaxComment] = ui.Hex("#747481")
	p.Syntax[SyntaxOperator] = ui.Hex("#a0a5b8")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#8a8e9e")
	p.Syntax[SyntaxConstant] = ui.Hex("#f2a679")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#e8c482")
	p.Syntax[SyntaxTag] = ui.Hex("#f590a8")
	p.Syntax[SyntaxAttribute] = ui.Hex("#e8c482")
	p.Syntax[SyntaxVariable] = ui.Hex("#e2e2ea")
	p.Syntax[SyntaxHeading] = ui.Hex("#8fb4ff")
	p.Syntax[SyntaxDeleted] = ui.Hex("#f0718b")
	p.Syntax[SyntaxInserted] = ui.Hex("#a9d48f")
	return p
}

func defaultLightPalette() *Palette {
	p := &Palette{
		Editor:         ui.Hex("#fcfcfd"),
		Chrome:         ui.Hex("#f4f4f7"),
		Panel:          ui.Hex("#f8f8fa"),
		Border:         ui.Hex("#e4e4ea"),
		Hover:          ui.RGBA(0, 0, 0, 0.04),
		Active:         ui.RGBA(109, 91, 208, 0.12),
		Text:           ui.Hex("#2a2a33"),
		Muted:          ui.Hex("#6c6c79"),
		Faint:          ui.Hex("#8e8e9a"),
		Accent:         ui.Hex("#6d5bd0"),
		AccentDim:      ui.RGBA(109, 91, 208, 0.5),
		Line:           ui.RGBA(0, 0, 0, 0.03),
		Selection:      ui.RGBA(109, 91, 208, 0.20),
		Gutter:         ui.Hex("#93939f"),
		GutterNow:      ui.Hex("#4a4a55"),
		Status:         ui.Hex("#f4f4f7"),
		StatusFg:       ui.Hex("#6c6c79"),
		Modified:       ui.Hex("#c4862a"),
		Danger:         ui.Hex("#d0365a"),
		Match:          ui.RGBA(230, 160, 40, 0.22),
		MatchNow:       ui.RGBA(230, 160, 40, 0.42),
		MatchRing:      ui.RGBA(196, 120, 20, 0.9),
		Guide:          ui.RGBA(0, 0, 0, 0.07),
		GuideNow:       ui.RGBA(0, 0, 0, 0.24),
		Bracket:        ui.RGBA(0, 0, 0, 0.28),
		Word:           ui.RGBA(0, 0, 0, 0.065),
		Shadow:         ui.RGBA(0, 0, 0, 0.12),
		Added:          ui.Hex("#3fa363"),
		Changed:        ui.Hex("#4a7fd4"),
		Removed:        ui.Hex("#d6456a"),
		Fill:           ui.Hex("#6d5bd0"),
		FillText:       ui.Hex("#ffffff"),
		DangerFill:     ui.Hex("#d0365a"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#ffffff"),
		SurfaceHover:   ui.Hex("#f2f2f6"),
		SurfacePressed: ui.Hex("#eaeaf0"),
		Scrollbar:      ui.RGBA(0, 0, 0, 0.18),
		Ansi: [16]ui.Color{
			ui.Hex("#2a2a33"), ui.Hex("#c8264f"), ui.Hex("#3d8a28"), ui.Hex("#a86a0c"),
			ui.Hex("#2a5bd7"), ui.Hex("#7c3bd6"), ui.Hex("#0b7c99"), ui.Hex("#a3a3ae"),
			ui.Hex("#6c6c79"), ui.Hex("#e0405f"), ui.Hex("#4fa63a"), ui.Hex("#c4862a"),
			ui.Hex("#4a78e8"), ui.Hex("#9558e8"), ui.Hex("#1a9cbd"), ui.Hex("#d6d6de"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#7c3bd6")
	p.Syntax[SyntaxType] = ui.Hex("#0b7c99")
	p.Syntax[SyntaxFunction] = ui.Hex("#2a5bd7")
	p.Syntax[SyntaxString] = ui.Hex("#3d8a28")
	p.Syntax[SyntaxNumber] = ui.Hex("#c2571a")
	p.Syntax[SyntaxComment] = ui.Hex("#868692")
	p.Syntax[SyntaxOperator] = ui.Hex("#555a6b")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#6c6f80")
	p.Syntax[SyntaxConstant] = ui.Hex("#c2571a")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#a86a0c")
	p.Syntax[SyntaxTag] = ui.Hex("#c8264f")
	p.Syntax[SyntaxAttribute] = ui.Hex("#a86a0c")
	p.Syntax[SyntaxVariable] = ui.Hex("#2a2a33")
	p.Syntax[SyntaxHeading] = ui.Hex("#2a5bd7")
	p.Syntax[SyntaxDeleted] = ui.Hex("#c8264f")
	p.Syntax[SyntaxInserted] = ui.Hex("#3d8a28")
	return p
}

func oneDarkProPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#282c34"),
		Chrome:         ui.Hex("#21252b"),
		Panel:          ui.Hex("#21252b"),
		Strip:          ui.Hex("#21252b"),
		Border:         ui.Hex("#181a1f"),
		Hover:          ui.Hex("#2c313a"),
		Active:         ui.Hex("#2c313a"),
		Text:           ui.Hex("#abb2bf"),
		Muted:          ui.Hex("#7f848e"),
		Faint:          ui.Hex("#6b717d"),
		Accent:         ui.Hex("#61afef"),
		AccentDim:      ui.Hex("#61afef").Alpha(float32(0x80) / 255),
		Fill:           ui.Hex("#404754"),
		FillText:       ui.Hex("#d7dae0"),
		DangerFill:     ui.Hex("#c24038"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#1d1f23"),
		SurfaceHover:   ui.Hex("#323842"),
		SurfacePressed: ui.Hex("#323842"),
		Scrollbar:      ui.Hex("#4e5666").Alpha(float32(0x60) / 255),
		Inverse:        ui.Hex("#21252b"),
		InverseText:    ui.Hex("#abb2bf"),
		Line:           ui.Hex("#2c313c"),
		Selection:      ui.Hex("#677696").Alpha(float32(0x60) / 255),
		Gutter:         ui.Hex("#495162"),
		GutterNow:      ui.Hex("#abb2bf"),
		Status:         ui.Hex("#21252b"),
		StatusFg:       ui.Hex("#9da5b4"),
		Modified:       ui.Hex("#d19a66"),
		Danger:         ui.Hex("#c24038"),
		Match:          ui.Hex("#ffffff").Alpha(float32(0x22) / 255),
		MatchNow:       ui.Hex("#d19a66").Alpha(float32(0x44) / 255),
		MatchRing:      ui.Hex("#ffffff").Alpha(float32(0x5a) / 255),
		Guide:          ui.Hex("#3b4048"),
		GuideNow:       ui.Hex("#c8c8c8").Alpha(float32(0x59) / 255),
		Bracket:        ui.Hex("#515a6b"),
		Word:           ui.Hex("#d2e0ff").Alpha(float32(0x2f) / 255),
		Shadow:         ui.Hex("#23252c"),
		Added:          ui.Hex("#109868"),
		Changed:        ui.Hex("#948B60"),
		Removed:        ui.Hex("#9A353D"),
		Ansi: [16]ui.Color{
			ui.Hex("#3f4451"), ui.Hex("#e05561"), ui.Hex("#8cc265"), ui.Hex("#d18f52"),
			ui.Hex("#4aa5f0"), ui.Hex("#c162de"), ui.Hex("#42b3c2"), ui.Hex("#d7dae0"),
			ui.Hex("#4f5666"), ui.Hex("#ff616e"), ui.Hex("#a5e075"), ui.Hex("#f0a45d"),
			ui.Hex("#4dc4ff"), ui.Hex("#de73ff"), ui.Hex("#4cd1e0"), ui.Hex("#e6e6e6"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#abb2bf")
	p.Syntax[SyntaxKeyword] = ui.Hex("#c678dd")
	p.Syntax[SyntaxType] = ui.Hex("#e5c07b")
	p.Syntax[SyntaxFunction] = ui.Hex("#61afef")
	p.Syntax[SyntaxString] = ui.Hex("#98c379")
	p.Syntax[SyntaxNumber] = ui.Hex("#d19a66")
	p.Syntax[SyntaxComment] = ui.Hex("#5c6370")
	p.Syntax[SyntaxOperator] = ui.Hex("#abb2bf")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#abb2bf")
	p.Syntax[SyntaxConstant] = ui.Hex("#d19a66")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#56b6c2")
	p.Syntax[SyntaxTag] = ui.Hex("#e06c75")
	p.Syntax[SyntaxAttribute] = ui.Hex("#d19a66")
	p.Syntax[SyntaxVariable] = ui.Hex("#e06c75")
	p.Syntax[SyntaxHeading] = ui.Hex("#e06c75")
	p.Syntax[SyntaxDeleted] = ui.Hex("#e06c75")
	p.Syntax[SyntaxInserted] = ui.Hex("#98c379")
	return p
}

func oneLightPalette() *Palette {
	p := &Palette{
		Dark:           false,
		Editor:         ui.Hex("#fafafa"),
		Chrome:         ui.Hex("#f0f0f0"),
		Panel:          ui.Hex("#f0f0f0"),
		Strip:          ui.Hex("#f0f0f0"),
		Border:         ui.Hex("#d4d4d4"),
		Hover:          ui.Hex("#e8e8e8"),
		Active:         ui.Hex("#dce6f5"),
		Text:           ui.Hex("#383a42"),
		Muted:          ui.Hex("#696c77"),
		Faint:          ui.Hex("#8a8d96"),
		Accent:         ui.Hex("#4078f2"),
		AccentDim:      ui.Hex("#4078f2").Alpha(float32(0x80) / 255),
		Fill:           ui.Hex("#315fc4"),
		FillText:       ui.Hex("#ffffff"),
		DangerFill:     ui.Hex("#ca1243"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#ffffff"),
		SurfaceHover:   ui.Hex("#e9edf4"),
		SurfacePressed: ui.Hex("#dce3ef"),
		Scrollbar:      ui.Hex("#383a42").Alpha(float32(0x33) / 255),
		Inverse:        ui.Hex("#ffffff"),
		InverseText:    ui.Hex("#383a42"),
		Line:           ui.Hex("#f0f0f0"),
		Selection:      ui.Hex("#4078f2").Alpha(float32(0x33) / 255),
		Gutter:         ui.Hex("#9d9d9f"),
		GutterNow:      ui.Hex("#383a42"),
		Status:         ui.Hex("#f0f0f0"),
		StatusFg:       ui.Hex("#696c77"),
		Modified:       ui.Hex("#986801"),
		Danger:         ui.Hex("#ca1243"),
		Match:          ui.Hex("#c18401").Alpha(float32(0x26) / 255),
		MatchNow:       ui.Hex("#c18401").Alpha(float32(0x4d) / 255),
		MatchRing:      ui.Hex("#986801"),
		Guide:          ui.Hex("#383a42").Alpha(float32(0x26) / 255),
		GuideNow:       ui.Hex("#383a42").Alpha(float32(0x59) / 255),
		Bracket:        ui.Hex("#4078f2"),
		Word:           ui.Hex("#4078f2").Alpha(float32(0x1a) / 255),
		Shadow:         ui.Hex("#000000").Alpha(float32(0x26) / 255),
		Added:          ui.Hex("#388a34"),
		Changed:        ui.Hex("#4078f2"),
		Removed:        ui.Hex("#ca1243"),
		Ansi: [16]ui.Color{
			ui.Hex("#383a42"), ui.Hex("#ca1243"), ui.Hex("#388a34"), ui.Hex("#986801"),
			ui.Hex("#4078f2"), ui.Hex("#a626a4"), ui.Hex("#0184bc"), ui.Hex("#d4d4d4"),
			ui.Hex("#696c77"), ui.Hex("#e45649"), ui.Hex("#50a14f"), ui.Hex("#c18401"),
			ui.Hex("#526fff"), ui.Hex("#b53db3"), ui.Hex("#0098c7"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#383a42")
	p.Syntax[SyntaxKeyword] = ui.Hex("#a626a4")
	p.Syntax[SyntaxType] = ui.Hex("#c18401")
	p.Syntax[SyntaxFunction] = ui.Hex("#4078f2")
	p.Syntax[SyntaxString] = ui.Hex("#50a14f")
	p.Syntax[SyntaxNumber] = ui.Hex("#986801")
	p.Syntax[SyntaxComment] = ui.Hex("#a0a1a7")
	p.Syntax[SyntaxOperator] = ui.Hex("#383a42")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#383a42")
	p.Syntax[SyntaxConstant] = ui.Hex("#986801")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#0184bc")
	p.Syntax[SyntaxTag] = ui.Hex("#e45649")
	p.Syntax[SyntaxAttribute] = ui.Hex("#986801")
	p.Syntax[SyntaxVariable] = ui.Hex("#e45649")
	p.Syntax[SyntaxHeading] = ui.Hex("#e45649")
	p.Syntax[SyntaxDeleted] = ui.Hex("#e45649")
	p.Syntax[SyntaxInserted] = ui.Hex("#50a14f")
	return p
}

func claudeDarkPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Mono:           true,
		Editor:         ui.Hex("#1a1917"),
		Chrome:         ui.Hex("#141312"),
		Panel:          ui.Hex("#171615"),
		Border:         ui.Hex("#34322f"),
		Hover:          ui.RGBA(255, 245, 230, 0.05),
		Active:         ui.RGBA(177, 185, 249, 0.14),
		Text:           ui.Hex("#ecebe6"),
		Muted:          ui.Hex("#9a9893"),
		Faint:          ui.Hex("#6b6964"),
		Accent:         ui.Hex("#d77757"),
		AccentDim:      ui.RGBA(215, 119, 87, 0.55),
		Line:           ui.RGBA(255, 245, 230, 0.035),
		Selection:      ui.RGBA(177, 185, 249, 0.24),
		Gutter:         ui.Hex("#5c5a55"),
		GutterNow:      ui.Hex("#d77757"),
		Status:         ui.Hex("#141312"),
		StatusFg:       ui.Hex("#9a9893"),
		Modified:       ui.Hex("#f2c14e"),
		Danger:         ui.Hex("#ff6b80"),
		Match:          ui.RGBA(242, 193, 78, 0.20),
		MatchNow:       ui.RGBA(242, 193, 78, 0.38),
		MatchRing:      ui.RGBA(242, 193, 78, 0.85),
		Guide:          ui.RGBA(255, 245, 230, 0.065),
		GuideNow:       ui.RGBA(255, 245, 230, 0.22),
		Bracket:        ui.RGBA(255, 245, 230, 0.30),
		Word:           ui.RGBA(255, 245, 230, 0.075),
		Shadow:         ui.RGBA(0, 0, 0, 0.45),
		Added:          ui.Hex("#4eba65"),
		Changed:        ui.Hex("#b1b9f9"),
		Removed:        ui.Hex("#ff6b80"),
		Fill:           ui.Hex("#d77757"),
		FillText:       ui.Hex("#141413"),
		DangerFill:     ui.Hex("#ff6b80"),
		DangerText:     ui.Hex("#141413"),
		Surface:        ui.Hex("#201f1d"),
		SurfaceHover:   ui.Hex("#272523"),
		SurfacePressed: ui.Hex("#2e2c29"),
		Scrollbar:      ui.RGBA(255, 245, 230, 0.16),
		Inverse:        ui.Hex("#2c2a27"),
		InverseText:    ui.Hex("#f0eee6"),
		Ansi: [16]ui.Color{
			ui.Hex("#34322f"), ui.Hex("#ff6b80"), ui.Hex("#4eba65"), ui.Hex("#f2c14e"),
			ui.Hex("#6a9fe0"), ui.Hex("#fd5db1"), ui.Hex("#5fb3a6"), ui.Hex("#c9c8c3"),
			ui.Hex("#62605b"), ui.Hex("#ff8a9b"), ui.Hex("#6fd685"), ui.Hex("#ffd451"),
			ui.Hex("#8db8f0"), ui.Hex("#ff85c6"), ui.Hex("#7fcfc2"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#b1b9f9")
	p.Syntax[SyntaxType] = ui.Hex("#5fb3a6")
	p.Syntax[SyntaxFunction] = ui.Hex("#f0a585")
	p.Syntax[SyntaxString] = ui.Hex("#8fcf8f")
	p.Syntax[SyntaxNumber] = ui.Hex("#f2c55c")
	p.Syntax[SyntaxComment] = ui.Hex("#7a7873")
	p.Syntax[SyntaxOperator] = ui.Hex("#9a9893")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#7f7d78")
	p.Syntax[SyntaxConstant] = ui.Hex("#f2c55c")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#af87ff")
	p.Syntax[SyntaxTag] = ui.Hex("#fd5db1")
	p.Syntax[SyntaxAttribute] = ui.Hex("#f2c55c")
	p.Syntax[SyntaxVariable] = ui.Hex("#ecebe6")
	p.Syntax[SyntaxHeading] = p.Accent
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func claudeLightPalette() *Palette {
	p := &Palette{
		Mono:           true,
		Editor:         ui.Hex("#fdfcfa"),
		Chrome:         ui.Hex("#f5f4f1"),
		Panel:          ui.Hex("#f9f8f6"),
		Border:         ui.Hex("#dcdad4"),
		Hover:          ui.RGBA(26, 25, 24, 0.045),
		Active:         ui.RGBA(87, 105, 247, 0.11),
		Text:           ui.Hex("#1a1918"),
		Muted:          ui.Hex("#66645f"),
		Faint:          ui.Hex("#8a8882"),
		Accent:         ui.Hex("#c4613f"),
		AccentDim:      ui.RGBA(196, 97, 63, 0.5),
		Line:           ui.RGBA(26, 25, 24, 0.03),
		Selection:      ui.RGBA(87, 105, 247, 0.16),
		Gutter:         ui.Hex("#a9a7a1"),
		GutterNow:      ui.Hex("#b65a3c"),
		Status:         ui.Hex("#f5f4f1"),
		StatusFg:       ui.Hex("#66645f"),
		Modified:       ui.Hex("#966c1e"),
		Danger:         ui.Hex("#ab2b3f"),
		Match:          ui.RGBA(212, 162, 64, 0.24),
		MatchNow:       ui.RGBA(212, 162, 64, 0.44),
		MatchRing:      ui.RGBA(150, 108, 30, 0.9),
		Guide:          ui.RGBA(26, 25, 24, 0.075),
		GuideNow:       ui.RGBA(26, 25, 24, 0.24),
		Bracket:        ui.RGBA(26, 25, 24, 0.28),
		Word:           ui.RGBA(26, 25, 24, 0.065),
		Shadow:         ui.RGBA(40, 30, 20, 0.14),
		Added:          ui.Hex("#2c7a39"),
		Changed:        ui.Hex("#5769f7"),
		Removed:        ui.Hex("#c8374f"),
		Fill:           ui.Hex("#d77757"),
		FillHover:      ui.Hex("#d77757").Mix(colorBlack, 0.08),
		FillPressed:    ui.Hex("#d77757").Mix(colorBlack, 0.16),
		FillText:       ui.Hex("#1a1918"),
		DangerFill:     ui.Hex("#ab2b3f"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#ffffff"),
		SurfaceHover:   ui.Hex("#f4f3ef"),
		SurfacePressed: ui.Hex("#ebe9e4"),
		Scrollbar:      ui.RGBA(26, 25, 24, 0.18),
		Ansi: [16]ui.Color{
			ui.Hex("#1a1918"), ui.Hex("#ab2b3f"), ui.Hex("#2c7a39"), ui.Hex("#966c1e"),
			ui.Hex("#3a63c8"), ui.Hex("#c8207c"), ui.Hex("#0f6e6e"), ui.Hex("#86847e"),
			ui.Hex("#66645f"), ui.Hex("#c8374f"), ui.Hex("#3c9a4c"), ui.Hex("#b08428"),
			ui.Hex("#5769f7"), ui.Hex("#e0409a"), ui.Hex("#1f8a8a"), ui.Hex("#4a4843"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#4c5ee0")
	p.Syntax[SyntaxType] = ui.Hex("#0f6e6e")
	p.Syntax[SyntaxFunction] = ui.Hex("#b0532f")
	p.Syntax[SyntaxString] = ui.Hex("#2c7a39")
	p.Syntax[SyntaxNumber] = ui.Hex("#966c1e")
	p.Syntax[SyntaxComment] = ui.Hex("#87857f")
	p.Syntax[SyntaxOperator] = ui.Hex("#66645f")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#83817b")
	p.Syntax[SyntaxConstant] = ui.Hex("#966c1e")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#7a4fe0")
	p.Syntax[SyntaxTag] = ui.Hex("#c8207c")
	p.Syntax[SyntaxAttribute] = ui.Hex("#966c1e")
	p.Syntax[SyntaxVariable] = ui.Hex("#1a1918")
	p.Syntax[SyntaxHeading] = p.Accent
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func cursorDarkPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#181818"),
		Chrome:         ui.Hex("#141414"),
		Panel:          ui.Hex("#141414"),
		Border:         ui.Hex("#242424"),
		Hover:          ui.RGBA(240, 240, 240, 0.067),
		Active:         ui.RGBA(240, 240, 240, 0.118),
		Text:           ui.Hex("#f0f0f0"),
		Muted:          ui.Hex("#989898"),
		Faint:          ui.Hex("#636363"),
		Accent:         ui.Hex("#81a1c1"),
		AccentDim:      ui.RGBA(129, 161, 193, 0.55),
		Line:           ui.RGBA(240, 240, 240, 0.065),
		Selection:      ui.RGBA(64, 64, 64, 0.6),
		Gutter:         ui.Hex("#666666"),
		GutterNow:      ui.Hex("#f0f0f0"),
		Status:         ui.Hex("#141414"),
		StatusFg:       ui.Hex("#989898"),
		Modified:       ui.Hex("#f1b467"),
		Danger:         ui.Hex("#e34671"),
		Match:          ui.RGBA(136, 192, 208, 0.27),
		MatchNow:       ui.RGBA(136, 192, 208, 0.40),
		MatchRing:      ui.RGBA(136, 192, 208, 0.85),
		Guide:          ui.RGBA(240, 240, 240, 0.075),
		GuideNow:       ui.RGBA(240, 240, 240, 0.19),
		Bracket:        ui.RGBA(240, 240, 240, 0.30),
		Word:           ui.RGBA(240, 240, 240, 0.118),
		Shadow:         ui.RGBA(0, 0, 0, 0.4),
		Added:          ui.Hex("#3fa266"),
		Changed:        ui.Hex("#d2943e"),
		Removed:        ui.Hex("#e34671"),
		Fill:           ui.Hex("#81a1c1"),
		FillHover:      ui.Hex("#87a6c4"),
		FillPressed:    ui.Hex("#81a1c1").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#191c22"),
		DangerFill:     ui.Hex("#fc6b83"),
		DangerText:     ui.Hex("#191c22"),
		Surface:        ui.Hex("#1d1d1d"),
		SurfaceHover:   ui.Hex("#242424"),
		SurfacePressed: ui.Hex("#2c2c2c"),
		Scrollbar:      ui.RGBA(240, 240, 240, 0.14),
		Inverse:        ui.Hex("#2a2a2a"),
		InverseText:    ui.Hex("#f0f0f0"),
		Ansi: [16]ui.Color{
			ui.Hex("#242424"), ui.Hex("#fc6b83"), ui.Hex("#3fa266"), ui.Hex("#d2943e"),
			ui.Hex("#81a1c1"), ui.Hex("#b48ead"), ui.Hex("#88c0d0"), ui.Hex("#f0f0f0"),
			ui.Hex("#9a9a9a"), ui.Hex("#fc6b83"), ui.Hex("#70b489"), ui.Hex("#f1b467"),
			ui.Hex("#87a6c4"), ui.Hex("#b48ead"), ui.Hex("#88c0d0"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#d6d6dd")
	p.Syntax[SyntaxKeyword] = ui.Hex("#82d2ce")
	p.Syntax[SyntaxType] = ui.Hex("#87c3ff")
	p.Syntax[SyntaxFunction] = ui.Hex("#efb080")
	p.Syntax[SyntaxString] = ui.Hex("#e394dc")
	p.Syntax[SyntaxNumber] = ui.Hex("#ebc88d")
	p.Syntax[SyntaxComment] = ui.Hex("#9a9a9a")
	p.Syntax[SyntaxOperator] = ui.Hex("#d6d6dd")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#a4a4a4")
	p.Syntax[SyntaxConstant] = ui.Hex("#82d2ce")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#82d2ce")
	p.Syntax[SyntaxTag] = ui.Hex("#87c3ff")
	p.Syntax[SyntaxAttribute] = ui.Hex("#aaa0fa")
	p.Syntax[SyntaxVariable] = ui.Hex("#d6d6dd")
	p.Syntax[SyntaxHeading] = ui.Hex("#aaa0fa")
	p.Syntax[SyntaxDeleted] = ui.Hex("#fc6b83")
	p.Syntax[SyntaxInserted] = ui.Hex("#70b489")
	return p
}

func cursorLightPalette() *Palette {
	p := &Palette{
		Editor:         ui.Hex("#fcfcfc"),
		Chrome:         ui.Hex("#f3f3f3"),
		Panel:          ui.Hex("#f3f3f3"),
		Border:         ui.Hex("#e2e2e2"),
		Hover:          ui.RGBA(20, 20, 20, 0.078),
		Active:         ui.RGBA(20, 20, 20, 0.141),
		Text:           ui.Hex("#141414"),
		Muted:          ui.Hex("#6d6d6d"),
		Faint:          ui.Hex("#848484"),
		Accent:         ui.Hex("#2778c1"),
		AccentDim:      ui.RGBA(39, 120, 193, 0.5),
		Line:           ui.RGBA(20, 20, 20, 0.078),
		Selection:      ui.RGBA(20, 20, 20, 0.12),
		Gutter:         ui.Hex("#a8a8a8"),
		GutterNow:      ui.Hex("#505050"),
		Status:         ui.Hex("#f3f3f3"),
		StatusFg:       ui.Hex("#6d6d6d"),
		Modified:       ui.Hex("#a46700"),
		Danger:         ui.Hex("#be1744"),
		Match:          ui.RGBA(59, 126, 132, 0.141),
		MatchNow:       ui.RGBA(59, 126, 132, 0.239),
		MatchRing:      ui.RGBA(59, 126, 132, 0.9),
		Guide:          ui.RGBA(20, 20, 20, 0.08),
		GuideNow:       ui.RGBA(20, 20, 20, 0.2),
		Bracket:        ui.RGBA(20, 20, 20, 0.28),
		Word:           ui.RGBA(20, 20, 20, 0.141),
		Shadow:         ui.RGBA(20, 20, 20, 0.14),
		Added:          ui.Hex("#007041"),
		Changed:        ui.Hex("#a46700"),
		Removed:        ui.Hex("#be1744"),
		Fill:           ui.Hex("#2778c1"),
		FillHover:      ui.Hex("#246aab"),
		FillPressed:    ui.Hex("#2778c1").Mix(colorBlack, 0.22),
		FillText:       ui.Hex("#fcfcfc"),
		DangerFill:     ui.Hex("#be1744"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#fcfcfc"),
		SurfaceHover:   ui.Hex("#ededed"),
		SurfacePressed: ui.Hex("#e3e3e3"),
		Scrollbar:      ui.RGBA(20, 20, 20, 0.16),
		Ansi: [16]ui.Color{
			ui.Hex("#141414"), ui.Hex("#be1744"), ui.Hex("#007041"), ui.Hex("#8b5700"),
			ui.Hex("#0064b0"), ui.Hex("#92156a"), ui.Hex("#176c74"), ui.Hex("#a8a8a8"),
			ui.Hex("#505050"), ui.Hex("#ce405b"), ui.Hex("#00854c"), ui.Hex("#a46700"),
			ui.Hex("#2778c1"), ui.Hex("#b54e90"), ui.Hex("#3b7e84"), ui.Hex("#d4d4d4"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#a30034")
	p.Syntax[SyntaxType] = ui.Hex("#005293")
	p.Syntax[SyntaxFunction] = ui.Hex("#cd4500")
	p.Syntax[SyntaxString] = ui.Hex("#7565cc")
	p.Syntax[SyntaxNumber] = ui.Hex("#92156a")
	p.Syntax[SyntaxComment] = ui.Hex("#717171")
	p.Syntax[SyntaxOperator] = p.Text
	p.Syntax[SyntaxPunctuation] = ui.Hex("#505050")
	p.Syntax[SyntaxConstant] = ui.Hex("#005293")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#3b7e84")
	p.Syntax[SyntaxTag] = ui.Hex("#007041")
	p.Syntax[SyntaxAttribute] = ui.Hex("#481b9c")
	p.Syntax[SyntaxVariable] = p.Text
	p.Syntax[SyntaxHeading] = ui.Hex("#005293")
	p.Syntax[SyntaxDeleted] = ui.Hex("#a30034")
	p.Syntax[SyntaxInserted] = ui.Hex("#007041")
	return p
}

func qoderDarkPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#191b1a"),
		Chrome:         ui.Hex("#242624"),
		Panel:          ui.Hex("#191b1a"),
		Strip:          ui.Hex("#191b1a"),
		Border:         ui.Hex("#363c37"),
		Hover:          ui.RGBA(220, 240, 225, 0.05),
		Active:         ui.RGBA(77, 156, 97, 0.2),
		Text:           ui.Hex("#d9dcd9"),
		Muted:          ui.Hex("#949d96"),
		Faint:          ui.Hex("#6b736d"),
		Accent:         ui.Hex("#8ee5a1"),
		AccentDim:      ui.RGBA(142, 229, 161, 0.5),
		Line:           ui.RGBA(220, 240, 225, 0.035),
		Selection:      ui.RGBA(77, 156, 97, 0.32),
		Gutter:         ui.Hex("#646d66"),
		GutterNow:      ui.Hex("#b3bab4"),
		Status:         ui.Hex("#242624"),
		StatusFg:       ui.Hex("#949d96"),
		Modified:       ui.Hex("#faad14"),
		Danger:         ui.Hex("#ff6b70"),
		Match:          ui.RGBA(250, 173, 20, 0.20),
		MatchNow:       ui.RGBA(250, 173, 20, 0.38),
		MatchRing:      ui.RGBA(250, 173, 20, 0.85),
		Guide:          ui.RGBA(220, 240, 225, 0.065),
		GuideNow:       ui.RGBA(220, 240, 225, 0.22),
		Bracket:        ui.RGBA(220, 240, 225, 0.30),
		Word:           ui.RGBA(220, 240, 225, 0.075),
		Shadow:         ui.RGBA(0, 0, 0, 0.35),
		Added:          ui.Hex("#73cd94"),
		Changed:        ui.Hex("#5a9fe0"),
		Removed:        ui.Hex("#e86a70"),
		Fill:           ui.Hex("#4d9c61"),
		FillHover:      ui.Hex("#62ad78"),
		FillPressed:    ui.Hex("#428955"),
		FillText:       ui.Hex("#080807"),
		DangerFill:     ui.Hex("#ff4d4f"),
		DangerText:     ui.Hex("#080807"),
		Surface:        ui.Hex("#222523"),
		SurfaceHover:   ui.Hex("#2d332e"),
		SurfacePressed: ui.Hex("#363d37"),
		Scrollbar:      ui.RGBA(220, 240, 225, 0.16),
		Inverse:        ui.Hex("#303632"),
		InverseText:    ui.Hex("#eeeeeb"),
		Ansi: [16]ui.Color{
			ui.Hex("#2b302c"), ui.Hex("#ff6b70"), ui.Hex("#73cd94"), ui.Hex("#ffd666"),
			ui.Hex("#75beff"), ui.Hex("#d59bd1"), ui.Hex("#79e0d4"), ui.Hex("#f4f5f3"),
			ui.Hex("#8b918d"), ui.Hex("#ff8a8e"), ui.Hex("#9be6b3"), ui.Hex("#ffe58f"),
			ui.Hex("#a3d3ff"), ui.Hex("#e6b9e2"), ui.Hex("#a2ede5"), ui.Hex("#ffffff"),
		},
	}
	qoderSyntax(p, [5]string{"#7cb196", "#7fb0e0", "#c4a3dc", "#dcaa72", "#e095aa"})
	p.Syntax[SyntaxComment] = ui.Hex("#758077")
	p.Syntax[SyntaxOperator] = ui.Hex("#a3aba5")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#8a948c")
	p.Syntax[SyntaxVariable] = ui.Hex("#e4e7e4")
	p.Syntax[SyntaxDeleted] = ui.Hex("#ff6b70")
	p.Syntax[SyntaxInserted] = ui.Hex("#73cd94")
	return p
}

func qoderLightPalette() *Palette {
	p := &Palette{
		Editor:         ui.Hex("#ffffff"),
		Chrome:         ui.Hex("#f2f4f2"),
		Panel:          ui.Hex("#ffffff"),
		Strip:          ui.Hex("#ffffff"),
		Border:         ui.Hex("#e3e6e3"),
		Hover:          ui.RGBA(0, 0, 0, 0.04),
		Active:         ui.RGBA(75, 111, 90, 0.12),
		Text:           ui.Hex("#141414"),
		Muted:          ui.Hex("#636261"),
		Faint:          ui.Hex("#838280"),
		Accent:         ui.Hex("#4b6f5a"),
		AccentDim:      ui.RGBA(75, 111, 90, 0.5),
		Line:           ui.RGBA(0, 0, 0, 0.03),
		Selection:      ui.RGBA(75, 111, 90, 0.22),
		Gutter:         ui.Hex("#949391"),
		GutterNow:      ui.Hex("#474645"),
		Status:         ui.Hex("#f2f4f2"),
		StatusFg:       ui.Hex("#636261"),
		Modified:       ui.Hex("#b77a0a"),
		Danger:         ui.Hex("#c9363e"),
		Match:          ui.RGBA(239, 176, 65, 0.24),
		MatchNow:       ui.RGBA(239, 176, 65, 0.44),
		MatchRing:      ui.RGBA(183, 122, 10, 0.9),
		Guide:          ui.RGBA(0, 0, 0, 0.07),
		GuideNow:       ui.RGBA(0, 0, 0, 0.24),
		Bracket:        ui.RGBA(0, 0, 0, 0.28),
		Word:           ui.RGBA(0, 0, 0, 0.065),
		Shadow:         ui.RGBA(0, 0, 0, 0.12),
		Added:          ui.Hex("#579b6e"),
		Changed:        ui.Hex("#3b81e9"),
		Removed:        ui.Hex("#ea7485"),
		Fill:           ui.Hex("#4b6f5a"),
		FillHover:      ui.Hex("#436651"),
		FillPressed:    ui.Hex("#3a5747"),
		FillText:       ui.Hex("#fdfdfd"),
		DangerFill:     ui.Hex("#c9363e"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#ffffff"),
		SurfaceHover:   ui.Hex("#f6f6f6"),
		SurfacePressed: ui.Hex("#efefef"),
		Scrollbar:      ui.RGBA(0, 0, 0, 0.18),
		Ansi: [16]ui.Color{
			ui.Hex("#24262b"), ui.Hex("#c9363e"), ui.Hex("#2e7d4f"), ui.Hex("#8a5a00"),
			ui.Hex("#0969a8"), ui.Hex("#8e4e8b"), ui.Hex("#0b7f78"), ui.Hex("#a7ada8"),
			ui.Hex("#727a74"), ui.Hex("#e04b53"), ui.Hex("#3f9a64"), ui.Hex("#b77a0a"),
			ui.Hex("#2b83c1"), ui.Hex("#aa69a7"), ui.Hex("#249d94"), ui.Hex("#d5dbd8"),
		},
	}
	qoderSyntax(p, [5]string{"#477a61", "#427db5", "#9870b4", "#ba7b37", "#b7647b"})
	p.Syntax[SyntaxComment] = ui.Hex("#848c86")
	p.Syntax[SyntaxOperator] = ui.Hex("#555b57")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#6c726d")
	p.Syntax[SyntaxVariable] = p.Text
	p.Syntax[SyntaxDeleted] = ui.Hex("#c9363e")
	p.Syntax[SyntaxInserted] = ui.Hex("#2e7d4f")
	return p
}

func qoderSyntax(p *Palette, chart [5]string) {
	var cols [5]ui.Color
	for i, hex := range chart {
		cols[i] = legible(ui.Hex(hex), p.Dark, p.Editor)
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword], p.Syntax[SyntaxHeading] = cols[0], cols[0]
	p.Syntax[SyntaxFunction] = cols[1]
	p.Syntax[SyntaxType], p.Syntax[SyntaxBuiltin], p.Syntax[SyntaxAttribute] = cols[2], cols[2], cols[2]
	p.Syntax[SyntaxString] = cols[3]
	p.Syntax[SyntaxNumber], p.Syntax[SyntaxConstant], p.Syntax[SyntaxTag] = cols[4], cols[4], cols[4]
}

func matrixPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Mono:           true,
		Editor:         ui.Hex("#050d08"),
		Chrome:         ui.Hex("#0e1317"),
		Panel:          ui.Hex("#0c1215"),
		Border:         ui.Hex("#1f2930"),
		Hover:          ui.RGBA(180, 205, 220, 0.06),
		Active:         ui.RGBA(61, 123, 255, 0.16),
		Text:           ui.Hex("#cdd7de"),
		Muted:          ui.Hex("#8a9ba7"),
		Faint:          ui.Hex("#66767f"),
		Accent:         ui.Hex("#22e06b"),
		AccentDim:      ui.RGBA(34, 224, 107, 0.5),
		Line:           ui.RGBA(34, 224, 107, 0.05),
		Selection:      ui.RGBA(34, 224, 107, 0.22),
		Gutter:         ui.Hex("#3f8a58"),
		GutterNow:      ui.Hex("#b0f7c5"),
		Status:         ui.Hex("#0b1013"),
		StatusFg:       ui.Hex("#8a9ba7"),
		Modified:       ui.Hex("#e7b85a"),
		Danger:         ui.Hex("#ff8a3d"),
		Match:          ui.RGBA(231, 184, 90, 0.22),
		MatchNow:       ui.RGBA(231, 184, 90, 0.40),
		MatchRing:      ui.RGBA(231, 184, 90, 0.85),
		Guide:          ui.RGBA(34, 224, 107, 0.07),
		GuideNow:       ui.RGBA(34, 224, 107, 0.25),
		Bracket:        ui.RGBA(34, 224, 107, 0.35),
		Word:           ui.RGBA(34, 224, 107, 0.10),
		Shadow:         ui.RGBA(0, 0, 0, 0.6),
		Added:          ui.Hex("#22e06b"),
		Changed:        ui.Hex("#4c8dff"),
		Removed:        ui.Hex("#ff5b6b"),
		Fill:           ui.Hex("#d8323f"),
		FillText:       ui.Hex("#ffffff"),
		DangerFill:     ui.Hex("#ff8a3d"),
		DangerText:     ui.Hex("#000000"),
		Surface:        ui.Hex("#141b20"),
		SurfaceHover:   ui.Hex("#1a2329"),
		SurfacePressed: ui.Hex("#212b32"),
		Scrollbar:      ui.RGBA(180, 205, 220, 0.18),
		Inverse:        ui.Hex("#1f2930"),
		InverseText:    ui.Hex("#e6edf1"),
		Ansi: [16]ui.Color{
			ui.Hex("#1a2228"), ui.Hex("#ff5b6b"), ui.Hex("#22e06b"), ui.Hex("#e7b85a"),
			ui.Hex("#4c8dff"), ui.Hex("#c78bff"), ui.Hex("#4fe0c8"), ui.Hex("#cdd7de"),
			ui.Hex("#66767f"), ui.Hex("#ff8590"), ui.Hex("#6dff9a"), ui.Hex("#f5d27f"),
			ui.Hex("#7aa8ff"), ui.Hex("#d9a8ff"), ui.Hex("#7df0dc"), ui.Hex("#f2f6f8"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#b4ecc4")
	p.Syntax[SyntaxKeyword] = ui.Hex("#e9fff0")
	p.Syntax[SyntaxType] = ui.Hex("#4fe0c8")
	p.Syntax[SyntaxFunction] = ui.Hex("#5cff8a")
	p.Syntax[SyntaxString] = ui.Hex("#d2ec6a")
	p.Syntax[SyntaxNumber] = ui.Hex("#f0cc6a")
	p.Syntax[SyntaxComment] = p.Muted
	p.Syntax[SyntaxOperator] = ui.Hex("#62c482")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#56996a")
	p.Syntax[SyntaxConstant] = ui.Hex("#f0cc6a")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#8cc4ff")
	p.Syntax[SyntaxTag] = ui.Hex("#4fe0c8")
	p.Syntax[SyntaxAttribute] = ui.Hex("#d2ec6a")
	p.Syntax[SyntaxVariable] = ui.Hex("#b4ecc4")
	p.Syntax[SyntaxHeading] = ui.Hex("#e9fff0")
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func purpleGoldPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#1b0f26"),
		Chrome:         ui.Hex("#12091a"),
		Panel:          ui.Hex("#150b1f"),
		Border:         ui.Hex("#33204a"),
		Hover:          ui.RGBA(227, 184, 74, 0.07),
		Active:         ui.RGBA(227, 184, 74, 0.15),
		Text:           ui.Hex("#f1e7d0"),
		Muted:          ui.Hex("#b6a5c4"),
		Faint:          ui.Hex("#7d6a93"),
		Accent:         ui.Hex("#e3b84a"),
		AccentDim:      ui.RGBA(227, 184, 74, 0.5),
		Line:           ui.RGBA(227, 184, 74, 0.05),
		Selection:      ui.RGBA(156, 72, 214, 0.42),
		Gutter:         ui.Hex("#5f4c78"),
		GutterNow:      ui.Hex("#f0cc6a"),
		Status:         ui.Hex("#3e1058"),
		StatusFg:       ui.Hex("#f3d47c"),
		Modified:       ui.Hex("#f0c46a"),
		Danger:         ui.Hex("#f07a86"),
		Match:          ui.RGBA(227, 184, 74, 0.24),
		MatchNow:       ui.RGBA(227, 184, 74, 0.4),
		MatchRing:      ui.RGBA(227, 184, 74, 0.85),
		Guide:          ui.RGBA(227, 184, 74, 0.08),
		GuideNow:       ui.RGBA(227, 184, 74, 0.24),
		Bracket:        ui.RGBA(227, 184, 74, 0.32),
		Word:           ui.RGBA(227, 184, 74, 0.1),
		Shadow:         ui.RGBA(0, 0, 0, 0.55),
		Added:          ui.Hex("#79c79a"),
		Changed:        ui.Hex("#f0c46a"),
		Removed:        ui.Hex("#f07a86"),
		Fill:           ui.Hex("#e3b84a"),
		FillHover:      ui.Hex("#e3b84a").Mix(colorWhite, 0.12),
		FillPressed:    ui.Hex("#e3b84a").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#2a0a38"),
		DangerFill:     ui.Hex("#f07a86"),
		DangerText:     ui.Hex("#2a0a38"),
		Surface:        ui.Hex("#221432"),
		SurfaceHover:   ui.Hex("#2a1a3d"),
		SurfacePressed: ui.Hex("#332148"),
		Scrollbar:      ui.RGBA(227, 184, 74, 0.16),
		Inverse:        ui.Hex("#4b1468"),
		InverseText:    ui.Hex("#f8ecc8"),
		Ansi: [16]ui.Color{
			ui.Hex("#2c1d3e"), ui.Hex("#f07a86"), ui.Hex("#8fd3a3"), ui.Hex("#f0c46a"),
			ui.Hex("#93acf0"), ui.Hex("#cf9bf2"), ui.Hex("#86cfc6"), ui.Hex("#e6dccb"),
			ui.Hex("#6a5880"), ui.Hex("#ff98a2"), ui.Hex("#ade3bd"), ui.Hex("#f8d88e"),
			ui.Hex("#b3c6f8"), ui.Hex("#e2bbf8"), ui.Hex("#a6e2da"), ui.Hex("#fff8e8"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#e6dccb")
	p.Syntax[SyntaxKeyword] = ui.Hex("#d29bf5")
	p.Syntax[SyntaxType] = ui.Hex("#f0c75e")
	p.Syntax[SyntaxFunction] = ui.Hex("#f6dcae")
	p.Syntax[SyntaxString] = ui.Hex("#eaa6c0")
	p.Syntax[SyntaxNumber] = p.Accent
	p.Syntax[SyntaxComment] = ui.Hex("#857199")
	p.Syntax[SyntaxOperator] = ui.Hex("#c2b0d2")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#9a82ab")
	p.Syntax[SyntaxConstant] = p.Accent
	p.Syntax[SyntaxBuiltin] = ui.Hex("#8fd6c6")
	p.Syntax[SyntaxTag] = ui.Hex("#d29bf5")
	p.Syntax[SyntaxAttribute] = ui.Hex("#f0c75e")
	p.Syntax[SyntaxVariable] = ui.Hex("#e6dccb")
	p.Syntax[SyntaxHeading] = p.Accent
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func grokBotLightPalette() *Palette {
	p := &Palette{
		Editor:         ui.Hex("#ffffff"),
		Chrome:         ui.Hex("#f5f5f5"),
		Panel:          ui.Hex("#fcfcfc"),
		Border:         ui.Hex("#e5e5e5"),
		Hover:          ui.RGBA(28, 28, 28, 0.06),
		Active:         ui.RGBA(28, 28, 28, 0.08),
		Text:           ui.Hex("#1c1c1c"),
		Muted:          ui.Hex("#656565"),
		Faint:          ui.Hex("#808080"),
		Accent:         ui.Hex("#1680f3"),
		AccentDim:      ui.RGBA(22, 128, 243, 0.5),
		Line:           ui.RGBA(28, 28, 28, 0.03),
		Selection:      ui.RGBA(30, 134, 252, 0.20),
		Gutter:         ui.Hex("#999999"),
		GutterNow:      ui.Hex("#3d3d3d"),
		Status:         ui.Hex("#f5f5f5"),
		StatusFg:       ui.Hex("#656565"),
		Modified:       ui.Hex("#da830e"),
		Danger:         ui.Hex("#e72e3b"),
		Match:          ui.RGBA(245, 147, 18, 0.24),
		MatchNow:       ui.RGBA(245, 147, 18, 0.44),
		MatchRing:      ui.RGBA(194, 115, 11, 0.9),
		Guide:          ui.RGBA(28, 28, 28, 0.07),
		GuideNow:       ui.RGBA(28, 28, 28, 0.24),
		Bracket:        ui.RGBA(28, 28, 28, 0.28),
		Word:           ui.RGBA(28, 28, 28, 0.065),
		Shadow:         ui.RGBA(28, 28, 28, 0.12),
		Added:          ui.Hex("#10ab61"),
		Changed:        ui.Hex("#1680f3"),
		Removed:        ui.Hex("#e72e3b"),
		Fill:           ui.Hex("#1c1c1c"),
		FillHover:      ui.Hex("#363636"),
		FillPressed:    ui.Hex("#525252"),
		FillText:       ui.Hex("#ffffff"),
		DangerFill:     ui.Hex("#c82532"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#ffffff"),
		SurfaceHover:   ui.Hex("#f1f1f1"),
		SurfacePressed: ui.Hex("#e8e8e8"),
		Scrollbar:      ui.RGBA(28, 28, 28, 0.18),
		Ansi: [16]ui.Color{
			ui.Hex("#1c1c1c"), ui.Hex("#cd2834"), ui.Hex("#00854a"), ui.Hex("#aa6300"),
			ui.Hex("#0b6dd3"), ui.Hex("#c62378"), ui.Hex("#008273"), ui.Hex("#a3a3a3"),
			ui.Hex("#656565"), ui.Hex("#e72e3b"), ui.Hex("#10ab61"), ui.Hex("#da830e"),
			ui.Hex("#1680f3"), ui.Hex("#e52f8b"), ui.Hex("#10a693"), ui.Hex("#d4d4d4"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#7547d0")
	p.Syntax[SyntaxType] = ui.Hex("#008273")
	p.Syntax[SyntaxFunction] = ui.Hex("#0b6dd3")
	p.Syntax[SyntaxString] = ui.Hex("#00854a")
	p.Syntax[SyntaxNumber] = ui.Hex("#c14c00")
	p.Syntax[SyntaxComment] = ui.Hex("#878787")
	p.Syntax[SyntaxOperator] = ui.Hex("#525252")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#6b6b6b")
	p.Syntax[SyntaxConstant] = ui.Hex("#c14c00")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#aa6300")
	p.Syntax[SyntaxTag] = ui.Hex("#cd2834")
	p.Syntax[SyntaxAttribute] = ui.Hex("#aa6300")
	p.Syntax[SyntaxVariable] = p.Text
	p.Syntax[SyntaxHeading] = ui.Hex("#0b6dd3")
	p.Syntax[SyntaxDeleted] = ui.Hex("#cd2834")
	p.Syntax[SyntaxInserted] = ui.Hex("#00854a")
	return p
}

func grokBotDarkPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#161616"),
		Chrome:         ui.Hex("#0e0e0e"),
		Panel:          ui.Hex("#121212"),
		Border:         ui.Hex("#262626"),
		Hover:          ui.RGBA(255, 255, 255, 0.06),
		Active:         ui.RGBA(255, 255, 255, 0.09),
		Text:           ui.Hex("#ededed"),
		Muted:          ui.Hex("#a9a9a9"),
		Faint:          ui.Hex("#737373"),
		Accent:         ui.Hex("#4d9bff"),
		AccentDim:      ui.RGBA(77, 155, 255, 0.55),
		Line:           ui.RGBA(255, 255, 255, 0.035),
		Selection:      ui.RGBA(24, 132, 252, 0.30),
		Gutter:         ui.Hex("#5c5c5c"),
		GutterNow:      ui.Hex("#c1c1c1"),
		Status:         ui.Hex("#0e0e0e"),
		StatusFg:       ui.Hex("#a9a9a9"),
		Modified:       ui.Hex("#e28600"),
		Danger:         ui.Hex("#ff6463"),
		Match:          ui.RGBA(251, 149, 0, 0.20),
		MatchNow:       ui.RGBA(251, 149, 0, 0.38),
		MatchRing:      ui.RGBA(251, 149, 0, 0.85),
		Guide:          ui.RGBA(255, 255, 255, 0.065),
		GuideNow:       ui.RGBA(255, 255, 255, 0.22),
		Bracket:        ui.RGBA(255, 255, 255, 0.30),
		Word:           ui.RGBA(255, 255, 255, 0.075),
		Shadow:         ui.RGBA(0, 0, 0, 0.45),
		Added:          ui.Hex("#00ba69"),
		Changed:        ui.Hex("#4d9bff"),
		Removed:        ui.Hex("#ff6463"),
		Fill:           ui.Hex("#f5f5f5"),
		FillHover:      ui.Hex("#dbdbdb"),
		FillPressed:    ui.Hex("#c1c1c1"),
		FillText:       ui.Hex("#161616"),
		DangerFill:     ui.Hex("#ff6463"),
		DangerText:     ui.Hex("#161616"),
		Surface:        ui.Hex("#1f1f1f"),
		SurfaceHover:   ui.Hex("#262626"),
		SurfacePressed: ui.Hex("#2e2e2e"),
		Scrollbar:      ui.RGBA(255, 255, 255, 0.16),
		Inverse:        ui.Hex("#262626"),
		InverseText:    ui.Hex("#f5f5f5"),
		Ansi: [16]ui.Color{
			ui.Hex("#2a2825"), ui.Hex("#d7766c"), ui.Hex("#91c17a"), ui.Hex("#cfb47c"),
			ui.Hex("#93adff"), ui.Hex("#bc97ff"), ui.Hex("#29c6be"), ui.Hex("#d7d1c9"),
			ui.Hex("#8d867e"), ui.Hex("#ff908b"), ui.Hex("#a4cb92"), ui.Hex("#e3cb98"),
			ui.Hex("#aec2ff"), ui.Hex("#cdb5ff"), ui.Hex("#59d6cf"), ui.Hex("#f2ede5"),
		},
	}
	p.Syntax[SyntaxPlain] = ui.Hex("#d7d1c9")
	p.Syntax[SyntaxKeyword] = ui.Hex("#bc97ff")
	p.Syntax[SyntaxType] = ui.Hex("#29c6be")
	p.Syntax[SyntaxFunction] = ui.Hex("#93adff")
	p.Syntax[SyntaxString] = ui.Hex("#91c17a")
	p.Syntax[SyntaxNumber] = ui.Hex("#d59556")
	p.Syntax[SyntaxComment] = ui.Hex("#8d867e")
	p.Syntax[SyntaxOperator] = ui.Hex("#b3ada5")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#9a948c")
	p.Syntax[SyntaxConstant] = ui.Hex("#d59556")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#cfb47c")
	p.Syntax[SyntaxTag] = ui.Hex("#d7766c")
	p.Syntax[SyntaxAttribute] = ui.Hex("#cfb47c")
	p.Syntax[SyntaxVariable] = ui.Hex("#e6e0d8")
	p.Syntax[SyntaxHeading] = ui.Hex("#93adff")
	p.Syntax[SyntaxDeleted] = ui.Hex("#f7768e")
	p.Syntax[SyntaxInserted] = ui.Hex("#9ece6a")
	return p
}

func pumpkinPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#1a1512"),
		Chrome:         ui.Hex("#130f0d"),
		Panel:          ui.Hex("#16120f"),
		Border:         ui.Hex("#2c231d"),
		Hover:          ui.RGBA(255, 230, 200, 0.05),
		Active:         ui.RGBA(255, 138, 31, 0.15),
		Text:           ui.Hex("#efe2cf"),
		Muted:          ui.Hex("#a8927c"),
		Faint:          ui.Hex("#73624f"),
		Accent:         ui.Hex("#ff8a1f"),
		AccentDim:      ui.RGBA(255, 138, 31, 0.5),
		Line:           ui.RGBA(255, 200, 140, 0.045),
		Selection:      ui.RGBA(255, 138, 31, 0.28),
		Gutter:         ui.Hex("#6b5a4c"),
		GutterNow:      ui.Hex("#ffb066"),
		Status:         ui.Hex("#a04606"),
		StatusFg:       ui.Hex("#fff1e0"),
		Modified:       ui.Hex("#ffc247"),
		Danger:         ui.Hex("#ff5a4a"),
		Match:          ui.RGBA(255, 194, 71, 0.22),
		MatchNow:       ui.RGBA(255, 194, 71, 0.40),
		MatchRing:      ui.RGBA(255, 194, 71, 0.85),
		Guide:          ui.RGBA(255, 230, 200, 0.07),
		GuideNow:       ui.RGBA(255, 180, 100, 0.28),
		Bracket:        ui.RGBA(255, 230, 200, 0.32),
		Word:           ui.RGBA(255, 230, 200, 0.08),
		Shadow:         ui.RGBA(0, 0, 0, 0.45),
		Added:          ui.Hex("#8fbf4a"),
		Changed:        ui.Hex("#ffc247"),
		Removed:        ui.Hex("#ff5a4a"),
		Fill:           ui.Hex("#ff8a1f"),
		FillHover:      ui.Hex("#ff8a1f").Mix(colorWhite, 0.12),
		FillPressed:    ui.Hex("#ff8a1f").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#1a0d03"),
		DangerFill:     ui.Hex("#c8321f"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#221b17"),
		SurfaceHover:   ui.Hex("#2a221d"),
		SurfacePressed: ui.Hex("#332923"),
		Scrollbar:      ui.RGBA(255, 230, 200, 0.16),
		Inverse:        ui.Hex("#2c211a"),
		InverseText:    ui.Hex("#fbeedc"),
		Ansi: [16]ui.Color{
			ui.Hex("#2c231d"), ui.Hex("#ff5a4a"), ui.Hex("#a8cf6a"), ui.Hex("#ffc247"),
			ui.Hex("#8aa8e8"), ui.Hex("#b88cf0"), ui.Hex("#7cc8b8"), ui.Hex("#efe2cf"),
			ui.Hex("#6f5f51"), ui.Hex("#ff7a6a"), ui.Hex("#c0e08a"), ui.Hex("#ffd77a"),
			ui.Hex("#a8c0f5"), ui.Hex("#cfaaf8"), ui.Hex("#9ee0d0"), ui.Hex("#fff8ee"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#b88cf0")
	p.Syntax[SyntaxType] = ui.Hex("#ffc247")
	p.Syntax[SyntaxFunction] = ui.Hex("#ff9e4a")
	p.Syntax[SyntaxString] = ui.Hex("#a8cf6a")
	p.Syntax[SyntaxNumber] = ui.Hex("#ff7a59")
	p.Syntax[SyntaxComment] = ui.Hex("#7d6c5d")
	p.Syntax[SyntaxOperator] = ui.Hex("#c9a98a")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#9a8470")
	p.Syntax[SyntaxConstant] = ui.Hex("#ff7a59")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#e8b45a")
	p.Syntax[SyntaxTag] = ui.Hex("#ff8a1f")
	p.Syntax[SyntaxAttribute] = ui.Hex("#ffc247")
	p.Syntax[SyntaxVariable] = ui.Hex("#f2e6d6")
	p.Syntax[SyntaxHeading] = ui.Hex("#ff8a1f")
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = ui.Hex("#a8cf6a")
	return p
}

func witchsBrewPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#15111c"),
		Chrome:         ui.Hex("#0f0b15"),
		Panel:          ui.Hex("#120e19"),
		Border:         ui.Hex("#2a2238"),
		Hover:          ui.RGBA(200, 170, 255, 0.05),
		Active:         ui.RGBA(142, 240, 79, 0.13),
		Text:           ui.Hex("#e4dcef"),
		Muted:          ui.Hex("#9d90b3"),
		Faint:          ui.Hex("#6c6082"),
		Accent:         ui.Hex("#8ef04f"),
		AccentDim:      ui.RGBA(142, 240, 79, 0.5),
		Line:           ui.RGBA(200, 170, 255, 0.045),
		Selection:      ui.RGBA(150, 90, 220, 0.42),
		Gutter:         ui.Hex("#5c5070"),
		GutterNow:      ui.Hex("#8ef04f"),
		Status:         ui.Hex("#3a1d63"),
		StatusFg:       ui.Hex("#c8ff9a"),
		Modified:       ui.Hex("#f0c860"),
		Danger:         ui.Hex("#ff5c8a"),
		Match:          ui.RGBA(240, 200, 96, 0.22),
		MatchNow:       ui.RGBA(240, 200, 96, 0.40),
		MatchRing:      ui.RGBA(240, 200, 96, 0.85),
		Guide:          ui.RGBA(200, 170, 255, 0.07),
		GuideNow:       ui.RGBA(142, 240, 79, 0.28),
		Bracket:        ui.RGBA(200, 170, 255, 0.35),
		Word:           ui.RGBA(200, 170, 255, 0.1),
		Shadow:         ui.RGBA(0, 0, 0, 0.5),
		Added:          ui.Hex("#5fd08a"),
		Changed:        ui.Hex("#b07ef5"),
		Removed:        ui.Hex("#ff5c8a"),
		Fill:           ui.Hex("#8ef04f"),
		FillHover:      ui.Hex("#8ef04f").Mix(colorWhite, 0.15),
		FillPressed:    ui.Hex("#8ef04f").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#0f0b15"),
		DangerFill:     ui.Hex("#ff5c8a"),
		DangerText:     ui.Hex("#0f0b15"),
		Surface:        ui.Hex("#1d1726"),
		SurfaceHover:   ui.Hex("#251e30"),
		SurfacePressed: ui.Hex("#2d253a"),
		Scrollbar:      ui.RGBA(200, 170, 255, 0.16),
		Inverse:        ui.Hex("#3a1d63"),
		InverseText:    ui.Hex("#eadcff"),
		Ansi: [16]ui.Color{
			ui.Hex("#2a2238"), ui.Hex("#ff5c8a"), ui.Hex("#8ef04f"), ui.Hex("#f0c860"),
			ui.Hex("#8aa0ff"), ui.Hex("#c18cff"), ui.Hex("#6ef0c8"), ui.Hex("#e4dcef"),
			ui.Hex("#675b7c"), ui.Hex("#ff85a8"), ui.Hex("#b4ff85"), ui.Hex("#ffdc8a"),
			ui.Hex("#aab8ff"), ui.Hex("#d8b0ff"), ui.Hex("#9ef8dc"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#c18cff")
	p.Syntax[SyntaxType] = ui.Hex("#6ef0c8")
	p.Syntax[SyntaxFunction] = ui.Hex("#a8ff6a")
	p.Syntax[SyntaxString] = ui.Hex("#f0a6d8")
	p.Syntax[SyntaxNumber] = ui.Hex("#f0c860")
	p.Syntax[SyntaxComment] = ui.Hex("#716588")
	p.Syntax[SyntaxOperator] = ui.Hex("#b3a6c8")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#8b7fa0")
	p.Syntax[SyntaxConstant] = ui.Hex("#f0c860")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#6ef0c8")
	p.Syntax[SyntaxTag] = ui.Hex("#c18cff")
	p.Syntax[SyntaxAttribute] = ui.Hex("#a8ff6a")
	p.Syntax[SyntaxVariable] = ui.Hex("#e8e0f2")
	p.Syntax[SyntaxHeading] = ui.Hex("#8ef04f")
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func bloodMoonPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#140e10"),
		Chrome:         ui.Hex("#0d090a"),
		Panel:          ui.Hex("#110c0d"),
		Border:         ui.Hex("#2e1a1e"),
		Hover:          ui.RGBA(255, 200, 210, 0.045),
		Active:         ui.RGBA(240, 67, 90, 0.15),
		Text:           ui.Hex("#ecdfe0"),
		Muted:          ui.Hex("#a68d91"),
		Faint:          ui.Hex("#75595e"),
		Accent:         ui.Hex("#f0435a"),
		AccentDim:      ui.RGBA(240, 67, 90, 0.5),
		Line:           ui.RGBA(255, 200, 210, 0.04),
		Selection:      ui.RGBA(196, 30, 58, 0.38),
		Gutter:         ui.Hex("#6e5559"),
		GutterNow:      ui.Hex("#ff8a9a"),
		Status:         ui.Hex("#5c0f1d"),
		StatusFg:       ui.Hex("#ffd0d6"),
		Modified:       ui.Hex("#e8b04a"),
		Danger:         ui.Hex("#ff7a5c"),
		Match:          ui.RGBA(232, 176, 74, 0.22),
		MatchNow:       ui.RGBA(232, 176, 74, 0.40),
		MatchRing:      ui.RGBA(232, 176, 74, 0.85),
		Guide:          ui.RGBA(255, 200, 210, 0.065),
		GuideNow:       ui.RGBA(240, 67, 90, 0.32),
		Bracket:        ui.RGBA(255, 200, 210, 0.32),
		Word:           ui.RGBA(255, 200, 210, 0.08),
		Shadow:         ui.RGBA(0, 0, 0, 0.5),
		Added:          ui.Hex("#7fb88a"),
		Changed:        ui.Hex("#9aa8e8"),
		Removed:        ui.Hex("#ff5470"),
		Fill:           ui.Hex("#c41e3a"),
		FillHover:      ui.Hex("#c41e3a").Mix(colorWhite, 0.1),
		FillPressed:    ui.Hex("#c41e3a").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#fff4f4"),
		DangerFill:     ui.Hex("#ff7a5c"),
		DangerText:     ui.Hex("#1a0507"),
		Surface:        ui.Hex("#1c1315"),
		SurfaceHover:   ui.Hex("#24191c"),
		SurfacePressed: ui.Hex("#2d1f23"),
		Scrollbar:      ui.RGBA(255, 200, 210, 0.16),
		Inverse:        ui.Hex("#5c0f1d"),
		InverseText:    ui.Hex("#ffe6ea"),
		Ansi: [16]ui.Color{
			ui.Hex("#2e1a1e"), ui.Hex("#ff5470"), ui.Hex("#8fc49a"), ui.Hex("#e8b04a"),
			ui.Hex("#9aa8e8"), ui.Hex("#c4a0f0"), ui.Hex("#8acfc8"), ui.Hex("#ecdfe0"),
			ui.Hex("#6e5559"), ui.Hex("#ff7a90"), ui.Hex("#aedcb6"), ui.Hex("#f5cc75"),
			ui.Hex("#b8c3f5"), ui.Hex("#dbbcff"), ui.Hex("#aee6e0"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#ff5470")
	p.Syntax[SyntaxType] = ui.Hex("#c4a0f0")
	p.Syntax[SyntaxFunction] = ui.Hex("#ffb3a8")
	p.Syntax[SyntaxString] = ui.Hex("#e8c48a")
	p.Syntax[SyntaxNumber] = ui.Hex("#ff8a7a")
	p.Syntax[SyntaxComment] = ui.Hex("#7a5f64")
	p.Syntax[SyntaxOperator] = ui.Hex("#c0a5a9")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#94797e")
	p.Syntax[SyntaxConstant] = ui.Hex("#ff8a7a")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#9aa8e8")
	p.Syntax[SyntaxTag] = ui.Hex("#ff5470")
	p.Syntax[SyntaxAttribute] = ui.Hex("#c4a0f0")
	p.Syntax[SyntaxVariable] = ui.Hex("#efe3e4")
	p.Syntax[SyntaxHeading] = ui.Hex("#f0435a")
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}

func gtaVIPalette() *Palette {
	p := &Palette{
		Dark:           true,
		Editor:         ui.Hex("#111419"),
		Chrome:         ui.Hex("#0a0c10"),
		Panel:          ui.Hex("#0d1014"),
		Border:         ui.Hex("#232832"),
		Hover:          ui.RGBA(220, 230, 245, 0.05),
		Active:         ui.RGBA(255, 173, 54, 0.14),
		Text:           ui.Hex("#eaeef3"),
		Muted:          ui.Hex("#98a2af"),
		Faint:          ui.Hex("#626c7a"),
		Accent:         ui.Hex("#ffad36"),
		AccentDim:      ui.RGBA(255, 173, 54, 0.5),
		Line:           ui.RGBA(220, 230, 245, 0.04),
		Selection:      ui.RGBA(74, 144, 226, 0.32),
		Gutter:         ui.Hex("#545e6c"),
		GutterNow:      ui.Hex("#ffffff"),
		Status:         ui.Hex("#0a0c10"),
		StatusFg:       ui.Hex("#eaeef3"),
		Modified:       ui.Hex("#f2e28a"),
		Danger:         ui.Hex("#ff4b4b"),
		Match:          ui.RGBA(255, 173, 54, 0.20),
		MatchNow:       ui.RGBA(255, 173, 54, 0.40),
		MatchRing:      ui.RGBA(255, 173, 54, 0.9),
		Guide:          ui.RGBA(220, 230, 245, 0.07),
		GuideNow:       ui.RGBA(255, 255, 255, 0.26),
		Bracket:        ui.RGBA(255, 255, 255, 0.34),
		Word:           ui.RGBA(220, 230, 245, 0.09),
		Shadow:         ui.RGBA(0, 0, 0, 0.5),
		Added:          ui.Hex("#6fd46f"),
		Changed:        ui.Hex("#4a90e2"),
		Removed:        ui.Hex("#ff4b4b"),
		Fill:           ui.Hex("#ffad36"),
		FillHover:      ui.Hex("#ffad36").Mix(colorWhite, 0.15),
		FillPressed:    ui.Hex("#ffad36").Mix(colorBlack, 0.15),
		FillText:       ui.Hex("#0c0d1b"),
		DangerFill:     ui.Hex("#d42c36"),
		DangerText:     ui.Hex("#ffffff"),
		Surface:        ui.Hex("#1a1e25"),
		SurfaceHover:   ui.Hex("#20252d"),
		SurfacePressed: ui.Hex("#272c35"),
		Scrollbar:      ui.RGBA(220, 230, 245, 0.16),
		Inverse:        ui.Hex("#000000"),
		InverseText:    ui.Hex("#ffffff"),
		Ansi: [16]ui.Color{
			ui.Hex("#232832"), ui.Hex("#ff4b4b"), ui.Hex("#6fd46f"), ui.Hex("#ffad36"),
			ui.Hex("#4a90e2"), ui.Hex("#c08cff"), ui.Hex("#5fd0d8"), ui.Hex("#eaeef3"),
			ui.Hex("#545e6c"), ui.Hex("#ff7474"), ui.Hex("#94e894"), ui.Hex("#ffc970"),
			ui.Hex("#7ab0f0"), ui.Hex("#d4adff"), ui.Hex("#8ae4ea"), ui.Hex("#ffffff"),
		},
	}
	p.Syntax[SyntaxPlain] = p.Text
	p.Syntax[SyntaxKeyword] = ui.Hex("#ffad36")
	p.Syntax[SyntaxType] = ui.Hex("#6fb8ff")
	p.Syntax[SyntaxFunction] = ui.Hex("#f2e28a")
	p.Syntax[SyntaxString] = ui.Hex("#8fd88f")
	p.Syntax[SyntaxNumber] = ui.Hex("#ff8a6a")
	p.Syntax[SyntaxComment] = ui.Hex("#5c6676")
	p.Syntax[SyntaxOperator] = ui.Hex("#bcc4cf")
	p.Syntax[SyntaxPunctuation] = ui.Hex("#808b99")
	p.Syntax[SyntaxConstant] = ui.Hex("#ff8a6a")
	p.Syntax[SyntaxBuiltin] = ui.Hex("#c08cff")
	p.Syntax[SyntaxTag] = ui.Hex("#ffad36")
	p.Syntax[SyntaxAttribute] = ui.Hex("#6fb8ff")
	p.Syntax[SyntaxVariable] = ui.Hex("#eaeef3")
	p.Syntax[SyntaxHeading] = ui.Hex("#ffad36")
	p.Syntax[SyntaxDeleted] = p.Removed
	p.Syntax[SyntaxInserted] = p.Added
	return p
}
