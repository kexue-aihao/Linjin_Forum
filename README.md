# 麟烬论坛（Linjin_Forum）

现代化社区论坛程序：Docker 一键部署，PostgreSQL 数据库，Nginx 反向代理，部署完成即可使用。

## 功能一览

- **社区核心**：版块 / 帖子（Markdown + XSS 清洗，图床直链独占一行自动嵌入图片）/ 嵌套评论 / 点赞 / 标签 / 投票（发帖附带单选或多选投票，可设截止时间，进度条实时统计）/ 全文搜索（PG tsvector，SQLite LIKE 降级）
- **热度体系**：每日签到随机获得 1-10 积分；消耗积分为任意帖子「加热」（1 积分 = 1 热度），热度大幅提升「热门」排序权重，作者收到加热通知；管理员可将优质帖「官方收录」，原帖展示收录标识
- **社交**：站内通知（回复/点赞/加热）、私信会话、个人主页（主题/回复/获赞统计）
- **账户**：注册登录（bcrypt + JWT）、密码强制 ≥64 位随机字符（内置安全密码生成器）、可选注册邮箱验证码（后台开启）、首个注册用户自动成为管理员
- **登录方式**：密码登录；TOTP 二步验证免密登录（兼容 Google/Microsoft Authenticator，扫码或手动添加）；第三方 OAuth 登录（GitHub / Google / Telegram，可选启用）
- **内容治理**：正则违禁词审计（命中拒绝发布，管理后台维护规则）、用户举报（帖子/楼层一键举报，管理员审核忽略或删除）
- **管理后台**：仪表盘（含待处理举报提醒）、用户管理（封禁/角色）、版块管理、内容审核、举报审核、审计规则、标签管理、帖子管理（置顶/精华/锁定/官方收录，帖内「管理」菜单）、站点设置（论坛名称、SMTP 邮件服务与注册邮箱验证、第三方登录 OAuth 凭据在线配置）

## 技术栈

| 层 | 技术 |
|----|------|
| 前端 | Vue 3 + Vite + TypeScript + Ant Design Vue + Pinia + Vue Router |
| 后端 | Go + Gin + GORM + JWT |
| 数据库 | PostgreSQL 16（生产）/ SQLite（本地开发，纯 Go 无 CGO） |
| 部署 | Docker Compose（app + db + nginx），Nginx 反向代理 |

## 目录结构

```
Linjin_Forum/
├── backend/
│   ├── cmd/server/        # 论坛服务入口
│   └── internal/          # config/model/handler/middleware/router/audit/markdown/database
├── frontend/
│   └── src/               # api/components/layouts/router/stores/styles/types/utils/views
├── deploy/
│   ├── allinone/Dockerfile        # 单容器镜像（后端 + 前端静态资源），1Panel 推荐
│   ├── backend/Dockerfile         # 拆分部署：Go 后端镜像
│   ├── frontend/Dockerfile        # 拆分部署：Nginx 托管前端镜像
│   ├── nginx/nginx.conf           # 拆分部署的 Nginx 配置
│   ├── docker-compose.yml         # 自包含编排（app + db + web，源码构建）
│   ├── docker-compose.1panel.yml  # 1Panel「容器-编排」模板（预编译镜像 + 外接 PG）
│   └── 1panel/linjin-forum/       # 1Panel 本地应用包（应用商店一键安装，PG 联动）
├── scripts/
│   ├── smoke.sh           # API 冒烟测试（注册/发帖/通知/私信/权限）
│   └── xss_check.sh       # XSS 清洗端到端验证
└── .github/workflows/docker-publish.yml  # 构建多架构镜像发布到 GHCR
```

## 快速开始（Docker 部署）

前置：Docker Engine 24+ 与 Docker Compose 插件。

```bash
# 1. 准备环境变量
cp .env.example .env
#    编辑 .env：必须配置 FORUM_JWT_SECRET（32+ 随机字符）与数据库密码

# 2. 构建并启动
docker compose -f deploy/docker-compose.yml --env-file .env up -d --build

# 3. 访问 http://<主机>:8088（端口由 FORUM_HTTP_PORT 控制）
#    注册首个账号（自动成为管理员）即可开始使用
```

数据持久化在 `pgdata` 卷中；升级版本只需拉新代码后重新 `up -d --build`。

## 1Panel 部署（推荐：预编译镜像 + 面板 PG 联动）

单容器镜像 `ghcr.io/kexue-aihao/linjin-forum`（amd64/arm64），前端静态资源已内置，
数据全部存于外部 PostgreSQL —— 容器无状态，删除重建不丢数据。

**发布镜像（一次性）**：推送 `v*` 标签（或在 GitHub Actions 手动运行 `docker-publish`），
CI 自动构建并推送 GHCR；首次发布后在 GitHub Packages 里把镜像可见性设为 Public。

**方式一：本地应用（一键安装 + 数据库自动联动）**

```bash
# 把应用包复制到 1Panel 本地应用目录
cp -r deploy/1panel/linjin-forum /opt/1panel/resource/apps/local/
```

1Panel → 应用商店 → 本地应用 → 麟烬论坛 → 安装。安装表单里选择面板中已装的
PostgreSQL 实例，**1Panel 会自动创建数据库与用户**，之后可在「数据库」面板统一
管理/备份；JWT 密钥与数据库密码默认随机生成。详见
[deploy/1panel/linjin-forum/README.md](deploy/1panel/linjin-forum/README.md)。

**方式二：容器编排**

