package main

import (
	"path"
	"strings"
)

type Component struct{ Name, Repo string }

// Exact names only: a DLL is not inherently a dependency. VISE ships its
// optional menu and helpers as part of the same framework, not separate mods.
var supportComponents = map[string]Component{
	"xinput1_4.dll":      {"XInput loader", ""},
	"vise_core.dll":      {"VISE core", "letilav0/VISE"},
	"vise-menu.asi":      {"VISE menu (optional)", "letilav0/VISE"},
	"vise-luau.asi":      {"VISE Luau loader", "letilav0/VISE"},
	"vise-vfs.asi":       {"VISE virtual filesystem", "letilav0/VISE"},
	"vise-mnk.asi":       {"VISE mouse & keyboard", "letilav0/VISE"},
	"vise-console.asi":   {"VISE console (optional)", "letilav0/VISE"},
	"vise-textures.asi":  {"VISE texture loader", "letilav0/VISE"},
	"vicehook.dll":       {"ViceHook compatibility library", ""},
	"scripthookvi.dll":   {"ScriptHook VI library", ""},
	"scripthook-vi.dll":  {"ScriptHook VI library", ""},
	"vcruntime140.dll":   {"Microsoft C++ runtime", ""},
	"vcruntime140_1.dll": {"Microsoft C++ runtime", ""},
	"msvcp140.dll":       {"Microsoft C++ runtime", ""},
	"msvcp140_1.dll":     {"Microsoft C++ runtime", ""},
	"msvcp140_2.dll":     {"Microsoft C++ runtime", ""},
	"concrt140.dll":      {"Microsoft C++ runtime", ""},
	"d3dcompiler_47.dll": {"Direct3D compiler library", ""},
	"sdl2.dll":           {"SDL runtime", ""},
	"sdl3.dll":           {"SDL runtime", ""},
	"libcurl.dll":        {"curl library", ""},
	"zlib1.dll":          {"zlib library", ""},
}

func component(rel string) (Component, bool) {
	c, ok := supportComponents[strings.ToLower(path.Base(rel))]
	return c, ok
}

func disabledPath(rel string) bool {
	parts := strings.Split(strings.ToLower(rel), "/")
	for _, part := range parts[:len(parts)-1] {
		if part == "disabled" || part == ".disabled" || part == "_disabled" {
			return true
		}
	}
	return false
}

// Do not assume a nested DLL is a standalone mod. It remains visible under
// Other files and can be explicitly registered as a custom mod if appropriate.
func otherFile(rel string) bool {
	rel = strings.TrimPrefix(strings.ToLower(rel), "bin/")
	return disabledPath(rel) || (isScript(rel) && (strings.HasPrefix(rel, "mods/") || strings.HasPrefix(rel, "plugins/")) && strings.Contains(rel, "/ui/")) || (strings.Count(rel, "/") > 1 && strings.EqualFold(path.Ext(rel), ".dll"))
}
