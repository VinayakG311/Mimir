package main

import "github.com/charmbracelet/lipgloss"

var (
	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ff5fd2")).
			Bold(true).
			Padding(0, 1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#555")).
			Padding(1).
			Margin(1)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#aaa")).
			Bold(true)

	inputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffd75f"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#777")).
			Padding(1)
)

var (
	separatorColor = lipgloss.Color("240")

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Bold(true)

	disabledStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	agentsListStyle = boxStyle.Copy().
			Width(30)

	agentDetailsStyle = boxStyle.Copy().
				Width(60)

	bottomBarStyle = lipgloss.NewStyle().
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(separatorColor).
			Padding(0, 1).
			Foreground(lipgloss.Color("245"))
	userStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	botStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("75"))

	chatBoxStyle = lipgloss.NewStyle().
			Padding(1).
			Border(lipgloss.RoundedBorder()).
			Width(80)
)
