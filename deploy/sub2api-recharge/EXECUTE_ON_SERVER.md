# 一次 SSH 会话搞定剩余 3 张红卡（#7843 / #8276 / #8354）

> 适用：你在**能 SSH 到 39.108.254.228 的机器**上执行。沙箱（agent 侧）22 端口封禁，无法代跑，故交付此清单。
> 配套文件：`sub2api-kit-v2/` 全套（deploy.sh / .env.v2 / docker-compose.yml / bootstrap-sub2api.sh / portal-setup.sh / nginx-sub2api.conf / 交接RUNBOOK_v2.md / RECHARGE_GUIDE.md）。

---

## 第 0 步：把套件传上去（你本机执行）

```bash
scp -r sub2api-kit-v2/* user@39.108.254.228:~/TOPGO/sub2api-deploy/
ssh user@39.108.254.228 'cd ~/TOPGO/sub2api-deploy && ls -la'   # 确认 8 个文件都在
```

> ⚠️ 历史坑（2026-10-28）：只 `mkdir` 没 `scp` → `cp .env.v2 .env` 报 `No such file`。**先传文件再跑脚本**。

---

## 第 1 步：一键部署（消 #7843 阶段一 + #8354 阶段一）

```bash
ssh user@39.108.254.228 'cd ~/TOPGO/sub2api-deploy && bash deploy.sh'
```

脚本自动完成：preflight → 生成 `.env`（随机密钥+注入 FreeSwitch key）→ `docker compose up -d` → 等 `/health`=200 → `bootstrap-sub2api.sh`（建 Admin Key + 接 FreeSwitch 上游 127.0.0.1:9000）。
跑完记下 `.admin_api_key` 与 `.env` 里的 `ADMIN_PASSWORD`。

---

## 第 2 步：nginx + DNS 暴露（消 #7843 收口 + #8354 公网）

```bash
ssh user@39.108.254.228 <<'EOF'
cd ~/TOPGO/sub2api-deploy
sudo cp nginx-sub2api.conf /etc/nginx/conf.d/sub2api.conf
sudo nginx -t && sudo systemctl reload nginx
EOF
```

DNS：在域名后台加 **A 记录** `sub2api.miyucaicai.cn → 39.108.254.228`。

---

## 第 3 步：收口公网暴露面（消 #7843 阶段二：3306/9000）

参考 RUNBOOK v2 第 7 节。核心：安全组/iptables 仅放行 `127.0.0.1` 与运维 IP，公网拒绝 3306（MySQL）与 9000（FreeSwitch）。

```bash
# 示例（按你实际安全组/防火墙改）：公网网卡丢弃 3306/9000 入站
sudo iptables -A INPUT -p tcp --dport 3306 -s 127.0.0.1 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 3306 -j DROP
sudo iptables -A INPUT -p tcp --dport 9000 -s 127.0.0.1 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 9000 -j DROP
```

---

## 第 4 步：补上游厂商 key（消 #8276 —— 全局瓶颈，否则仍 429）

sub2api 转发到 freellm，freellm 后台**没配带配额的厂商 key** → 用户调模型还是 429。
登录 freellm 后台（api1.miyucaicai.cn 管理端）→ 配置 OpenAI / Anthropic / Deepseek 等真实 key 且**带额度**。
（具体入口随 freellm 版本而异，以你 39.108.254.228 上 freellm 实际后台为准。）

---

## 第 5 步：开启对外充值门户（消 #8354 阶段二）

```bash
ssh user@39.108.254.228 'cd ~/TOPGO/sub2api-deploy && bash portal-setup.sh'   # 生成 10 张演示充值码
```

后台 UI：设置 → 允许注册（开）→ 支付/订阅计划（建月卡等）→ 支付宝/Stripe（填密钥，可选）。
详见 `RECHARGE_GUIDE.md` 第 2 节。

---

## 第 6 步：客户端切网关（零发版）

小程序「API 配置」页：
- `gatewayUrl` → `https://sub2api.miyucaicai.cn/v1`
- User Token → 你注册后生成的 `sk-` 密钥
保存 → 测试（`model=auto`）应返回 200 + 真实内容。

---

## 验收（四张卡全部 done 的条件）

- [ ] `https://sub2api.miyucaicai.cn/health` → 200
- [ ] 新邮箱自助注册成功
- [ ] 演示充值码兑换 → 余额增加
- [ ] `sk-` key 打 `/v1/chat/completions` → 200 且真实返回（**且不再 429**，证明第 4 步生效）
- [ ] 5432/6379 不监听 0.0.0.0；3306/9000 公网不可达
- [ ] 跑通后把 3 张「已探索」卡置 `done` 并回写 GTD #1255/#1258/#1471/#1491