1Panel → 容器 → 编排 → 创建编排，粘贴
[deploy/docker-compose.1panel.yml](deploy/docker-compose.1panel.yml)（按注释改好
数据库参数与 JWT 密钥）。数据库在 1Panel「数据库」面板中提前创建，
`FORUM_DB_HOST` 填 PG 容器名（同在 `1panel-network` 网络内直连）。

**反向代理**：1Panel → 网站 → 创建网站 → 反向代理，代理地址
`127.0.0.1:40080`（安装时选择的端口）；HTTPS 在网站设置里一键签发。
后端已正确处理 `X-Forwarded-*`，无需额外配置。

## 环境变量

| 变量 | 默认 | 说明 |
|------|------|------|
| `FORUM_PORT` | `8080` | 后端监听端口 |
| `FORUM_DB_DRIVER` | `pg` | `pg` / `sqlite`（sqlite 仅本地开发） |
| `FORUM_DB_HOST/PORT/USER/PASSWORD/NAME` | - | PostgreSQL 连接信息 |
| `FORUM_DB_SSLMODE` | `disable` | `disable` / `require` |
| `FORUM_JWT_SECRET` | 空 | **生产必配**；留空则每次启动生成临时密钥（重启后所有登录失效） |
| `FORUM_JWT_EXPIRE_HOURS` | `168` | JWT 有效期（小时） |
| `FORUM_ADMIN_BOOTSTRAP` | `true` | 首个注册用户自动成为管理员（建站后建议关闭） |
| `FORUM_APP_NAME` | `麟烬论坛` | 站点名 |
| `FORUM_HTTP_PORT` | `8088` | （Compose）Nginx 对外端口 |

## 本地开发

```bash
# 后端（SQLite，免装 PG）
cd backend
FORUM_DB_DRIVER=sqlite go run ./cmd/server

# 前端（Vite 代理 /api → localhost:8080）
cd frontend
npm install
npm run dev            # http://localhost:5173
```

测试与验证：

```bash
cd backend && go test ./...        # 单元测试（config/handler/markdown）
bash scripts/smoke.sh              # API 冒烟（需先起全新 sqlite 后端）
bash scripts/xss_check.sh          # XSS 清洗端到端（自起自停）
```

## 自定义域名与 HTTPS

Compose 内的 Nginx 仅监听 80（容器内）。生产上 HTTPS 建议二选一：

1. **前置网关**（推荐）：宿主机跑 Caddy / Nginx + certbot / 云负载均衡，将 `443 → 主机:8088` 反代，证书在前置层管理；
2. **改造 web 容器**：挂载证书与 443 监听配置到 `deploy/nginx/nginx.conf`，并把 compose 端口映射改为 `443:443`。

反代层已正确传递 `X-Forwarded-Proto/For`，后端无需额外改动。

## 登录方式配置

三种登录方式，密码登录默认可用，其余按需启用：

- **TOTP 二步验证免密登录**：用户在「设置 → 二步验证」用验证器 App（Google Authenticator、Microsoft Authenticator 等）扫码或手动添加密钥（验证器中显示为「站点名 (用户名)」），启用后即可在登录页「验证码登录」页签用 6 位动态码免密登录。无需任何服务端配置。
- **GitHub / Google / Telegram OAuth**：推荐在「管理后台 → 站点设置 → 第三方登录」在线配置（页面直接给出各平台应填写的回调地址，保存即生效）；也支持环境变量方式（见 `.env.example`，后台配置优先于环境变量）。使用前先在「基本设置」填好站点对外地址。
- **注册邮箱验证**：「管理后台 → 站点设置 → 邮件服务」配置 SMTP（支持 SSL/STARTTLS，QQ/163 等使用授权码）并可发送测试邮件；打开「注册需要邮箱验证码」后，新用户注册须通过邮箱验证码校验（60 秒冷却、小时级限次、10 分钟有效）。

> 站点名称、对外地址、SMTP、OAuth 凭据均存储在数据库 settings 表中，管理后台修改实时生效；对应环境变量仅作为未配置时的回退值。

## 安全说明

- 密码策略：注册与改密强制 **≥64 字符**（≤72 字节，bcrypt 上限），页面提供基于 Web Crypto 的安全密码生成器；bcrypt 哈希存储；登录错误信息统一防止用户名枚举；封禁账号拒绝登录
- 用户内容经 gomarkdown 渲染后由 bluemonday UGC 策略清洗（`<script>`/事件属性/`javascript:` 链接全部移除，外链自动加 `rel=nofollow noopener`）；图床直链仅 http(s) 图片 URL 会被嵌入
- 内容治理：发帖/编辑/回复及投票主题/选项实时匹配管理员维护的正则审计规则（Go RE2 语法），命中即拒绝；用户举报进入管理后台审核队列，删除处理会一并结案同目标举报
- 投票：随帖创建后不可修改；每位用户仅可投一次（应用层校验 + 唯一索引兜底），多选按上限校验，截止后拒绝新投票
- 积分与加热：签到每日一次（唯一索引兜底防并发重复）；加热扣分为条件更新原子操作，余额不足直接拒绝，杜绝负余额
- 邮箱验证码：6 位随机码 10 分钟有效，同邮箱 60 秒冷却 / 每小时最多 5 封，校验错误 5 次作废，验证成功即消费不可复用
- API 统一 JWT 鉴权 + 管理员 RBAC；跨用户操作（改资料/删内容）均校验属主；同一用户对同一内容仅可举报一次（唯一索引兜底）
- Nginx 层 gzip、安全响应头、静态资源指纹长缓存；容器非 root 运行
