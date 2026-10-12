# TOPGO Platform 白标 + 自运营落地清单

> 目标：把 `39.108.254.228:9000` 上跑的**老版本/上游版**（带「升级高级版 → freellmapi.co/#pricing」跳转）
> 换成这个 **TOPGO fork**，实现：① 去掉跳转到别人网站；② 用户自助注册；
> ③ 用户在我平台**自动 + 手动**充值；④ 套餐 + 超额按量计费。
>
> 关键结论：**本 fork 源码里已无任何 `freellmapi.co` / `touwaeriol` / `sub2apipay` 引用**。
> 那个跳转是老版本残留，部署本 fork 即自动消失。自助注册、支付、订阅能力**均已内置**，只需配置。

---

## 0. 前置条件
- 服务器需安装 **Docker + Docker Compose**（或按 `deploy/install.sh` 走二进制部署）。
- 准备 **PostgreSQL 15+** 与 **Redis 7+**（Docker Compose 已自带服务；独立部署需自备）。
- 一个**域名 + HTTPS 证书**（支付回调 Stripe 强制 HTTPS，其他强烈建议）。

---

## 1. 部署流程（红线：先本地测试 → 提交 → 推送 → 再部署）

> 🔴 **部署红线（必读）**：本地 `sub2api-main` 的白标改动**已全部提交到新分支 `topgo-whitelabel`**（白标 49 文件 + 本清单 + 脚本 + freellm 打通 Runbook 7.4）；远程 github 仍是上游原版 `bede951`；
> 远程仓库 `anbeime/api-token` 上仍是上游原版 `bede951`。
> 若跳过下面 B 步直接 `git clone` 远程再部署 = 服务器拉回**原版**，白标全白做。
> **而且：推送前必须先过本地测试（第 8 节），否则一堆 BUG 随代码上线。**
>
> 🔴 **双主机仓库铁律（防误删 freellm）**：`anbeime/api-token` 在 **两个主机上是两个不同构建**——
> - **github.com/anbeime/api-token** 的 `master` = **sub2api（Go，白标目标，本仓库）**；
> - **gitee.com/anbeime/api-token** 的 `master` = **freellm（Node，`:9000` 现跑的那套）**。
> 两者是同名不同构建，**没合并在一个树里**。因此：**白标只 push 到 `github`，绝不 push 到 `gitee`**——
> 否则把 Go 代码推上 gitee 会**直接覆盖掉 gitee 上现存的 freellm**。服务器也从 **github** clone（只得到 sub2api，不会把 freellm 一起拉下来）。

### A. 本地测试（详见第 8 节，必须全绿）
```bash
cd C:/D/sub2api-main
# 前端：安装依赖 + 类型检查 + 构建 + 单测（需 node + 出网装依赖）
cd frontend && npm install && npm run build && npm run test
# 后端：若有 go 工具链
cd .. && go build ./... && go vet ./... && go test ./backend/internal/...
# 后端：若无 go，用 Docker 编译（Dockerfile 内 golang:1.26）
docker build -t topgo-sub2api:local .   # 编译失败即暴露后端 BUG
```

### B. 提交并推送到新分支 `topgo-whitelabel`（只推 github，护住 gitee 上的 freellm）
> 白标 49 文件 + 部署清单 + 打通 Runbook **已全部合入单分支 `topgo-whitelabel`**（不碰 `master`，便于评审/回滚）。
```bash
cd C:/D/sub2api-main
git status                       # 确认在 topgo-whitelabel 分支、工作区干净
git push github topgo-whitelabel # ✅ 推新分支到 github（gitee 上装的是 freellm Node 代码，严禁推！会覆盖）
```
> 🚫 **严禁** `git push origin <任何>`（本仓库 `origin` = gitee，推上去会覆盖 freellm）。
> 🚫 也**不要** `git push github master`（master 仍是上游原版 bede951，白标在分支上）。
> 若 push github 报网络错，重试 5–8 次；gitee 偶不稳也**不要**改推 gitee。
> 服务器部署时需指定分支：`git clone -b topgo-whitelabel https://github.com/anbeime/api-token.git`
> 或已 clone：`git checkout topgo-whitelabel && git pull github topgo-whitelabel`。

