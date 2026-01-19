package gitfame

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"text/tabwriter"
)

func makeKeyOrder(orderBy string) []string {
	base := []string{"lines", "commits", "files"}
	if orderBy == "" || orderBy == "lines" {
		return base
	}

	res := []string{orderBy}
	for _, k := range base {
		if k != orderBy {
			res = append(res, k)
		}
	}

	return res
}

func sortStats(stats []AuthorStats, orderBy string) {
	keys := makeKeyOrder(orderBy)

	sort.Slice(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]

		for _, k := range keys {
			var va, vb int

			switch k {
			case "lines":
				va, vb = a.Lines, b.Lines
			case "commits":
				va, vb = a.Commits, b.Commits
			case "files":
				va, vb = a.Files, b.Files
			}

			if va != vb {
				return va > vb
			}
		}

		return a.Name < b.Name
	})
}

func writeTabular(w io.Writer, stats []AuthorStats) error {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', 0)
	fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles")

	for _, s := range stats {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", s.Name, s.Lines, s.Commits, s.Files)
	}

	return tw.Flush()
}

func writeCSV(w io.Writer, stats []AuthorStats) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		return err
	}

	for _, s := range stats {
		record := []string{
			s.Name,
			strconv.Itoa(s.Lines),
			strconv.Itoa(s.Commits),
			strconv.Itoa(s.Files),
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}

	cw.Flush()

	return cw.Error()
}

func writeJSON(w io.Writer, stats []AuthorStats) error {
	enc := json.NewEncoder(w)
	return enc.Encode(stats)
}

func writeJSONLines(w io.Writer, stats []AuthorStats) error {
	enc := json.NewEncoder(w)
	for _, s := range stats {
		if err := enc.Encode(s); err != nil {
			return err
		}
	}

	return nil
}
