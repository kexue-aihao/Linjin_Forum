#!/usr/bin/env bash
# XSS 清洗 + Markdown 渲染端到端验证（自建全新 sqlite 库并自动激活授权）
set -eu
cd "$(dirname "$0")/../backend"
rm -f forum.db
FORUM_DB_DRIVER=sqlite go run ./cmd/server > "${TMPDIR:-/tmp}/forum_md.log" 2>&1 &
SRV=$!
sleep 5

T=$(curl -s -X POST http://localhost:8080/api/auth/register -H 'Content-Type: application/json' \
  -d '{"username":"ma","email":"ma@example.com","password":"aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_"}' \
  | python -c "import sys,json;print(json.load(sys.stdin)['data']['token'])")

curl -s -X POST http://localhost:8080/api/threads -H "Content-Type: application/json" \
  -H "Authorization: Bearer $T" \
  -d '{"board_id":1,"title":"MD Test","content":"# Hello\n\n<script>alert(1)</script>\n\n**bold** [link](https://example.com)","tags":[]}' > /dev/null

python - <<'EOF'
import sqlite3, sys
sys.stdout.reconfigure(encoding='utf-8')
c = sqlite3.connect('forum.db')
html = c.execute('SELECT content_html FROM threads WHERE id=1').fetchone()[0]
print('content_html:', html)
assert '<script' not in html, 'XSS not sanitized!'
assert '<h1' in html and '<strong>' in html, 'Markdown render missing'
assert 'onerror' not in html
print('XSS sanitize + Markdown render: PASS')
EOF

kill "$SRV" 2>/dev/null || true
