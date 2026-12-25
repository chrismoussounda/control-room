package session

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"text/tabwriter"
	"time"
)

func WriteTable(w io.Writer, sessions []Session, now time.Time) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROFILE\tSTATUS\tSINCE\tCONTEXT\tNAME\tFOLDER\tPID") //nolint:errcheck // tabwriter reports errors on Flush
	for _, s := range sessions {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%d\n", //nolint:errcheck
			s.Profile, s.Status, formatSince(now, s.StatusSince), formatTokens(s.ContextTokens), s.Name, s.Cwd, s.PID)
	}
	return tw.Flush()
}

func WaitingFirst(sessions []Session) []Session {
	ordered := slices.Clone(sessions)
	slices.SortStableFunc(ordered, func(a, b Session) int {
		return cmp.Compare(waitingRank(a), waitingRank(b))
	})
	return ordered
}

func waitingRank(s Session) int {
	if s.Status == StatusWaiting {
		return 0
	}
	return 1
}

func formatSince(now, since time.Time) string {
	if since.UnixMilli() <= 0 {
		return "-"
	}
	d := now.Sub(since)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dd", int(d.Hours())/24)
	}
}

func formatTokens(n int) string {
	if n <= 0 {
		return "-"
	}
	return fmt.Sprintf("%dk", (n+500)/1000)
}
