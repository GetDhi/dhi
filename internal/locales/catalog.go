// Package locales provides the supported languages shared with the admin picker.
package locales

import (
	_ "embed"
	"encoding/json"
	"strings"
)

type Language struct {
	Code      string `json:"code"`
	Label     string `json:"label"`
	Direction string `json:"direction"`
}

//go:embed catalog.json
var catalogJSON []byte

var byCode = func() map[string]Language {
	var catalog struct {
		Languages []Language `json:"languages"`
	}
	if err := json.Unmarshal(catalogJSON, &catalog); err != nil {
		panic(err)
	}
	result := make(map[string]Language, len(catalog.Languages))
	for _, language := range catalog.Languages {
		result[language.Code] = language
	}
	return result
}()

func Lookup(code string) (Language, bool) {
	code = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(code)), "_", "-")
	language, ok := byCode[code]
	return language, ok
}
