# app-icon-generator

A CLI tool that generates app icons for all platforms from a single 1024x1024 PNG image — similar to [appicon.co](https://www.appicon.co/), but runs locally.

## Install

### Homebrew

```bash
brew install febriliankr/tap/app-icon-generator
```

### Go

```bash
go install github.com/febriliankr/app-icon-generator@latest
```

## Usage

```bash
app-icon-generator icon.png
```

### Options

```
-output string      Output directory (default "AppIcons")
-platforms string    Comma-separated: iphone,ipad,watch,macos,android (default "all")
-android-name string  Android icon filename without extension (default "ic_launcher")
```

### Examples

```bash
# Generate for all platforms
app-icon-generator icon.png

# Only iOS and Android
app-icon-generator -platforms iphone,android icon.png

# Custom output directory
app-icon-generator -output MyIcons icon.png

# Custom Android filename
app-icon-generator -android-name app_icon icon.png
```

## Output

```
AppIcons/
├── AppIcon-iPhone.appiconset/   # 11 icons + Contents.json
├── AppIcon-iPad.appiconset/     # 10 icons + Contents.json
├── AppIcon-watchOS.appiconset/  #  8 icons + Contents.json
├── AppIcon-macOS.appiconset/    # 11 icons + Contents.json
└── android/
    ├── mipmap-mdpi/             # 48x48
    ├── mipmap-hdpi/             # 72x72
    ├── mipmap-xhdpi/            # 96x96
    ├── mipmap-xxhdpi/           # 144x144
    ├── mipmap-xxxhdpi/          # 192x192
    └── playstore/               # 512x512
```

Apple platform folders include `Contents.json` for direct use as Xcode asset catalogs.

## Requirements

- Go 1.25+
- Input image must be a 1024x1024 PNG
