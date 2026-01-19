package gitfame

import (
	"encoding/json"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"
)

type LanguageEntry struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Extensions []string `json:"extensions"`
}

func normalizeExt(ext string) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		return ext
	}

	if ext[0] != '.' {
		ext = "." + ext
	}

	return ext
}

func makeExtSet(exts []string) map[string]struct{} {
	extSet := make(map[string]struct{})

	for _, ext := range exts {
		ext = normalizeExt(ext)
		if ext != "" {
			extSet[ext] = struct{}{}
		}
	}

	return extSet
}

func loadLanguageExtensions() ([]LanguageEntry, error) {
	var arr []LanguageEntry
	if err := json.Unmarshal(embeddedLanguageExtensions, &arr); err != nil {
		return nil, fmt.Errorf("не смог загрузить language_extensions.json: %w", err)
	}

	return arr, nil
}

func buildLanguageMap(arr []LanguageEntry) map[string][]string {
	m := make(map[string][]string)

	for _, lang := range arr {
		key := strings.ToLower(lang.Name)
		m[key] = lang.Extensions
	}

	return m
}

func applyLanguageExtensions(
	extSet map[string]struct{},
	languages []string,
	stderr io.Writer,
) error {
	if len(languages) == 0 {
		return nil
	}

	arr, err := loadLanguageExtensions()
	if err != nil {
		return err
	}

	langMap := buildLanguageMap(arr)

	for _, lang := range languages {
		if lang == "" {
			continue
		}

		lang = strings.ToLower(strings.TrimSpace(lang))

		exts, ok := langMap[lang]

		if !ok {
			fmt.Fprintf(stderr, "warning: используется язык, которого нет %q\n", lang)
		}

		for _, ext := range exts {
			ext = normalizeExt(ext)
			if ext != "" {
				extSet[ext] = struct{}{}
			}
		}
	}

	return nil
}

func filtrByExtensions(files []string, extSet map[string]struct{}) []string {
	if len(extSet) == 0 {
		return files
	}

	var correctFiles []string

	for _, s := range files {
		if _, ok := extSet[path.Ext(s)]; ok {
			correctFiles = append(correctFiles, s)
		}
	}

	return correctFiles
}

func matchAny(path string, patterns []string) (bool, error) {
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		ok, err := filepath.Match(p, path)
		if err != nil {
			return false, fmt.Errorf("не корректный паттерн %s: %w", p, err)
		}

		if ok {
			return true, nil
		}
	}

	return false, nil
}

func filtrByGlobs(files []string, restrictTo, exclude []string) ([]string, error) {
	var correctFiles []string

	for _, s := range files {
		if len(restrictTo) > 0 {
			ok, err := matchAny(s, restrictTo)
			if err != nil {
				return nil, err
			}

			if !ok {
				continue
			}
		}

		if len(exclude) > 0 {
			ok, err := matchAny(s, exclude)
			if err != nil {
				return nil, err
			}

			if ok {
				continue
			}
		}

		correctFiles = append(correctFiles, s)
	}

	return correctFiles, nil
}
