package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

type IconSize struct {
	Size    float64
	Scale   int
	Idiom   string
	Role    string // watchOS only
	Subtype string // watchOS only
}

type ContentsImage struct {
	Size     string `json:"size"`
	Idiom    string `json:"idiom"`
	Filename string `json:"filename"`
	Scale    string `json:"scale"`
	Role     string `json:"role,omitempty"`
	Subtype  string `json:"subtype,omitempty"`
}

type ContentsJSON struct {
	Images []ContentsImage `json:"images"`
	Info   struct {
		Version int    `json:"version"`
		Author  string `json:"author"`
	} `json:"info"`
}

type AndroidSize struct {
	Name string
	Size int
}

var iPhoneSizes = []IconSize{
	{20, 2, "iphone", "", ""},
	{20, 3, "iphone", "", ""},
	{29, 2, "iphone", "", ""},
	{29, 3, "iphone", "", ""},
	{40, 2, "iphone", "", ""},
	{40, 3, "iphone", "", ""},
	{60, 2, "iphone", "", ""},
	{60, 3, "iphone", "", ""},
	{76, 2, "ipad", "", ""},
	{76, 1, "ipad", "", ""},
	{1024, 1, "ios-marketing", "", ""},
}

var iPadSizes = []IconSize{
	{20, 1, "ipad", "", ""},
	{20, 2, "ipad", "", ""},
	{29, 1, "ipad", "", ""},
	{29, 2, "ipad", "", ""},
	{40, 1, "ipad", "", ""},
	{40, 2, "ipad", "", ""},
	{76, 1, "ipad", "", ""},
	{76, 2, "ipad", "", ""},
	{83.5, 2, "ipad", "", ""},
	{1024, 1, "ios-marketing", "", ""},
}

var watchOSSizes = []IconSize{
	{24, 2, "watch", "notificationCenter", "38mm"},
	{27.5, 2, "watch", "notificationCenter", "42mm"},
	{29, 2, "watch", "companionSettings", ""},
	{29, 3, "watch", "companionSettings", ""},
	{40, 2, "watch", "appLauncher", "38mm"},
	{44, 2, "watch", "appLauncher", "40mm"},
	{50, 2, "watch", "appLauncher", "44mm"},
	{1024, 1, "watch-marketing", "", ""},
}

var macOSSizes = []IconSize{
	{16, 1, "mac", "", ""},
	{16, 2, "mac", "", ""},
	{32, 1, "mac", "", ""},
	{32, 2, "mac", "", ""},
	{64, 1, "mac", "", ""},
	{64, 2, "mac", "", ""},
	{128, 1, "mac", "", ""},
	{128, 2, "mac", "", ""},
	{256, 1, "mac", "", ""},
	{256, 2, "mac", "", ""},
	{512, 1, "mac", "", ""},
}

var androidSizes = []AndroidSize{
	{"mipmap-mdpi", 48},
	{"mipmap-hdpi", 72},
	{"mipmap-xhdpi", 96},
	{"mipmap-xxhdpi", 144},
	{"mipmap-xxxhdpi", 192},
	{"playstore", 512},
}

