# Records docs/demo/demo.gif - run with `task demo`, never against a work workspace.
# Needs vhs (with ttyd and ffmpeg), bb logged in, BB_DEMO_REPO and BB_DEMO_PR.

Output docs/demo/demo.gif

Require bb

Set Shell bash
Set FontSize 16
Set Width 1200
Set Height 640
Set Padding 20
Set TypingSpeed 40ms
Set Theme "Catppuccin Mocha"

Env BB_PAGER cat

Hide
Type 'cd "$(mktemp -d)" && bb repo clone "$BB_DEMO_REPO" demo -- --quiet && cd demo && clear'
Enter
Sleep 4s
Show

Type "bb pr list"
Enter
Sleep 3s

Type 'bb pr view "$BB_DEMO_PR"'
Enter
Sleep 5s

Type 'bb pr checks "$BB_DEMO_PR"'
Enter
Sleep 4s

Type "bb run list -L 5"
Enter
Sleep 4s

Type "bb pr list --json number,title,author --jq '.[] | [.number, .title, .author.login] | @tsv'"
Enter
Sleep 4s
