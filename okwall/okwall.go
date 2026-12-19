package main

import (
	"fmt"
	"image"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	// important so, else decode fails
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/crazy3lf/colorconv"
)

const (
	COLOR_DARK       = 0
	COLOR_BRIGHT     = 7
	COLOR_1          = 1
	COLOR_2          = 2
	COLOR_3          = 3
	COLOR_4          = 4
	COLOR_5          = 5
	COLOR_6          = 6
	COLOR_BACKGROUND = 8
	COLOR_FOREGROUND = 9
)

// uint32 representing #00rrggbb
type hex uint32
type vec3 struct {
	x float64
	y float64
	z float64
}
type lab struct {
	l float64
	a float64
	b float64
}

type cli_opts struct {
	filePath            string
	lightnessWeight     float64
	downsampleFactor    int
	foregroundLightness float64
	backgroundLightness float64
	useoklab            bool
}

func color_hex_to_rgb255(c hex) (uint8, uint8, uint8) {
	return uint8(c >> 16), uint8(c >> 8), uint8(c)
}

func image_read(opts cli_opts) image.Image {
	f, err := os.Open(opts.filePath)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	image, _, err := image.Decode(f)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	return image
}

func color_color_to_hex(color color.Color) hex {
	r, g, b, _ := color.RGBA()
	// fmt.Printf("R%f\nG%f\nB%f\n", float32(r)/65535.0*255.0, float32(g)/65535.0*255.0, float32(b)/65535.0*255.0)
	// (col >> 8 for 65535 to 255 range conv) << (4 * x) for placing in hex sequence (#xx(xx)xx)
	r = r >> 8 << 16
	g = g >> 8 << 8
	b = b >> 8 << 0

	// fmt.Printf("#%x\n", r+g+b)
	return hex(r + g + b)
}

