package tui

import (
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type modalType int

const (
	modalDelete modalType = iota
	modalTopup
)

type modalModel struct {
	active    bool
	modalType modalType
	message   string
	serverID  int
	confirmed bool
}

func newModalModel(message string, serverID int) modalModel {
	return modalModel{
		active:    true,
		modalType: modalDelete,
		message:   message,
		serverID:  serverID,
	}
}

func newTopupModal() modalModel {
	return modalModel{
		active:    true,
		modalType: modalTopup,
	}
}

func (m modalModel) Update(msg tea.KeyMsg) (modalModel, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		m.confirmed = true
		m.active = false
	case "n", "N", "esc", "q":
		m.confirmed = false
		m.active = false
	}
	return m, nil
}

func (m modalModel) View(background string, width, height int) string {
	if !m.active {
		return background
	}

	var content strings.Builder

	switch m.modalType {
	case modalDelete:
		content.WriteString(modalTitleStyle.Render("Confirm Delete"))
		content.WriteString("\n\n")
		content.WriteString(m.message)
		content.WriteString("\n\n")
		content.WriteString(ModalHelp())
	case modalTopup:
		content.WriteString(titleStyle.Render("Top Up Balance"))
		content.WriteString("\n\n")
		content.WriteString("To add funds to your account, visit:\n\n")
		content.WriteString(selectedStyle.Render("  https://dashboard.bithost.io"))
		content.WriteString("\n\n")
		content.WriteString("Open in browser?")
		content.WriteString("\n\n")
		content.WriteString(helpStyle.Render("y: open browser • q/n/esc: cancel"))
	}

	modal := modalStyle.Render(content.String())

	modalWidth := lipgloss.Width(modal)
	modalHeight := lipgloss.Height(modal)

	x := max((width-modalWidth)/2, 0)
	y := max((height-modalHeight)/2, 0)

	return placeOverlay(x, y, modal, background, width, height)
}

func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}

	return cmd.Start()
}

func placeOverlay(x, y int, overlay, background string, width, height int) string {
	bgLines := strings.Split(background, "\n")
	overlayLines := strings.Split(overlay, "\n")

	for len(bgLines) < height {
		bgLines = append(bgLines, "")
	}

	for i, overlayLine := range overlayLines {
		bgY := y + i
		if bgY >= 0 && bgY < len(bgLines) {
			bgLines[bgY] = insertAt(bgLines[bgY], x, overlayLine, width)
		}
	}

	return strings.Join(bgLines, "\n")
}

func insertAt(bgLine string, x int, overlay string, _ int) string {
	bgRunes := []rune(bgLine)

	for len(bgRunes) < x {
		bgRunes = append(bgRunes, ' ')
	}

	overlayRunes := []rune(overlay)
	overlayWidth := lipgloss.Width(overlay)

	result := append(bgRunes[:x], overlayRunes...)

	afterX := x + overlayWidth
	if afterX < len(bgRunes) {
		result = append(result, bgRunes[afterX:]...)
	}

	return string(result)
}
