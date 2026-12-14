Output docs/assets/demo.gif

Set FontSize 14
Set Width 1200
Set Height 720
Set Padding 20
Set TypingSpeed 35ms
Set Theme "Catppuccin Mocha"

Type "export APP_ENV=development HTTP_ADDR=:8080 PLATFORM_AUTH_TOKEN=demo-token"
Enter
Sleep 500ms
Type "go run ./cmd/platform-api >/tmp/platform-api.log 2>&1 &"
Enter
Sleep 4s
Type "cat /tmp/platform-api.log"
Enter
Sleep 700ms
Type "curl -sS -i http://127.0.0.1:8080/healthz"
Enter
Sleep 1s
Type "curl -sS -i -X POST http://127.0.0.1:8080/v1/policies/evaluate -H 'Authorization: Bearer demo-token' -H 'Content-Type: application/json' -d '{\"actor\":\"platform-api\",\"action\":\"read\",\"resource\":\"demo-resource\"}'"
Enter
Sleep 1s
Type "go test -race ./..."
Enter
Sleep 4s
