package tui

func DashboardHelp() string {
	return helpStyle.Render("n: new server • s: ssh keys • t: top up • r: refresh • enter: details • d: delete • q: quit")
}

func DetailHelp() string {
	return helpStyle.Render("c: copy ssh • d: delete • q/esc: back")
}

func WizardHelp() string {
	return helpStyle.Render("↑/↓: navigate • enter: select • q/esc: back")
}

func SSHKeysHelp() string {
	return helpStyle.Render("a: add key • q/esc: back")
}

func ModalHelp() string {
	return helpStyle.Render("y: confirm • q/n/esc: cancel")
}
