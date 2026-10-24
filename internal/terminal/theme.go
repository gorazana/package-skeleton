package terminal

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Theme returns a fresh, per-session theme. Monochrome preserves visible focus
// and checkbox state without relying on hue. No process-global renderer changes.
func Theme(color bool) *huh.Theme {
	t := huh.ThemeBase()
	t.Help = help.Styles{}
	t.Focused.Title = t.Focused.Title.Bold(true)
	t.Focused.FocusedButton = t.Focused.FocusedButton.UnsetForeground().UnsetBackground().Bold(true).Underline(true)
	t.Focused.BlurredButton = t.Focused.BlurredButton.UnsetForeground().UnsetBackground()
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.UnsetForeground()
	t.Focused.SelectedPrefix = lipgloss.NewStyle().SetString("[x] ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().SetString("[ ] ")
	if color {
		brand := lipgloss.AdaptiveColor{Light: "#006A68", Dark: "#68D7C2"}
		accent := lipgloss.AdaptiveColor{Light: "#986100", Dark: "#F1B75B"}
		danger := lipgloss.AdaptiveColor{Light: "#A32638", Dark: "#F88989"}
		t.Focused.Title = t.Focused.Title.Foreground(brand)
		t.Focused.Base = t.Focused.Base.BorderForeground(brand)
		t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(accent)
		t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(accent)
		t.Focused.SelectedPrefix = t.Focused.SelectedPrefix.Foreground(brand)
		t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(brand)
		t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(brand)
		t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(brand)
		t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(danger)
		t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(danger)
		t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(brand)
	}
	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
}
