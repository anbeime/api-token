#!/usr/bin/env bash
# =============================================================================
# portal-setup.sh — Sub2API 对外充值门户配置（在 bootstrap-sub2api.sh 之后跑）
#
# 方案 A 门户落地第二阶段：把 Sub2API 从"内部网关"变成"对外自助注册 + 充值"门户。
# 本脚本只做「确定能成功」的自动化：生成演示充值码（balance 类型）。
# 其余（公开注册开关 / 订阅计划 / 在线支付支付宝·Stripe）因涉及较多字段与密钥，
# 建议在后台 UI 操作，步骤见同目录 RECHARGE_GUIDE.md。
#
# 用法（服务器上，与 .env / bootstrap 生成的 .admin_api_key 同目录）：
#   chmod +x portal-setup.sh && ./portal-setup.sh
# 依赖: curl, python3
# =============================================================================
set -euo pipefail
cd "$(dirname "$0")"

set -a; [ -f .env ] && . ./.env; set +a

API="http://127.0.0.1:${SERVER_PORT:-8081}"   # 8080 被 AML-Adapter 占用, sub2api 用 8081
jget() { python3 -c "import sys,json;d=json.load(sys.stdin);print(eval('d'+sys.argv[1]))" "$1" 2>/dev/null || echo ""; }

echo "[1/2] 读取 Admin API Key ..."
AKFILE=".admin_api_key"
if [ -f "$AKFILE" ]; then
  AKEY="$(cat "$AKFILE")"
else
  echo "  未找到 .admin_api_key（bootstrap-sub2api.sh 应已生成并保存）。请先跑 bootstrap-sub2api.sh"
  exit 1
fi
[ -n "$AKEY" ] || { echo "  Admin Key 为空，退出"; exit 1; }
echo "  Admin Key 已读取 (前缀: ${AKEY:0:10}...)"

echo "[2/2] 生成演示充值码 (type=balance, 面值 ¥${REDEEM_VALUE:-10} x ${REDEEM_COUNT:-10}) ..."
GEN=$(curl -s -m 20 -X POST "$API/api/v1/admin/redeem-codes/generate" \
  -H "x-api-key: $AKEY" -H 'Content-Type: application/json' \
  -d "{\"count\":${REDEEM_COUNT:-10},\"type\":\"balance\",\"value\":${REDEEM_VALUE:-10}}")
echo "$GEN" | head -c 1000; echo

echo
echo "===== 门户基础配置完成 ====="
echo "后台地址:   https://sub2api.miyucaicai.cn   (登录: $ADMIN_EMAIL / .env 的 ADMIN_PASSWORD)"
echo "用户注册:   打开后台地址 → 注册页（若默认未开放，后台「设置」开启允许注册，详见 RECHARGE_GUIDE.md）"
echo "用户充值:   上方生成的充值码 → 用户在「兑换 / 充值码」页输入 → 余额到账 → 用余额调 /v1"
echo "订阅计划 / 在线支付(支付宝·Stripe): 见 RECHARGE_GUIDE.md，建议在后台 UI 配置"
echo "客户端对接: gatewayUrl 改 https://sub2api.miyucaicai.cn/v1，用户用各自的 sk- key（见 RECHARGE_GUIDE.md）"
