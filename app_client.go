package main

import (
	"path/filepath"
	"strings"

	"CoreForge/internal/client"
	"CoreForge/internal/events"
	"CoreForge/internal/settings"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// SetClient saves the game client. path may be the client's folder; an empty path
// removes the client.
func (a *App) SetClient(path, winePrefix, args string) error {
	exe, err := client.Locate(path)
	if err != nil {
		return err
	}
	if err := a.store.Update(func(s *settings.Settings) {
		s.Client = nil
		if exe != "" {
			s.Client = &client.Config{Path: exe, WinePrefix: strings.TrimSpace(winePrefix), Args: strings.TrimSpace(args)}
		}
	}); err != nil {
		return err
	}
	a.emit.Emit(events.EvtStateChanged)
	return nil
}

// PlayClient starts the game client. A client that fails right after starting is
// reported through EvtError.
func (a *App) PlayClient() error {
	c := a.store.Get().Client
	if c == nil {
		return client.ErrNotConfigured
	}
	dir, err := settings.AppDataDir()
	if err != nil {
		return err
	}
	return client.Launch(*c, filepath.Join(dir, "client.log"), func(err error) {
		a.emit.Emit(events.EvtError, map[string]string{"op": "Play", "message": err.Error()})
	})
}

// BrowseForClient opens the native file picker for the game client.
func (a *App) BrowseForClient() (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Select the WoW client (Wow.exe) or a start script"})
}
