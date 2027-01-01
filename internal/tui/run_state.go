package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/ops"
	"github.com/yoru0/maidata/internal/pipeline"
)

const (
	runBuffer      = 256
	runChromeLines = 4
	errorPrefix    = "ERROR: "
)

type runEvent struct {
	progress ops.Event
	results  []pipeline.Result
	done     bool
}

type runMsg struct {
	events  []ops.Event
	results []pipeline.Result
	done    bool
}

type runState struct {
	events    <-chan runEvent
	cancel    context.CancelFunc
	lines     []string
	log       viewport.Model
	canceling bool
	done      bool
}

func startRun(steps []pipeline.Step, width, height int) (runState, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	events := make(chan runEvent, runBuffer)
	go func() {
		results := pipeline.Run(ctx, steps, func(event ops.Event) { events <- runEvent{progress: event} })
		events <- runEvent{results: results, done: true}
	}()

	r := runState{events: events, cancel: cancel, log: viewport.New()}
	r.log.SoftWrap = true
	return r.resize(width, height), waitForRun(events)
}

func waitForRun(events <-chan runEvent) tea.Cmd {
	return func() tea.Msg {
		var msg runMsg
		for event := <-events; ; event = <-events {
			if event.done {
				msg.done = true
				msg.results = event.results
				return msg
			}
			msg.events = append(msg.events, event.progress)
			if len(events) == 0 {
				return msg
			}
		}
	}
}

func (r runState) resize(width, height int) runState {
	r.log.SetWidth(max(width, 1))
	r.log.SetHeight(max(height-runChromeLines, 1))
	return r
}

func (r runState) apply(msg runMsg) (runState, tea.Cmd) {
	follow := r.log.AtBottom()
	r.lines = slices.Clone(r.lines)
	for _, event := range msg.events {
		line := event.Message
		if event.IsError {
			line = errorStyle.Render(errorPrefix + line)
		}
		r.lines = append(r.lines, line)
	}
	if msg.done {
		r.done = true
		r.cancel()
		r.lines = append(r.lines, "", titleStyle.Render("Results"))
		for _, result := range msg.results {
			r.lines = append(r.lines, resultLine(result))
		}
	}
	r.log.SetContentLines(r.lines)
	if follow || msg.done {
		r.log.GotoBottom()
	}
	if msg.done {
		return r, nil
	}
	return r, waitForRun(r.events)
}

func (r runState) stop() runState {
	r.canceling = true
	r.cancel()
	return r
}

func (r runState) view() string {
	title, help := "Running", "↑/↓ scroll · esc cancel"
	switch {
	case r.done:
		title, help = "Finished", "↑/↓ scroll · enter/esc back to menu"
	case r.canceling:
		title, help = "Canceling", "waiting for the current item to finish"
	}
	return titleStyle.Render(title) + "\n\n" + r.log.View() + "\n\n" + helpStyle.Render(help)
}

func resultLine(result pipeline.Result) string {
	summary := ""
	if result.Report != nil {
		summary = result.Report.Summary()
	}
	switch {
	case errors.Is(result.Err, context.Canceled):
		return errorStyle.Render(strings.TrimSpace(fmt.Sprintf("- %s: canceled %s", result.Name, summary)))
	case result.Err != nil:
		return errorStyle.Render(fmt.Sprintf("✗ %s: %v", result.Name, result.Err))
	case result.Report != nil && len(result.Report.Errors) > 0:
		return errorStyle.Render("!") + " " + result.Name + ": " + summary
	}
	return successStyle.Render("✓") + " " + result.Name + ": " + summary
}
