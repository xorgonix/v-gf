package handlers

import (
	"html/template"
	"sync"
)

var (
	tmplCache   = make(map[string]*template.Template)
	tmplCacheMu sync.Mutex
	tmplFuncs   = template.FuncMap{
		"default": func(def interface{}, given ...interface{}) interface{} {
			if len(given) == 0 || (len(given) == 1 && given[0] == nil) {
				return def
			}
			if s, ok := given[0].(string); ok && s == "" {
				return def
			}
			return given[0]
		},
	}
)

func getTemplate(files ...string) *template.Template {
	tmplCacheMu.Lock()
	defer tmplCacheMu.Unlock()

	key := ""
	for _, f := range files {
		key += f + ":"
	}
	if t, ok := tmplCache[key]; ok {
		return t
	}

	t, err := template.New("").Funcs(tmplFuncs).ParseFiles(files...)
	if err != nil {
		return nil
	}
	tmplCache[key] = t
	return t
}