### C. 服务器拉取并部署（在 39.108.254.228 上，用 SecureCRT，从 github 拉）
```bash
# 已 clone 过（github）：
cd /root/api-token && git pull github master
# 或首次：
git clone https://github.com/anbeime/api-token.git && cd api-token
docker compose up -d            # 启动 Gateway(:8080) + Orchestrator(:8787)
```
- 部署后访问 `http://<服务器IP>:8080`，首次启动 `AUTO_SETUP=true` 会自动初始化管理员账号（见控制台输出/日志）。
- 若 9000 端口被老进程占用，先停掉老容器/进程再映射新端口，或把新 Gateway 直接映射到 9000。

> ⚠️ **更正**：本节早期写的「部署本 fork 即自动去除跳转」**不成立**。经源码核验 `:9000` 实际跑的是
> **freellm（freeapi，Node/TypeScript + SQLite `data/freeapi.db`）**，`freellmapi.co` 跳转在 freellm 前端，**不在本 Sub2API fork**。
> 正确解法见第 7.4 节与绿卡 #8131（Sub2API 前置门户 + freellm 上游代理打通）。本 fork 只解决「白标门面」，
> 跳转要修得把 freellm 收编为上游。

---

## 2. 开启用户自助注册
后台 **设置 → 通用/注册** 中找到开关（源码键名 `registration_enabled`）：
- 设为 **开启**（默认在测试中为 `true`）。
- 可选：用 `registration_email_suffix_whitelist` 限制只允许特定邮箱后缀；
  或用 `invitation_code`（邀请码）做灰度白名单注册。
- 可选：开启**分销返利**（`affiliate_rebate_*`），让用户带新用户拿返点——纯运营增强，不影响核心。

验证：退出管理员，前台应能看到注册入口，用新邮箱可自助注册并拿到自己的 API Key。

---

## 3. 充值：自动 + 手动兜底
详见 `docs/PAYMENT_CN.md`。

### 3.1 自动充值（推荐先做）
后台 **设置 → 支付设置**：
1. 开启 **启用支付**。
2. 配置参数：商品名前缀/后缀、最低/最高金额、每日限额、订单超时、最大待支付订单数。
3. **服务商管理** 添加至少一个实例（三选一或并存）：
   - **支付宝官方** / **微信官方**：资金直达你的商户账户，费率最低（需商户号+证书）。
   - **EasyPay 易支付**：第三方聚合，接入门槛最低（用**你自己的**商户账号，别用别人邀请链接，已在本仓库文档中清理）。
   - **Stripe**：国际收款（注意 6%+ 手续费）。
4. 前台「充值」页用户选金额+支付方式 → 创建订单 → 支付 → **Webhook 自动验签 → 余额到账**，无需人工。

### 3.2 手动兜底
- **管理员后台直接调余额**：类型 `admin_balance`（源码常量 `AdjustmentTypeAdminBalance`），用户转账给你后手动加余额。
- **充值码（RechargeCode）**：生成一次性/批量充值码，用户在前台输入即到账，适合卡密/渠道分发。
- 两者都在自动支付异常、对公、或早期无支付资质时作为兜底。

---

## 4. 套餐 + 超额按量（`003_subscription.sql` 已建表）
计费核心在 `backend/internal/service/account_stats_pricing.go` 与订阅表：
- `groups.subscription_type`：计费模式（`standard` = 按余额扣费 等）。
- `groups.daily/weekly/monthly_limit_usd`：订阅的**周期额度上限**（滑动窗口）。
- `user_subscriptions`：用户订阅，含 `starts_at/expires_at` 与滑动窗口已用额度。
- `usage_logs` 带 `subscription_id` + `rate_multiplier`（倍率）。
- 请求路径已做订阅校验：`USAGE_LIMIT_EXCEEDED` / `SUBSCRIPTION_NOT_FOUND` / `SUBSCRIPTION_INVALID` 会被拦截。

