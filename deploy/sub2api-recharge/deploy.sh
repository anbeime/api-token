#!/usr/bin/env bash
# =============================================================================
# deploy.sh — sub2api 一键部署（专题 #85 / TOPGO Platform 账号网关）
#
# 用法（在能 SSH 的机器上）:
#   1) 把整个 sub2api-kit-v2 目录传上去:
#        scp -r sub2api-kit-v2/* user@39.108.254.228:~/TOPGO/sub2api-deploy/
#   2) 进去跑:
#        ssh user@39.108.254.228 'cd ~/TOPGO/sub2api-deploy && bash deploy.sh'
#
# 本脚本取代之前手敲的 cp/openssl/sed 步骤，规避两类失败:
#   - 文件没传上来就 cp .env.v2 .env → No such file（preflight 直接报错并给出 scp 命令）
#   - 密码里的 ! 触发 bash 历史扩展把密码改乱（首行 set +H 关闭历史扩展）
#
# 说明: 脚本只生成一次 .env（已存在则跳过），重跑不会覆盖数据库密码。
# =============================================================================
set +H                      # 关闭历史扩展, 防止密码里的 ! 被 bash 吞掉变成别的字符
set -euo pipefail
cd "$(dirname "$0")"

# ---- 上游 FreeSwitch 真实 key（同机 127.0.0.1:9000，源自 backend/skills/inkos_skill.py:63）----
# 上游 key 不入库: 优先读 .env 的 FS_UPSTREAM_KEY, 其次环境变量 FS_KEY
# 部署前: export FS_KEY='你的 freellm 上游 key'  (或在 .env 里写 FS_UPSTREAM_KEY=xxx)
FS_KEY="${FS_UPSTREAM_KEY:-${FS_KEY:-}}"

echo "==> [preflight] 检查必备文件 ..."
for f in .env.v2 docker-compose.yml bootstrap-sub2api.sh portal-setup.sh nginx-sub2api.conf; do
  if [ ! -f "$f" ]; then
    echo "  缺少 $f —— 你大概率没把 sub2api-kit-v2 整个目录 scp 上来。"
    echo "  正确做法: scp -r sub2api-kit-v2/* user@39.108.254.228:~/TOPGO/sub2api-deploy/"
    echo "  然后再:   ssh user@39.108.254.228 'cd ~/TOPGO/sub2api-deploy && bash deploy.sh'"
    exit 1
  fi
done
echo "  OK, 5 个文件齐全"

# ---- 生成 .env（仅当不存在，避免重跑覆盖密码/密钥）----
if [ -f .env ]; then
  echo "==> .env 已存在, 跳过生成（保留原密码与密钥）"
else
  echo "==> 生成 .env（随机密钥 + 注入上游 key）..."
  PG=$(openssl rand -hex 16)
  JWT=$(openssl rand -hex 32)
  TOTP=$(openssl rand -hex 32)
  APW="Aa1@$(openssl rand -hex 6)"   # 用 @ 不用 !：! 已被 set +H 关掉，但 @ 更稳
  # 自动探测 docker0 网关 IP（sub2api 容器内访问宿主机 9000 必须走它，不能用 127.0.0.1）
  GW=$(ip -4 addr show docker0 2>/dev/null | awk '/inet /{print $2}' | cut -d/ -f1 | head -1)
  GW=${GW:-172.17.0.1}
  echo "  docker0 网关 = $GW（容器内访问宿主机 9000 用此 IP）"
  python3 - "$PG" "$JWT" "$TOTP" "$APW" "$FS_KEY" "$GW" <<'PY'
import sys
pg, jwt, totp, apw, fs, gw = sys.argv[1:7]
with open('.env.v2', 'r', encoding='utf-8') as f:
    s = f.read()
s = (s.replace('__GEN_PG__', pg)
       .replace('__GEN_JWT__', jwt)
       .replace('__GEN_TOTP__', totp)
       .replace('__GEN_ADMINPW__', apw)
       .replace('__FS_KEY__', fs)
       .replace('http://172.17.0.1:9000', 'http://' + gw + ':9000'))
with open('.env', 'w', encoding='utf-8') as f:
    f.write(s)
print("  .env 已生成（FS_UPSTREAM_BASE=http://%s:9000）" % gw)
PY
  chmod 600 .env
fi

# 确保脚本可执行
chmod +x bootstrap-sub2api.sh portal-setup.sh

echo "==> docker compose up -d ..."
docker compose up -d

# 宿主机端口读 .env 的 SERVER_PORT（8080 已被 AML-Adapter 占用，sub2api 用 8081）
set -a; [ -f .env ] && . ./.env; set +a
HOST_PORT="${SERVER_PORT:-8081}"
echo "==> 等待服务健康 (http://127.0.0.1:$HOST_PORT/health) ..."
API="http://127.0.0.1:$HOST_PORT"
code=""
for i in $(seq 1 40); do
  code=$(curl -s -o /dev/null -w '%{http_code}' -m 5 "$API/health" || true)
  [ "$code" = "200" ] && { echo "  health OK"; break; }
  sleep 3
done
if [ "${code:-}" != "200" ]; then
  echo "  服务未就绪，先看日志: docker compose logs --tail 100 sub2api"
  exit 1
fi

echo "==> 跑 bootstrap（生成 Admin Key + 接入 FreeSwitch 上游账号）..."
./bootstrap-sub2api.sh

echo
echo "==================== 部署完成 ===================="
echo "后台地址:     https://sub2api.miyucaicai.cn   (登录见 .env 的 ADMIN_EMAIL / ADMIN_PASSWORD)"
echo "网关地址:     https://sub2api.miyucaicai.cn/v1  (用户 sk- key 走这里)"
echo
echo "下一步（对外充值门户，方案 A）:"
echo "  bash portal-setup.sh            # 生成 10 张演示充值码（可用 REDEEM_COUNT / REDEEM_VALUE 覆盖）"
echo "  后台开公开注册 / 配支付宝·Stripe: 见同目录 RECHARGE_GUIDE.md"
echo "  客户端切网关: gatewayUrl=https://sub2api.miyucaicai.cn/v1 + 你的 sk- key（零发版，见 RECHARGE_GUIDE.md 第 3 节）"
echo "  nginx + DNS: 见 RUNBOOK v2 第 6 节（sub2api.miyucaicai.cn A -> 39.108.254.228）"
