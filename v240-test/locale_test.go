package main

import (
    "strings"
    "testing"
)
func TestLocaleTable(t *testing.T) {
    if len(languages) != 10 || len(localeStrings)<100 { t.Fatal("incomplete language table") }
    for key, values := range localeStrings {
        if len(values)!=len(languages) { t.Fatal(key) }
        for _, v:=range values { if strings.TrimSpace(v)=="" { t.Fatal(key) } }
    }
}
func TestLanguageSelection(t *testing.T) {
    for input,want:=range map[string]string{"pl-PL":"pl","pt-BR":"pt-BR","es-MX":"es","zh-Hans-CN":"zh-CN","zh-TW":"en","ja-JP":"en","vi-VN":"vi","tr-TR":"tr"} {
        if got:=languageForWindowsLocale(input);got!=want { t.Errorf("%s => %s, want %s",input,got,want) }
    }
}
func TestLocalePreservesValues(t *testing.T) {
    if got:=translate("pl","Checked 5 of 7 mods. No game files changed.");!strings.Contains(got,"5 z 7") { t.Fatal(got) }
    if got:=translate("zh-CN","Checking VanIty {0}…");!strings.Contains(got,"VanIty {0}") { t.Fatal(got) }
    if got:=translate("de","mods/VanIty.asi");got!="mods/VanIty.asi" { t.Fatal(got) }
    if got:=translate("xx","Up to date");got!="Up to date" { t.Fatal(got) }
    if got:=translate("pt-BR","Up to date");got!="Atualizado" { t.Fatal(got) }
}
