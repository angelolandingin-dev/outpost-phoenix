package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var versionFile string

// Build-time variables overridden via -ldflags in CI releases. When they are
// not overridden, the embedded VERSION file supplies them so a local `go build`
// cannot ship a stale version number.
var (
	AppVersion  = ""
	RepoOwner   = "angelolandingin-dev"
	RepoName    = "outpost-phoenix"
	KlipyAPIKey = ""
)

func main() {
	if strings.TrimSpace(AppVersion) == "" {
		AppVersion = strings.TrimSpace(versionFile)
	}
	waitForUpdate := false
	for _, arg := range os.Args[1:] {
		if arg == "--updated" {
			waitForUpdate = true
			break
		}
	}
	if !AcquireSingleInstance("Outpost Phoenix", waitForUpdate) {
		return
	}
	defer ReleaseSingleInstance()

	cleanupOldBinary()
	InitWindowsAppIdentity()

	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "Outpost Phoenix",
		Width:            1140,
		Height:           760,
		MinWidth:         820,
		MinHeight:        540,
		Frameless:        true,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: app.localMediaHandler(),
		},
		BackgroundColour: &options.RGBA{R: 12, G: 13, B: 16, A: 255},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme:               windows.Dark,
			WebviewUserDataPath: webviewUserDataPath(),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

func webviewUserDataPath() string {
	appData, err := os.UserConfigDir()
	if err != nil || appData == "" {
		appData = os.Getenv("APPDATA")
	}
	if appData == "" {
		appData = os.TempDir()
	}
	return filepath.Join(appData, "outpost-phoenix", "WebView2")
}
