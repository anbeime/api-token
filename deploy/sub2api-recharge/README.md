# TOPGO 充值后台 · Sub2API 部署套件

> 专题 #85（TOPGO Platform 账号管理网关）。本目录是**第三方 sub2api 镜像的部署套件**，与仓库根部的自研 TOPGO Gateway（Go 源码）是两套东西：
> - 根部 `backend/` = 自研网关源码，可自行编译
> - 本目录 = 直接用官方 `sub2api` 镜像起「对外自助注册 + 充值码 + 余额计费」门户，上游接本机 `127.0.0.1:9000` 的 FreeLLMAPI

**关系**：自研网关负责智能路由/GEO；Sub2API 负责对外售卖额度（用户注册、充值码、订阅、按余额扣费）。当前阶段先用 Sub2API 打通变现闭环。

---

## 2026-11-29 修复点（红标，勿回退）

| # | 问题 | 修法 |
|---|---|---|
| 1 | Docker Hub 国内超时，`weishaw/sub2api` 拉不下来 | `docker-compose.yml` 的 image 改 `docker.1ms.run/weishaw/sub2api:latest`（manifest 实测含 linux/amd64）；备选 `hub.rat.dev/weishaw/sub2api:latest`、`docker.m.daocloud.io/weishaw/sub2api:latest` |
| 2 | 宿主机 8080 被 Antinet-AML-Adapter(uvicorn) 占用 | `.env.v2` 的 `SERVER_PORT=8081`，nginx `proxy_pass` 指 8081；容器内仍 8080（healthcheck 不变） |
| 3 | nginx 证书路径错 | `/etc/nginx/ssl/miyucaicai.cn/fullchain.pem`（通配符证书覆盖 sub2api 子域） |
| 4 | 容器内 `127.0.0.1:9000` 指容器自身 | `deploy.sh` 自动探测 docker0 网关（默认 172.17.0.1），上游写 `http://<gw>:9000` |
| 5 | 上游 key 不入库 | `deploy.sh` 的 `FS_KEY` 从环境变量读（部署前 `export FS_KEY=...`），真实 key 不进仓库 |

---

## 部署（服务器执行）

### 前置
- 阿里云 DNS：`sub2api` 和 `model` 两条 A 记录 → `39.108.254.228`（已发布，本地 `nslookup sub2api.miyucaicai.cn 223.5.5.5` 应返回该 IP）
- 安全组放行 443
- 本机 `127.0.0.1:9000` 的 FreeLLMAPI 网关在跑（上游），且其厂商 key **带配额**（否则转发 429，见卡 #8276）

### 第 0 步：解包 + 自动部署

```bash
cd ~ && git clone https://github.com/anbeime/api-token.git
cd ~/api-token/deploy/sub2api-recharge
export FS_KEY='你的-freellm-上游-key'     # 从本机 backend/skills/inkos_skill.py 取，勿提交
bash deploy.sh
```

`deploy.sh` 依次：preflight 检查 5 文件 → 生成 `.env`（随机密钥 + docker0 网关 + FS key）→ `docker compose up -d` → 等 `127.0.0.1:8081/health`=200 → bootstrap（建 Admin Key + 接 9000 上游 + 建演示用户）。
跑完打印 Admin API Key / 后台地址 / 网关地址。

> 若报 `bind: address already in use`：8081 也被占，改 `.env` 的 `SERVER_PORT`（如 8082）+ nginx 上游，重跑。
> 若报拉镜像超时：换 `docker-compose.yml` 的镜像前缀为备选加速源（见上表 #1）。

### 第 1 步：nginx 反代

```bash
cd ~/api-token/deploy/sub2api-recharge
sudo cp nginx-sub2api.conf /etc/nginx/conf.d/sub2api.conf
sudo nginx -t && sudo systemctl reload nginx
curl -s -o /dev/null -w 'health HTTP=%{http_code}\n' https://127.0.0.1/health -H "Host: sub2api.miyucaicai.cn" -k
```

### 第 2 步：充值码 + 后台配置

```bash
cd ~/api-token/deploy/sub2api-recharge && bash portal-setup.sh
```

浏览器打开 `https://sub2api.miyucaicai.cn`，管理员账号看 `.env` 的 `ADMIN_EMAIL` / `ADMIN_PASSWORD`。后台开「允许注册」→ 建订阅计划 →（可选）配支付宝/Stripe。详细 UI 步骤见 `RECHARGE_GUIDE.md`。

---

## 验收

- [ ] `nslookup sub2api.miyucaicai.cn 223.5.5.5` → 39.108.254.228
- [ ] `curl http://127.0.0.1:8081/health`（服务器本机）→ 200
- [ ] `https://sub2api.miyucaicai.cn/health` → 200（不再 502）
- [ ] 新邮箱自助注册成功
- [ ] 充值码兑换 → 余额增加
- [ ] `sk-` key 打 `/v1/chat/completions` → 200 真实内容

## 本地查验

`tools/local_verify_sub2api.py`（在知易项目根目录，用 venv_x64 跑）：四解析器真查 DNS + socket 直连端口（绕 HTTP_PROXY）+ 绕过 DNS 带 Host/SNI 测反代 + 本地 9000 探活，末尾动态判读。

## 安全

- `.env` 和 `.admin_api_key` **绝不提交**（本次未入库）
- `FS_KEY` 只在服务器运行时通过环境变量注入
- 换网关前备份 `data/freeapi.db`；Sub2API 连独立 Postgres，不动 freellm 数据
