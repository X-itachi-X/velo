# 🚲 Velo (V2)

**Velo** is a local-first, lightweight project management tool designed for developers who live in the terminal. Built with Go and the [Charm](https://charm.sh) ecosystem, it combines the speed of a CLI with the rich interactivity of a TUI.

> [!NOTE]  
> Velo follows a "Git-like" philosophy: your tasks are stored locally in a `.velo/` directory, staying right where your code is.

---

## ✨ Features

- **🎨 Lofi Aesthetics**: Beautifully styled status cards and interactive lists using `Lipgloss`.
- **🚀 Instant Interaction**: Full-screen interactive dashboard (`velo dash`) built with `Bubble Tea`.
- **🔍 Fuzzy Search**: Start tasks effortlessly with built-in fuzzy searching (`velo start`).
- **⏱️ Time Tracking**: Automatic tracking of time spent on tasks.
- **📦 Local-First**: No cloud, no account, no latency. Data is stored in plain JSON.

---

## 🛠️ Installation

### 1. Prerequisites
- [Go 1.21+](https://golang.org/dl/) installed on your system.

### 2. Install (Recommended Way)
Install Velo directly using Go:
```bash
go install github.com/ankit/velo@latest
```

### 3. Configure Your Path
After installing, you need to ensure your system can find the `velo` command. If the command is not found, follow these steps:

1. Open your shell configuration (assuming you use Bash):
   ```bash
   nano ~/.bashrc
   ```
2. Scroll to the very bottom and add this exact line to tell your system where the Go binaries are:
   ```bash
   export PATH=$PATH:$(go env GOPATH)/bin
   ```
3. Save the file (in nano, press `Ctrl+O`, `Enter`, then `Ctrl+X`).
4. Refresh your terminal to apply the changes:
   ```bash
   source ~/.bashrc
   ```

### 4. Build from Source (Alternative)
```bash
git clone https://github.com/ankit/velo.git
cd velo
go build -o velo
sudo mv velo /usr/local/bin/
```

---

## 🚀 Quick Start Guide

### 1. Initialize Velo
Go to your project root and initialize the task repository:
```bash
velo init
```

### 2. Add Your First Task
```bash
velo add --id "FEAT-001" --desc "Implement Authentication" --time 4
```

### 3. Start the Interactive Dashboard
Launch the lofi-styled dashboard to see all your tasks and pick one to start:
```bash
velo dash
```
*Use **Arrow Keys** to navigate, **Enter** to start a task, and **'q'** to quit.*

### 4. Check Status
Get a styled summary of your active task:
```bash
velo status
```

### 5. Quick Start with Fuzzy Search
Don't remember the ID? Just run `start` without arguments:
```bash
velo start
```

---

## ⌨️ Command Reference

| Command | Description |
| :--- | :--- |
| `velo init` | Initializes a new `.velo` repository in the current directory. |
| `velo add` | Adds a new task to the backlog. |
| `velo dash` | Opens the interactive Bubble Tea dashboard. |
| `velo status` | Displays a lofi-themed card for the active task. |
| `velo start [ID]` | Starts a task. Opens fuzzy finder if no ID is provided. |
| `velo stop` | Pauses the timer on the current active task. |
| `velo done` | Marks the active task as completed. |
| `velo block` | Marks the active task as blocked. |

---

## 🎨 Why Velo?

Most project management tools are heavy, browser-based, and disconnected from your development workflow. **Velo** is designed to:
1. **Reduce Context Switching**: Stay in your terminal.
2. **Be Aesthetic**: Work is hard; your TUI shouldn't be ugly.
3. **Be Fast**: Zero network requests means zero waiting.

---

## 📄 License
MIT License. Feel free to use and contribute!
