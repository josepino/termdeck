package ui

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	"termdeck/internal/deck"
)

type slideLayout string

const (
	layoutCover   slideLayout = "cover"
	layoutSection slideLayout = "section"
	layoutBullets slideLayout = "bullets"
	layoutCode    slideLayout = "code"
	layoutTable   slideLayout = "table"
	layoutQuote   slideLayout = "quote"
	layoutSplit   slideLayout = "split"
	layoutHero    slideLayout = "hero"
	layoutDefault slideLayout = "default"
)

type Model struct {
	width     int
	height    int
	slides    []deck.Slide
	current   int
	help      bool
	renderer  *glamour.TermRenderer
	theme     Theme
	deckTitle string
}

func NewModel(slides []deck.Slide, theme Theme, deckTitle string) Model {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		w, h = 80, 24
	}

	r, _ := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(max(42, w-14)),
	)
	return Model{
		width:     w,
		height:    h,
		slides:    slides,
		theme:     theme,
		renderer:  r,
		deckTitle: deckTitle,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width != m.width {
			m.width = msg.Width
			m.height = msg.Height
			wrap := max(42, msg.Width-14)
			m.renderer, _ = glamour.NewTermRenderer(glamour.WithAutoStyle(), glamour.WithWordWrap(wrap))
		} else {
			m.height = msg.Height
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "right", "down", " ", "n", "j", "l":
			if m.current < len(m.slides)-1 {
				m.current++
			}
		case "left", "up", "p", "k", "h":
			if m.current > 0 {
				m.current--
			}
		case "g":
			m.current = 0
		case "G":
			m.current = len(m.slides) - 1
		case "esc":
			m.help = false
		case "?":
			m.help = !m.help
		}
	}
	return m, nil
}

func (m Model) View() string {
	if len(m.slides) == 0 {
		return "No slides found."
	}

	contentWidth := max(48, m.width-6)
	bodyHeight := max(12, m.height-5)

	header := m.renderHeader(contentWidth)
	body := m.renderSlide(m.slides[m.current], contentWidth, bodyHeight)
	footer := m.renderFooter(contentWidth)

	content := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	placed := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content,
		lipgloss.WithWhitespaceBackground(m.theme.BG),
	)
	return placed
}

func (m Model) renderHeader(w int) string {
	brand := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render("termdeck")
	sep := lipgloss.NewStyle().Foreground(m.theme.Border).Render(" • ")
	deckName := lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true).Render(truncate(m.deckTitle, max(10, w-18)))
	return lipgloss.NewStyle().Padding(0, 2).Render(lipgloss.JoinHorizontal(lipgloss.Left, brand, sep, deckName))
}

func (m Model) renderSlide(s deck.Slide, w, h int) string {
	panel := lipgloss.NewStyle().
		Width(w).
		Height(h).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Border).
		BorderBackground(m.theme.BG)

	innerW := w - 6
	innerH := h - 4
	layout := detectLayout(s.Raw)

	var content string
	switch layout {
	case layoutCover:
		content = m.renderCoverSlide(s.Raw, innerW, innerH)
	case layoutSection:
		content = m.renderSectionSlide(s.Raw, innerW, innerH)
	case layoutCode:
		content = m.renderCodeSlide(s.Raw, innerW, innerH)
	case layoutTable:
		content = m.renderTableSlide(s.Raw, innerW, innerH)
	case layoutQuote:
		content = m.renderQuoteSlide(s.Raw, innerW, innerH)
	case layoutBullets:
		content = m.renderBulletSlide(s.Raw, innerW, innerH)
	case layoutSplit:
		content = m.renderSplitSlide(s.Raw, innerW, innerH)
	case layoutHero:
		content = m.renderHeroSlide(s.Raw, innerW, innerH)
	default:
		content = m.renderDefaultSlide(s.Raw, innerW, innerH)
	}

	return panel.Render(content)
}