**配置要点**：
1. 给需要套餐的用户/分组分配订阅（设周期限额 + 有效期 `default_validity_days`）。
2. **套餐内**走订阅额度；**超额**部分按余额（`quota`）继续扣，实现「套餐 + 超额按量」。
3. `rate_multiplier` 可对特定模型/分组设倍率（加价）。

> ⚠️ **待确认 / 可能需开发的一点**：内置支付目前主要卖「余额充值」，
> 「用户在前台自助购买套餐包」是否已有完整购买流，还是套餐仅由管理员分配。
> 若需要用户自助购包，可用「充值码发放套餐」临时顶替，或基于 `user_subscriptions` 表
> 在支付成功回调里增加「购包」分支（中等工作量，可单独排期）。

---

## 5. 白标收尾
- **已处理**：`docs/PAYMENT_CN.md` 中指向第三方、带原作者邀请码的外链已清除（改为中性指引）。
- **建议自查**：
  - 前端 logo / 站点标题 / 浏览器图标（`frontend/index.html` 的 `/logo.png`）换成你自己的品牌。
  - 全局搜索仓库确认无残留 `freellm` / `sub2api` / 原作者 GitHub 的硬编码展示文案（本 fork 已无，重新拉取上游时注意）。
  - `backend/internal/config/config.go` 的 `DefaultCSPPolicy` 含 Cloudflare/Stripe/Google Fonts 白名单，属功能必需（验证码、支付、字体），**不要删**。

---

## 6. 一句话总结
部署本 fork → 开 `registration_enabled` → 配支付（官方/易支付/Stripe + Webhook）→ 用 `admin_balance`/充值码做手动兜底 → 用 `groups` 限额 + 余额实现套餐超额。跳转问题随老版本退役自然消失。

---

## 7. 部署 Runbook（管理邮箱 `wasonbeer@2925.com` + 密码处理）

### 7.1 管理邮箱与密码的铁律
- **管理邮箱（超级管理员登录账号）已定为 `wasonbeer@2925.com`** → 部署命令里固定 `ADMIN_EMAIL=wasonbeer@2925.com`。
- **不要在任何聊天/文档里把密码发给 AI 或他人。** 两类密码都在服务器本地配置，不经手外人：
  - `ADMIN_PASSWORD`：管理员后台登录密码。`AUTO_SETUP=true` 且库内无 admin 时才用此值建账号；设成你自己的强密码。
  - `smtp_password`：发信密码（见 7.3），存服务器数据库，不经手他人。
- `ADMIN_EMAIL` 只是登录账号，**不代表发信地址**——发信由独立的 SMTP 配置决定。

### 7.2 部署命令（复用既有 PG/Redis，绝不新建库、绝不 `down -v`）
```bash
docker run -d --name topgo-gateway -p 8080:8080 --restart unless-stopped \
  -e SERVER_MODE=release -e AUTO_SETUP=true \
  -e ADMIN_EMAIL=wasonbeer@2925.com -e ADMIN_PASSWORD=<你自己的强密码> \
  -e DATABASE_HOST=<既有PG主机> -e DATABASE_PORT=5432 \
  -e DATABASE_USER=<用户> -e DATABASE_PASSWORD=<PG密码> \
  -e DATABASE_DBNAME=<库名> -e DATABASE_SSLMODE=disable \
  -e REDIS_HOST=<既有Redis> -e REDIS_PORT=6379 -e REDIS_PASSWORD=<如有> \
  -e JWT_SECRET=<沿用旧值,避免全员重新登录> \
  topgo-sub2api:local
```
> 本 fork 前端/后端品牌已白标为 **TOPGO Gateway**（黄卡 #8132：用户可见 `Sub2API` 字面量已清零）。
> 镜像构建：`docker build -t topgo-sub2api:local .`（Dockerfile 内含 node:24 + golang:1.26）。

