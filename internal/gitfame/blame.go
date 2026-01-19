package gitfame

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type BlameBlock struct {
	Commit    string
	Author    string
	Committer string
	LineCount int
}

func isHash(s string) bool {
	if len(s) != 40 {
		return false
	}

	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}

	return true
}

func parseBlame(out []byte) ([]BlameBlock, error) {
	scanner := bufio.NewScanner(bytes.NewReader(out))

	var (
		blocks []BlameBlock
		cur    *BlameBlock
	)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if line[0] == '\t' {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) >= 4 && isHash(fields[0]) {
			if cur != nil {
				blocks = append(blocks, *cur)
			}

			numLines := 1
			if n, err := strconv.Atoi(fields[3]); err == nil {
				numLines = n
			}

			cur = &BlameBlock{
				Commit:    fields[0],
				LineCount: numLines,
			}

			continue
		}

		if cur == nil {
			continue
		}

		if strings.HasPrefix(line, "author ") {
			cur.Author = strings.TrimPrefix(line, "author ")
			continue
		}

		if strings.HasPrefix(line, "committer ") {
			cur.Committer = strings.TrimPrefix(line, "committer ")
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if cur != nil {
		blocks = append(blocks, *cur)
	}

	return blocks, nil
}

func gitBlame(repo, revision, file string) ([]BlameBlock, error) {
	cmd := exec.Command("git", "-C", repo, "blame", "--line-porcelain", revision, "--", file)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	blocks, err := parseBlame(out)
	if err != nil {
		return nil, err
	}

	return blocks, nil
}

func gitLastFileCommit(repo, revision, file string) (hash, author, committer string, err error) {
	cmd := exec.Command("git", "-C", repo, "log", "-1",
		`--format=%H%x00%an%x00%cn`, revision, "--", file)

	out, err := cmd.Output()
	if err != nil {
		return "", "", "", err
	}

	parts := strings.Split(string(bytes.TrimSpace(out)), "\x00")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("unexpected log format")
	}

	return parts[0], parts[1], parts[2], nil
}
