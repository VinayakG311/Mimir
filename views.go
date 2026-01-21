package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func agentsListView(m Model) string {
	content := "Agents\n\n"

	for i, agent := range m.agents {
		cursor := "  "
		style := lipgloss.NewStyle()

		if i == m.selectedAgent {
			cursor = "▶ "
			style = selectedStyle
		}

		line := cursor + agent.Name
		if !agent.Enabled {
			line = disabledStyle.Render(line)
		}

		content += style.Render(line) + "\n"
	}

	content += "\n↑ ↓ navigate"
	return agentsListStyle.Render(content)
}

func agentDetailsView(m Model) string {
	agent := m.agents[m.selectedAgent]

	status := "DISABLED"
	if agent.Enabled {
		status = "ENABLED"
	}

	content := fmt.Sprintf(
		"Agent Details\n\n"+
			"Name: %s\n"+
			"Status: %s\n"+
			"Path: %s\n\n"+
			"Description:\n%s\n\n"+
			"Capabilities:\n",
		agent.Name,
		status,
		agent.Path,
		agent.Description,
	)

	for _, cap := range agent.Capabilities {
		content += " • " + cap + "\n"
	}

	content += "\nPress e to enable/disable"
	return agentDetailsStyle.Render(content)
}

func bottomBarViewAgent(m Model) string {
	return bottomBarStyle.Render("b-back   e-toggle agent   q-quit")
}

func chatbotView(m Model) string {
	var b strings.Builder

	for _, msg := range m.chatHistory {
		if msg.Role == "user" {
			b.WriteString(userStyle.Render("You: ") + msg.Content + "\n\n")
		} else {
			b.WriteString(botStyle.Render("Bot: ") + msg.Content + "\n\n")
		}
	}

	return chatBoxStyle.Render(b.String())
}
