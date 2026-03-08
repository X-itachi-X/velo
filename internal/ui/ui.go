package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var (
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555")).Bold(true)
	successStyle = lipgloss.NewStyle().Foreground(SoftOrange).Bold(true)
	infoStyle    = lipgloss.NewStyle().Foreground(MutedPurple)
)

func Success(msg string) {
	fmt.Println(successStyle.Render("✓ " + msg))
}

func Error(msg string) {
	fmt.Println(errorStyle.Render("✗ Error: " + msg))
}

func Info(msg string) {
	fmt.Println(infoStyle.Render(msg))
}

func Warn(msg string) {
	fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#FFA500")).Render(msg))
}

func Highlight(msg string) string {
	return lipgloss.NewStyle().Foreground(SoftOrange).Bold(true).Render(msg)
}
