# Sub2API 对外充值门户操作手册（方案 A）

> 配套：`sub2api-kit-v2/` 部署套件（docker-compose.yml / .env.v2 / bootstrap-sub2api.sh / portal-setup.sh / nginx-sub2api.conf / deploy.sh）
> 适用专题：#85（TOPGO Platform 账号管理网关）；关联卡 #8130（freellm≠Sub2API）/ #8131（打通方案）/ #8276（上游 provider key 瓶颈）

---

## 0. 为什么走方案 A（而不是改 freellm）

freellm（api1.miyucaicai.cn/api/ai）**无 `/signup`、单管理员、无计费/订单模块**——用户无法自助注册、无法自助充值（卡 #8130）。
Sub2API **原生自带**：公开注册、用户余额、充值码（redeem-code）、订阅计划、支付宝 / Stripe 在线支付。

架构（方案 A）：

```
外部用户 ──注册/登录/充值──> sub2api.miyucaicai.cn (门户 + 计费 + 配额)
                                    │ 上游账号 base_url
                                    ▼
                          http://127.0.0.1:9000/v1  (freellm / FreeSwitch, 仅内网)
                                    │ OpenAI 兼容 /v1/chat/completions
                                    ▼
                          真实厂商模型 (OpenAI/Anthropic/Deepseek …)
```

freellm 前端（含 freellmapi.co 跳转）永不被用户看到；freellm 的 `freeapi.db` 原封不动被透明代理复用（卡 #8131）。

---

## 1. 部署顺序（第一阶段：起服务 + 接上游）

1. 服务器探环境（docker / 端口 / docker0），见 RUNBOOK v2 第 3 节。
2. 上传 `sub2api-kit-v2/` 全部 6 个文件（含新增 `deploy.sh`）到 `~/TOPGO/sub2api-deploy`（**部署目录在 TOPGO 根目录下，不是 `/root`**；若 TOPGO 实际不在 `~/TOPGO` 则替换为真实绝对路径）。然后服务器上一条命令完成部署：`bash deploy.sh`（preflight → 生成 `.env` → `docker compose up -d` → `bootstrap-sub2api.sh`）。详见 RUNBOOK v2 第 2 节。
3. `docker compose up -d` → `http://127.0.0.1:8080/health` 返回 200。
4. `bash bootstrap-sub2api.sh` → 生成 Admin Key（保存进 `.admin_api_key`），并建 freellm 上游账号。
   - 上游 `base_url = http://127.0.0.1:9000`（同机，不走 docker0；compose 里 `FS_UPSTREAM_BASE` 默认已改同机）。
   - 上游 `api_key = freellm 的 unified_api_key`（即现有 token，freellm SQLite `settings` 表 `key=unified_api_key`）。
   - `custom_base_url_enabled = true`（go-openai 自动补 `/v1/chat/completions`）。
5. nginx + DNS：`sub2api.miyucaicai.cn` → 443 → `127.0.0.1:8080`，证书复用 `*.miyucaicai.cn`（见 nginx-sub2api.conf）。
6. **【真瓶颈】先补 freellm 上游厂商 key**（卡 #8276）：freellm 后台配 OpenAI/Anthropic/Deepseek 等真实 key 且**带配额**，否则 Sub2API 转发过去仍 429。

---

## 2. 门户配置（第二阶段：对外充值）

### 2.1 开启公开注册

登录后台 → **设置（Settings）** → 找到「允许注册 / Allow Register / Enable Register」开关 → 打开。
（Sub2API 默认多带 Turnstile 验证码，开放注册后用户需过验证码。若部署后默认已开放则无需操作。）
> 注：不同版本字段名略异，以部署后后台页面实际为准。`portal-setup.sh` 不硬改此开关，避免写错字段。

### 2.2 生成充值码（卡密充值 · MVP 最快路径）

自动化（已就绪）：
```bash
cd ~/TOPGO/sub2api-deploy
./portal-setup.sh          # 生成 10 张 balance 充值码，面值 ¥10（可用 REDEEM_COUNT / REDEEM_VALUE 覆盖）
```
后台手动：后台 → **充值码 / Redeem Codes** → 生成 → 选类型 `balance`、面值、数量。

用户侧：注册登录后 → **兑换 / 充值码** 页输入码 → 余额到账 → 调 API 时按余额扣费。

**售卖方式（无需接第三方支付）**：你线下用微信 / 支付宝收款，把对应面值的充值码发给用户；或挂微店 / 小店卖码。这是上线最快的 MVP。

### 2.3 订阅计划（周期套餐）

后台 → **支付 / Payment → 订阅计划 / Plans** → 新建计划（名称、价格、时长、关联用户组 group、权益）。
或 API（admin）：
```bash
curl -X POST http://127.0.0.1:8080/api/v1/admin/payment/plans \
  -H "x-api-key: $AKEY" -H 'Content-Type: application/json' \
  -d '{"name":"月卡","price":30,"duration_days":30,"group_id":<组ID>,"features":["全模型"]}'
```
> 计划字段较多，建议直接用后台 UI 创建；若 API 报字段错误，以 UI 为准。

