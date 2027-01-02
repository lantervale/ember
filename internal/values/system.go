package values

import "runtime"

// systemColours are CSS's system colours and the deprecated ones that
// stand for them, in the light and the dark scheme, as Chrome resolves
// them on macOS (TestChromeResolvesSystemColoursInEachScheme):
// 0xRRGGBBAA. Windows has some of its own (windowsColours).
//
//nolint:gochecknoglobals // the system colours' table
var systemColours = []struct {
	name        string
	light, dark uint32
}{
	{"canvas", 0xffffffff, 0x121212ff},
	{"canvastext", 0x000000ff, 0xffffffff},
	{"field", 0xffffffff, 0x3b3b3bff},
	{"fieldtext", 0x000000ff, 0xffffffff},
	{"buttonface", 0xefefefff, 0x6b6b6bff},
	{"buttontext", 0x000000ff, 0xffffffff},
	{"buttonborder", 0x000000ff, 0xffffffff},
	{"linktext", 0x0000eeff, 0x9e9effff},
	{"visitedtext", 0x551a8bff, 0xd0adf0ff},
	{"activetext", 0xff0000ff, 0xff0000ff},
	{"graytext", 0x808080ff, 0x808080ff},
	{"highlight", 0x80bcfe99, 0xb3d7ffcc},
	{"highlighttext", 0x000000ff, 0x000000ff},
	{"mark", 0xffff00ff, 0xffff00ff},
	{"marktext", 0x000000ff, 0x000000ff},
	{"selecteditem", 0xb3d7ffff, 0x99c8ffff},
	{"selecteditemtext", 0x000000ff, 0x3b3b3bff},
	{"accentcolor", 0x0075ffff, 0x0075ffff},
	{"accentcolortext", 0xffffffff, 0xffffffff},
	{"activeborder", 0x000000ff, 0xffffffff},
	{"activecaption", 0xffffffff, 0x121212ff},
	{"appworkspace", 0xffffffff, 0x121212ff},
	{"background", 0xffffffff, 0x121212ff},
	{"buttonhighlight", 0xefefefff, 0x6b6b6bff},
	{"buttonshadow", 0xefefefff, 0x6b6b6bff},
	{"captiontext", 0x000000ff, 0xffffffff},
	{"inactiveborder", 0x000000ff, 0xffffffff},
	{"inactivecaption", 0xffffffff, 0x121212ff},
	{"inactivecaptiontext", 0x808080ff, 0x808080ff},
	{"infobackground", 0xffffffff, 0x121212ff},
	{"infotext", 0x000000ff, 0xffffffff},
	{"menu", 0xffffffff, 0x121212ff},
	{"menutext", 0x000000ff, 0xffffffff},
	{"scrollbar", 0xffffffff, 0x121212ff},
	{"threeddarkshadow", 0x000000ff, 0xffffffff},
	{"threedface", 0xefefefff, 0x6b6b6bff},
	{"threedhighlight", 0x000000ff, 0xffffffff},
	{"threedlightshadow", 0x000000ff, 0xffffffff},
	{"threedshadow", 0x000000ff, 0xffffffff},
	{"window", 0xffffffff, 0x121212ff},
	{"windowframe", 0x000000ff, 0xffffffff},
	{"windowtext", 0x000000ff, 0xffffffff},
}

// windowsColours are those of Windows, as it is installed, that differ from systemColours: there Chrome takes
// them from the system.
//
//nolint:gochecknoglobals // the system colours' table on Windows
var windowsColours = map[string]struct{ light, dark uint32 }{
	"buttonface":       {0xf0f0f0ff, 0x6b6b6bff},
	"buttonhighlight":  {0xf0f0f0ff, 0x6b6b6bff},
	"buttonshadow":     {0xf0f0f0ff, 0x6b6b6bff},
	"threedface":       {0xf0f0f0ff, 0x6b6b6bff},
	"linktext":         {0x0066ccff, 0x9e9effff},
	"visitedtext":      {0x0066ccff, 0xd0adf0ff},
	"activetext":       {0x0066ccff, 0xff0000ff},
	"graytext":         {0x6d6d6dff, 0x808080ff},
	"highlight":        {0x0078d4ff, 0x1967d2ff},
	"highlighttext":    {0xffffffff, 0xffffffff},
	"selecteditem":     {0x1967d2ff, 0x99c8ffff},
	"selecteditemtext": {0xffffffff, 0x3b3b3bff},
}

// SystemColour is the system colour of that name, in lower case; false for no
// system colour.
func SystemColour(name string) (System, bool) {
	at, known := systemColoursByName[name]

	return at, known
}

//nolint:gochecknoglobals // derived from the tables
var systemColoursByName = systemColoursOn(runtime.GOOS)

// systemColoursOn are the system colours by name on the system goos.
func systemColoursOn(goos string) map[string]System {
	byName := make(map[string]System, len(systemColours))
	for _, named := range systemColours {
		if own, differs := windowsColours[named.name]; differs && goos == "windows" {
			named.light, named.dark = own.light, own.dark
		}
		byName[named.name] = System{
			Name:  named.name,
			Light: channels(named.light),
			Dark:  channels(named.dark),
		}
	}

	return byName
}

func channels(rgba uint32) Color {
	channel := func(shift uint) float64 {
		return float64(rgba>>shift&0xff) / RGBScale
	}

	return Color{
		R: channel(24),
		G: channel(16),
		B: channel(8),
		A: channel(0),
	}
}
