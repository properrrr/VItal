package main

import (
    _ "embed"
    "path/filepath"
    "regexp"
    "strings"
)

//go:embed locales.tsv
var localeTable string

type languageOption struct { Code, Name string }
var languages = []languageOption{
    {"en", "English"}, {"pl", "Polski"}, {"pt-BR", "Português (Brasil)"},
    {"es", "Español"}, {"de", "Deutsch"}, {"fr", "Français"}, {"ru", "Русский"},
    {"zh-CN", "简体中文"}, {"vi", "Tiếng Việt"}, {"tr", "Türkçe"},
}
type localeTemplate struct {
    match *regexp.Regexp
    keys []string
    values []string
}
var localeStrings = map[string][]string{}
var localeTemplates []localeTemplate
var placeholder = regexp.MustCompile(`\{[0-9]+\}`)

func init() {
    for _, line := range strings.Split(localeTable, "\n") {
        line = strings.TrimSuffix(line, "\r")
        if line == "" || strings.HasPrefix(line,"#") { continue }
        fields := strings.Split(line, "|")
        if len(fields) != len(languages) { panic("invalid locale row: "+fields[0]) }
        if _, ok := localeStrings[fields[0]]; ok { panic("duplicate locale row: "+fields[0]) }
        localeStrings[fields[0]] = fields
        if placeholder.MatchString(fields[0]) {
            key := fields[0]
            pattern, start := "^", 0
            keys := []string{}
            for _, pos := range placeholder.FindAllStringIndex(key,-1) {
                pattern += regexp.QuoteMeta(key[start:pos[0]])+"(.+?)"
                keys = append(keys,key[pos[0]:pos[1]])
                start = pos[1]
            }
            pattern += regexp.QuoteMeta(key[start:])+"$"
            localeTemplates = append(localeTemplates,localeTemplate{regexp.MustCompile(pattern), keys, fields})
        }
    }
}

func languageIndex(code string) int {
    for i, opt := range languages {
        if strings.EqualFold(code,opt.Code) { return i }
    }
    return 0
}
func languageForWindowsLocale(locale string) string {
    locale = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(locale,"_","-")))
    base := strings.SplitN(locale,"-",2)[0]
    if base == "pt" { return "pt-BR" }
    // Traditional Chinese is not yet available.
    if base == "zh" {
        if locale == "zh" || locale == "zh-cn" || locale == "zh-sg" || strings.HasPrefix(locale,"zh-hans") { return "zh-CN" }
        return "en"
    }
    for _, opt := range languages {
        if base == opt.Code { return opt.Code }
    }
    return "en"
}
func translate(code, s string) string {
    idx := languageIndex(code)
    if idx == 0 || s == "" { return s }
    if values, ok := localeStrings[s]; ok && !placeholder.MatchString(s) { return values[idx] }
    for _, template := range localeTemplates {
        match := template.match.FindStringSubmatch(s)
        if match == nil { continue }
        // Replace placeholders in one pass so literal braces in mod names survive.
        args := map[string]string{}
        for i, k := range template.keys { args[k] = match[i+1] }
        return placeholder.ReplaceAllStringFunc(template.values[idx],func(k string) string {
            if value, ok := args[k]; ok { return value }; return k
        })
    }
    return s // unknown diagnostic text remains English
}

// Appearance is independent of the scan's settings snapshot.
func (a *App) setLanguage(code string) error {
    a.mu.Lock()
    defer a.mu.Unlock()
    old := a.cfg.Language
    a.cfg.Language = languages[languageIndex(code)].Code
    if e := save(filepath.Join(data,"checker-settings.json"),a.cfg); e != nil {
        a.cfg.Language = old
        return e
    }
    return nil
}
