package main

import (
	"embed"
	"fmt"
	"log"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var versionFile string

// main initializes the application, opens the SQLite store, creates a window,
// and runs the app until it exits.
func main() {

	store, err := OpenStore()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	service := &AppService{store: store}
	schemaVersion, err := service.SchemaVersion()
	if err != nil {
		schemaVersion = "unknown"
	}
	version := strings.TrimSpace(versionFile)

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Services' is a list of Go struct instances. The frontend has access to the
	// methods of these instances via generated bindings.
	// 'Mac' options tailor the application when running on macOS.
	app := application.New(application.Options{
		Name: "machina",
		// The native About panel (AppMenu role) shows Name as its title and
		// Description as its message, so the version and schema version ride
		// along on the description's following lines.
		Description: fmt.Sprintf(
			"Cross-platform typing tutor\nVersion %s\nSQLite schema %s", version, schemaVersion,
		),
		Services: []application.Service{
			application.NewService(service),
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

	// macOS treats the first top-level menu as the app menu and labels it with
	// the app name; without it the View menu is relabeled to the app name
	// instead. Built manually rather than via the AppMenu role: the role's
	// About item uses the native orderFrontStandardAboutPanel selector, which
	// shows the bundle Info.plist and ignores our Description. The custom
	// About item routes to Wails's About dialog (Name + Description), which
	// carries the version and schema version. The role is a no-op on other
	// platforms (NewAppMenu returns nil), so this is darwin-only too.
	menu := app.NewMenu()
	if runtime.GOOS == "darwin" {
		appMenu := menu.AddSubmenu("machina")
		appMenu.Add("About machina").OnClick(func(ctx *application.Context) {
			app.Menu.ShowAbout()
		})
		appMenu.AddRole(application.ServicesMenu)
		appMenu.AddSeparator()
		appMenu.AddRole(application.Hide)
		appMenu.AddRole(application.HideOthers)
		appMenu.AddRole(application.UnHide)
		appMenu.AddSeparator()
		appMenu.AddRole(application.Quit)
	}

	// Add an "Open Developer Tools" item to a View menu in the application
	// menu bar (dev builds only; the production build compiles the OpenDevTools
	// role out to nil).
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