### 7.3 发信（SMTP）—— 与登录密码无关
若要让用户注册 / 邮箱验证 / 密码重置**真的收到邮件**，需在后台「设置 → SMTP」配置（或部署时环境变量），与 `ADMIN_PASSWORD` 完全独立：
- `smtp_from`：发件地址，可设为 `wasonbeer@2925.com`，**前提是 2925.com 能发信**（自有 SMTP 中继 / 腾讯企业邮 / 阿里云邮 / Postmark 等事务邮件服务）。
- `smtp_host / smtp_port / smtp_username / smtp_password / smtp_use_tls`：按你的邮件服务商填写；后台有「测试 SMTP 连接」按钮可验证。
- **不配 SMTP 也能跑平台**：可在后台关掉「必须邮箱验证」(email_verify_enabled)，或管理员手动激活用户；只是注册用户收不到验证/重置邮件。

### 7.4 关于 `:9000` 跳转的重要更正 + freellm 打通 Runbook

⚠️ 第 1 节早期写的「部署本 fork 即自动去除跳转」**已作废**。经源码核验（freellm 仓库 `server/src/db/index.ts`、`migrations.ts`、`.env`）：
- `:9000` 实际跑的是 **freellm（freeapi，Node/TypeScript + SQLite `server/data/freeapi.db`）**，与本项目（Go + Vue + PostgreSQL）是**两个不同应用、两个数据库**。
- `freellmapi.co/#pricing` 跳转在 **freellm 前端**（`PremiumPage.tsx`），**不在本 Sub2API fork**，单纯部署本 fork 修不掉它。
- 正确解法 = **打通方案（绿卡 #8131）**：Sub2API 当面向用户的白标门户，freellm 退为内网上游代理，用户永不见 freellm 旧 UI，自然也见不到跳转，且自带注册/支付/订阅。

#### 7.4.1 现状（服务器真实 `.env` 已核实）
freellm 部署配置：`PORT=9000`、`HOST_BIND=0.0.0.0`（**当前公网全绑定暴露**）、`NODE_ENV=production`、`FREESWITCH_ENTERPRISE` 未设置（走内置免费供应商）。
→ 打通 = 把 freellm 从「公网直暴露」改为「只听 127.0.0.1 的内网上游」，公网只留 Sub2API。

#### 7.4.2 收编 freellm（退内网）
```bash
# 在服务器 freellm 目录下改 .env（注意：是服务器上的 freellm，不是本仓库）
sed -i 's/^HOST_BIND=0.0.0.0/HOST_BIND=127.0.0.1/' .env   # 或直接删掉该行（freellm 默认就是 127.0.0.1）
# 重启 freellm 容器 / 进程，PORT 仍保持 9000（仅本机可访问）
docker restart freellmapi        # 或 pm2 / node 重启
# 确认公网已不可达：
curl -s --noproxy '*' -m 5 http://<公网IP>:9000/ && echo "仍暴露!" || echo "✅ 公网已不可达（预期）"
```
> freellm 代码在 **gitee（Node）**，受双主机铁律保护，**绝不 push 它的改动到 github**；此处只改服务器上的 `.env`，不动仓库、不提交。

#### 7.4.3 取 freellm 主密钥 `unified_api_key`
```bash
cd /path/to/freellmapi
node getkey.mjs          # 官方取密钥脚本（读 server/data/freeapi.db）→ 输出 UNIFIED_KEY=freellmapi-xxxx
# 备用：直接读库
# node -e "const D=require('better-sqlite3');const db=new D('./server/data/freeapi.db',{readonly:true});console.log(db.prepare(\"SELECT value FROM settings WHERE key='unified_api_key'\").get().value)"
```
> 该 key 即 Sub2API 调 freellm `/v1` 时的 `Authorization: Bearer <key>`（格式 `freellmapi-<48hex>`，首次迁移自动生成）。

#### 7.4.4 Sub2API 加上游渠道（白标门户接 freellm）
后台 **渠道/Channels → 新增 APIKey 渠道**：
- `base_url` = `http://127.0.0.1:9000/v1`（Sub2API 原生支持 `custom_base_url_enabled`，可接任意 OpenAI 兼容上游）
- `api_key` = 7.4.3 取到的 `unified_api_key`
- 把 freellm 暴露的模型挂到该渠道
用户持 Sub2API key 打 `POST /v1/chat/completions` → Sub2API 透明代理到 freellm → 返回 200，全程不见 freellm 旧 UI、不见跳转。

