//go:build windows

package profile

import "strings"

// adaptToPlatform is a no-op: the shipped profiles describe the Windows layout.
func (r *ResolvedProfile) adaptToPlatform() {}

// composeOverlay: Windows uses the compose file as it is.
func composeOverlay(string) (file, container string) { return "", "" }

func canonicalRoot(abs string) string { return abs }

// SamePath compares paths the way the Windows filesystem does.
func SamePath(a, b string) bool { return strings.EqualFold(a, b) }

func foldPath(p string) string { return strings.ToLower(p) }
