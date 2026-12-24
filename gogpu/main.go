package main

import (
	"log"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/desktop"
)

func main() {
	isDark := detectSystemDark()

	gogpuApp := gogpu.NewApp(
		gogpu.DefaultConfig().
			WithTitle("Mortgage Calculator").
			WithSize(windowWidth, windowHeight).
			WithMinSize(minWinWidth, minWinHeight),
	)

	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(uiThemeForMode(isDark)),
	)

	ui := newMortgageUI(isDark, gogpuApp, uiApp)
	uiApp.SetRoot(ui.root)

	if err := desktop.Run(gogpuApp, uiApp); err != nil {
		log.Fatal(err)
	}
}
