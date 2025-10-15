package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	taps      []time.Time
	startTime time.Time
	lastTap   time.Time
	bpm       float64
	duration  time.Duration
}

type tickMsg time.Time

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ":
			now := time.Now()
			if len(m.taps) == 0 {
				m.startTime = now
			}
			m.taps = append(m.taps, now)
			m.lastTap = now
			// Calculate BPM
			if len(m.taps) > 1 {
				elapsed := m.taps[len(m.taps)-1].Sub(m.taps[0])
				m.bpm = float64(len(m.taps)-1) / elapsed.Seconds() * 60
			}
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tickMsg:
		now := time.Now()
		if len(m.taps) > 0 {
			m.duration = now.Sub(m.startTime)
			if now.Sub(m.lastTap) > 3*time.Second {
				return m, tea.Quit
			}
		}
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	}
	return m, nil
}

func (m model) View() string {
	if len(m.taps) == 0 {
		return "Press space to start tapping"
	}
	var sb strings.Builder
	sb.WriteString("Taps: ")
	for range m.taps {
		sb.WriteString("•")
	}
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("BPM: %.1f\n", m.bpm))
	sb.WriteString(fmt.Sprintf("Duration: %s\n", m.duration.Truncate(time.Second)))
	return sb.String()
}

func main() {
	p := tea.NewProgram(model{})
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
	}
}
