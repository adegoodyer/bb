# Records docs/demo/demo.gif with made-up data - run with `task demo`.
# Runs inside the vhs Docker image, where docs/demo/fakeapi answers as
# api.bitbucket.org; bb itself is unmodified.

Output docs/demo/demo.gif

Set Shell bash
Set FontSize 16
Set Width 1200
Set Height 640
Set Padding 20
Set TypingSpeed 45ms
Set Theme "Catppuccin Mocha"

Env SSL_CERT_FILE "/tmp/fakeapi-ca.pem"
Env BB_TOKEN "demo"
Env BB_EMAIL "demo@example.com"
Env BB_REPO "example/app"
Env BB_CONFIG_DIR "/tmp/bb"
Env BB_PAGER "cat"
Env PATH "/demo-bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

Hide
Type "fakeapi -ca /tmp/fakeapi-ca.pem 2>/dev/null & sleep 1; clear"
Enter
Sleep 2s
Show

Type "bb pr status"
Sleep 300ms
Enter
Sleep 4s

Ctrl+L
Sleep 500ms
Type "bb pr view 12"
Sleep 300ms
Enter
Sleep 5s

Ctrl+L
Sleep 500ms
Type "bb pr checks 12"
Sleep 300ms
Enter
Sleep 4s

Ctrl+L
Sleep 500ms
Type "bb run list -L 5"
Sleep 300ms
Enter
Sleep 4s

Ctrl+L
Sleep 500ms
Type "bb pr list --json number,title,author --jq '.[] | [.number, .author.login, .title] | @tsv'"
Sleep 300ms
Enter
Sleep 5s
