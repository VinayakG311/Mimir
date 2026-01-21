# Mimir

An AI-powered Unix shell interface with multiple interaction modes, built with Go and Python. Mimir provides a beautiful terminal UI for executing commands, chatting with an AI assistant, and managing AI agents.

## Features

### Multiple Interaction Modes

- **Normal Mode**: Execute shell commands directly with safety checks
- **Smart Mode**: Convert natural language instructions into bash scripts using AI
- **Chatbot Mode**: Interactive chat interface with an AI assistant via WebSocket
- **Agentic Mode**: Manage and configure AI agents for specialized tasks

### Key Capabilities

- **Safe Command Execution**: Built-in protection against dangerous commands (e.g., `rm`, `dd`, system modifications)
- **Command History**: Track and view your command history in the terminal
- **Real-time Chat**: Stream responses from the AI chatbot
- **Agent Management**: Enable/disable and configure specialized agents:
  - GitHub Agent: Handle repositories and pull requests
  - File Management Agent: Filesystem operations
  - Log Analyzer Agent: Analyze system and application logs
  - Search Agent: Semantic search capabilities

### Technical Features

- Beautiful terminal UI built with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- WebSocket-based real-time communication
- LLM integration via OpenRouter API
- Cross-platform support (macOS, Linux)

## Prerequisites

- Go 1.25.6 or later
- Python 3.x
- OpenRouter API key (for AI features)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd Mimir
```

2. Install Go dependencies:
```bash
go mod download
```

3. Install Python dependencies:
```bash
pip install websockets requests
```

4. Configure your OpenRouter API key in:
   - `llm.py`: Set `OPENROUTER_API_KEY`
   - `chatbot.py`: Set `OPENROUTER_API_KEY`

## Running

### Start the Chatbot Server

First, start the Python chatbot server (required for Chatbot mode):

```bash
python chatbot.py
```

The server will start on `ws://localhost:8765`.

### Start the Main Application

In a separate terminal, run the Go application:

```bash
go run .
```

## Usage

### Keyboard Shortcuts

- `1` - Switch to Normal mode
- `2` - Switch to Smart mode
- `3` - Switch to Chatbot mode
- `4` - Switch to Agentic mode
- `b` - Go back to Normal mode (from Agentic mode)
- `q` - Quit the application

### Agentic Mode Navigation

- `↑` / `↓` - Navigate between agents
- `e` - Toggle agent enable/disable status

### Mode Descriptions

**Normal Mode**: Type commands directly and press Enter to execute. Dangerous commands are blocked automatically.

**Smart Mode**: Describe what you want to do in natural language (e.g., "list all Python files in the current directory"). The AI will generate a safe bash script and execute it.

**Chatbot Mode**: Have a conversation with an AI assistant. Type your message and press Enter to send. Responses stream in real-time.

**Agentic Mode**: Browse and manage AI agents. View agent details, capabilities, and toggle their enabled status.

## Architecture

- **Go Application** (`main.go`, `components.go`, `views.go`, `styles.go`): Terminal UI and interaction logic
- **Shell Execution** (`shell_exec.go`): Safe command execution with danger checks
- **Chatbot Client** (`chatbot_client.go`): WebSocket client for chatbot communication
- **Python LLM** (`llm.py`): Converts natural language to bash scripts via OpenRouter API
- **Python Chatbot** (`chatbot.py`): WebSocket server providing chat functionality

## Safety Features

The application includes built-in safety mechanisms:

- Blocks dangerous commands (e.g., `rm`, `mv /`, `dd`, `shutdown`, `reboot`)
- Prevents modification of system directories
- Safe command validation before execution

## License

See LICENSE file for details.
