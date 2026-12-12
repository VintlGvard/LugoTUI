Output docs/assets/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1200
Set Height 720
Set Padding 16
Set Theme "TokyoNight"
Set TypingSpeed 30ms
Set Framerate 24
Set WindowBar Colorful
Set BorderRadius 10

Hide
Type "CGO_ENABLED=0 go build -o /tmp/lugo-harbor ./examples/reference && CGO_ENABLED=0 go build -o /tmp/lugo-chat ./examples/ai_chat && CGO_ENABLED=0 go build -o /tmp/lugo-reactive ./examples/reactive && CGO_ENABLED=0 go build -o /tmp/lugo-cli ./cmd/lugotui && clear"
Enter
Sleep 2.5s
Show

Type "go run ./examples/reference -hybrid"
Sleep 350ms
Hide
Ctrl+U
Type "/tmp/lugo-harbor -hybrid"
Show
Enter
Sleep 1.0s

Tab
Sleep 200ms
Enter
Sleep 600ms
Type "replay"
Sleep 400ms
Enter
Sleep 2.8s

Tab
Tab
Tab
Sleep 250ms
Enter
Sleep 400ms
Down
Sleep 250ms
Enter
Sleep 700ms

Tab
Tab
Sleep 250ms
Type "Pier 07 clear"
Ctrl+J
Type "Channel 16 nominal"
Sleep 300ms
Enter
Sleep 1.2s
Ctrl+Q
Sleep 350ms

Type "go run ./examples/ai_chat"
Sleep 350ms
Hide
Ctrl+U
Type "/tmp/lugo-chat"
Show
Enter
Sleep 700ms
Type "Show me reactive state"
Sleep 250ms
Enter
Sleep 1.6s
Ctrl+Q
Sleep 350ms

Type "go run ./examples/reactive"
Sleep 350ms
Hide
Ctrl+U
Type "/tmp/lugo-reactive -root examples/reactive/scene"
Show
Enter
Sleep 700ms
Type "Lua render(state) + Go slot"
Tab
Sleep 200ms
Enter
Sleep 1.1s
Ctrl+Q
Sleep 350ms

Type "lugotui --dev-tools"
Sleep 350ms
Hide
Ctrl+U
Type "/tmp/lugo-cli --app internal/assets/demo.lua --dev-tools --dev-tools-key ctrl+o"
Show
Enter
Sleep 700ms
Down 7
Enter
Sleep 400ms
Tab 4
Sleep 200ms
Ctrl+O
Sleep 1.0s
Tab
Sleep 1.3s
Ctrl+Q
Sleep 350ms

Hide
Type "rm -f /tmp/lugo-harbor /tmp/lugo-chat /tmp/lugo-reactive /tmp/lugo-cli"
Enter
Sleep 300ms
