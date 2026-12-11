package main

import (
	"fmt"

	lugo "github.com/VintlGvard/LugoTUI"
)

var watchReport = [...]string{
	"# Tide window\n\n**06:12** · East pier open for inspection.\n\n",
	"> Wind is steady from the northwest.\n\n- Check fenders on dock B.\n- Record the next buoy pulse.\n\n",
	"```lua\nlocal channel = 16\nlocal interval_s = 30\n```\n\n",
	"### Watch complete\n\nThe next crew has the ~pier map~ revised signal sheet.\n",
}

type reportReplay struct {
	stream   lugo.MarkdownStream
	received int
}

func (r *reportReplay) start(rt *lugo.Runtime, _ any) error {
	if err := setVisible(rt, "palette", false); err != nil {
		return err
	}
	if step := rt.Int("feed_step", -1); step >= 0 && step < len(watchReport) {
		return nil
	}
	*r = reportReplay{}
	if err := rt.Patch("report", map[string]any{"document": lugo.StyledDocument{}}); err != nil {
		return err
	}
	if err := rt.ScrollToBottom("report"); err != nil {
		return err
	}
	return updateFeed(rt, 0, "Receiving report")
}

func (r *reportReplay) advance(rt *lugo.Runtime, _ any) error {
	step := rt.Int("feed_step", -1)
	if step < 0 || step >= len(watchReport) {
		return nil
	}
	if r.received == step {
		if err := r.stream.Append(watchReport[step]); err != nil {
			return updateFeed(rt, -1, fmt.Sprintf("Report failed: %v", err))
		}
		r.received++
	}
	if r.received == len(watchReport) {
		if err := r.stream.Finalize(); err != nil {
			return updateFeed(rt, -1, fmt.Sprintf("Report failed: %v", err))
		}
	}
	doc, err := r.stream.Document(lugo.MarkdownOptions{Theme: rt.Theme()})
	if err != nil {
		return updateFeed(rt, -1, fmt.Sprintf("Report failed: %v", err))
	}
	if err := rt.Patch("report", map[string]any{"document": doc}); err != nil {
		return err
	}
	if step+1 == len(watchReport) {
		return updateFeed(rt, step+1, "Report received")
	}
	return updateFeed(rt, step+1, "Receiving report")
}

func updateFeed(rt *lugo.Runtime, step int, caption string) error {
	if err := rt.Set("feed_step", step); err != nil {
		return err
	}
	return rt.Replace("feed-status", feedStatus(step, caption))
}

func feedStatus(step int, caption string) *lugo.Node {
	row := lugo.Row(lugo.Text(caption).Grow(1).Wrap(false).FG(muted)).SetID("feed-status").Height(1).BG(deck)
	if step >= 0 && step < len(watchReport) {
		row.Add(lugo.Timer(600, "report_chunk").SetID(fmt.Sprintf("chunk-%d", step)).
			Prop("format", "compact").Interval(100).Width(5).FG(seafoam))
	}
	return row
}
