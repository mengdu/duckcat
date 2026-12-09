package app

import (
	"duckcat/internal/app/attach"
	"duckcat/internal/app/catalog"
	"duckcat/internal/app/extensions"
	"duckcat/internal/app/host"
	"duckcat/internal/app/query"
	"duckcat/internal/app/querylogs"
	"duckcat/internal/app/quickopen"
	"duckcat/internal/app/result"
	"duckcat/internal/app/savedquery"
	"duckcat/internal/app/settings"
	"duckcat/internal/db"
	"duckcat/internal/logger"
	"duckcat/internal/theme"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mengdu/mo"
)

const TitleBarHeight = host.TitleBarHeight

// App assembles feature modules and owns the main window shell. Feature state
// lives in the modules; callbacks below describe the few links between them.
type App struct {
	*host.Host
	Query        *query.Module
	Results      *result.Module
	Catalog      *catalog.Module
	SavedQueries *savedquery.Module
	Attach       *attach.Module
	Extensions   *extensions.Module
	Settings     *settings.Module
	QueryLogs    *querylogs.Module
	QuickOpen    *quickopen.Module

	sidebarTab          sidebarSection
	commandCenterHandle ui.Handle
	themeFade           theme.Fade
}

func (a *App) Init() error {
	if mygo.IsDev() {
		return a.InitAt(filepath.Join("./tmp", ".duckcat"))
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return a.InitAt(filepath.Join(dir, ".duckcat"))
}

// InitAt uses an explicit application directory, also used by isolated UI tests.
func (a *App) InitAt(homeDir string) error {
	if err := os.MkdirAll(homeDir, 0755); err != nil {
		return err
	}
	a.Host = &host.Host{HomeDir: homeDir, SidebarWidth: 260}
	if err := a.LoadConfig(); err != nil {
		return err
	}
	a.LogFile = filepath.Join(homeDir, "app.log")
	if err := logger.Init(a.LogFile, mygo.IsDev()); err != nil {
		return err
	}
	a.DB = &db.DB{}
	if err := a.DB.Init(filepath.Join(homeDir, "duckcat.db")); err != nil {
		return err
	}
	a.DB.SetLogFile(a.LogFile)
	a.Themes = theme.NewRegistry(filepath.Join(homeDir, "themes"))
	for _, e := range a.Themes.LoadErrors() {
		mo.Warnf("load theme %s fail: %s", e.Path, e.Err)
	}
	a.Palette = a.ResolvePalette(true)
	a.initModules()
	a.Query.RestoreSession()
	mo.Info("Start...")
	return nil
}

// initModules wires feature requests here rather than allowing packages to
// import the application or form cycles. All callbacks run on the UI thread.
func (a *App) initModules() {
	h := a.Host
	a.Catalog = &catalog.Module{Host: h, SchemasByDB: make(map[string][]string)}
	a.SavedQueries = &savedquery.Module{Host: h, Store: savedquery.Store{HomeDir: h.HomeDir, DB: h.DB}}
	a.Results = &result.Module{Host: h}
	a.Results.LoadExportHistory()
	a.Query = &query.Module{Host: h, Catalog: a.Catalog, SavedQueries: a.SavedQueries, Results: a.Results}
	a.Attach = &attach.Module{Host: h, Catalog: a.Catalog, OnCatalogChanged: a.Catalog.Refresh}
	a.Extensions = &extensions.Module{Host: h}
	a.Settings = &settings.Module{Host: h}
	a.QueryLogs = &querylogs.Module{Host: h}
	a.QuickOpen = &quickopen.Module{Host: h}

	h.InvalidateSettings = a.Settings.InvalidateWindow
	a.Query.EmptyView = a.emptyWorkspaceView
	a.Query.OnActivated = a.QuickOpen.Remember
	a.Query.QueryLogsButton = a.QueryLogs.ButtonView
	a.Query.OnCatalogChanged = func(database string) {
		a.Catalog.Refresh()
		if database != "" {
			a.Catalog.RefreshSchemas(database)
		}
	}
	a.Catalog.ActiveDatabase = func() string {
		if tab := a.Query.ActiveTab(); tab != nil {
			return tab.Database
		}
		return ""
	}
	a.Results.FindDocument = func(id string) *result.Document {
		if tab := a.Query.FindTab(id); tab != nil {
			return tab.ResultDocument()
		}
		return nil
	}
	a.SavedQueries.OnOpen = a.Query.OpenPanelTab
	a.SavedQueries.OnDelete = a.Query.CloseTabForPanel
	a.SavedQueries.IsActive = a.Query.IsPanelActive
	a.SavedQueries.OnRename = func(panel savedquery.Panel) {
		a.Query.RenameDialog = query.RenameDialogState{Open: true, OldTitle: panel.Title, Name: panel.Title}
	}
	a.SavedQueries.OnLoaded = func(items []savedquery.Item) {
		if len(a.Query.Tabs) == 0 && len(items) > 0 {
			a.Query.OpenPanelTab(items[0].Panel, false)
		}
	}
	a.QueryLogs.InsertSQL = a.Query.InsertIntoActiveEditor
	a.QueryLogs.OpenQuery = func(database, schema, sql string, run bool) { a.Query.NewScratchpadTab(database, schema, sql, run) }
	a.QuickOpen.Items = a.quickOpenItems
	a.QuickOpen.ActiveKey = a.activeQuickQueryKey
	a.QuickOpen.Loading = func() bool { return a.SavedQueries.Loading }
	a.QuickOpen.BeforeOpen = func() {
		if len(a.SavedQueries.Items) == 0 && !a.SavedQueries.Loading {
			a.SavedQueries.Refresh()
		}
	}
	a.QuickOpen.OnSelect = func(item quickopen.Item) {
		if item.Kind == quickopen.Saved {
			a.Query.OpenPanelTab(item.Panel, false)
		} else {
			a.Query.SetActiveTab(item.TabID)
		}
	}
}

// Start loads window data only after DispatchFor can publish worker results.
func (a *App) Start(window *mygo.Window) {
	a.MainWindow = window
	stopScaleWatch := host.WatchDisplayScale(window, func(scale float32) {
		if a.MainWindow != window || a.DisplayScale == scale {
			return
		}
		a.DisplayScale = scale
		window.Invalidate()
	})
	window.OnClosed(func() {
		stopScaleWatch()
		a.Query.FlushSession()
		a.Results.FlushExportHistory()
		if a.MainWindow == window {
			a.MainWindow = nil
			a.Catalog.Loading = false
			a.SavedQueries.Loading = false
			a.Extensions.Loading = false
		}
		a.Settings.Close()
	})
	a.Extensions.Init()
	if err := a.Attach.Init(); err != nil {
		mo.Errorf("init attachs fail: %s", err)
	}
	a.Catalog.Refresh()
	a.Extensions.Refresh()
	a.SavedQueries.Refresh()
	a.Catalog.LoadSQLCatalog()
}

func (a *App) SettingsMenuItem() *mygo.MenuItem { return a.Settings.SettingsMenuItem() }

func (a *App) ToggleSidebar() {
	a.SidebarHidden = !a.SidebarHidden
	a.Invalidate()
}

// ViewMenuItem returns the View application menu with working sidebar and zoom items.
func (a *App) ViewMenuItem() *mygo.MenuItem {
	items := []*mygo.MenuItem{
		{
			ID:          "toggle-sidebar",
			Label:       "Toggle Sidebar",
			Accelerator: "CmdOrCtrl+B",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.ToggleSidebar() },
		},
		mygo.Separator(),
		{Role: mygo.RoleResetZoom, Click: func(*mygo.MenuItem, *mygo.Window) { a.ResetZoom() }},
		{Role: mygo.RoleZoomIn, Click: func(*mygo.MenuItem, *mygo.Window) { a.ZoomIn() }},
		{Role: mygo.RoleZoomOut, Click: func(*mygo.MenuItem, *mygo.Window) { a.ZoomOut() }},
		mygo.Separator(),
		{Role: mygo.RoleToggleFullScreen},
	}
	if mygo.IsDev() {
		items = append(items,
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleToggleDevTools},
		)
	}
	return &mygo.MenuItem{
		Role:    mygo.RoleViewMenu,
		Submenu: items,
	}
}
