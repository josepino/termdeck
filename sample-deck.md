# TermDeck
A terminal-native presentation engine for the terminal.

---

## Why this exists

- Big headings with safer terminal rendering.
- Full-screen focus with a cleaner visual structure.
- Markdown-first authoring with no special custom syntax.
- Better fit for technical talks and live demos.

---

## Slide designs

- Cover slides from `# Title` and subtitle text.
- Section slides from short `## Section` slides.
- Bullet slides from normal lists.
- Code slides from fenced code blocks.
- Table slides from standard Markdown tables.
- Quote slides from standard blockquotes.
- Split slides with side-by-side content.

---

## Code example

```bash
go mod tidy
go run . -theme neon sample-deck.md
```

---

## Tool comparison

| Tool | Best for |
|---|---|
| termdeck | terminal-native talks |
| slides | simple markdown decks |
| presenterm | markdown slideshow workflows |

---

## Design note

> Do not make the terminal feel like a broken webpage.

Keep the layout readable, bold, and stable across different terminal widths.

---

## Split view demo

- Left side has bullet points
- Great for comparisons
- Or side-by-side explanations

---SPLIT---

- Right side has more details
- Works with any markdown
- Including nested content

---

## Next version

- Presenter notes.
- Timer mode.
- Stronger code and demo slides.
- More themes and layout polish.
