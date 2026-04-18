package deck

import (
    "regexp"
    "strings"
)

type Slide struct {
    Raw   string
    Title string
}

var splitRe = regexp.MustCompile(`(?m)^---\s*$`)

func ParseSlides(input string) []Slide {
    normalized := strings.ReplaceAll(input, "\r\n", "\n")
    parts := splitRe.Split(normalized, -1)
    slides := make([]Slide, 0, len(parts))

    for _, part := range parts {
        part = strings.TrimSpace(part)
        if part == "" {
            continue
        }
        slides = append(slides, Slide{
            Raw:   part,
            Title: ExtractTitle(part),
        })
    }

    return slides
}

func IsTitleSlide(raw string) bool {
    trimmed := strings.TrimSpace(raw)
    if trimmed == "" {
        return false
    }

    lines := strings.Split(trimmed, "\n")
    first := strings.TrimSpace(lines[0])
    return strings.HasPrefix(first, "# ") && len(lines) <= 4
}

func ExtractTitle(raw string) string {
    for _, line := range strings.Split(raw, "\n") {
        line = strings.TrimSpace(line)
        if strings.HasPrefix(line, "# ") {
            return strings.TrimSpace(strings.TrimPrefix(line, "# "))
        }
    }
    return "Untitled"
}

func ExtractSubtitle(raw string) string {
    parts := make([]string, 0, 4)
    for _, line := range strings.Split(raw, "\n") {
        line = strings.TrimSpace(line)
        if line == "" || strings.HasPrefix(line, "# ") {
            continue
        }
        parts = append(parts, line)
    }
    if len(parts) == 0 {
        return "Built for terminal-native talks and technical demos."
    }
    return strings.Join(parts, " ")
}
