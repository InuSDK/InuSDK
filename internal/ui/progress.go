// File for the progress bar
package ui

import (
	"fmt"
	"os"

	"github.com/InuSDK/InuSDK/internal/preferences"
	"github.com/schollz/progressbar/v3"
)

func barTheme(prefs preferences.Preferences) progressbar.Theme {
	// Switch between different themes across the application
	switch prefs.Theme {
	case "mono":
		return progressbar.Theme{Saucer: "=", SaucerHead: ">", SaucerPadding: " ", BarStart: "[", BarEnd: "]"}
	case "minimal":
		return progressbar.Theme{Saucer: "#", SaucerHead: "#", SaucerPadding: " "}
	default:
		return progressbar.Theme{
			Saucer:        "[magenta]=[reset]",
			SaucerHead:    "[green]#[reset]",
			SaucerPadding: " ",
			BarStart:      "{",
			BarEnd:        "}",
		}
	}
}

func NewDownloadBar(total int64) *progressbar.ProgressBar {
	prefs := preferences.Load()

	return progressbar.NewOptions64(
		total,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription("   Downloading"),
		progressbar.OptionSetVisibility(!prefs.Quiet),
		progressbar.OptionShowBytes(true),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(40),
		progressbar.OptionEnableColorCodes(prefs.Theme != "mono"),
		progressbar.OptionSetRenderBlankState(true),
		progressbar.OptionSetTheme(barTheme(prefs)),
		progressbar.OptionOnCompletion(func() { fmt.Fprintln(os.Stderr) }),
	)
}

func NewSpinner(description string) *progressbar.ProgressBar {
	prefs := preferences.Load()

	return progressbar.NewOptions(
		-1,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription(description),
		progressbar.OptionSetVisibility(!prefs.Quiet),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionOnCompletion(func() { fmt.Fprintln(os.Stderr) }),
	)
}
