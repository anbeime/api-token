#!/usr/bin/env bash
# =============================================================================
# bootstrap-sub2api.sh — 起容器后一条命令完成: 登录 → 生成 Admin Key → 接 FreeSwitch 上游 → 建用户+Key
# 用法(服务器上, 与 .env / docker-compose.yml 同目录):
#   chmod +x bootstrap-sub2api.sh && ./bootstrap-sub2api.sh
# 可选: SKIP_USER=1 只建上游不建用户
# 依赖: curl, python3 (仅用于解析 JSON, 语法已按 py3.6 兼容)
# =============================================================================
set -euo pipefail
cd "$(dirname "$0")"

set -a; [ -f .env ] && . ./.env; set +a

API="http://127.0.0.1:${SERVER_PORT:-8081}"   # 8080 被 AML-Adapter 占用, sub2api 用 8081
jget() { python3 -c "import sys,json;d=json.load(sys.stdin);print(eval('d'+sys.argv[1]))" "$1" 2>/dev/null || echo ""; }

echo "[1/6] 等待 /health ..."
for i in $(seq 1 60); do
  code=$(curl -s -o /dev/null -w '%{http_code}' -m 5 "$API/health" || true)
  [ "$code" = "200" ] && { echo "  health OK"; break; }
  sleep 3
done
[ "${code:-}" = "200" ] || { echo "  health 未就绪, 先看: docker compose logs --tail 100 sub2api"; exit 1; }

echo "[2/6] 管理员登录 $ADMIN_EMAIL ..."
LOGIN=$(curl -s -m 15 -X POST "$API/api/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}")
JWT=$(echo "$LOGIN" | jget "['data']['access_token']")
[ -n "$JWT" ] || { echo "  登录失败: $LOGIN"; exit 1; }
echo "  JWT 已获取"

echo "[3/6] 生成 Admin API Key (settings.admin_api_key, 前缀 admin-) ..."
AKEY=$(curl -s -m 15 -X POST "$API/api/v1/admin/settings/admin-api-key/regenerate" \
  -H "Authorization: Bearer $JWT" | jget "['data']['key']")
[ -n "$AKEY" ] || { echo "  生成失败, 改用后台: 设置 → Admin API Key → 重新生成"; exit 1; }
echo "  Admin Key: ${AKEY:0:10}... (完整值见下方 / 后台设置页)"

echo "[4/6] 接入 FreeSwitch 上游账号 (platform=openai, type=apikey) ..."
# base_url 不带 /v1: 系统自动拼 /v1/chat/completions;
# 渠道监控 joinURL 也拼 /v1/chat/completions, 带 /v1 会拼成 /v1/v1/ 导致误报
BODY=$(python3 - <<PY
import json,os
print(json.dumps({
 "name":"FreeSwitch-Upstream",
 "platform":"openai",
 "type":"apikey",
 "credentials":{"base_url":os.environ.get("FS_UPSTREAM_BASE","http://172.17.0.1:9000"),
                "api_key":os.environ.get("FS_UPSTREAM_KEY","")},
 "concurrency":50, "priority":1
}))
PY
)
ACCT=$(curl -s -m 20 -X POST "$API/api/v1/admin/accounts" \
  -H "x-api-key: $AKEY" -H 'Content-Type: application/json' -d "$BODY")
AID=$(echo "$ACCT" | jget "['data']['id']")
if [ -n "$AID" ]; then echo "  上游账号 id=$AID 已创建"; else echo "  返回: $ACCT"; fi

if [ "${SKIP_USER:-0}" != "1" ]; then
  echo "[5/6] 建演示用户 ..."
  UEMAIL="${DEMO_USER_EMAIL:-demo@miyucaicai.cn}"
  UPASS="${DEMO_USER_PASSWORD:-Demo@2026aa}"
  U=$(curl -s -m 20 -X POST "$API/api/v1/admin/users" \
    -H "x-api-key: $AKEY" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$UEMAIL\",\"password\":\"$UPASS\",\"username\":\"demo\",\"balance\":0,\"concurrency\":5}")
  echo "  $U" | head -c 300; echo

  echo "[6/6] 用该用户 JWT 创建 API Key (POST /api/v1/keys) ..."
  UJWT=$(curl -s -m 15 -X POST "$API/api/v1/auth/login" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$UEMAIL\",\"password\":\"$UPASS\"}" | jget "['data']['access_token']")
  if [ -n "$UJWT" ]; then
    K=$(curl -s -m 20 -X POST "$API/api/v1/keys" -H "Authorization: Bearer $UJWT" \
      -H 'Content-Type: application/json' -d '{"name":"demo-key"}')
    echo "  $K" | head -c 400; echo
  else
    echo "  用户登录失败, 跳过建 key"
  fi
fi

echo
echo "===== 结果 ====="
echo "Admin API Key: $AKEY"
echo "后台地址:     https://sub2api.miyucaicai.cn  (登录: $ADMIN_EMAIL / .env 里 ADMIN_PASSWORD)"
echo "网关地址:     https://sub2api.miyucaicai.cn/v1  (用户 sk- key 走这里)"

# 保存 Admin Key 供 portal-setup.sh 读取
echo "$AKEY" > .admin_api_key
echo "Admin Key 已保存到 .admin_api_key (portal-setup.sh 复用)"

echo
echo ">>> 下一步(对外充值门户, 方案 A): 跑 ./portal-setup.sh 生成演示充值码"
echo ">>> 订阅计划 / 在线支付(支付宝·Stripe) / 公开注册开关: 见 RECHARGE_GUIDE.md 后台 UI 操作"
