package main

import (
	"duckcat/internal/app"
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
)

func main() {
	a := &app.App{}

	if err := a.Init(); err != nil {
		log.Fatal(err)
	}

	mygo.Use(updater.Plugin)
	appItems := []*mygo.MenuItem{
		{Role: mygo.RoleAbout},
		updater.MenuItem(),
		mygo.Separator(),
		a.SettingsMenuItem(),
		mygo.Separator(),
	}
	if runtime.GOOS == "darwin" {
		appItems = append(appItems,
			// Non-nil empty submenu so MyGo's darwin backend registers NSApp.setServicesMenu:.
			&mygo.MenuItem{Role: mygo.RoleServices, Submenu: []*mygo.MenuItem{}},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleHide},
			&mygo.MenuItem{Role: mygo.RoleHideOthers},
			&mygo.MenuItem{Role: mygo.RoleUnhide},
			mygo.Separator(),
		)
	}
	appItems = append(appItems, &mygo.MenuItem{Role: mygo.RoleQuit})

	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Duckcat", Submenu: appItems},
		{Role: mygo.RoleEditMenu},
		a.ViewMenuItem(),
		{Role: mygo.RoleWindowMenu},
	}))
	mygo.Theme.SetSource(a.ThemeSource())
	mygo.Theme.OnUpdated(a.OnSystemThemeUpdated)

	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:                "Duckcat",
			Width:                1000,
			Height:               618,
			MinWidth:             350,
			MinHeight:            280,
			StateKey:             "main", // Opens where the user left it last time.
			TitleBarStyle:        mygo.TitleBarHidden,
			TitleBarHeight:       app.TitleBarHeight,
			TrafficLightPosition: &mygo.Point{X: 14, Y: 13},
			BackgroundColor:      a.InitialBackgroundColor(),
			Content:              ui.View(a.View),
		})
		a.Start(window)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
