//go:build !solution

package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/gitfame"
)

func validateConfig(cfg *gitfame.Config) error {
	switch cfg.OrderBy {
	case "lines", "commits", "files":
	default:
		return fmt.Errorf("неверное значение --order-by: %q", cfg.OrderBy)
	}

	switch cfg.Format {
	case "tabular", "csv", "json", "json-lines":
	default:
		return fmt.Errorf("неверное значение --format: %q", cfg.Format)
	}

	return nil
}

func main() {
	var cfg gitfame.Config

	rootCmd := &cobra.Command{
		Use:   "gitfame",
		Short: "	",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var err error

			cfg.Repository, _ = cmd.Flags().GetString("repository")
			cfg.Revision, _ = cmd.Flags().GetString("revision")
			cfg.OrderBy, _ = cmd.Flags().GetString("order-by")
			cfg.UseCommitter, _ = cmd.Flags().GetBool("use-committer")
			cfg.Format, _ = cmd.Flags().GetString("format")

			cfg.Extensions, _ = cmd.Flags().GetStringSlice("extensions")
			cfg.Languages, _ = cmd.Flags().GetStringSlice("languages")
			cfg.Exclude, _ = cmd.Flags().GetStringSlice("exclude")
			cfg.RestrictTo, _ = cmd.Flags().GetStringSlice("restrict-to")

			cfg.ShowProgress, _ = cmd.Flags().GetBool("progress")
			if err = validateConfig(&cfg); err != nil {
				return err
			}

			err = gitfame.Run(os.Stdout, os.Stderr, cfg)

			return err
		},
	}

	rootCmd.Flags().String("repository", ".", "Путь до Git репозитория")
	rootCmd.Flags().String("revision", "HEAD", "Указатель на коммит")
	rootCmd.Flags().String("order-by", "lines", "Ключ сортировки результатов: lines|commits|files")
	rootCmd.Flags().Bool("use-committer", false, "Заменяем в расчётах автора на коммиттера")
	rootCmd.Flags().String("format", "tabular", "Формат вывода: tabular|csv|json|json-lines")

	rootCmd.Flags().StringSlice("extensions", nil, "Cписок расширений")
	rootCmd.Flags().StringSlice("languages", nil, "Cписок языков")
	rootCmd.Flags().
		StringSlice("exclude", nil, "Набор Glob паттернов, исключающих файлы из расчёта")
	rootCmd.Flags().
		StringSlice("restrict-to", nil, "Набор Glob паттернов, исключающий все файлы, не удовлетворяющие ни одному из паттернов набора")
	rootCmd.Flags().Bool("progress", false, "Показывать прогресс")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
