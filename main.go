package main

import (
	"changeme/service"
	"context"
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"log"

	"github.com/mengdu/mo"
	"github.com/wailsapp/wails/v3/pkg/application"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

type JSONLogger struct {
	encoder *json.Encoder
}

func (l *JSONLogger) Log(ctx context.Context, level mo.Level, msg string, kv []mo.Field) {
	line := map[string]interface{}{
		"level": strings.ToLower(level.String()),
		"msg":   msg,
	}

	for _, v := range kv {
		line[v.Key()] = v.Value()
	}

	l.encoder.Encode(line)
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
		os.Exit(-1)
	}

	workDir := filepath.Join(homeDir, ".duckcat")
	panelsDir := filepath.Join(workDir, "panels")
	err = os.MkdirAll(filepath.Join(panelsDir, ".duckcat"), 0755)
	if err != nil {
		log.Fatal(err)
		os.Exit(-1)
	}

	dbfile := filepath.Join(workDir, "duckcat.db")
	db, err := InitDB(dbfile)
	if err != nil {
		log.Fatal(err)
		os.Exit(-1)
	}
	defer db.Close()

	logfile := filepath.Join(workDir, "run.log")
	logout := &lumberjack.Logger{
		Filename:   logfile,
		MaxSize:    500, // MB
		MaxBackups: 10,
		MaxAge:     30, // days
		Compress:   false,
		LocalTime:  false,
	}

	logger := &JSONLogger{
		encoder: json.NewEncoder(logout),
	}

	mo.SetRecorder(logger)
	mo.SetBase(
		mo.Value("ts", mo.Timestamp(time.RFC3339)),
	)
	mo.Info("Starting...")

	queryService := service.NewQueryService(db, workDir, logfile)
	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "Duckcat",
		Description: "Duckcat database client",
		Services: []application.Service{
			application.NewService(queryService),
			application.NewService(service.NewPanelService(panelsDir)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	queryService.SetApp(app)

	menu := app.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.EditMenu)
	app.Menu.Set(menu)

	// Create context menu
	columnHeaderContextMenu := app.ContextMenu.New()
	columnHeaderContextMenu.Add("Copy column name").OnClick(func(ctx *application.Context) {
		data := ctx.ContextMenuData()
		app.Clipboard.SetText(data)
	})

	app.ContextMenu.Add("col-header", columnHeaderContextMenu)

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Duckcat",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			Backdrop: application.MacBackdropTranslucent,
			TitleBar: application.MacTitleBar{
				AppearsTransparent:   false,
				Hide:                 false,
				HideTitle:            false,
				FullSizeContent:      false,
				UseToolbar:           false,
				HideToolbarSeparator: false,
			},
		},
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		URL:              "/",
	})

	// Run the application. This blocks until the application has been exited.
	err = app.Run()
	if err != nil {
		mo.Errorw("App run fail", mo.Value("err", err))

		dislog := app.Dialog.Error().
			SetTitle("Something wrong!").
			SetMessage(err.Error())
		dislog.AttachToWindow(win)
		dislog.Show()
	}
}
