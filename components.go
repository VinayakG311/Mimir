package main

import (
	"strings"
)

func historyBox(m Model) string {
	content := "No history yet"
	if len(m.history) > 0 {
		content = strings.Join(m.history, "\n")
	}

	return boxStyle.
		Width(70).
		Render(titleStyle.Render("History") + "\n\n" + content)
}

func outputBox(m Model) string {
	return boxStyle.
		Width(70).
		Render(titleStyle.Render("Output") + "\n\n" + m.output)
}

func inputBox(m Model) string {
	return boxStyle.
		Width(70).
		Render(
			titleStyle.Render("Input") + "\n\n" +
				inputStyle.Render("> "+m.input.View()),
		)
}

func agentsBox(m Model) string {
	names := make([]string, 0, len(m.agents))

	for _, agent := range m.agents {
		if agent.Enabled {
			names = append(names, agent.Name)
		}
	}
	return boxStyle.
		Width(30).
		Render(
			titleStyle.Render("Enabled Agents") + "\n\n• " +
				strings.Join(names, "\n• "),
		)
}
