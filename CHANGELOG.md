# Changelog

本项目的所有重要变更都记录在本文件中。

## [v0.8.3] - 2026-12-21

### 新增

- **SSH 主机管理（证书机器部署）**：新增「主机管理」页与 `machines` 资源——SSH 连接信息（地址/端口/用户/密码或私钥）从「每张证书的部署目标」解耦为独立资源，同机多证书复用一份凭证（加密存储），换 IP 只改一处；部署目标改为主机引用 + 证书/私钥路径。支持连接测试、Host key 指纹固化（变更即拒绝，防中间人）、机器维度一键部署全部关联目标、部署历史（deploy_logs）可追溯；覆盖旧证书前自动备份 `.bak`
- **证书机器部署 Phase 3**：部署目标的 reload 命令支持预设模板一键选择（Nginx / Docker Nginx / OpenResty / Apache / Caddy / HAProxy，可自定义）；MCP 新增 4 个工具——`list_machines` / `list_cert_deploys`（只读）、`run_cert_deploy` / `deploy_machine_all`（readwrite Token 专属），AI 可查询主机与部署目标、代触发证书部署并同步拿到结果（MCP 工具总量达 15 个）
- **域名台账按域名聚合**：同一域名同时来自注册商账号与 DNS 账号时合并为一行——类型 / 厂商多 tag 展示，注册商与到期时间取注册行（多注册商账号取最早到期），解析归属沿用既有标注；「合并视图 ⇄ 原始记录」开关便于排查同步问题；CSV 导出同口径
- **DNS 管理页双托管 Zone 聚合**：同一域名托管在多个云账号时合并为一行（厂商多 tag、解析记录数汇总），展开后按账号显示明细与独立操作；单账号 Zone 行为不变
- **表单保存测试门禁**：主机弹窗「保存」默认禁用，SSH 连接测试通过后才解锁；测试失败不产生任何落库数据
- **证书监控页条件搜索 + 分页**：主机关键词搜索、状态筛选（健康 / 临期 / 异常 / 未检测 / 已排除）、分页 20/50/100
- **告警中心 Tab 化 + 分页**：渠道 / 规则 / 记录改为横向 Tab 切换，三个列表均带分页
- **证书申请页简化**：页面只保留申请记录列表，申请表单收入「申请证书」弹窗；SAN 数悬浮展示全部域名明细
- **兼容旧数据**：历史 ssh_host 部署目标（内联连接信息）照常执行，编辑时可迁移为主机引用

### 修复

- **深色模式表格行悬浮色过亮**：全局表格 hover 色写死浅色值，深色模式下选中行接近纯白刺眼；现深色模式使用主题同系灰色，浅色不受影响
- **证书申请页下载按钮与相邻操作对不齐**：下拉按钮增加垂直居中对齐

## [v0.8.2] - 2026-09-23

### 新增

- **DNS 管理页 / 解析记录页分页**：托管域名列表与解析记录列表新增分页（默认每页 20，可切 20/50/100），搜索或筛选时自动回到第一页；数据来自本地镜像缓存，采用客户端分页，翻页零延迟且不产生云厂商 API 调用

### 修复

- **Zone 列表解析记录数显示为 0**：Cloudflare 的 `ListZones` 接口不返回记录数（恒为 0），Zone 缓存刷新时该值会覆盖解析记录镜像同步回写的真实计数，导致列表显示 0 条但详情页有记录；现 Zone 缓存刷新后统一以本地解析记录镜像统计回填，不再信任厂商返回的统计口径

## [v0.8.1] - 2026-09-21

### 修复

- **MCP 列表类工具返回格式错误**：`list_zones` / `list_dns_records` / `list_certs` / `list_cloud_accounts` / `list_alert_logs` 此前直接返回顶层数组，违反 MCP 协议「structuredContent 必须为 JSON 对象」的约定，部分客户端（如 WorkBuddy）校验报 `expected record, received array`；现统一包装为 `{items, total}` 对象，并在工具注册层增加数组自动兜底包装，杜绝新增工具再次踩坑

## [v0.8.0] - 2026-09-21

### 新增

