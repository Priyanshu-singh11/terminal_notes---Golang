package main

import "github.com/charmbracelet/lipgloss"

type Styles struct {
	Header    lipgloss.Style
	Input     lipgloss.Style
	Textarea  lipgloss.Style
	ListTitle lipgloss.Style
	Popup     lipgloss.Style
}

var (
	colorBg       = lipgloss.Color("#0F0E17")
	colorAccent   = lipgloss.Color("#8B5CF6")
	colorAccentDk = lipgloss.Color("#6D28D9")
	colorSurface  = lipgloss.Color("#1A1826")
	colorText     = lipgloss.Color("#F2F2F7")
)

var AppStyles = Styles{
	Header: lipgloss.NewStyle().
		Bold(true).
		Foreground(colorText).
		Background(colorAccentDk).
		Padding(1, 4).
		MarginTop(1).
		MarginBottom(1).
		Width(50).
		Align(lipgloss.Center).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorAccent),

	Input: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorAccent).
		Background(colorSurface).
		Foreground(colorText).
		Padding(0, 2).
		Width(50).
		MarginTop(1),

	Textarea: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorAccent).
		Background(colorBg).
		Foreground(colorText).
		Padding(1, 2).
		Width(74).
		Height(22).
		MarginTop(1),

	ListTitle: lipgloss.NewStyle().
		Bold(true).
		Foreground(colorText).
		Background(colorAccentDk).
		Padding(0, 3).
		MarginBottom(1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorAccent),

	Popup: lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#490000")).
		Padding(0, 2).
		Bold(true).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#af0000")),
}
