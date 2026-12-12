# Offline AI Chat

A minimal offline chat interface built with LugoTUI's public Go API (`WithViewFunc`, `RichView`, `MarkdownStream`, `Textarea` with `SubmitOnEnter` and `AutoHeight`, and `Timer` for deterministic chunk streaming). No network requests or API keys are required.

```sh
go run ./examples/ai_chat
go run ./examples/ai_chat -check
go test ./examples/ai_chat
```

Keys:
- `Enter`: submit prompt and start simulated Markdown + code streaming
- `Ctrl+J`: insert a newline in the composer
- `Ctrl+L`: reset the transcript
- `Ctrl+Q`: quit
