package gitfame

import (
	"fmt"
	"io"
)

type authorRawStats struct {
	Lines   int
	Commits map[string]struct{}
	Files   map[string]struct{}
}

type AuthorStats struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func collectStats(
	repo string,
	files []string,
	cfg Config,
	stderr io.Writer,
) (map[string]*authorRawStats, error) {
	stats := make(map[string]*authorRawStats)

	for i, file := range files {
		if cfg.ShowProgress && (i%10 == 0) {
			fmt.Fprintf(stderr, "processing %d/%d: %s\n", i+1, len(files), file)
		}

		blocks, err := gitBlame(repo, cfg.Revision, file)
		if err != nil {
			return nil, err
		}

		if len(blocks) == 0 {
			hash, author, committer, err := gitLastFileCommit(repo, cfg.Revision, file)
			if err != nil {
				return nil, err
			}

			name := author
			if cfg.UseCommitter {
				name = committer
			}

			st := getOrCreate(stats, name)
			st.Commits[hash] = struct{}{}
			st.Files[file] = struct{}{}

			continue
		}

		for _, b := range blocks {
			name := b.Author
			if cfg.UseCommitter {
				name = b.Committer
			}

			st := getOrCreate(stats, name)
			st.Lines += b.LineCount
			st.Commits[b.Commit] = struct{}{}
			st.Files[file] = struct{}{}
		}
	}

	return stats, nil
}

func getOrCreate(m map[string]*authorRawStats, name string) *authorRawStats {
	st, ok := m[name]
	if !ok {
		st = &authorRawStats{
			Commits: make(map[string]struct{}),
			Files:   make(map[string]struct{}),
		}
		m[name] = st
	}

	return st
}

func toAuthorStats(raw map[string]*authorRawStats) []AuthorStats {
	res := make([]AuthorStats, 0, len(raw))
	for name, st := range raw {
		res = append(res, AuthorStats{
			Name:    name,
			Lines:   st.Lines,
			Commits: len(st.Commits),
			Files:   len(st.Files),
		})
	}

	return res
}
