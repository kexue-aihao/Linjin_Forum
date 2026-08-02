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

## 服务器部署指南（1Panel 一键部署，推荐）

论坛以单容器镜像 `ghcr.io/kexue-aihao/linjin-forum`（amd64/arm64）交付：前端静态资源已内置，
数据全部存于外部 PostgreSQL —— **论坛容器完全无状态，随时删除重建都不丢数据**。
整个部署链路：`1Panel（Docker 环境）→ PostgreSQL 容器 → 论坛容器 → 反向代理域名`。

### 第 0 步：准备服务器与 1Panel

一台 Linux 服务器（1C2G 起步即可），安装 [1Panel 面板](https://1panel.cn/docs/installation/online_installation/)：

```bash
curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh
```

装好后进入面板：**应用商店 → 安装 `OpenResty`（建站反代用）和 `PostgreSQL`（数据库）**。

### 第 1 步：配置 PostgreSQL 数据库（重要）

论坛的所有数据都存在 PG 里，这一步是整个部署的核心。要点：

1. **安装**：应用商店安装 PostgreSQL（16/17/18 均可），端口保持默认 `5432`，
   「端口外部访问」**不需要**勾选（论坛容器走内部网络连接，不暴露公网更安全）。
2. **网络原理**：1Panel 安装的所有应用都挂在 `1panel-network` 这个 Docker 网络里，
   容器之间用「容器名」互相访问。用 `docker ps` 可以看到 PG 容器名形如
   `1Panel-postgresql-xxxx` —— 论坛的 `FORUM_DB_HOST` 填的就是它。
   ⚠️ 不要填 `127.0.0.1` 或 `localhost`（容器内的 localhost 是容器自己，连不上 PG）。
3. **建库建用户**：三选一
   - **推荐**：什么都不用做 —— 第 2 步的一键脚本会自动创建用户 `linjin_forum`、
     数据库 `linjin_forum` 并生成随机密码；
   - 面板手动建：1Panel → 数据库 → 创建数据库（名称/用户/密码自定），
     **「访问权限」务必选「所有人」或包含容器网段**（默认仅本机会拒绝论坛容器的连接）；
   - 命令行手动建：
     ```bash
     docker exec -it $(docker ps --format '{{.Names}}' | grep -i postgresql | head -1) \
       psql -U postgres -c "CREATE USER linjin_forum WITH PASSWORD '你的强密码'; \
                            CREATE DATABASE linjin_forum OWNER linjin_forum;"
     ```
4. **表结构零维护**：论坛启动时自动建表/迁移（GORM AutoMigrate），升级版本也会自动补新表新列，
   无需手动执行任何 SQL。
5. **备份**：1Panel → 数据库 → 对应库 → 备份（支持定时）；或手动导出：
   ```bash
   PG=$(docker ps --format '{{.Names}}' | grep -i postgresql | head -1)
   docker exec "$PG" pg_dump -U linjin_forum linjin_forum > linjin_forum_$(date +%F).sql
   ```
6. **可视化管理（可选）**：应用商店装 pgAdmin4。登录邮箱/密码在容器环境变量里
   （`docker inspect <pgadmin容器名> | grep PGADMIN`）；添加服务器时
   Host 填 **PG 容器名**、用户名密码填数据库用户的（不是 pgAdmin 的登录账号）。

### 第 2 步：一键部署论坛（自动建库 + 随机密码）

SSH 到服务器，整段粘贴执行（幂等脚本：**首次执行是安装，之后重复执行就是升级**）：

```bash
PG=$(docker ps --format '{{.Names}}' | grep -i postgresql | head -1)
PGPASS=$(docker inspect "$PG" --format '{{range .Config.Env}}{{println .}}{{end}}' | grep '^POSTGRES_PASSWORD=' | cut -d= -f2-)
PGUSER=$(docker inspect "$PG" --format '{{range .Config.Env}}{{println .}}{{end}}' | grep '^POSTGRES_USER=' | cut -d= -f2-); PGUSER=${PGUSER:-postgres}
DBPASS=$(tr -dc 'A-Za-z0-9' </dev/urandom | head -c 32)
JWT=$(tr -dc 'A-Za-z0-9' </dev/urandom | head -c 48)
psql_run() { docker exec -e PGPASSWORD="$PGPASS" "$PG" psql -U "$PGUSER" "$@"; }
psql_run -tc "SELECT 1 FROM pg_roles WHERE rolname='linjin_forum'" | grep -q 1 || psql_run -c "CREATE USER linjin_forum"
psql_run -c "ALTER USER linjin_forum WITH PASSWORD '$DBPASS'"
psql_run -tc "SELECT 1 FROM pg_database WHERE datname='linjin_forum'" | grep -q 1 || psql_run -c "CREATE DATABASE linjin_forum OWNER linjin_forum"
docker pull ghcr.io/kexue-aihao/linjin-forum:latest
docker rm -f linjin-forum 2>/dev/null || true
docker run -d --name linjin-forum --restart always --network 1panel-network -p 40080:8080 \
  -e FORUM_DB_HOST="$PG" \
  -e FORUM_DB_USER=linjin_forum \
  -e FORUM_DB_PASSWORD="$DBPASS" \
  -e FORUM_DB_NAME=linjin_forum \
  -e FORUM_JWT_SECRET="$JWT" \
  ghcr.io/kexue-aihao/linjin-forum:latest
echo "部署完成！浏览器访问 http://<服务器IP>:40080"
```

脚本做了什么：自动找到 PG 容器 → 建用户/建库（已存在则跳过）→ 重置为新随机密码 →
拉最新镜像 → 以无状态容器启动论坛。首个注册的账号自动成为管理员。

验证：`curl http://127.0.0.1:40080/api/health` 返回 `"db":"ok"` 即部署成功；
异常时用 `docker logs linjin-forum` 查看原因（最常见是数据库连不上：检查 `FORUM_DB_HOST`
是否为 PG 容器名、两个容器是否同在 `1panel-network`）。

> 每次执行脚本都会轮换 JWT 密钥与数据库密码（更安全），副作用是所有用户需要重新登录。

### 第 3 步：反向代理建站（域名 + HTTPS）

1. 域名解析：在 DNS 服务商处把 `bbs.你的域名.com` A 记录指向服务器 IP
2. 1Panel → 网站 → 创建网站 → **反向代理**：
   - 主域名：`bbs.你的域名.com`
   - 代理地址：`127.0.0.1:40080`
3. HTTPS：网站 → 对应站点 → HTTPS → Let's Encrypt 一键申请并开启「自动续签」
4. 部署完成后进管理后台 → 站点设置 → 基本设置，把「站点对外地址」填成
   `https://bbs.你的域名.com`（第三方登录回调和邮件链接都靠它拼接）

后端已正确处理 `X-Forwarded-Proto/For`（1Panel 反代模板默认传递），无需额外配置。
不用 1Panel 的话，任意 Nginx 挂上这段即可：

```nginx
server {
    listen 80;
    server_name bbs.example.com;
    location / {
        proxy_pass http://127.0.0.1:40080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 升级到新版本

重新执行第 2 步的一键脚本即可（拉取 `latest` 镜像重建容器，数据库自动迁移，数据不丢）。

### 其他部署方式

- **1Panel 本地应用包**（应用商店一键安装 + 面板数据库联动）：
  `cp -r deploy/1panel/linjin-forum /opt/1panel/resource/apps/local/`，然后
  应用商店 → 本地应用 → 麟烬论坛 → 安装，表单里选择面板已装的 PostgreSQL，
  **1Panel 自动建库建用户**。详见 [deploy/1panel/linjin-forum/README.md](deploy/1panel/linjin-forum/README.md)。
- **1Panel 容器编排**：容器 → 编排 → 粘贴
  [deploy/docker-compose.1panel.yml](deploy/docker-compose.1panel.yml)（按注释改数据库参数与 JWT）。
- **纯 Docker Compose（自带 PG，适合无面板服务器）**：
  ```bash
  git clone https://github.com/kexue-aihao/Linjin_Forum.git && cd Linjin_Forum
  cp .env.example .env    # 编辑：FORUM_JWT_SECRET 与数据库密码必改
  docker compose -f deploy/docker-compose.yml --env-file .env up -d --build
  # 访问 http://<主机>:8088；数据在 pgdata 卷；升级：git pull 后重新 up -d --build
  ```
  该方式 HTTPS 建议在前置网关（宿主机 Nginx/Caddy 或云负载均衡）终结证书后反代到 8088。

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
| `FORUM_APP_NAME` | `麟烬论坛` | 站点名（后台「站点设置」可改，优先于此值） |
| `FORUM_EXTERNAL_URL` | 空 | 站点对外地址（OAuth 回调用；推荐改在后台配置） |
| `FORUM_HTTP_PORT` | `8088` | （Compose）Nginx 对外端口 |

> SMTP 邮件、注册邮箱验证、GitHub/Google/Telegram OAuth 凭据**没有必配环境变量**——
> 全部在「管理后台 → 站点设置」中在线配置（存数据库，改完即时生效）。
> OAuth 的环境变量版本见 `.env.example`，仅作为后台未配置时的回退。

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

## 登录方式配置

三种登录方式，密码登录默认可用，其余按需启用：

- **TOTP 二步验证免密登录**：用户在「设置 → 二步验证」用验证器 App（Google Authenticator、Microsoft Authenticator 等）扫码或手动添加密钥（验证器中显示为「站点名 (用户名)」），启用后即可在登录页「验证码登录」页签用 6 位动态码免密登录。无需任何服务端配置。
- **GitHub / Google / Telegram OAuth**：推荐在「管理后台 → 站点设置 → 第三方登录」在线配置（页面直接给出各平台应填写的回调地址，保存即生效）；也支持环境变量方式（见 `.env.example`，后台配置优先于环境变量）。使用前先在「基本设置」填好站点对外地址。
- **注册邮箱验证**：「管理后台 → 站点设置 → 邮件服务」配置 SMTP（支持 SSL/STARTTLS，QQ/163 等使用授权码）并可发送测试邮件；打开「注册需要邮箱验证码」后，新用户注册须通过邮箱验证码校验（60 秒冷却、小时级限次、10 分钟有效）。

> 站点名称、对外地址、SMTP、OAuth 凭据均存储在数据库 settings 表中，管理后台修改实时生效；对应环境变量仅作为未配置时的回退值。

## API 接口

论坛全部功能都通过 REST API 提供（前端页面调用的就是同一套接口），可直接用脚本 / 程序管理站点。

**约定**

- 基础路径：`http(s)://<站点地址>/api`，请求与响应均为 JSON（UTF-8）
- 成功响应：`{"data": ...}`（列表接口为 `{"data":{"items":[...],"total":N,"page":N,"page_size":N}}`）
- 失败响应：HTTP 4xx/5xx + `{"error":"人类可读的错误信息"}`
- 鉴权：登录接口返回 `token`，之后请求头带 `Authorization: Bearer <token>`（默认有效期 168 小时）
- 管理接口：需要 `role=admin` 的账号 token；分页参数 `page`（默认 1）、`page_size`（默认 20，上限 100）

**快速上手：API 管理站点**

```bash
# 1. 登录拿 token
TOKEN=$(curl -s -X POST https://bbs.example.com/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<密码>"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["token"])')

# 2. 调管理接口：改站点名 + 查看待处理举报数
curl -s -X PUT https://bbs.example.com/api/admin/settings \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"site_name":"新论坛名"}'
curl -s https://bbs.example.com/api/admin/stats -H "Authorization: Bearer $TOKEN"
```

**公开接口（无需登录）**

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查（含数据库状态，可接监控） |
| GET | `/site` | 站点信息：名称 / 可用登录方式 / 是否开启邮箱验证 |
| POST | `/auth/register` | 注册 `{username,email,password,email_code?}` |
| POST | `/auth/login` | 密码登录 `{username,password}` → `{token,user}` |
| POST | `/auth/login-totp` | TOTP 免密登录 `{username,code}` |
| POST | `/auth/email-code` | 发送注册邮箱验证码 `{email}`（需后台开启邮箱验证） |
| GET | `/auth/oauth/:provider` | OAuth 授权跳转（`github` / `google`） |
| POST | `/auth/oauth/telegram` | Telegram 登录组件回调 |
| GET | `/boards` · `/boards/:id` | 版块列表 / 详情 |
| GET | `/threads` | 帖子列表 `?page&page_size&board_id&tag&sort=latest\|hot` |
| GET | `/threads/:id` | 帖子详情（含投票；带 token 时含个人投票状态） |
| GET | `/posts/threads/:id` | 楼层（回复）分页列表 |
| GET | `/likes/status` | 点赞状态 `?target_type=thread\|post&target_id` |
| GET | `/search` | 全文搜索 `?q&page` |
| GET | `/tags` | 标签列表 |
| GET | `/users/:id` · `/users/:id/threads` · `/users/:id/posts` | 用户主页 / 其主题 / 其回复 |

**用户接口（需登录 token）**

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/auth/me` | 当前用户信息（含积分、TOTP 状态） |
| POST | `/threads` | 发帖 `{board_id,title,content,tags[],poll?}`，poll：`{question,options[],max_choices,duration_days}` |
| PUT / DELETE | `/threads/:id` | 编辑 / 删除帖子（作者或管理员） |
| POST | `/threads/:id/vote` | 投票 `{option_ids[]}`（一人一次） |
| POST | `/threads/:id/heat` | 加热 `{points}`（消耗积分，1 分 = 1 热度） |
| POST | `/posts/threads/:id` | 回帖 `{content,parent_id}`（`parent_id=0` 为直接回帖） |
| DELETE | `/posts/:id` | 删除回复（作者或管理员） |
| POST | `/likes/toggle` | 点赞/取消 `{target_type,target_id}` |
| POST | `/me/checkin` | 每日签到（随机 1-10 积分，每天一次） |
| GET | `/me/checkin/status` | 签到状态与积分余额 |
| PUT | `/me/profile` · `/me/password` | 修改资料 / 密码 |
| POST | `/me/totp/setup` · `/confirm` · `/disable` | 绑定 / 启用 / 关闭二步验证 |
| GET | `/notifications` · `/notifications/unread-count` | 通知列表 / 未读数 |
| POST | `/notifications/read` | 标记已读 `{ids[]}` 或 `{all:true}` |
| GET | `/messages/conversations` · `/messages/with/:id` · `/messages/unread-count` | 私信会话 / 历史 / 未读 |
| POST | `/messages/to/:id` | 发送私信 `{content}` |
| POST | `/reports` | 举报 `{target_type,target_id,reason}` |

**管理接口（需管理员 token）**

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/stats` | 仪表盘统计（用户/帖子/今日新增/待处理举报） |
| GET / PUT | `/admin/settings` | 读取 / 更新站点设置（站点名、对外地址、SMTP、邮箱验证开关、OAuth 凭据；PUT 为部分更新，只传要改的键） |
| POST | `/admin/settings/test-mail` | 用当前 SMTP 配置发送测试邮件 `{to}` |
| POST / PUT / DELETE | `/admin/boards` · `/admin/boards/:id` | 版块管理 |
| POST | `/admin/threads/:id/pin` | 置顶 `{value:bool}` |
| POST | `/admin/threads/:id/essence` | 精华 `{value:bool}` |
| POST | `/admin/threads/:id/feature` | 官方收录 `{value:bool}` |
| POST | `/admin/threads/:id/lock` | 锁定 `{locked:bool}` |
| GET | `/admin/users` | 用户列表 `?page&q`（用户名/昵称搜索） |
| POST | `/admin/users/:id/status` | 封禁/解封 `{status:"active"\|"banned"}` |
| POST | `/admin/users/:id/role` | 设置角色 `{role:"user"\|"admin"}` |
| GET | `/admin/posts` | 最新回复列表（内容审核）`?page&q` |
| DELETE | `/admin/tags/:id` | 删除标签（连带解除帖子关联） |
| GET / POST | `/admin/audit-rules` | 审计规则列表 / 新建 `{pattern,note,enabled}`（Go RE2 正则） |
| PUT / DELETE | `/admin/audit-rules/:id` | 更新 / 删除审计规则 |
| GET | `/admin/reports` | 举报列表 `?page&status=pending\|resolved\|dismissed\|all` |
| POST | `/admin/reports/:id/resolve` | 处理举报 `{action:"dismiss"\|"delete"}`（delete 会删除目标内容并结案同目标举报） |

## 安全说明

- 密码策略：注册与改密强制 **≥64 字符**（≤72 字节，bcrypt 上限），页面提供基于 Web Crypto 的安全密码生成器；bcrypt 哈希存储；登录错误信息统一防止用户名枚举；封禁账号拒绝登录
- 用户内容经 gomarkdown 渲染后由 bluemonday UGC 策略清洗（`<script>`/事件属性/`javascript:` 链接全部移除，外链自动加 `rel=nofollow noopener`）；图床直链仅 http(s) 图片 URL 会被嵌入
- 内容治理：发帖/编辑/回复及投票主题/选项实时匹配管理员维护的正则审计规则（Go RE2 语法），命中即拒绝；用户举报进入管理后台审核队列，删除处理会一并结案同目标举报
- 投票：随帖创建后不可修改；每位用户仅可投一次（应用层校验 + 唯一索引兜底），多选按上限校验，截止后拒绝新投票
- 积分与加热：签到每日一次（唯一索引兜底防并发重复）；加热扣分为条件更新原子操作，余额不足直接拒绝，杜绝负余额
- 邮箱验证码：6 位随机码 10 分钟有效，同邮箱 60 秒冷却 / 每小时最多 5 封，校验错误 5 次作废，验证成功即消费不可复用
- API 统一 JWT 鉴权 + 管理员 RBAC；跨用户操作（改资料/删内容）均校验属主；同一用户对同一内容仅可举报一次（唯一索引兜底）
- Nginx 层 gzip、安全响应头、静态资源指纹长缓存；容器非 root 运行
