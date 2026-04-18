# termdeck

A terminal-native presentation MVP for Ubuntu/Linux.

## Version update

This version switches to standard Markdown-driven layouts and removes the fragile ASCII-first title approach.

## What changed

- Cover slides now use a safer framed title design.
- The theme label is no longer shown in the header.
- Help works across all slide types.
- Slide styling now comes from common Markdown structure.
- Added multiple automatic slide layouts.

## Supported slide patterns

Use normal Markdown only:

- `# Title` plus text below it for a cover slide.
- `## Heading` plus bullet points for bullet slides.
- `## Heading` plus fenced code blocks for code slides.
- `## Heading` plus a Markdown table for comparison slides.
- `## Heading` plus blockquotes for quote slides.
- Short `## Section` slides for section-divider layouts.

## Run locally on Ubuntu

```bash
go mod tidy
go run . -theme neon sample-deck.md
```

Or build it:

```bash
go build -o termdeck .
./termdeck -theme forest sample-deck.md
```

## Controls

- Next: `Right`, `Down`, `Space`, `n`, `j`, `l`
- Previous: `Left`, `Up`, `p`, `k`, `h`
- First slide: `g`
- Last slide: `G`
- Help toggle: `?`
- Quit: `q`
