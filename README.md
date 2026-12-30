# 🦖 RexCode — AI Coding Studio

Your own Claude + Claude Code style coding studio, with **Rexy** the animated
T-Rex pet. Runs in your browser or as a Windows app. Free and open source.

![RexCode](screenshot.png)

## Download (Windows)

**[RexCode Setup v1.0.0](https://github.com/anutoshray209-hue/RexCode/releases/tag/v1.0.0)**
— unzip, double-click `RexCode.exe`. **RexCoder Mini 0.5B is preinstalled**
in the `models` folder, so it works with no download. Bigger models can be
downloaded inside the app.

## Or run in browser

Open `index.html` in Chrome/Edge, or serve this folder:
`python3 -m http.server 8000`

## Features

- Chat + coding agent: ask for a game/website, files are created for you
- Claude Code-style UX: `/help /clear /model /plan /diff /init /context /status`,
  `@file` mentions, `!run`, Manual / Auto-edit / Plan modes (Shift+Tab),
  permission cards with diffs, todo checklist, status bar
- **Rex models on-device via Hugging Face** (Transformers.js, WebGPU/WASM):
  **RexAgent 4B** (most powerful small agent, Qwen3-4B, ~2.9 GB, WebGPU), RexCoder 1.5B, RexCoder Mini 0.5B, RexGem 1B, RexMini 1.7B, RexLlama 1B. Agent mode: plan → write files → run preview → read console errors → auto-fix (up to 3 rounds) → report
- BYOK: Claude / OpenAI / Gemini with your own key (stays in your browser)
- Demo templates: landing page, snake game, calculator, todo app
- Code editor, live preview + console, project .zip download
- Rexy: 100% code-built animated SVG pet (idle/thinking/coding/happy/sleep)

## Build the exe

```bash
cp index.html launcher/
cd launcher && GOOS=windows GOARCH=amd64 go build -o RexCode.exe .
```

## License

MIT. Base models via Hugging Face (Qwen2.5-Coder Apache-2.0, Gemma, SmolLM2,
Llama) — see in-app credits. RexCode is an original project by
[Anutosh Vikram](https://github.com/anutoshray209-hue), not affiliated with Anthropic.

## Changelog
- v1.1 (2026-12-30): RexAgent 4B most powerful small-agent model + agent loop
  (plan → write → preview → console errors → auto-fix), real mode only,
  new Rexy logo.
- v1.0 (2026-12-30): First release — Rex models, Claude Code-style UX,
  Rexy pet, Windows Setup.exe with preinstalled RexCoder Mini.
