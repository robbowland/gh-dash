package footer

import (
	"path"
	"strings"

	bbHelp "charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/git"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/keys"
	"github.com/dlvhdr/gh-dash/v4/internal/utils"
)

const viewSeparator = " | "

type Model struct {
	ctx             *context.ProgramContext
	leftSection     *string
	rightSection    *string
	help            bbHelp.Model
	ShowAll         bool
	ShowConfirmQuit bool
}

func NewModel(ctx *context.ProgramContext) Model {
	help := bbHelp.New()
	help.ShowAll = true
	help.Styles = ctx.Styles.Help.BubbleStyles
	l := ""
	r := ""
	return Model{
		ctx:          ctx,
		help:         help,
		leftSection:  &l,
		rightSection: &r,
	}
}

func (m Model) View() string {
	var footer string

	if m.ShowConfirmQuit {
		footer = lipgloss.NewStyle().
			Render("Really quit? (Press y/enter to confirm, any other key to cancel)")
	} else {
		viewSwitcher := m.renderViewSwitcher(m.ctx)
		leftSection := ""
		if m.leftSection != nil {
			leftSection = *m.leftSection
		}
		rightSection := ""
		if m.rightSection != nil {
			rightSection = *m.rightSection
		}
		// On the right, where you are: the repository and you, then what
		// the view adds.
		rightContent := m.renderRepoInfo(m.ctx)
		if rightSection != "" {
			if rightContent != "" {
				rightContent = lipgloss.JoinHorizontal(lipgloss.Top, rightContent,
					m.repoInfoStyle(m.ctx).Render(" • "), rightSection)
			} else {
				rightContent = rightSection
			}
		}
		spacing := lipgloss.NewStyle().
			Background(m.ctx.Styles.Common.FooterStyle.GetBackground()).
			Render(
				strings.Repeat(
					" ",
					utils.Max(0,
						m.ctx.ScreenWidth-lipgloss.Width(viewSwitcher)-
							lipgloss.Width(leftSection)-lipgloss.Width(rightContent),
					)))

		footer = m.ctx.Styles.Common.FooterStyle.
			Render(lipgloss.JoinHorizontal(lipgloss.Top, viewSwitcher, leftSection, spacing,
				rightContent))
	}

	if m.ShowAll {
		keymap := keys.CreateKeyMapForView(m.ctx.View)
		fullHelp := m.help.View(keymap)
		return lipgloss.JoinVertical(lipgloss.Top, footer, fullHelp)
	}

	return footer
}

func (m *Model) SetShowConfirmQuit(val bool) {
	m.ShowConfirmQuit = val
}

func (m *Model) SetWidth(width int) {
	m.help.SetWidth(width)
}

func (m *Model) UpdateProgramContext(ctx *context.ProgramContext) {
	m.ctx = ctx
	m.help.Styles = ctx.Styles.Help.BubbleStyles
}

func (m *Model) renderViewButton(view config.ViewType) string {
	isActive := m.ctx.View == view

	// Define icons and labels for each view
	var icon, label string
	// Define icons - notifications has solid/outline variants
	solidBell := ""
	outlineBell := ""

	switch view {
	case config.NotificationsView:
		if m.ctx.View == config.NotificationsView {
			icon = solidBell
		} else {
			icon = outlineBell
		}
		label = ""
	case config.PRsView:
		icon = ""
		label = " PRs"
	case config.IssuesView:
		icon = ""
		label = " Issues"
	}

	if isActive {
		// Active: colored icon + prominent background
		// Use gold for notifications bell, green for others
		iconColor := m.ctx.Theme.SuccessText
		if view == config.NotificationsView {
			iconColor = compat.AdaptiveColor{
				Light: lipgloss.Color("#B8860B"),
				Dark:  lipgloss.Color("#FFD700"),
			} // Gold
		}
		activeStyle := lipgloss.NewStyle().
			Foreground(iconColor).
			Background(m.ctx.Styles.ViewSwitcher.ActiveView.GetBackground()).
			Bold(true)
		if label != "" {
			return activeStyle.Render(icon) + activeStyle.Render(label)
		}
		return activeStyle.Render(icon)
	}

	// Inactive: faint styling
	return m.ctx.Styles.ViewSwitcher.InactiveView.Render(icon + label)
}

func (m *Model) renderViewSwitcher(ctx *context.ProgramContext) string {
	separator := ctx.Styles.Tabs.TabSeparator.Render(viewSeparator)
	items := []string{" "}
	views := []config.ViewType{config.NotificationsView, config.PRsView, config.IssuesView}
	if ctx.Config != nil {
		views = ctx.Config.Views()
	}
	for _, v := range views {
		if v == config.RepoView {
			continue
		}
		if len(items) > 1 {
			items = append(items, separator)
		}
		items = append(items, m.renderViewButton(v))
	}
	items = append(items, " ")

	return ctx.Styles.ViewSwitcher.Root.Render(lipgloss.JoinHorizontal(lipgloss.Top, items...))
}

// repoInfoStyle is the faint grey of an inactive view, on the footer.
func (m *Model) repoInfoStyle(ctx *context.ProgramContext) lipgloss.Style {
	style := ctx.Styles.Common.FooterStyle
	if fg := ctx.Styles.ViewSwitcher.InactiveView.GetForeground(); fg != nil {
		return style.Foreground(fg)
	}
	return style.Foreground(ctx.Theme.FaintText)
}

// renderRepoInfo is the repository and you: " repo • @you".
func (m *Model) renderRepoInfo(ctx *context.ProgramContext) string {
	grey := m.repoInfoStyle(ctx)
	var parts []string
	if m.ctx.RepoPath != "" {
		name := path.Base(m.ctx.RepoPath)
		if m.ctx.RepoUrl != "" {
			name = git.GetRepoShortName(m.ctx.RepoUrl)
		}
		parts = append(parts, grey.Render(" "+name))
	}
	if ctx.User != "" {
		parts = append(parts, grey.Render("@"+ctx.User))
	}
	if len(parts) == 0 {
		return ""
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, " ", strings.Join(parts, grey.Render(" • ")), " ")
}

func (m *Model) SetLeftSection(leftSection string) {
	*m.leftSection = leftSection
}

func (m *Model) SetRightSection(rightSection string) {
	*m.rightSection = rightSection
}