- **内置 MCP 服务器（AI 接入）**：新增 `/mcp` 端点（Streamable HTTP，官方 Go SDK 实现），Claude / Cursor / WorkBuddy 等 AI 助手填 URL + API Token 即可查询 DomHub 数据；首期开放 8 个只读工具（概览 / 域名 / Zone / 解析记录 / 全局搜索 / 证书监控 / 云账号 / 告警日志），复用 `dht_` API Token 鉴权与 Zone 级数据授权，云账号密钥全程脱敏
- **API Token 权限分档（readonly / readwrite）**：令牌新增「只读 / 读写」权限——只读（默认）仅可调用查询接口与 MCP 读工具，读写令牌额外开放 DNS 解析记录的创建 / 修改 / 删除；REST API 对只读令牌的写请求返回 403，签发界面支持选择并在列表中展示权限徽标
- **MCP 写工具**：新增 `create_dns_record` / `update_dns_record` / `delete_dns_record` 三个写操作工具（readwrite Token 专属）——按本地镜像 record_id 定位记录（先 `list_dns_records` 查询即可），复用 Zone 级数据授权，全部操作自动写入审计日志
- **DomHub Skill 包**：仓库新增 `skills/domhub/SKILL.md`，一键安装到 WorkBuddy / Claude Code 等 AI 助手后，AI 自动掌握 DomHub 工具编排（先查后改、删除前确认、TTL 约定、NS 记录保护等安全红线）
- **README 重点推介 AI 接入**：MCP 章节升级为门面位置，功能特性首条展示 AI 能力

## [v0.7.3] - 2026-09-20

### 新增

- **钉钉机器人安全设置支持**：渠道配置新增「加签密钥」与「自定义关键词」字段——加签按官方规范计算 HMAC-SHA256 签名拼接到 Webhook；关键词缺失时自动附带在消息开头；IP 白名单模式无需额外配置
- **邮件 / Telegram 渠道专用表单**：邮件渠道告别手写 JSON——常用服务商（QQ / 163 / 126 / Gmail / Outlook）一键填充 SMTP 地址与端口、端口下拉可选可自定义（465/587）、授权码密码框、收件人逗号分隔自动拆分（兼容中文逗号）；Telegram 为 Bot Token / Chat ID 双输入框；编辑时自动回填存量配置

### 修复

- **Webhook 类渠道裸地址兼容**：Webhook / 钉钉 / 企业微信配置直接填裸 URL 时自动按 Webhook 地址处理（此前 JSON 解析直接报错，界面提示与实际行为不符，钉钉渠道实际不可用）
- **通知渠道结果校验**：钉钉 / 企业微信 / Telegram 机器人接口失败时 HTTP 仍为 200，此前只检查 HTTP 状态码导致误报"发送成功"；现解析响应体业务码（errcode / ok），失败正确报错
- **邮件 465 隐式 TLS**：`smtp.SendMail` 不支持 465 隐式 TLS 端口（国内邮箱服务商标配，按原提示配置必失败），现 465 走 TLS 直连；主题按 RFC 2047 编码修复中文乱码；PLAIN 认证失败自动回退 AUTH LOGIN（163/QQ）
- **企业微信超长截断**：markdown 内容超 4096 字节上限时按字符截断，避免整条被拒

## [v0.7.2] - 2026-09-18

### 变更

- **Docker 默认存储改为 SQLite**：`docker compose up -d` 即单容器部署，不再默认拉取 mysql:8.4（约 600MB），数据持久化到 `domhub_data` 卷（`/app/data/domhub.db`）；MySQL 场景改由叠加文件 `docker-compose.mysql.yml` 提供（`docker compose -f docker-compose.yml -f docker-compose.mysql.yml up -d`）
- **compose 显式分离双密钥**：新增 `DOMHUB_CRYPTO_KEY`（云凭证加密），与 `DOMHUB_JWT_SECRET` 独立，日后更换 JWT 密钥不影响已存凭证解密
- **Dockerfile**：预创建 `/app/data` 并归属运行用户（uid 10001），避免挂载卷后 SQLite 文件创建失败
- **鉴权网关兼容**（v0.7.1 后追加）：JWT 中间件多通道凭据（X-Api-Key → Authorization → domhub_token Cookie）+ 前端登录同步写 Cookie，适配会改写 Authorization 头的托管平台网关；新增 `cmd/demoseed` 演示环境自举工具

## [v0.7.1] - 2026-09-16

### 新增

- **两步验证（2FA / TOTP）**：零依赖 RFC 6238 实现（兼容 Google Authenticator 等验证器 App）；登录两段式（密码 → 6 位动态码），绑定走二维码扫码，关闭需动态码确认，管理员可重置；TOTP 密钥 AES-GCM 加密存储
- **API 接口目录**：Token 页内置全部 60+ 接口分组展示，带 METHOD 徽标、中文说明、curl 示例一键复制与搜索过滤
- **配置导出**：域名列表、单 Zone 解析记录一键导出 CSV（UTF-8 BOM，Excel 直开不乱码）
- **审计增强**：操作列统一中文徽标；新增 Zone 精确筛选；`dns.update` 记录变更前后状态 diff，详情弹窗可视化对比
- **移动端适配**：≤768px 侧边栏收进抽屉，弹窗与工具栏自适应