func main() {
	inputFile := flag.String("input", "", "Path to 1024x1024 PNG image")
	outputDir := flag.String("output", "AppIcons", "Output directory")
	androidName := flag.String("android-name", "ic_launcher", "Filename for Android icons (without extension)")
	platforms := flag.String("platforms", "all", "Comma-separated platforms: iphone,ipad,watch,macos,android or 'all'")
	flag.Parse()

	// Allow positional argument as input
	if *inputFile == "" && flag.NArg() > 0 {
		*inputFile = flag.Arg(0)
	}

	if *inputFile == "" {
		fmt.Fprintln(os.Stderr, "Usage: app-icon-generator [flags] <input.png>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Generates app icons for iOS, macOS, watchOS, and Android from a 1024x1024 PNG.")
		fmt.Fprintln(os.Stderr, "")
		flag.PrintDefaults()
		os.Exit(1)
	}

	src, err := loadPNG(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading image: %v\n", err)
		os.Exit(1)
	}

	bounds := src.Bounds()
	if bounds.Dx() != 1024 || bounds.Dy() != 1024 {
		fmt.Fprintf(os.Stderr, "Error: image must be 1024x1024, got %dx%d\n", bounds.Dx(), bounds.Dy())
		os.Exit(1)
	}

	selectedPlatforms := parsePlatforms(*platforms)

	generated := 0

	if selectedPlatforms["iphone"] {
		n, err := generateAppleIcons(src, *outputDir, "AppIcon-iPhone.appiconset", "iPhone", iPhoneSizes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating iPhone icons: %v\n", err)
			os.Exit(1)
		}
		generated += n
	}

	if selectedPlatforms["ipad"] {
		n, err := generateAppleIcons(src, *outputDir, "AppIcon-iPad.appiconset", "iPad", iPadSizes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating iPad icons: %v\n", err)
			os.Exit(1)
		}
		generated += n
	}

	if selectedPlatforms["watch"] {
		n, err := generateAppleIcons(src, *outputDir, "AppIcon-watchOS.appiconset", "watchOS", watchOSSizes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating watchOS icons: %v\n", err)
			os.Exit(1)
		}
		generated += n
	}

	if selectedPlatforms["macos"] {
		n, err := generateAppleIcons(src, *outputDir, "AppIcon-macOS.appiconset", "macOS", macOSSizes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating macOS icons: %v\n", err)
			os.Exit(1)
		}
		generated += n
	}

	if selectedPlatforms["android"] {
		n, err := generateAndroidIcons(src, *outputDir, *androidName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating Android icons: %v\n", err)
			os.Exit(1)
		}
		generated += n
	}

	fmt.Printf("✅ Generated %d icons in %s/\n", generated, *outputDir)
}

func parsePlatforms(s string) map[string]bool {
	result := map[string]bool{}
	if s == "all" {
		for _, p := range []string{"iphone", "ipad", "watch", "macos", "android"} {
			result[p] = true
		}
		return result
	}
	for _, p := range strings.Split(s, ",") {
		result[strings.TrimSpace(strings.ToLower(p))] = true
	}
	return result
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func resizeImage(src image.Image, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

func savePNG(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func formatSize(size float64) string {
	if size == float64(int(size)) {
		return fmt.Sprintf("%d", int(size))
	}
	return fmt.Sprintf("%.1f", size)
}

func generateAppleIcons(src image.Image, outputDir, subDir, label string, sizes []IconSize) (int, error) {
	dir := filepath.Join(outputDir, subDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, err
	}

	contents := ContentsJSON{}
	contents.Info.Version = 1
	contents.Info.Author = "app-icon-generator-cli"

	generated := 0
	seen := map[string]bool{}

	for _, s := range sizes {
		pixelSize := int(s.Size * float64(s.Scale))
		sizeStr := formatSize(s.Size)
		filename := fmt.Sprintf("icon_%sx%s@%dx.png", sizeStr, sizeStr, s.Scale)

		// Avoid duplicate filenames
		if seen[filename] {
			continue
		}
		seen[filename] = true

		img := resizeImage(src, pixelSize)
		outPath := filepath.Join(dir, filename)
		if err := savePNG(img, outPath); err != nil {
			return 0, fmt.Errorf("saving %s: %w", outPath, err)
		}

		entry := ContentsImage{
			Size:     fmt.Sprintf("%sx%s", sizeStr, sizeStr),
			Idiom:    s.Idiom,
			Filename: filename,
			Scale:    fmt.Sprintf("%dx", s.Scale),
		}
		if s.Role != "" {
			entry.Role = s.Role
		}
		if s.Subtype != "" {
			entry.Subtype = s.Subtype
		}
		contents.Images = append(contents.Images, entry)
		generated++
	}

	contentsPath := filepath.Join(dir, "Contents.json")
	data, err := json.MarshalIndent(contents, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(contentsPath, data, 0644); err != nil {
		return 0, err
	}

	fmt.Printf("  📱 %s: %d icons → %s/\n", label, generated, subDir)
	return generated, nil
}

func generateAndroidIcons(src image.Image, outputDir, filename string) (int, error) {
	dir := filepath.Join(outputDir, "android")
	generated := 0

	for _, s := range androidSizes {
		subDir := filepath.Join(dir, s.Name)
		if err := os.MkdirAll(subDir, 0755); err != nil {
			return 0, err
		}

		img := resizeImage(src, s.Size)
		outPath := filepath.Join(subDir, filename+".png")
		if err := savePNG(img, outPath); err != nil {
			return 0, fmt.Errorf("saving %s: %w", outPath, err)
		}
		generated++
	}

	fmt.Printf("  🤖 Android: %d icons → android/\n", generated)
	return generated, nil
}