func (m Model) renderCoverSlide(raw string, w, h int) string {
	title := deck.ExtractTitle(raw)
	subtitle := deck.ExtractSubtitle(raw)

	label := lipgloss.NewStyle().
		Foreground(m.theme.BG).
		Background(m.theme.Accent).
		Bold(true).
		Padding(0, 2).
		Render(" terminal-native presentation engine ")

	accentBar := lipgloss.NewStyle().
		Foreground(m.theme.Accent2).
		Render(strings.Repeat("━", min(w, max(18, len(title)+12))))

	titleBlock := lipgloss.NewStyle().
		Foreground(m.theme.Text).
		Bold(true).
		Align(lipgloss.Center).
		Render(strings.ToUpper(title))

	frameWidth := min(w-6, max(22, len(title)+14))
	titleFrame := lipgloss.NewStyle().
		Width(frameWidth).
		Border(lipgloss.ThickBorder()).
		BorderForeground(m.theme.Accent).
		Foreground(m.theme.Accent2).
		Bold(true).
		Padding(1, 3).
		Align(lipgloss.Center).
		Render(titleBlock)

	subtitleBlock := lipgloss.NewStyle().
		Foreground(m.theme.Muted).
		Align(lipgloss.Center).
		Render(subtitle)

	parts := []string{"", center(w, label), "", center(w, accentBar), "", center(w, titleFrame), "", center(w, subtitleBlock)}
	if m.help {
		parts = append(parts, "", center(w, m.helpBox(min(56, w))))
	}
	content := lipgloss.JoinVertical(lipgloss.Center, parts...)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}

func (m Model) renderSectionSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	kicker := extractBody(raw)

	accentBar := lipgloss.NewStyle().
		Foreground(m.theme.Accent).
		Render(strings.Repeat("━", w/3))

	title := lipgloss.NewStyle().Foreground(m.theme.Accent2).Bold(true).Align(lipgloss.Center).Render(strings.ToUpper(heading))
	sub := lipgloss.NewStyle().Foreground(m.theme.Muted).Align(lipgloss.Center).Render(kicker)

	parts := []string{"", center(w, accentBar), "", center(w, title)}
	if strings.TrimSpace(kicker) != "" {
		parts = append(parts, "", center(w, sub))
	}
	if m.help {
		parts = append(parts, "", center(w, m.helpBox(min(56, w))))
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Center, parts...))
}

func (m Model) renderBulletSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	headingBox := m.titleTag(heading, w)
	md := m.renderMarkdown(body)
	content := lipgloss.JoinVertical(lipgloss.Left, headingBox, "", md)
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderCodeSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	headingBox := m.titleTag(heading, w)
	md := m.renderMarkdown(body)
	codeWrap := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Accent).
		Padding(0, 1).
		Render(md)
	content := lipgloss.JoinVertical(lipgloss.Left, headingBox, "", codeWrap)
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderTableSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	headingBox := m.titleTag(heading, w)
	md := m.renderMarkdown(body)
	tableWrap := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Border).
		Padding(0, 1).
		Render(md)
	content := lipgloss.JoinVertical(lipgloss.Left, headingBox, "", tableWrap)
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderQuoteSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	quote := extractQuote(body)
	rest := stripQuotes(body)

	title := m.titleTag(heading, w)
	quoteBox := lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(m.theme.Accent2).
		Foreground(m.theme.Text).
		Bold(true).
		Padding(0, 2).
		Render(quote)

	content := lipgloss.JoinVertical(lipgloss.Left, title, "", quoteBox)
	if strings.TrimSpace(rest) != "" {
		content += "\n\n" + lipgloss.NewStyle().Foreground(m.theme.Muted).Render(rest)
	}
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderDefaultSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	content := lipgloss.JoinVertical(lipgloss.Left, m.titleTag(heading, w), "", m.renderMarkdown(body))
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderSplitSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := removeFirstHeading(raw)
	parts := strings.SplitN(body, "---SPLIT---", 2)

	leftMd := ""
	rightMd := ""
	if len(parts) >= 1 {
		leftMd = m.renderMarkdown(strings.TrimSpace(parts[0]))
	}
	if len(parts) >= 2 {
		rightMd = m.renderMarkdown(strings.TrimSpace(parts[1]))
	}

	half := (w - 3) / 2
	divider := lipgloss.NewStyle().
		Foreground(m.theme.Border).
		Render("│")

	leftBox := lipgloss.NewStyle().Width(half).Render(leftMd)
	rightBox := lipgloss.NewStyle().Width(half).Render(rightMd)

	split := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", divider, " ", rightBox)
	content := lipgloss.JoinVertical(lipgloss.Left, m.titleTag(heading, w), "", split)
	if m.help {
		content += "\n\n" + m.helpBox(min(56, w))
	}
	return content
}

func (m Model) renderHeroSlide(raw string, w, h int) string {
	heading := extractFirstHeading(raw)
	body := strings.TrimSpace(removeFirstHeading(raw))

	heroText := heading
	if body != "" {
		heroText = body
	}

	hero := lipgloss.NewStyle().
		Foreground(m.theme.Accent2).
		Bold(true).
		Align(lipgloss.Center).
		Render(strings.ToUpper(heroText))

	accentBar := lipgloss.NewStyle().
		Foreground(m.theme.Accent).
		Render(strings.Repeat("━", w/4))

	parts := []string{center(w, accentBar), "", center(w, hero), "", center(w, accentBar)}
	if m.help {
		parts = append(parts, "", center(w, m.helpBox(min(56, w))))
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Center, parts...))
}

