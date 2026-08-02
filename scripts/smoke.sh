#!/usr/bin/env bash
# ============================================================
# 麟烬论坛 - API 冒烟测试脚本
# 用法（在仓库根目录执行）：
#   1. 启动后端（全新 sqlite 库便于本地验证）：
#      cd backend && rm -f forum.db && FORUM_DB_DRIVER=sqlite go run ./cmd/server
#   2. 另开终端执行： bash scripts/smoke.sh
# 环境变量：
#   BASE_URL      默认 http://localhost:8080
# 注意：脚本假设目标库是全新库（注册的冒烟用户名不存在冲突）。
# ============================================================
set -u

BASE_URL="${BASE_URL:-http://localhost:8080}"
PASS=0
FAIL=0

req() {
  # req METHOD PATH [DATA] [TOKEN]
  local method="$1" path="$2" data="${3:-}" token="${4:-}"
  local args=(-s -X "$method" -w $'\n%{http_code}' "$BASE_URL$path" -H 'Content-Type: application/json')
  [ -n "$data" ] && args+=(-d "$data")
  [ -n "$token" ] && args+=(-H "Authorization: Bearer $token")
  curl "${args[@]}"
}

check() {
  local name="$1" got="$2" want="$3"
  if [ "$got" = "$want" ]; then
    PASS=$((PASS + 1)); echo "  [PASS] $name"
  else
    FAIL=$((FAIL + 1)); echo "  [FAIL] $name: got=$got want=$want"
  fi
}

jqval() { python -c "import sys,json;d=json.load(sys.stdin);print(eval('d'+sys.argv[1]))" "$1"; }

echo "== 1. 健康检查 =="
out=$(req GET /api/health)
code=$(echo "$out" | tail -1)
check "health 200" "$code" "200"
status=$(echo "$out" | head -1 | jqval "['status']")
check "health status=ok" "$status" "ok"

echo "== 2. 注册与登录 =="
T1=$(curl -s -X POST "$BASE_URL/api/auth/register" -H 'Content-Type: application/json' -d '{"username":"smoke_a","email":"smoke_a@example.com","password":"aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_"}' | jqval "['data']['token']")
T2=$(curl -s -X POST "$BASE_URL/api/auth/register" -H 'Content-Type: application/json' -d '{"username":"smoke_b","email":"smoke_b@example.com","password":"aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_"}' | jqval "['data']['token']")
check "注册返回 token" "$([ -n "$T1" ] && [ "$T1" != "None" ] && echo yes)" "yes"
T2=$(curl -s -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' -d '{"username":"smoke_b","password":"aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_aB3_"}' | jqval "['data']['token']")
check "登录返回 token" "$([ -n "$T2" ] && [ "$T2" != "None" ] && echo yes)" "yes"
me=$(curl -s "$BASE_URL/api/auth/me" -H "Authorization: Bearer $T2" | jqval "['data']['username']")
check "/auth/me 返回用户" "$me" "smoke_b"
role_a=$(curl -s "$BASE_URL/api/auth/me" -H "Authorization: Bearer $T1" | jqval "['data']['role']")
check "首个注册用户引导为管理员" "$role_a" "admin"

echo "== 3. 帖子全链路 =="
tid=$(curl -s -X POST "$BASE_URL/api/threads" -H 'Content-Type: application/json' -H "Authorization: Bearer $T1" -d '{"board_id":1,"title":"Smoke Test Thread","content":"smoke content golang vue","tags":["go","vue"]}' | jqval "['data']['id']")
check "发帖返回 id" "$([ "$tid" != "None" ] && echo yes)" "yes"
list_total=$(curl -s "$BASE_URL/api/threads?page=1&page_size=10" | jqval "['data']['total']")
check "列表 total>=1" "$([ "${list_total:-0}" -ge 1 ] && echo yes)" "yes"
tag_total=$(curl -s "$BASE_URL/api/threads?tag=go" | jqval "['data']['total']")
check "标签筛选命中" "$([ "${tag_total:-0}" -ge 1 ] && echo yes)" "yes"
search_hit=$(curl -s "$BASE_URL/api/search?q=golang" | jqval "['data']['total']")
check "搜索命中" "$([ "${search_hit:-0}" -ge 1 ] && echo yes)" "yes"

echo "== 4. 楼层与点赞 =="
pid=$(curl -s -X POST "$BASE_URL/api/posts/threads/$tid" -H 'Content-Type: application/json' -H "Authorization: Bearer $T2" -d '{"content":"first floor"}' | jqval "['data']['id']")
check "发楼层" "$([ "$pid" != "None" ] && echo yes)" "yes"
liked=$(curl -s -X POST "$BASE_URL/api/likes/toggle" -H 'Content-Type: application/json' -H "Authorization: Bearer $T2" -d "{\"target_type\":\"thread\",\"target_id\":$tid}" | jqval "['data']['liked']")
check "点赞" "$liked" "True"

echo "== 5. 通知与私信 =="
ncount=$(curl -s "$BASE_URL/api/notifications/unread-count" -H "Authorization: Bearer $T1" | jqval "['data']['count']")
check "楼主收到未读通知（回复+点赞）" "$([ "${ncount:-0}" -ge 2 ] && echo yes)" "yes"
uid_b=$(curl -s "$BASE_URL/api/auth/me" -H "Authorization: Bearer $T2" | jqval "['data']['id']")
mcode=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/messages/to/$uid_b" -H 'Content-Type: application/json' -H "Authorization: Bearer $T1" -d '{"content":"smoke dm"}')
check "发送私信 201" "$mcode" "201"
munread=$(curl -s "$BASE_URL/api/messages/unread-count" -H "Authorization: Bearer $T2" | jqval "['data']['count']")
check "对方未读私信 >=1" "$([ "${munread:-0}" -ge 1 ] && echo yes)" "yes"

echo "== 6. 权限拦截 =="
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/admin/boards" -H 'Content-Type: application/json' -H "Authorization: Bearer $T2" -d '{"name":"x","slug":"x","description":"","sort_order":9}')
check "普通用户访问管理接口 403" "$code" "403"
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/api/admin/stats" -H "Authorization: Bearer $T1")
check "管理员访问统计 200" "$code" "200"

echo ""
echo "========== 结果：$PASS 通过，$FAIL 失败 =========="
[ "$FAIL" -eq 0 ]
