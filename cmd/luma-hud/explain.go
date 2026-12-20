package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// newExplainCommand is luma-hud explain: why the line looks as it does
// right now, in sentences, for the agent to tell and a person to read
// (ADR-0021; agent-interface/plan.md, choice 6).
func newExplainCommand(e env) *cobra.Command {
	var f printFlags
	var all bool
	c := &cobra.Command{
		Use:   "explain [segment]",
		Short: "Say why your status line looks as it does right now",
		Long: "Say why the status line looks as it does right now: what each notable\n" +
			"item is and means, why it is colored, what is hidden and when it will\n" +
			"show, and what will change next. Name a segment for just that item;\n" +
			"--all explains every item.",
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			only := ""
			if len(args) == 1 {
				only = args[0]
			}
			return explainLine(e, c.OutOrStdout(), c.ErrOrStderr(), f, only, all)
		},
	}
	addUpdateFlags(c, &f)
	c.Flags().BoolVar(&all, "all", false, "Explain every item, not only what is notable now")
	return c
}

// explainLine tells the update f names, piece by piece, grouped by segment
// group.
func explainLine(e env, out, errOut io.Writer, f printFlags, only string, all bool) error {
	d, err := drawUpdate(e, errOut, f, false)
	if err != nil {
		return err
	}
	if only != "" {
		if _, ok := d.segmentNamed(only); !ok {
			_, _ = fmt.Fprintf(errOut, "No segment is called %s\n\nSee every segment with:\n  luma-hud segments\n", only)
			return exitError(exitCouldNt)
		}
	}
	cut := map[string]bool{}
	for _, l := range d.lines {
		for _, s := range l.Spans {
			cut[s.Segment] = s.Cut
		}
	}
	x := explainer{settings: d.resolved.Settings, in: d.in}
	var b strings.Builder
	var told []render.Piece
	flush := func() {
		if len(told) == 0 {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(groupHeading(told[0].Group) + "\n")
		for _, p := range told {
			b.WriteString(wrap(x.piece(p, cut[p.Segment.Name]), "  ", 76))
		}
		if facts := x.facts(told); facts != "" {
			b.WriteString(wrap(facts, "  ", 76))
		}
		told = nil
	}
	for _, p := range render.Pieces(d.groups, d.resolved.Settings.Choices, d.in) {
		if only != "" && p.Segment.Name != only {
			continue
		}
		if only == "" && !all && !notable(p, cut[p.Segment.Name]) {
			continue
		}
		if len(told) > 0 && told[0].Group != p.Group {
			flush()
		}
		told = append(told, p)
	}
	flush()
	if b.Len() == 0 {
		b.WriteString("Nothing stands out right now: every item is plain, and nothing is waiting\n" +
			"to show. See every item with: luma-hud explain --all\n")
	}
	_, _ = fmt.Fprint(out, b.String())
	return nil
}

// groupHeading is a segment group's name in plain words, as people read
// it: group.context_overview is Context overview.
func groupHeading(name string) string {
	words := strings.ReplaceAll(strings.TrimPrefix(name, "group."), "_", " ")
	if words == "" {
		return name
	}
	return strings.ToUpper(words[:1]) + words[1:]
}

// notable is what plain explain tells: a piece colored or cut, or one set
// to show only when it matters, which is waiting.
func notable(p render.Piece, cut bool) bool {
	switch {
	case p.Shown:
		return p.Class != "" || cut
	case p.Hidden == render.HiddenAuto:
		return p.Segment.With == ""
	}
	return false
}

// explainer words pieces with the settings and data of one update.
type explainer struct {
	settings config.Settings
	in       segment.Input
}

// piece is one piece's story: what it is, then why it looks as it does,
// then the numbers, then what changes next.
func (x explainer) piece(p render.Piece, cut bool) string {
	s := p.Segment
	name := strings.ToUpper(s.Label[:1]) + s.Label[1:]
	parts := []string{name + ": " + lowerFirst(s.About)}
	switch {
	case p.Shown && p.Class != "":
		parts = append(parts, fmt.Sprintf("It is %s: %s.", x.colored(p.Class), x.because(p)))
	case p.Shown:
		parts = append(parts, "It shows "+quote(p.Text)+", plain.")
	case p.Hidden == render.HiddenAuto:
		parts = append(parts, "It is hidden, set to auto, which shows it only when it matters: "+x.whenShown(p)+".")
	case p.Hidden == render.HiddenNever:
		parts = append(parts, "It is hidden: set to never show.")
	case p.Hidden == render.HiddenFacetOff:
		parts = append(parts, "It is hidden: "+s.Facet()+" is turned off.")
	case p.Hidden == render.HiddenWith:
		parts = append(parts, "It is hidden, as the item it goes with is.")
	case p.Hidden == render.HiddenNothing:
		parts = append(parts, "It has nothing to show right now.")
	}
	if cut {
		parts = append(parts, "It is cut to fit the line.")
	}
	if next := x.next(p); next != "" {
		parts = append(parts, next)
	}
	return strings.Join(parts, " ")
}

// colored names a style class by its meaning and the color the person sees:
// "warning (amber)".
func (x explainer) colored(class string) string {
	meaning := map[string]string{segment.ClassWarn: "warning", segment.ClassCritical: "critical", segment.ClassUnknown: "unknown"}[class]
	if meaning == "" {
		meaning = class
	}
	if c := render.ColorName(class, x.settings.Scheme); c != "" {
		return meaning + " (" + c + ")"
	}
	return meaning
}

// because is the true conditions behind a piece's color, in plain words:
// those of the level it is colored at.
func (x explainer) because(p render.Piece) string {
	level := segment.TagWarn
	if p.Class == segment.ClassCritical {
		level = segment.TagCritical
	}
	var why []string
	for _, c := range p.Segment.Conditions {
		if slices.Contains(p.True, c.Name) && c.Tag == level {
			why = append(why, lowerFirst(strings.TrimSuffix(c.About, ".")))
		}
	}
	if len(why) == 0 {
		return "a condition it watches is true"
	}
	return strings.Join(why, ", and ")
}

// whenShown is the conditions a piece set to auto shows on.
func (x explainer) whenShown(p render.Piece) string {
	var when []string
	for _, c := range p.Segment.Conditions {
		if slices.Contains(p.Prefs.ShowWhen, c.Name) {
			when = append(when, lowerFirst(strings.TrimSuffix(c.About, ".")))
		}
	}
	if len(when) == 0 {
		return "a condition it watches is true"
	}
	return strings.Join(when, ", or ")
}

// next is what will change a piece's look next, from its conditions not
// true yet, when its color follows them.
func (x explainer) next(p render.Piece) string {
	if !p.Shown || len(p.Prefs.ColorWhen) == 0 {
		return ""
	}
	for _, c := range p.Segment.Conditions {
		if slices.Contains(p.True, c.Name) || c.Tag == segment.TagSituational {
			continue
		}
		class := string(c.Tag)
		if c.Tag == segment.TagWarn && !slices.Contains(p.Prefs.ColorWhen, segment.ColorWarn) {
			continue
		}
		return fmt.Sprintf("Next, it turns %s: %s.", x.colored(class), lowerFirst(strings.TrimSuffix(c.About, ".")))
	}
	return ""
}

// facts are the numbers behind a segment group's pieces, once, after
// their story.
func (x explainer) facts(told []render.Piece) string {
	var out []string
	seen := map[string]bool{}
	for _, p := range told {
		f := x.factsOf(p.Segment)
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return strings.Join(out, " ")
}

// factsOf are the numbers behind one segment's facet.
func (x explainer) factsOf(s segment.Segment) string {
	set, v, snap := x.settings.Segments, x.in.Values, x.in.Snapshot
	switch s.Facet() {
	case "context":
		c := v.Compaction
		if !c.Known {
			return "Context used is not known yet: it comes with the first response."
		}
		return fmt.Sprintf("Right now: %s used, and Claude Code compacts at about %s, %s from now. Warning starts under %s left, critical under %s.",
			segment.Tokens(snap.Context.Tokens), segment.Tokens(snap.Context.Tokens+c.Left), segment.Tokens(max(c.Left, 0)),
			segment.Tokens(set.WarnMargin), segment.Tokens(set.CriticalMargin))
	case "usage":
		w, state := snap.FiveHour, v.FiveHourWindow
		if strings.HasPrefix(s.Name, "usage.seven_day") {
			w, state = snap.SevenDay, v.SevenDayWindow
		}
		if w == nil {
			return "No such window was reported: it comes with a subscription."
		}
		pace := "on pace"
		switch {
		case state.WontMakeIt:
			pace = "at this rate, the limit comes before the reset"
		case state.OffPace:
			pace = "faster than an even pace"
		}
		reset := ""
		if state.ResetKnown {
			reset = ", resetting in " + duration(state.ToReset)
		}
		return fmt.Sprintf("Right now: %.0f%% used, %s%s.", w.UsedPercent, pace, reset)
	case "cost":
		if snap.Cost == nil {
			return ""
		}
		return fmt.Sprintf("Right now: %s. Warning over %s, critical over %s.", segment.Dollars(int64(snap.Cost.USD*100+0.5)),
			segment.Dollars(int64(set.CostWarnOver*100)), segment.Dollars(int64(set.CostCriticalOver*100)))
	case "git":
		g := v.Git
		switch s.Name {
		case "git.commits_behind", "git.commits_behind_indicator":
			return fmt.Sprintf("Right now: %d behind; it warns over %d.", g.Behind, set.GitBehindThreshold)
		case "git.commits_ahead", "git.commits_ahead_indicator":
			return fmt.Sprintf("Right now: %d ahead; it warns over %d.", g.Ahead, set.GitAheadThreshold)
		}
	}
	return ""
}

// duration is a time left as people say it: 5d 9h, 2h 10m, or 25m.
func duration(d time.Duration) string {
	d = d.Round(time.Minute)
	if h := int(d.Hours()); h >= 24 {
		return fmt.Sprintf("%dd %dh", h/24, h%24)
	}
	if h := int(d.Hours()); h > 0 {
		return fmt.Sprintf("%dh %dm", h, int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

func lowerFirst(s string) string {
	if s == "" || (len(s) > 1 && strings.ToUpper(s[:2]) == s[:2]) {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func quote(s string) string { return "“" + s + "”" }

// wrap fills text to width, each line indented.
func wrap(text, indent string, width int) string {
	var b strings.Builder
	line := indent
	for _, word := range strings.Fields(text) {
		if columns(line)+1+columns(word) > width && strings.TrimSpace(line) != "" {
			b.WriteString(line + "\n")
			line = indent
		}
		if strings.TrimSpace(line) != "" {
			line += " "
		}
		line += word
	}
	b.WriteString(line + "\n")
	return b.String()
}
