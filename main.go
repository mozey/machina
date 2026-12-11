package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main initializes the application, opens the SQLite store, creates a window,
// and runs the app until it exits.
func main() {

	store, err := OpenStore()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Services' is a list of Go struct instances. The frontend has access to the
	// methods of these instances via generated bindings.
	// 'Mac' options tailor the application when running on macOS.
	app := application.New(application.Options{
		Name:        "machina",
		Description: "Cross-platform typing tutor",
		Services: []application.Service{
			application.NewService(&AppService{store: store}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "machina",
		Width:  1100,
		Height: 780,
		// Fixed-size window sized to fit the lesson + keyboard with the finger
		// label and method picker stacked under it (and the Stats page) without
		// scrolling. The hidden-inset title bar reserves a 50px band at the top
		// on macOS, so the usable height is the window height minus 50px. 780px
		// leaves ~24px of slack below the finished-state stats/Restart button.
		DisableResize: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			// Same hidden-inset look as MacTitleBarHiddenInset, but with
			// HideTitle disabled so macOS draws the window title (set above via
			// WebviewWindowOptions.Title) in the title-bar area next to the
			// traffic lights. This keeps the translucent "content floats behind
			// the title bar" aesthetic while still showing the native title.
			TitleBar: application.MacTitleBar{
				AppearsTransparent:   true,
				Hide:                 false,
				HideTitle:            false,
				FullSizeContent:      true,
				UseToolbar:           true,
				HideToolbarSeparator: true,
			},
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	// Add an "Open Developer Tools" item to a View menu in the application menu
	// bar (dev builds only; the production build compiles the OpenDevTools role
	// out to nil). The AppMenu role comes first because macOS treats the first
	// top-level menu as the app menu and labels it with the app name; without it
	// the View menu is relabeled to the app name instead.
	menu := app.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddSubmenu("View").AddRole(application.OpenDevTools)

	// Add a "Navigate" submenu whose items emit a `navigate` Wails event that
	// the frontend listens for to switch pages.
	navigate := menu.AddSubmenu("Navigate")
	navigate.Add("Typing Tutor").OnClick(func(ctx *application.Context) {
		app.Event.Emit("navigate", "tutor")
	})
	navigate.Add("Lessons").OnClick(func(ctx *application.Context) {
		app.Event.Emit("navigate", "lessons")
	})
	navigate.Add("Stats").OnClick(func(ctx *application.Context) {
		app.Event.Emit("navigate", "stats")
	})

	app.Menu.Set(menu)

	// Run the application. This blocks until the application has been exited.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
