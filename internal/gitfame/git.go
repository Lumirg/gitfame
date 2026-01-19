package gitfame

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"
)

func gitLsTree(repo, revision string) ([]string, error) {
	cmd := exec.Command("git", "-C", repo, "ls-tree", "-r", "--name-only", revision)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var files []string

	s := bufio.NewScanner(bytes.NewReader(out))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line != "" {
			files = append(files, line)
		}
	}

	return files, s.Err()
}
