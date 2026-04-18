package ui

import (
    "fmt"
    "regexp"
    "strings"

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
    r, _ := glamour.NewTermRenderer(glamour.WithAutoStyle(), glamour.WithWordWrap(78))
    return Model{slides: slides, theme: theme, renderer: r, deckTitle: deckTitle}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
        wrap := max(42, msg.Width-14)
        m.renderer, _ = glamour.NewTermRenderer(glamour.WithAutoStyle(), glamour.WithWordWrap(wrap))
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
    if m.width == 0 || m.height == 0 {
        return "Loading..."
    }

    outer := lipgloss.NewStyle().
        Background(m.theme.BG).
        Foreground(m.theme.Text).
        Width(m.width).
        Height(m.height)

    contentWidth := max(48, m.width-6)
    bodyHeight := max(12, m.height-5)

    header := m.renderHeader(contentWidth)
    body := m.renderSlide(m.slides[m.current], contentWidth, bodyHeight)
    footer := m.renderFooter(contentWidth)

    return outer.Render(lipgloss.JoinVertical(lipgloss.Left, header, body, footer))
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
        Background(m.theme.Panel).
        Border(lipgloss.RoundedBorder()).
        BorderForeground(m.theme.Border)

    innerW := w - 6
    innerH := h - 2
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

    topBar := lipgloss.NewStyle().
        Background(m.theme.Accent2).
        Width(min(w, max(18, len(title)+12))).
        Height(1).
        Render("")

    titleBlock := lipgloss.NewStyle().
        Foreground(m.theme.Text).
        Bold(true).
        Width(w).
        Align(lipgloss.Center).
        Render(strings.ToUpper(title))

    titleFrame := lipgloss.NewStyle().
        Width(min(w-6, max(22, len(title)+14))).
        Border(lipgloss.ThickBorder()).
        BorderForeground(m.theme.Accent).
        Foreground(m.theme.Accent2).
        Bold(true).
        Padding(1, 3).
        Align(lipgloss.Center).
        Render(titleBlock)

    subtitleBlock := lipgloss.NewStyle().
        Foreground(m.theme.Muted).
        Width(min(w-8, max(26, len(subtitle)+4))).
        Align(lipgloss.Center).
        Render(subtitle)

    parts := []string{"", center(w, label), "", center(w, topBar), "", center(w, titleFrame), "", center(w, subtitleBlock)}
    if m.help {
        parts = append(parts, "", center(w, m.helpBox(min(56, w))))
    }
    content := lipgloss.JoinVertical(lipgloss.Center, parts...)
    return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}

func (m Model) renderSectionSlide(raw string, w, h int) string {
    heading := extractFirstHeading(raw)
    kicker := extractBody(raw)
    banner := lipgloss.NewStyle().Background(m.theme.Accent).Width(w / 3).Height(1).Render("")
    title := lipgloss.NewStyle().Foreground(m.theme.Accent2).Bold(true).Width(w).Align(lipgloss.Center).Render(strings.ToUpper(heading))
    sub := lipgloss.NewStyle().Foreground(m.theme.Muted).Width(w).Align(lipgloss.Center).Render(kicker)
    parts := []string{"", center(w, banner), "", title}
    if strings.TrimSpace(kicker) != "" {
        parts = append(parts, "", sub)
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
    return lipgloss.NewStyle().Width(w).Height(h).Render(content)
}

func (m Model) renderCodeSlide(raw string, w, h int) string {
    heading := extractFirstHeading(raw)
    body := removeFirstHeading(raw)
    headingBox := m.titleTag(heading, w)
    md := m.renderMarkdown(body)
    codeWrap := lipgloss.NewStyle().
        Border(lipgloss.NormalBorder()).
        BorderForeground(m.theme.Accent).
        Background(m.theme.CodeBG).
        Padding(0, 1).
        Width(w - 2).
        Render(md)
    content := lipgloss.JoinVertical(lipgloss.Left, headingBox, "", codeWrap)
    if m.help {
        content += "\n\n" + m.helpBox(min(56, w))
    }
    return lipgloss.NewStyle().Width(w).Height(h).Render(content)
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
        Width(w - 2).
        Render(md)
    content := lipgloss.JoinVertical(lipgloss.Left, headingBox, "", tableWrap)
    if m.help {
        content += "\n\n" + m.helpBox(min(56, w))
    }
    return lipgloss.NewStyle().Width(w).Height(h).Render(content)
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
        Width(w - 4).
        Render(quote)

    content := lipgloss.JoinVertical(lipgloss.Left, title, "", quoteBox)
    if strings.TrimSpace(rest) != "" {
        content += "\n\n" + lipgloss.NewStyle().Foreground(m.theme.Muted).Render(rest)
    }
    if m.help {
        content += "\n\n" + m.helpBox(min(56, w))
    }
    return lipgloss.NewStyle().Width(w).Height(h).Render(content)
}

func (m Model) renderDefaultSlide(raw string, w, h int) string {
    heading := extractFirstHeading(raw)
    body := removeFirstHeading(raw)
    content := lipgloss.JoinVertical(lipgloss.Left, m.titleTag(heading, w), "", m.renderMarkdown(body))
    if m.help {
        content += "\n\n" + m.helpBox(min(56, w))
    }
    return lipgloss.NewStyle().Width(w).Height(h).Render(content)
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
    line := lipgloss.NewStyle().Background(m.theme.Border).Width(max(0, w-lipgloss.Width(tag)-1)).Height(1).Render("")
    return lipgloss.JoinHorizontal(lipgloss.Center, tag, " ", line)
}

func (m Model) helpBox(w int) string {
    return lipgloss.NewStyle().
        Foreground(m.theme.Text).
        Background(m.theme.CodeBG).
        Border(lipgloss.NormalBorder()).
        BorderForeground(m.theme.Accent).
        Padding(1, 2).
        Width(max(28, min(58, w))).
        Render("Keys\n• next: right / space / n\n• prev: left / p\n• first/last: g / G\n• help toggle: ?\n• quit: q")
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

func detectLayout(raw string) slideLayout {
    trimmed := strings.TrimSpace(raw)
    if deck.IsTitleSlide(trimmed) {
        return layoutCover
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

func center(w int, s string) string {
    return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(s)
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

func max(a, b int) int { if a > b { return a }; return b }
func min(a, b int) int { if a < b { return a }; return b }
