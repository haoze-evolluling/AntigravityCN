package main

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/icons/*.svg assets/logo.svg
var iconFiles embed.FS

func mustIcon(name string) *ui.SVG {
	data, err := iconFiles.ReadFile("assets/icons/" + name + ".svg")
	if err != nil {
		panic("missing icon: " + name)
	}
	return ui.MustParseSVG(data)
}

func mustLogo() *ui.SVG {
	data, err := iconFiles.ReadFile("assets/logo.svg")
	if err != nil {
		panic("missing logo")
	}
	return ui.MustParseSVG(data)
}

var (
	icTranslate     = mustIcon("translate")
	icSettings      = mustIcon("settings")
	icWarningFill   = mustIcon("warning_fill")
	icDescription   = mustIcon("description")
	icDescriptionF  = mustIcon("description_fill")
	icWebAssetFill  = mustIcon("web_asset_fill")
	icContentCopy   = mustIcon("content_copy")
	icFolderOpen    = mustIcon("folder_open")
	icDeleteSweep   = mustIcon("delete_sweep")
	icRefresh       = mustIcon("refresh")
	icInfo          = mustIcon("info")
	icInfoFill      = mustIcon("info_fill")
	icRocketLaunch  = mustIcon("rocket_launch_fill")
	icBackupRestore = mustIcon("settings_backup_restore")
	icPalette       = mustIcon("palette")
	icDesktopWin    = mustIcon("desktop_windows")
	icLightMode     = mustIcon("light_mode")
	icDarkMode      = mustIcon("dark_mode")
	icLockFill      = mustIcon("lock_fill")
	icArrowOutward  = mustIcon("arrow_outward")
	icDelete        = mustIcon("delete")
	icMinimize      = mustIcon("minimize")
	icMaximize      = mustIcon("crop_square")
	icRestore       = mustIcon("filter_none")
	icClose         = mustIcon("close")
	icLogo          = mustLogo()
)
