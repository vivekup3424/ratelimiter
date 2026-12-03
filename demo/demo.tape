Output demo/demo.gif

Set Shell "bash"
Set FontSize 18
Set Width 1200
Set Height 680
Set Padding 24
Set TypingSpeed 40ms
Set Theme "Catppuccin Mocha"

Hide
Type "export PS1='$ ' && docker compose up -d --build --wait > /dev/null 2>&1 && docker compose exec -T redis redis-cli FLUSHALL > /dev/null && clear"
Enter
Wait@300s /\$\s*$/
Show

Type "# 3 copies of the server behind nginx, all sharing one bucket in Redis:"
Enter
Type `docker compose ps --format "table {{.Name}}\t{{.State}}"`
Enter
Sleep 2s

Type "# The bucket holds 5 tokens. Send 9 quick requests through nginx:"
Enter
Sleep 500ms
Type `for i in $(seq 1 9); do curl -s -o /dev/null -w "%{http_code}  copy=%header{x-served-by}  remaining=%header{x-ratelimit-remaining}\n" localhost:8080; done`
Enter
Sleep 4s

Type "# Every copy drew from the same 5 tokens, so only 5 got through."
Enter
Sleep 3s

Hide
Type "docker compose down > /dev/null 2>&1"
Enter
Wait@120s /\$\s*$/