### 2.4 在线支付（网页内一键微信 / 支付宝 / Stripe 直付）

Sub2API **原生支持**支付宝与 Stripe（源码 `payment_handler.go` 的 `UpdatePaymentConfig`、settings 的 `PaymentVisibleMethodAlipay*`；CSP 已放行 `*.stripe.com`）。配置路径：

后台 → **支付 / Payment → 支付配置**：
- **支付宝**：填支付宝开放平台 / 易支付（EPay）等网关的 AppID、私钥、公钥、回调地址（`sub2api.miyucaicai.cn/api/v1/payment/notify/...`）。
- **Stripe**：填 Publishable Key + Secret Key + Webhook。

配置后用户在前台「充值」页可选择「支付宝 / 微信(若接)/ Stripe」→ 跳支付 → 异步回调自动入账余额。

> 微信支付原生直连需商户号 + 证书，Sub2API 主要通过支付宝 / Stripe 覆盖；微信侧可走 Stripe（境外）或支付宝（境内用户多）。若必须微信 native，按卡 #6167 方案自建下单 + 异步通知验签，再手动给用户加余额（admin 调 `redeem-codes/create-and-redeem` 指定 user_id）。

---

## 3. 客户端 / 小程序对接（无需改代码发版）

客户端**已具备切网关能力**，本轮（2026-10-27）又加固了两处，使「切到 Sub2API」在小程序内全链路一致生效：

- `ai-trend-publish/pages/api-config/api-config.wxml`：网关地址、User Token 两输入框提示文案已注明「对接 Sub2API 门户时改为 `https://sub2api.miyucaicai.cn/v1`、Token 填自己的 `sk-` 开头个人密钥」。
- `pages/content-creator/content-creator.js`：两处 endpoint 初始默认值已优先读本地 `freeswitch_config.gatewayUrl`（不再无 secrets 时写死 api1），与主 AI 路径（`ai-service.callAI` → `getFreeSwitchConfig`）行为一致。

**用户侧切换步骤（零发版）**：

1. 小程序 → 「API 配置」页 → FreeSwitch 网关卡片：
   - 网关地址 `gatewayUrl` → 填 `https://sub2api.miyucaicai.cn/v1`
   - User Token → 填**你自己**在 Sub2API 注册后生成的 `sk-` 开头密钥（每人独立、带余额）
2. 保存 → 点「测试」：用 `model=auto` 发一次，应返回 200 + 真实模型内容。
3. 服务端通用代理（`callAIServerProxy` / `draft-api.py` 的 `/ai/chat`）仍指向 freellm（api1），作为你本人未填本地 key 时的兜底；成员共享管理员 Token 的逻辑不变。

> 说明：Sub2API 的 `sk-` key 走的是 OpenAI 兼容 `/v1/chat/completions`，`normalizeGatewayUrl` 对 `sub2api.miyucaicai.cn` **不做任何变形**（仅 api1 裸域名会自动补 `/api/ai`），所以直接填 `.../v1` 即可正确拼装。

**不改动默认行为**：`ai-service.js` 的 `DEFAULT_GATEWAY` 仍保持 `https://api1.miyucaicai.cn/api/ai`——Sub2API 未部署前，全小程序默认仍走已验证可用的 api1，不会被破坏。

---

## 4. 验收清单（对外充值门户）

- [ ] `https://sub2api.miyucaicai.cn/health` → 200
- [ ] 后台允许注册已开；用新邮箱能自助注册成功
- [ ] 用一张演示充值码兑换 → 该用户余额增加
- [ ] `sk-` key 打 `https://sub2api.miyucaicai.cn/v1/chat/completions` → 200 且真实返回模型内容
- [ ] freellm 上游账号状态 active 且 Test 通过（且 freellm 后台厂商 key 带配额，无 429）
- [ ] （可选）订阅计划已建、在线支付回调能自动入账
- [ ] 5432 / 6379 不监听 0.0.0.0；3306 / 9000 公网不可达（RUNBOOK v2 第 7 节）

---

## 5. 风险与约束

- **provider key 是全局瓶颈**（卡 #8276）：Sub2API 转发到 freellm，freellm 后台厂商 key 未配/限速 → 用户仍 429。部署前必先补。
- **沙箱无法直连**：本环境 22 端口封禁，以上均需你在能 SSH 的机器执行；agent 只交付指令与脚本。
- **备份**：换网关前 `cp data/freeapi.db` 备份（卡 #8130）；Sub2API 连独立 Postgres，不动 freellm 数据。
- **合规**：对外售卖 AI 额度涉及营业执照 / 增值电信业务等合规，上线前自行评估。
