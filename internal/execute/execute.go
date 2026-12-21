package execute

import (
	"errors"
	"fmt"
	"github.com/mullerjoel/web/internal/shared"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

func RunFzf(lines []string) []int {
	cmd := exec.Command("fzf", "--multi")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))

	out, err := cmd.Output()
	if err != nil {
		msg := "fzf failed"
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 130 {
			msg = "no selection made"
		}
		shared.ThrowErrorWithMessage(msg)
		return nil
	}

	var idxs []int
	for l := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		idxs = append(idxs, slices.Index(lines, l))
	}
	return idxs
}

func OpenUrls(urls []string) {
	for _, url := range urls {
		openUrl(url)
	}
}

func openUrl(url string) {
	var cmd string
	var args = []string{url}

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		cmd = "xdg-open"
	}
	command := exec.Command(cmd, args...)
	err := command.Start()
	shared.CheckError(err)
}

func CloneRepo(url string) {
	args := []string{"clone", url}
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	shared.CheckError(err)
}

func CopyUrls(urls []string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "pbcopy"
	case "windows":
		cmd = "clip"
	default:
		cmd = "xclip"
		args = []string{"-selection", "clipboard"}
	}

	command := exec.Command(cmd, args...)
	command.Stdin = strings.NewReader(strings.Join(urls, "\n"))
	err := command.Run()
	shared.CheckError(err)
}

func PrintUrls(urls []string) {
	fmt.Println(strings.Join(urls, "\n"))
}