### 修复

- **阿里云 CDN 部署**：补必填参数 `SSLProtocol=on`（此前报 MissingSSLProtocol）；私钥为 PKCS#1 格式时自动转 PKCS#8
- **腾讯云 CDN 部署**：接口名改为 `UploadCertificate`（旧名 `UploadServerCertificate` 在 SSL 2019-12-05 版已下线，报 InvalidAction），响应字段同步更新
- **配置导出文件名**：`Content-Disposition` 引号未闭合导致文件名后缀异常（`csv_`），改为 ASCII 兜底名 + `filename*=UTF-8''` 中文名
- **2FA 登录不跳转**：动态码验证通过后正式 token 未落盘，导致路由守卫拦回登录页

### 运维健壮性

- **`/healthz` 健康检查**：免鉴权探活接口，带 DB 连通性探测（2s 超时），DB 异常返回 503
- **启动 fail-fast**：`config.yaml` 缺失且未显式设置 `DOMHUB_DB_DRIVER` / `DOMHUB_DB_DSN` 时拒绝启动，杜绝从错误工作目录启动时静默回退 sqlite 空库
- **CI**：Go 版本与 go.mod 对齐（1.25 → 1.26）

## [v0.7.0] - 2026-09-14

### 新增

- **证书申请（ACME）**：免费证书自动签发，DNS-01 验证复用已接入云账号的解析通道，支持泛域名；Let's Encrypt 生产/测试环境、ZeroSSL（EAB）多 CA；到期前 30 天自动续期（08:30 每日检查）
- **证书部署**：签发/续期成功后自动下发——阿里云 CDN / 腾讯云 CDN 证书上传与域名绑定（复用云账号 AK），SSH 主机写入证书/私钥并执行 reload 命令；支持多部署目标、手动执行、失败通知告警渠道
- **SSL 证书监控**：从域名与解析记录自动发现监控主机，TLS 拨测读取到期时间，多档位到期告警，支持手动添加与排除
- **域名归属视图**：域名列表展示各域名由哪些账号托管解析（同步中/未接管状态区分），启动时缓存空窗自动预热
- **批量操作与记录模板**：解析记录多选批量改 TTL / 批量删除（NS 保护）；记录模板（A/CNAME/MX/SPF 组合）跨 Zone 一键下发，带预览确认
- **Zone 批量授权**：用户授权页支持筛选、全选、批量勾选 Zone
- **跨 Zone 全局搜索**：顶栏搜索框，授权感知地搜 Zone 与解析记录
- **仪表盘增强**：厂商分布、30 天到期时间线、最近变更时间轴
- **Cloudflare 接入**：域名台账、DNS 解析管理、橙云代理（Proxied）全链路支持
- **深浅色模式**：顶栏一键切换，跟随 localStorage 记忆，防闪烁

### 优化

- 前端视觉重设计：现代浅色风格、靛蓝主色、卡片描边、登录页重做
- 导航重构：域名管理/证书管理前置，新增「安全配置」分组（审计日志、用户与权限）
- 解析记录本地镜像：Zone 列表与记录列表走缓存秒开，变更后自动回源刷新
- 解析快照：查看记录时自动留档（每 Zone 保留 50 份），任意两份快照比较、一键生成恢复计划并执行（含 NS 高危强确认）
- 定时漂移检测：现网与快照有差异时自动留档新基线并告警，避免重复通知

### 修复

- 修复定时任务 cert_check 传 nil context 导致的 panic（08:00 首次真实触发时崩溃）
- 修复通配符证书 DNS-01 验证记录写到 `_acme-challenge.*.example.com` 的 FQDN 错误
- 修复 Zone 缓存空窗期域名归属列误报「未接管」
- 修复侧边栏一级导航未左对齐（CSS 后代选择器误伤）

## [v0.5.0] - 2026-09 初

- Zone 元数据本地缓存，列表秒开
- API Token（`dht_` 前缀），CI / 自动化可编程调用
- 告警渠道测试发送（钉钉 / 企业微信 / 邮件 / Webhook / Telegram）
- 体验补丁包与 README 重写

## [v0.4.0 及之前]

- M0：项目骨架、JWT 登录、CI / 部署配置
- M1：多云账号接入（腾讯云 / 阿里云 / AWS）、域名台账、到期告警
- M2：DNS 解析管理（preview → push）、审计日志
- M3：RBAC 三角色、Zone 级授权
- M4：解析快照、漂移检测、域名 Tags、系统设置、GitHub OAuth