#### 7.4.5 公网只暴露 Sub2API
- nginx / Docker：只发布 Sub2API（默认 `:8080`，或反代到 443）；freellm 的 `:9000` 保持 `127.0.0.1` 不发布。
- 若想沿用用户熟悉的 `:9000` 公网端口：让 Sub2API 发布到 `0.0.0.0:9000`、freellm 改绑 `127.0.0.1:9001`（内部），渠道 base_url 改成 `http://127.0.0.1:9001/v1`。
  ⚠️ **同端口冲突**：`0.0.0.0:9000` 与 `127.0.0.1:9000` 不能共存（前者含后者），必须错开端口。

#### 7.4.6 验证（= 第 8 节 L4）
- 用 Sub2API key 调 `http://127.0.0.1:8080/v1/chat/completions` → 经 freellm 返回 200；
- `curl --noproxy '*' http://<公网IP>:9000/` 不可达（freellm 已内网）—— 跳转自然消失。

#### 7.4.7 备选：freellm 内置 `FREESWITCH_ENTERPRISE`（反向委派，本方案不启用）
freellm `.env.example` 含企业模式：`FREESWITCH_ENTERPRISE=1` + `ENTERPRISE_BASE_URL=http://localhost:8080` + `ENTERPRISE_ADMIN_KEY=...`，作用是**让 freellm 把请求反向委派给 TOPGO 网关**。这与本方案「网关→freellm 上游」方向相反，故保持 `FREESWITCH_ENTERPRISE` 不设置。仅记录备查。


---

## 8. 推送前本地测试清单（质量闸门）

### L0 静态 sanity（沙箱/无网可跑，抓低级 BUG）
- [x] 后端产品代码(排除 `_test.go`) 无 `"Sub2API"` 字面量残留（已验证清零）
- [ ] 内部标识符未被误伤：`github.com/Wei-Shaw/sub2api`(import)、`sub2api-admin`(WS 子协议)、`sub2api_locale`/`sub2api_login_agreement_consent`(localStorage key)、`tls.sub2api.org`(外链) 仍在
- [x] 前端除刻意保留 7 处外无 `sub2api` 残留（已验证）
- [ ] i18n 长行括号/引号配对（zh.ts / en.ts）—— 由 L1 的 `npm run build` 权威验证

### L1 前端构建 + 单测（需 node + 出网装依赖）
```bash
cd frontend
npm install
npm run build          # 全量 TS/Vue 编译，抓语法/类型错误（改了 34 文件字符串 + logo）
npm run test           # vitest；重点 title.spec.ts（断言已改 TOPGO Gateway）须过
```
> 若 build 报某个 i18n 长行语法错，回查对应 zh.ts / en.ts 行号修复。

### L2 后端编译 + 单测（需 go 或 Docker）
```bash
# 有 go：
go build ./... && go vet ./... && go test ./backend/internal/...
# 无 go（用 Dockerfile 内 golang:1.26）：
docker build -t topgo-sub2api:local .
```
> 纯字符串改动，语法风险低；但 `setting_service.go` / `auth_service.go` 改了多处默认 fallback，build 能确认无括号/类型错。

### L3 容器冒烟（本地 Docker 起一套完整环境）
```bash
docker compose up -d        # PG + Redis + Gateway
docker logs -f topgo-gateway # 看 migrate 成功、listen :8080
curl -s localhost:8080/     # 页面正常返回
# 登录 admin（ADMIN_EMAIL/PASSWORD）→ 访问渠道/设置页
# 浏览器看标签/站点名 = TOPGO Gateway（验证白标，不配 site_name 也应是 TOPGO Gateway）
```

### L4 freellm 打通验证（仅走绿卡 #8131 打通方案时）
- [ ] Sub2API 后台新增 APIKey 渠道：base_url=http://127.0.0.1:9000/v1，api_key=freellm unified_api_key
- [ ] 用 Sub2API 的 key 调 `POST /v1/chat/completions` → 经 freellm 返回 200（验证透明代理 + 模型复用）
- [ ] freellm 改绑 127.0.0.1，公网只暴露 Sub2API

> 🚦 **门禁**：L0–L3 全绿才允许 `git push`；L4 是打通方案的额外验证，可部署后做。