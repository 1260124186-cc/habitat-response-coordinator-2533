package audit

import (
	"fmt"
	"strings"
)

func Render(entries []Entry) string {
	lines := make([]string, 0, len(entries))
	for _, e := range entries {
		lines = append(lines, fmt.Sprintf("%s %s %s: %s", e.At.Format("15:04:05"), e.Actor, e.Action, e.Detail))
	}
	return strings.Join(lines, "\n")
}
func Actions(entries []Entry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Action)
	}
	return out
}
func HasAction(entries []Entry, action string) bool {
	for _, item := range entries {
		if item.Action == action {
			return true
		}
	}
	return false
}
func Last(entries []Entry) Entry {
	if len(entries) == 0 {
		return Entry{}
	}
	return entries[len(entries)-1]
}
