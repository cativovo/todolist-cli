package tui

import "charm.land/lipgloss/v2"

var dialogStyle = lipgloss.NewStyle().
	Width(60).
	Height(4).
	Padding(1).
	Border(lipgloss.RoundedBorder())

var notificationStyle = lipgloss.NewStyle().
	Width(20).
	Padding(0, 1).
	Border(lipgloss.RoundedBorder())

var dialogTitleStyle = lipgloss.NewStyle().
	Width(58).
	Align(lipgloss.Center).
	MarginBottom(1)

var inputStyle = lipgloss.NewStyle().
	Border(lipgloss.NormalBorder()).
	Width(56).
	PaddingLeft(1).
	PaddingRight(1)