func (m Model) renderMarkdown(text string) string {
	out, err := m.renderer.Render(strings.TrimSpace(text))
	if err != nil {
		return text
	}
	return strings.TrimSpace(out)
}

func (m Model) titleTag(title string, w int) string {
	tag := lipgloss.NewStyle().
		Foreground(m.theme.BG).
		Background(m.theme.Accent).
		Bold(true).
		Padding(0, 2).
		Render(strings.ToUpper(title))
	lineWidth := max(0, w-lipgloss.Width(tag)-1)
	line := lipgloss.NewStyle().
		Foreground(m.theme.Border).
		Render(strings.Repeat("─", lineWidth))
	return tag + " " + line
}

func (m Model) helpBox(w int) string {
	return lipgloss.NewStyle().
		Foreground(m.theme.Text).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Accent).
		Padding(1, 2).
		Width(max(28, min(58, w))).
		Render("Keys\n• next: right / space / n\n• prev: left / p\n• first/last: g / G\n• help toggle: ? / esc\n• quit: q")
}

func (m Model) renderFooter(w int) string {
	progress := float64(m.current+1) / float64(len(m.slides))
	barWidth := max(10, w-36)
	filled := int(progress * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	left := lipgloss.NewStyle().Foreground(m.theme.Muted).Render(" ? help  •  q quit ")
	bar := lipgloss.NewStyle().Foreground(m.theme.Accent).Render(strings.Repeat("█", filled)) + lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("░", barWidth-filled))
	right := lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true).Render(fmt.Sprintf(" %d/%d ", m.current+1, len(m.slides)))
	return lipgloss.NewStyle().Padding(0, 2).Render(left + bar + right)
}

// --- Layout detection ---

func detectLayout(raw string) slideLayout {
	trimmed := strings.TrimSpace(raw)
	if deck.IsTitleSlide(trimmed) {
		return layoutCover
	}
	// Split must be checked before code/bullets since split slides contain those
	if strings.Contains(trimmed, "---SPLIT---") {
		return layoutSplit
	}
	if isSectionSlide(trimmed) {
		return layoutSection
	}
	if strings.Contains(trimmed, "```") {
		return layoutCode
	}
	if hasMarkdownTable(trimmed) {
		return layoutTable
	}
	if strings.Contains(trimmed, "\n>") || strings.HasPrefix(trimmed, ">") {
		return layoutQuote
	}
	if hasBullets(trimmed) {
		return layoutBullets
	}
	if isHeroSlide(trimmed) {
		return layoutHero
	}
	return layoutDefault
}

func isSectionSlide(raw string) bool {
	lines := nonEmptyLines(raw)
	if len(lines) == 1 && strings.HasPrefix(lines[0], "## ") {
		return true
	}
	if len(lines) == 2 && strings.HasPrefix(lines[0], "## ") {
		return true
	}
	return false
}

func isHeroSlide(raw string) bool {
	lines := nonEmptyLines(raw)
	if len(lines) == 1 {
		return true
	}
	return false
}

func hasBullets(raw string) bool {
	bulletRe := regexp.MustCompile(`(?m)^\s*[-*+]\s+.+$|^\s*\d+\.\s+.+$`)
	return bulletRe.MatchString(raw)
}

func hasMarkdownTable(raw string) bool {
	lines := strings.Split(raw, "\n")
	for i := 0; i < len(lines)-1; i++ {
		if strings.Contains(lines[i], "|") && strings.Contains(lines[i+1], "---") {
			return true
		}
	}
	return false
}

// --- Text extraction helpers ---

func extractFirstHeading(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			return strings.TrimSpace(strings.TrimLeft(line, "# "))
		}
	}
	return "Slide"
}

func removeFirstHeading(raw string) string {
	lines := strings.Split(raw, "\n")
	removed := false
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !removed && (strings.HasPrefix(trimmed, "# ") || strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "### ")) {
			removed = true
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func extractBody(raw string) string {
	return strings.TrimSpace(removeFirstHeading(raw))
}

func extractQuote(raw string) string {
	quotes := []string{}
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, ">") {
			quotes = append(quotes, strings.TrimSpace(strings.TrimPrefix(t, ">")))
		}
	}
	return strings.Join(quotes, " ")
}

func stripQuotes(raw string) string {
	out := []string{}
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, ">") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func nonEmptyLines(raw string) []string {
	out := []string{}
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// --- Utility helpers ---

func center(w int, s string) string {
	return lipgloss.PlaceHorizontal(w, lipgloss.Center, s)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return s[:n-1] + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
