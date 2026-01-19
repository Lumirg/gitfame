package gitfame

import (
	"fmt"
	"io"
)

func Run(stdout, stderr io.Writer, cfg Config) error {
	files, err := gitLsTree(cfg.Repository, cfg.Revision)
	if err != nil {
		return err
	}

	extSet := makeExtSet(cfg.Extensions)

	if err = applyLanguageExtensions(extSet, cfg.Languages, stderr); err != nil {
		return err
	}

	files = filtrByExtensions(files, extSet)

	files, err = filtrByGlobs(files, cfg.RestrictTo, cfg.Exclude)
	if err != nil {
		return err
	}

	raw, err := collectStats(cfg.Repository, files, cfg, stderr)
	if err != nil {
		return err
	}

	stats := toAuthorStats(raw)
	sortStats(stats, cfg.OrderBy)

	switch cfg.Format {
	case "tabular":
		return writeTabular(stdout, stats)
	case "csv":
		return writeCSV(stdout, stats)
	case "json":
		return writeJSON(stdout, stats)
	case "json-lines":
		return writeJSONLines(stdout, stats)
	default:
		return fmt.Errorf("unknown format: %s", cfg.Format)
	}
}
