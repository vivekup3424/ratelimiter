Output demo/demo.gif

Set Shell "bash"
Set FontSize 18
Set Width 1200
Set Height 640
Set Padding 24
Set TypingSpeed 40ms
Set Theme "Catppuccin Mocha"

Hide
Type "export PS1='$ ' && go build -o /tmp/ratelimiter-demo . && clear"
Enter
Sleep 3s
Type "/tmp/ratelimiter-demo > /dev/null 2>&1 & sleep 1; clear"
Enter
Sleep 2s
Show

Type "# A bucket holds 5 tokens and refills 1 per second. Send 7 quick requests:"
Enter
Sleep 500ms
Type `for i in $(seq 1 7); do curl -s -o /dev/null -w "%{http_code}  remaining=%header{x-ratelimit-remaining}  retry-after=%header{retry-after}\n" localhost:8080; done`
Enter
Sleep 3s

Type "# A few seconds later, tokens have dripped back in:"
Enter
Sleep 1s
Type "curl -i localhost:8080"
Enter
Sleep 4s

Hide
Type "kill %1"
Enter
Sleep 500ms
