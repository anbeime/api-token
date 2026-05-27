<div align="center">

# TOPGO Orchestrator

**智能 AI 资源调度引擎**

自动化管理与供给 AI 模型资源，并将其同步至 TOPGO Gateway。

[![Python](https://img.shields.io/badge/Python-3.10+-3776AB?style=for-the-badge&logo=python&logoColor=white)](https://python.org)
[![Playwright](https://img.shields.io/badge/Playwright-Chromium-2EAD33?style=for-the-badge&logo=playwright&logoColor=white)](https://playwright.dev)
[![uv](https://img.shields.io/badge/uv-Package_Manager-DE5FE9?style=for-the-badge)](https://docs.astral.sh/uv/)
[![FastAPI](https://img.shields.io/badge/FastAPI-API_&_Web-009688?style=for-the-badge&logo=fastapi&logoColor=white)](https://fastapi.tiangolo.com)
[![Vue](https://img.shields.io/badge/Vue_3-Frontend-4FC08D?style=for-the-badge&logo=vue.js&logoColor=white)](https://vuejs.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)](LICENSE)

[快速开始](#快速开始) · [文档](#文档) · [配置说明](docs/configuration.md) · [Docker 部署](docs/docker.md) · [常见问题](docs/troubleshooting.md)

</div>

---

## 核心定位

> TOPGO Orchestrator（智能调度引擎）负责自动化管理与供给 AI 模型资源，并将其同步至 [TOPGO Gateway](https://github.com/anbeime/api-token)。

二者共同构成 TOPGO 平台的核心：

| 组件 | 功能 |
|------|------|
| **TOPGO Orchestrator** | 智能调度引擎 - 资源探测、轮转、标签化管理 |
| **TOPGO Gateway** | 统一API网关 - 智能路由、精准计费、对外服务 |

## 核心能力

| 类型 | 功能 | 说明 |
|---|---|---|
| 📧 | 自动注册 | 自动注册 Team 账号并获取 AI 认证 |
| 🔄 | 智能轮转 | 按可用量自动轮转、补位、复用资源 |
| 🔍 | 自动巡检 | 自动检查资源健康度并触发轮转 |
| ☁️ | 远端同步 | 同步认证到 **TOPGO Gateway** |
| 🔐 | OAuth 导入 | 支持手动接管 OAuth 流程导入资源 |

## 支持的外部组件

| 分类 | 项目 |
|---|---|
| 邮箱服务 | [CloudMail](https://github.com/maillab/cloud-mail), [Cloudflare Temp Email](https://github.com/dreamhunter2333/cloudflare_temp_email) |
| 资源同步 | [TOPGO Gateway](https://github.com/anbeime/api-token) |

## 快速开始

### 1. 安装

```bash
# Linux
bash setup.sh

# Windows / macOS
```

### 2. 配置

```bash
# 复制配置示例
cp .env.example .env

# 编辑配置
# 主要配置项:
# - TOPGO_GATEWAY_URL: Gateway API 地址
# - TOPGO_GATEWAY_API_KEY: Gateway 管理密钥
```

### 3. 启动

```bash
# 启动 Web 面板 + API
uv run autoteam api
```

访问 http://localhost:8787

## 资源标签体系

TOPGO Orchestrator 为每个资源实例提供多维度标签：

```yaml
resource:
  physical:
    region: "us-west"
    isp: "azure"
  capabilities:
    language: ["zh-CN", "en-US"]
    specialty: ["reasoning", "code_generation"]
    compliance: ["gdpr"]
  dynamic:
    health_score: 95
    current_latency: 88ms
```

## 术语对照

| 旧术语 | 新术语 |
|--------|--------|
| 账号 | 资源实例 |
| 额度 | 可用量 |
| 轮转 | 资源调度 |
| 同步 | 资源推送 |

## 相关项目

- [TOPGO Gateway](https://github.com/anbeime/api-token) - 统一API网关

## 许可证

MIT License

---

**TOPGO Orchestrator** - 您的智能资源调度解决方案