func ansii_get_color_sequence(color hex) string {
	r, g, b := color_hex_to_rgb255(color)
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

func ansii_get_terminator() string {
	return "\033[0m"
}

func image_get_colormap(image image.Image, opts cli_opts) map[hex]int {
	m := make(map[hex]int)
	inc := opts.downsampleFactor

	bounds := image.Bounds()
	for x := bounds.Min.X; x < bounds.Max.X; x += inc {
		for y := bounds.Min.Y; y < bounds.Max.Y; y += inc {
			hex := color_color_to_hex(image.At(x, y))
			m[hex]++
		}
	}

	return m
}

func color_linear_srgb_to_oklab(c vec3) lab {
	l := 0.4122214708*c.x + 0.5363325363*c.y + 0.0514459929*c.z
	m := 0.2119034982*c.x + 0.6806995451*c.y + 0.1073969566*c.z
	s := 0.0883024619*c.x + 0.2817188376*c.y + 0.6299787005*c.z

	l_ := math.Pow(l, 1.0/3.0)
	m_ := math.Pow(m, 1.0/3.0)
	s_ := math.Pow(s, 1.0/3.0)

	return lab{
		0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_,
		1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_,
		0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_,
	}
}

func color_oklab_get_chroma(lab lab) float64 {
	return math.Sqrt(lab.a*lab.a + lab.b*lab.b)
}

func color_rgb255_to_linear_srgb(r uint8, g uint8, b uint8) vec3 {
	var rgb vec3
	rgb.x = math.Pow(float64(r), 2.2)
	rgb.y = math.Pow(float64(g), 2.2)
	rgb.z = math.Pow(float64(b), 2.2)
	return rgb
}

func colors_sort_hsl(colors []hex, opts cli_opts) {
	sort.SliceStable(colors, func(i, j int) bool {
		_, sI, lI := colorconv.RGBToHSL(color_hex_to_rgb255(colors[i]))
		_, sJ, lJ := colorconv.RGBToHSL(color_hex_to_rgb255(colors[j]))
		compI := sI + lI*opts.lightnessWeight
		compJ := sJ + lJ*opts.lightnessWeight
		if compI == compJ {
			return colors[i] < colors[j]
		} else {
			return compI < compJ
		}
	})
}

func colors_sort_oklab(colors []hex, opts cli_opts) {
	sort.SliceStable(colors, func(i, j int) bool {
		labI := color_linear_srgb_to_oklab(color_rgb255_to_linear_srgb(color_hex_to_rgb255(colors[i])))
		cI := color_oklab_get_chroma(labI)
		labJ := color_linear_srgb_to_oklab(color_rgb255_to_linear_srgb(color_hex_to_rgb255(colors[j])))
		cJ := color_oklab_get_chroma(labJ)
		compI := cI + labI.l*opts.lightnessWeight
		compJ := cJ + labJ.l*opts.lightnessWeight
		if compI == compJ {
			return colors[i] < colors[j]
		} else {
			return compI < compJ
		}
	})
}

func colormap_sort(colormap map[hex]int, opts cli_opts) []hex {
	// sort keys/colors by some thing digga IDK
	colors := make([]hex, len(colormap))
	i := 0
	for k := range colormap {
		colors[i] = k
		i++
	}

	if opts.useoklab {
		colors_sort_oklab(colors, opts)
	} else {
		colors_sort_hsl(colors, opts)
	}

	return colors
}

// returns (foreground [hex], background [hex])
func palette_get_foreground_background(palette []hex, opts cli_opts) (hex, hex) {
	// var backgroundColor hex
	// var foregroundColor hex
	// _, _, darkestL := colorconv.RGBToHSL(255, 255, 255)
	// _, _, brightestL := colorconv.RGBToHSL(hexToRgb255(0x00000000))
	// for _, c := range palette {
	// 	_, _, cL := colorconv.RGBToHSL(hexToRgb255(c))
	// 	if cL < darkestL {
	// 		darkestL = cL
	// 		backgroundColor = c
	// 	}
	// 	if cL > brightestL {
	// 		brightestL = cL
	// 		foregroundColor = c
	// 	}
	// }
	backgroundColor := palette[1]
	foregroundColor := palette[6]

	//TODO: add oklab fore and background picking
	{
		dH, dS, dL := colorconv.RGBToHSL(color_hex_to_rgb255(backgroundColor))
		// if dL > 0.05 {
		dL = opts.backgroundLightness
		// }
		dC, err := colorconv.HSLToColor(dH, dS, dL)
		if err != nil {
			fmt.Println(err)
			panic(err)
		}
		backgroundColor = color_color_to_hex(dC)

		bH, bS, bL := colorconv.RGBToHSL(color_hex_to_rgb255(foregroundColor))
		// if bL < opts. {
		bL = opts.foregroundLightness
		// }
		bC, err := colorconv.HSLToColor(bH, bS, bL)
		if err != nil {
			fmt.Println(err)
			panic(err)
		}
		foregroundColor = color_color_to_hex(bC)
	}

	return foregroundColor, backgroundColor
}

// palette -> 0..steps - 1 --- colors, after that background, foreground
func colors_generate_palette(colors []hex, opts cli_opts) []hex {

	// bounds := image.Bounds()

	// fmt.Printf("Image Size:			%dpx x %dpx = %dpx\n", bounds.Max.X, bounds.Max.Y, bounds.Max.X*bounds.Max.Y)
	// fmt.Printf("Total Pixels processed:		%dpx\n", bounds.Max.X*bounds.Max.Y)
	fmt.Printf("Number of individual colors:	%d\n", len(colors))

	steps := 8
	palette := make([]hex, steps)
	pi := 0
	for i := 0; i < len(colors); i += len(colors) / (steps - 1) {
		k := colors[i]
		palette[pi] = k
		pi++

		// fmt.Printf("%s #%x appeared %d times\n", getAnsiiColorSequence(k)+"█"+getAnsiiTerminator(), k, m[k])
	}

	foregroundColor, backgroundColor := palette_get_foreground_background(palette, opts)
	palette = append(palette, backgroundColor)
	palette = append(palette, foregroundColor)

	fmt.Println()
	fmt.Println("generated Color palette")
	for i, c := range palette {
		if i == len(palette)-2 {
			fmt.Printf("  | ")
		}
		fmt.Printf(" %s ", ansii_get_color_sequence(c)+""+ansii_get_terminator())
	}
	fmt.Printf("\n")
	fmt.Println()

	return palette
}

// [colors-kitty.conf] format example
// foreground   #d9acb4
// background   #0A030B
// cursor       #d9acb4
//
// color0       #0A030B
// color8       #97787d
// color1       #4C1A43
// color9       #4C1A43
// color2       #592346
// color10      #592346
// color3       #6D2F4E
// color11      #6D2F4E
// color4       #7C3463
// color12      #7C3463
// color5       #863D59
// color13      #863D59
// color6       #9B4B61
// color14      #9B4B61
// color7       #d9acb4
// color15      #d9acb4
func config_write_kitty_file(palette []hex) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Println(err)
		return
	}

	filePath := cacheDir + "/wal/colors-kitty.conf"
	f, err := os.Create(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	str := ""
	str += fmt.Sprintf("foreground   #%s\n", fmt.Sprintf("%06x", palette[9]))
	str += fmt.Sprintf("background   #%s\n", fmt.Sprintf("%06x", palette[8]))
	str += fmt.Sprintf("cursor       #%s\n", fmt.Sprintf("%06x", palette[9]))
	str += "\n"
	str += fmt.Sprintf("color0       #%s\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("color8       #%s\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("color1       #%s\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("color9       #%s\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("color2       #%s\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("color10      #%s\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("color3       #%s\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("color11      #%s\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("color4       #%s\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("color12      #%s\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("color5       #%s\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("color13      #%s\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("color6       #%s\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("color14      #%s\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("color7       #%s\n", fmt.Sprintf("%06x", palette[7]))
	str += fmt.Sprintf("color15      #%s\n", fmt.Sprintf("%06x", palette[7]))

	numBytes, err := f.Write([]byte(str))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Wrote %d Bytes to: %s\n", numBytes, filePath)
}

// [colors-waybar.css] format example
// @define-color foreground #bca7a8;
// @define-color background #090606;
// @define-color cursor #bca7a8;
//
// @define-color color0 #090606;
// @define-color color1 #463739;
// @define-color color2 #69272F;
// @define-color color3 #53433C;
// @define-color color4 #4C3D42;
// @define-color color5 #4C4445;
// @define-color color6 #706261;
// @define-color color7 #bca7a8;
// @define-color color8 #837475;
// @define-color color9 #463739;
// @define-color color10 #69272F;
// @define-color color11 #53433C;
// @define-color color12 #4C3D42;
// @define-color color13 #4C4445;
// @define-color color14 #706261;
// @define-color color15 #bca7a8;
func config_write_waybar_file(palette []hex) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	filePath := cacheDir + "/wal/colors-waybar.css"
	f, err := os.Create(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	str := ""
	str += fmt.Sprintf("@define-color foreground #%s;\n", fmt.Sprintf("%06x", palette[9]))
	str += fmt.Sprintf("@define-color background #%s;\n", fmt.Sprintf("%06x", palette[8]))
	str += fmt.Sprintf("@define-color cursor #%s;\n", fmt.Sprintf("%06x", palette[9]))

	str += "\n"
	str += fmt.Sprintf("@define-color color0 #%s;\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("@define-color color1 #%s;\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("@define-color color2 #%s;\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("@define-color color3 #%s;\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("@define-color color4 #%s;\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("@define-color color5 #%s;\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("@define-color color6 #%s;\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("@define-color color7 #%s;\n", fmt.Sprintf("%06x", palette[7]))
	str += fmt.Sprintf("@define-color color8 #%s;\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("@define-color color9 #%s;\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("@define-color color10 #%s;\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("@define-color color11 #%s;\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("@define-color color12 #%s;\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("@define-color color13 #%s;\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("@define-color color14 #%s;\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("@define-color color15 #%s;\n", fmt.Sprintf("%06x", palette[7]))

	numBytes, err := f.Write([]byte(str))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Wrote %d Bytes to: %s\n", numBytes, filePath)
}

// [colors.lua] format example
// COLORNAME = "#hex"
func config_write_hyprland_file(palette []hex) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println(err)
		return
	}

	filePath := configDir + "/hypr/colors.lua"
	f, err := os.Create(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	str := ""
	str += fmt.Sprintf("FOREGROUND = \"#%s\"\n", fmt.Sprintf("%06x", palette[9]))
	str += fmt.Sprintf("BACKGROUND = \"#%s\"\n", fmt.Sprintf("%06x", palette[8]))
	str += fmt.Sprintf("CURSOR     = \"#%s\"\n", fmt.Sprintf("%06x", palette[9]))
	str += "\n"
	str += fmt.Sprintf("COLOR0     = \"#%s\"\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("COLOR1     = \"#%s\"\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("COLOR2     = \"#%s\"\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("COLOR3     = \"#%s\"\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("COLOR4     = \"#%s\"\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("COLOR5     = \"#%s\"\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("COLOR6     = \"#%s\"\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("COLOR7     = \"#%s\"\n", fmt.Sprintf("%06x", palette[7]))
	str += fmt.Sprintf("COLOR8     = \"#%s\"\n", fmt.Sprintf("%06x", palette[0]))
	str += fmt.Sprintf("COLOR9     = \"#%s\"\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("COLOR10    = \"#%s\"\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("COLOR11    = \"#%s\"\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("COLOR12    = \"#%s\"\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("COLOR13    = \"#%s\"\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("COLOR14    = \"#%s\"\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("COLOR15    = \"#%s\"\n", fmt.Sprintf("%06x", palette[7]))

	numBytes, err := f.Write([]byte(str))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Wrote %d Bytes to: %s\n", numBytes, filePath)
}

// [frappe]
// # Spicetify
// text               = TEXT
// subtext            = TEXT
// main               = BASE
// main-elevated      = SURFACE
// highlight          = HIGHLIGHT
// highlight-elevated = SURFACE2
// sidebar            = DARKISH
// player             = DARKISH2
// card               = SURFACE
// shadow             = DARKISH
// selected-row       = OVERLAY
// button             = IDK
// button-active      = OVERLAY
// button-disabled    = IDKDARKER
// tab-active         = SURFACE
// notification       = SURFACE
// notification-error = ERROR
// equalizer          = WHITE
// misc               = SURFACE2
//
// # Catppuccin
// crust              = 232634
// mantle             = 292c3c
// base               = 303446
// surface0           = 414559
// surface1           = 51576d
// surface2           = acb0be
// overlay0           = 737994
// overlay1           = 838ba7
// overlay2           = 949cbb
// rosewater          = f2d5cf
// flamingo           = eebebe
// pink               = f4b8e4
// maroon             = ea999c
// red                = e78284
// peach              = ef9f76
// yellow             = e5c890
// green              = a6d189
// teal               = 81c8be
// sapphire           = 85c1dc
// blue               = 8caaee
// sky                = 99dadb
// mauve              = ca9ee6
// lavender           = babbf1
func config_write_spicetify_file(palette []hex) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println(err)
		return
	}

	filePath := configDir + "/spicetify/Themes/catppuccin/color.ini"
	f, err := os.Create(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	str := ""
	str += "[frappe]\n"
	str += "# Spicetify\n"
	str += fmt.Sprintf("text               = %s\n", fmt.Sprintf("%06x", palette[COLOR_FOREGROUND]))
	str += fmt.Sprintf("subtext            = %s\n", fmt.Sprintf("%06x", palette[COLOR_4]))
	str += fmt.Sprintf("main               = %s\n", fmt.Sprintf("%06x", palette[COLOR_DARK]))
	str += fmt.Sprintf("main-elevated      = %s\n", fmt.Sprintf("%06x", palette[COLOR_DARK]))
	str += fmt.Sprintf("highlight          = %s\n", fmt.Sprintf("%06x", palette[COLOR_1]))
	str += fmt.Sprintf("highlight-elevated = %s\n", fmt.Sprintf("%06x", palette[COLOR_2]))
	str += fmt.Sprintf("sidebar            = %s\n", fmt.Sprintf("%06x", palette[COLOR_DARK]))
	str += fmt.Sprintf("player             = %s\n", fmt.Sprintf("%06x", palette[COLOR_1]))
	str += fmt.Sprintf("card               = %s\n", fmt.Sprintf("%06x", palette[COLOR_2]))
	str += fmt.Sprintf("shadow             = %s\n", fmt.Sprintf("%06x", palette[COLOR_1]))
	str += fmt.Sprintf("selected-row       = %s\n", fmt.Sprintf("%06x", palette[COLOR_BRIGHT]))
	str += fmt.Sprintf("button             = %s\n", fmt.Sprintf("%06x", palette[COLOR_5]))
	str += fmt.Sprintf("button-active      = %s\n", fmt.Sprintf("%06x", palette[COLOR_6]))
	str += fmt.Sprintf("button-disabled    = %s\n", fmt.Sprintf("%06x", palette[COLOR_2]))
	str += fmt.Sprintf("tab-active         = %s\n", fmt.Sprintf("%06x", palette[COLOR_1]))
	str += fmt.Sprintf("notification       = %s\n", fmt.Sprintf("%06x", palette[COLOR_1]))
	str += fmt.Sprintf("notification-error = %s\n", fmt.Sprintf("%06x", palette[COLOR_6]))
	str += fmt.Sprintf("equalizer          = %s\n", fmt.Sprintf("%06x", palette[COLOR_FOREGROUND]))
	str += fmt.Sprintf("misc               = %s\n", fmt.Sprintf("%06x", palette[COLOR_5]))

	str += "\n"
	str += "# Catppuccin\n"

	str += fmt.Sprintf("crust              = %s\n", fmt.Sprintf("%06x", palette[8]))
	str += fmt.Sprintf("mantle             = %s\n", fmt.Sprintf("%06x", palette[8]))
	str += fmt.Sprintf("base               = %s\n", fmt.Sprintf("%06x", palette[8]))

	str += fmt.Sprintf("surface0           = %s\n", fmt.Sprintf("%06x", palette[9]))
	str += fmt.Sprintf("surface1           = %s\n", fmt.Sprintf("%06x", palette[9]))
	str += fmt.Sprintf("surface2           = %s\n", fmt.Sprintf("%06x", palette[9]))

	str += fmt.Sprintf("overlay0           = %s\n", fmt.Sprintf("%06x", palette[7]))
	str += fmt.Sprintf("overlay1           = %s\n", fmt.Sprintf("%06x", palette[7]))
	str += fmt.Sprintf("overlay2           = %s\n", fmt.Sprintf("%06x", palette[7]))

	str += fmt.Sprintf("rosewater          = %s\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("flamingo           = %s\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("pink               = %s\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("maroon             = %s\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("red                = %s\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("peach              = %s\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("yellow             = %s\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("green              = %s\n", fmt.Sprintf("%06x", palette[2]))
	str += fmt.Sprintf("teal               = %s\n", fmt.Sprintf("%06x", palette[3]))
	str += fmt.Sprintf("sapphire           = %s\n", fmt.Sprintf("%06x", palette[4]))
	str += fmt.Sprintf("blue               = %s\n", fmt.Sprintf("%06x", palette[5]))
	str += fmt.Sprintf("sky                = %s\n", fmt.Sprintf("%06x", palette[6]))
	str += fmt.Sprintf("mauve              = %s\n", fmt.Sprintf("%06x", palette[1]))
	str += fmt.Sprintf("lavender           = %s\n", fmt.Sprintf("%06x", palette[2]))

	numBytes, err := f.Write([]byte(str))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Wrote %d Bytes to: %s\n", numBytes, filePath)
}

func config_write_files(palette []hex) {
	config_write_kitty_file(palette)
	config_write_waybar_file(palette)
	config_write_hyprland_file(palette)
	// config_write_spicetify_file(palette)
}

func cli_opts_get_default() cli_opts {
	var opts cli_opts
	opts.filePath = ""
	opts.lightnessWeight = 1.0
	opts.downsampleFactor = 1
	opts.backgroundLightness = 0.05
	opts.foregroundLightness = 0.95
	opts.useoklab = false
	return opts
}

func cli_print_helptext() {
	opts := cli_opts_get_default()

	fmt.Println("okwall, an ok wallpaper color extraction utility")
	fmt.Println("")
	fmt.Println("usage:	okwall [options] [path to image]")
	fmt.Println("")
	fmt.Println("valid options + defaults:")
	fmt.Printf("-w=%f	set weight of pixel lightness in palette calculation\n", opts.lightnessWeight)
	fmt.Println("		greater means output is more focused on lightness")
	fmt.Println("		smaller means output is more focused on saturation")
	fmt.Printf("-d=%d		sets the downsample factor to a fixed amount (e.g 2, 4, 5)\n", opts.downsampleFactor)
	fmt.Println("		currently only destroys highlight colors for better performance")
	fmt.Printf("-fg=%f	lightness of the picked forground\n", opts.foregroundLightness)
	fmt.Printf("-bg=%f	lightness of the picked background\n", opts.backgroundLightness)
	fmt.Println("-ok		default off, if given uses oklab for color picking logic")
}

func cli_opts_prepare() (cli_opts, bool) {
	args := os.Args[1:]
	opts := cli_opts_get_default()

	for _, arg := range args {
		switch arg {
		default:
			opts.filePath = arg
		}

		if strings.Contains(arg, "-ok") {
			opts.useoklab = true
		}

		if strings.Contains(arg, "-w=") {
			f, err := strconv.ParseFloat(arg[3:], 64)
			if err != nil {
				fmt.Println(err)
				return opts, false
			}
			opts.lightnessWeight = f
		}

		if strings.Contains(arg, "-fg=") {
			f, err := strconv.ParseFloat(arg[4:], 64)
			if err != nil {
				fmt.Println(err)
				return opts, false
			}
			opts.foregroundLightness = f
		}

		if strings.Contains(arg, "-bg=") {
			f, err := strconv.ParseFloat(arg[4:], 64)
			if err != nil {
				fmt.Println(err)
				return opts, false
			}
			opts.backgroundLightness = f
		}

		if strings.Contains(arg, "-d=") {
			i, err := strconv.Atoi(arg[3:])
			if err != nil {
				fmt.Println(err)
				return opts, false
			}
			opts.downsampleFactor = i
		}
	}

	if opts.filePath == "" {
		return opts, false
	}

	return opts, true
}

func ansii_print_info_ln(s string) {
	fmt.Printf(ansii_get_color_sequence(0x0055FF55)+"%s\n"+ansii_get_terminator(), s)
}

func config_load_cache(imagecachedir string) {
	usrcachedir, err := os.UserCacheDir()
	if err != nil {
		println(err)
		return
	}
	userconfdir, err := os.UserConfigDir()
	if err != nil {
		println(err)
		return
	}

	kittycachepath := imagecachedir + "/colors-kitty.conf"
	waybarcachepath := imagecachedir + "/colors-waybar.css"
	hyprcachepath := imagecachedir + "/colors.lua"

	cachedir := usrcachedir + "/wal"
	confdir := userconfdir + "/hypr"
	fmt.Printf("copying %s to %s\n", kittycachepath, cachedir)
	kcp := exec.Command("cp", kittycachepath, cachedir)
	kcp.Output()

	fmt.Printf("copying %s to %s\n", waybarcachepath, cachedir)
	wcp := exec.Command("cp", waybarcachepath, cachedir)
	wcp.Output()

	fmt.Printf("copying %s to %s\n", hyprcachepath, confdir)
	hcp := exec.Command("cp", hyprcachepath, confdir)
	hcp.Output()
}

func image_get_hash(imagepath string, optsid string) string {
	hashcmd := exec.Command("sha256sum", imagepath)
	imagehashbytes, err := hashcmd.Output()
	if err != nil {
		println(err)
		return "67"
	}
	imagehash := string(imagehashbytes)
	imagehash = strings.Split(imagehash, " ")[0]
	return imagehash + optsid
}

// cache_dir_path [string], success [bool]
func config_check_cache(imagehash string) (string, bool) {
	cachedir, err := os.UserCacheDir()
	if err != nil {
		println(err)
		return "", false
	}

	cachedir += "/okwall"
	fmt.Printf("trying to read cache from: %s\n", cachedir)
	//TODO: create okwall cache dir of not there
	direntries, err := os.ReadDir(cachedir)
	if err != nil {
		println(err)
		return "", false
	}

	for _, d := range direntries {
		// fmt.Println(cachedir + "/" + d.Name())
		if d.Name() == imagehash {
			return cachedir + "/" + d.Name(), true
		}
	}

	fmt.Println("found no cache for the given image...")
	return "", false
}

func config_create_cache(imagehash string) {
	cachedir, err := os.UserCacheDir()
	if err != nil {
		println(err)
		return
	}
	configdir, err := os.UserConfigDir()
	if err != nil {
		println(err)
		return
	}

	kittycolors := cachedir + "/wal/colors-kitty.conf"
	waybarcolors := cachedir + "/wal/colors-waybar.css"
	hyprcolors := configdir + "/hypr/colors.lua"

	cdir := cachedir + "/okwall/" + imagehash
	fmt.Printf("creating new cache entry at: %s\n", cdir)
	mkdircmd := exec.Command("mkdir", cdir)
	mkdircmd.Output()

	fmt.Printf("copying %s to %s\n", kittycolors, cdir)
	kcp := exec.Command("cp", kittycolors, cdir)
	kcp.Output()

	fmt.Printf("copying %s to %s\n", waybarcolors, cdir)
	wcp := exec.Command("cp", waybarcolors, cdir)
	wcp.Output()

	fmt.Printf("copying %s to %s\n", hyprcolors, cdir)
	hcp := exec.Command("cp", hyprcolors, cdir)
	hcp.Output()
}

func main() {
	opts, valid := cli_opts_prepare()
	if !valid {
		cli_print_helptext()
		return
	}
	optsid := strings.ReplaceAll(fmt.Sprint(opts), " ", "")
	optsid = strings.ReplaceAll(optsid, "/", "")
	optsid = strings.ReplaceAll(optsid, "{", "")
	optsid = strings.ReplaceAll(optsid, "}", "")
	optsid = strings.ReplaceAll(optsid, ".", "")
	fmt.Println(optsid)

	// don't process 40 million pixels again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again and again danke

	imagehash := image_get_hash(opts.filePath, optsid)
	cachedir, iscached := config_check_cache(imagehash)
	if iscached {
		config_load_cache(cachedir)
		return
	}

	// start := time.Now()
	image := image_read(opts)
	// ansii_print_info_ln("-> image_read")
	// ansii_print_info_ln(fmt.Sprintf("-> %dms", time.Since(start).Milliseconds()))

	// start = time.Now()
	colormap := image_get_colormap(image, opts)
	// ansii_print_info_ln("-> image_get_colormap")
	// ansii_print_info_ln(fmt.Sprintf("-> %dms", time.Since(start).Milliseconds()))

	// start := time.Now()
	colors := colormap_sort(colormap, opts)
	// ansii_print_info_ln("-> colormap_sort")
	// ansii_print_info_ln(fmt.Sprintf("-> %dms", time.Since(start).Milliseconds()))

	// start = time.Now()
	palette := colors_generate_palette(colors, opts)
	// ansii_print_info_ln("-> colors_generate_palette")
	// ansii_print_info_ln(fmt.Sprintf("-> %dms", time.Since(start).Milliseconds()))

	// start = time.Now()
	config_write_files(palette)
	config_create_cache(imagehash)
	// ansii_print_info_ln("-> config_write_files")
	// ansii_print_info_ln(fmt.Sprintf("-> %dms", time.Since(start).Milliseconds()))
}
