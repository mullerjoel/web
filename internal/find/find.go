package find

import (
	"bytes"
	"fmt"
	"github.com/mullerjoel/web/internal/execute"
	"github.com/mullerjoel/web/internal/shared"
	"strings"
	"text/tabwriter"
)

func renderLines(items []shared.Item) []string {
	if len(items) == 0 {
		return nil
	}

	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 3, ' ', 0)
	for _, item := range items {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", item.Category, item.Name, item.Desc)
	}
	tw.Flush()

	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func FindItem(items []shared.Item) []shared.Item {
	lines := renderLines(items)
	if len(lines) < 1 {
		shared.ThrowErrorWithMessage("no urls read")
	}

	var selected []shared.Item
	for _, i := range execute.RunFzf(lines) {
		selected = append(selected, items[i])
	}
	return selected
}
