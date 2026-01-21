package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gorilla/websocket"
)

type Mode string
type ChatMessage struct {
	Role    string // "user" or "assistant"
	Content string
}

const (
	Normal  Mode = "NORMAL"
	Smart   Mode = "SMART"
	Chatbot Mode = "CHATBOT"
	Agentic Mode = "AGENTIC"
)

type Agent struct {
	Name         string
	Enabled      bool
	Path         string
	Description  string
	Capabilities []string
}

type Model struct {
	mode          Mode
	input         textinput.Model
	history       []string
	output        string
	agents        []Agent
	chatHistory   []ChatMessage
	selectedAgent int
	width         int
	height        int
	chatConn      *websocket.Conn
}

type chatbotChunkMsg string
type chatbotErrMsg error

func closeChatbotConn(conn *websocket.Conn) {
	if conn == nil {
		return
	}
	// Best-effort close handshake; peer may already be gone.
	_ = conn.WriteMessage(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
	)
	_ = conn.Close()
}

func initialModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Type a command..."
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 50

	model := Model{
		mode:    Normal,
		input:   ti,
		history: []string{},
		output:  "",
		agents: []Agent{
			{
				Name:        "GitHub Agent",
				Enabled:     true,
				Path:        "/agents/github.py",
				Description: "Handles GitHub repositories and PRs",
				Capabilities: []string{
					"Clone repositories",
					"Create pull requests",
					"Manage issues",
				},
			},
			{
				Name:        "File Management Agent",
				Enabled:     true,
				Path:        "/agents/files.py",
				Description: "Manages filesystem operations",
				Capabilities: []string{
					"Move files",
					"Batch rename",
					"Search directories",
				},
			},
			{
				Name:        "Log Analyzer Agent",
				Enabled:     false,
				Path:        "/agents/logs.py",
				Description: "Analyzes system and app logs",
				Capabilities: []string{
					"Error detection",
					"Pattern analysis",
				},
			},
			{
				Name:        "Search Agent",
				Enabled:     false,
				Path:        "/agents/search.py",
				Description: "Performs semantic search",
				Capabilities: []string{
					"Search files",
					"Search codebases",
				},
			},
		},
		chatHistory: []ChatMessage{},
	}

	// Keep chatbot connection alive for the lifetime of the program so it is
	// ready regardless of the current UI mode.
	conn, err := connectChatbot()
	if err != nil {
		model.chatHistory = append(model.chatHistory, ChatMessage{
			Role:    "assistant",
			Content: "Failed to connect to chatbot: " + err.Error(),
		})
	} else {
		model.chatConn = conn
	}

	return model
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{textinput.Blink}
	if m.chatConn != nil {
		cmds = append(cmds, listenChatbot(m.chatConn))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {

		case "q":
			if m.chatConn != nil {
				closeChatbotConn(m.chatConn)
				m.chatConn = nil
			}
			return m, tea.Quit

		case "1":
			m.mode = Normal
			return m, nil
		case "2":
			m.mode = Smart
			return m, nil
		case "3":
			m.mode = Chatbot
			return m, nil
		case "4":
			m.mode = Agentic
			return m, nil
		case "up":
			if m.mode == Agentic {
				if m.selectedAgent > 0 {
					m.selectedAgent--
				}
			}
		case "b":
			m.mode = Normal
			return m, nil
		case "down":
			if m.mode == Agentic {
				if m.selectedAgent < len(m.agents)-1 {
					m.selectedAgent++
				}
			}
		case "enter":
			value := m.input.Value()
			if m.mode == Chatbot {
				userText := strings.TrimSpace(m.input.Value())
				if userText == "" {
					return m, nil
				}

				// Show user message immediately
				m.chatHistory = append(m.chatHistory, ChatMessage{
					Role:    "user",
					Content: userText,
				})

				// Send to Python chatbot
				if m.chatConn != nil {
					if err := sendChatbotMessage(m.chatConn, userText); err != nil {
						if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
							closeChatbotConn(m.chatConn)
							m.chatConn = nil
							m.chatHistory = append(m.chatHistory, ChatMessage{
								Role:    "assistant",
								Content: "Chatbot connection closed",
							})
						} else {
							closeChatbotConn(m.chatConn)
							m.chatConn = nil
							m.chatHistory = append(m.chatHistory, ChatMessage{
								Role:    "assistant",
								Content: "Chatbot send error: " + err.Error(),
							})
						}
					}
				} else {
					m.chatHistory = append(m.chatHistory, ChatMessage{
						Role:    "assistant",
						Content: "Chatbot not connected",
					})
				}

				m.input.Reset()
				return m, nil
			}

			if m.mode == Smart {
				output, err := runSmartMode(value)

				if err != nil {
					m.output = err.Error()
				} else {
					m.output = output
				}

				m.history = append(m.history, value)
				m.input.Reset()
			}
			if m.mode == Normal {

				if strings.TrimSpace(value) != "" {
					entry := fmt.Sprintf("[MODE: %s] > %s", m.mode, value)
					m.history = append(m.history, entry)
					out, err := runShellCommand(value)
					if err != nil {
						m.output = err.Error() + "\n" + out
					} else {
						m.output = out
					}

				}
				m.input.SetValue("")
			}
		case "e":
			if m.mode == Agentic {
				m.agents[m.selectedAgent].Enabled =
					!m.agents[m.selectedAgent].Enabled
			}
		}

	case chatbotChunkMsg:
		m.chatHistory = append(m.chatHistory, ChatMessage{
			Role:    "assistant",
			Content: string(msg),
		})
		if m.chatConn != nil {
			return m, listenChatbot(m.chatConn)
		}
		return m, nil

	case chatbotErrMsg:
		err := error(msg)
		// Treat websocket close as a normal event.
		if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
			if m.chatConn != nil {
				closeChatbotConn(m.chatConn)
				m.chatConn = nil
			}
			m.chatHistory = append(m.chatHistory, ChatMessage{
				Role:    "assistant",
				Content: "Chatbot connection closed",
			})
			return m, nil
		}

		if m.chatConn != nil {
			closeChatbotConn(m.chatConn)
			m.chatConn = nil
		}
		m.chatHistory = append(m.chatHistory, ChatMessage{
			Role:    "assistant",
			Content: "Chatbot connection error: " + err.Error(),
		})
		return m, nil

	}

	var cmd tea.Cmd
	if m.mode == Normal || m.mode == Smart || m.mode == Chatbot {
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

func (m Model) View() string {
	header := headerStyle.Render(
		fmt.Sprintf("AI Unix Shell   Mode: %s", m.mode),
	)
	if m.mode == Chatbot {
		body := chatbotView(m)

		return lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			body,
			inputBox(m),
			footerStyle.Render("1-Normal  2-Smart  3-Chatbot  4-Agentic   q-Quit"),
		)
	}
	if m.mode == Agentic {
		body := lipgloss.JoinHorizontal(
			lipgloss.Top,
			agentsListView(m),
			agentDetailsView(m),
		)

		return lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			body,
			bottomBarViewAgent(m),
		)
	}
	left := lipgloss.JoinVertical(
		lipgloss.Left,
		historyBox(m),
		inputBox(m),
		outputBox(m),
		footerStyle.Render("1-Normal  2-Smart  3-Chatbot  4-Agentic   q-Quit"),
	)

	right := agentsBox(m)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		right,
	)

	return lipgloss.JoinVertical(lipgloss.Left, header, body)
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if err := p.Start(); err != nil {
		fmt.Println("Error:", err)
	}
}

// listenChatbot waits for one chatbot message and returns it as a tea.Msg so
// the UI can update; caller should schedule it again after handling.
func listenChatbot(conn *websocket.Conn) tea.Cmd {
	return func() tea.Msg {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return chatbotErrMsg(err)
		}
		return chatbotChunkMsg(message)
	}
}
