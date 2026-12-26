# Go 后端：课程与学习清单

使用 `net/http`、`database/sql`、`modernc.org/sqlite` 和 `encoding/json/v2`，现已注册课程读取、管理员登录/退出/状态查询和受会话保护的单项状态修改路由。前端登录与单项保存已联调；数据仍是开发样例，正式运行配置和入口保护尚未完成。课程导入已实现 v1 校验、新增与重复导入主流程并通过临时库正式测试，读取错误处理与先读后写整理已完成；已加入过时标记，工作库结构已迁移，旧测试项处理、预览确认与前端导入尚未完成；总体进度计算尚未实现。

## 启动和检查

在 WSL 中从本目录运行（数据库路径相对于当前工作目录）：

```sh
cd ~/blog_project/backend
go run .
```

多个 `.go` 文件属于同一个 `package main`，需要 `go run .`，不要只运行 `go run main.go`。修改 Go 文件后需停止并重启进程。服务监听 `127.0.0.1:8080`，以 `mode=rw` 可读写打开现有 `data/blog.db`，文件不存在时报错，不会自动建表、迁移或插入样例。登录和状态修改还要求数据库已有 admin_sessions 表；不要对现有库重跑整份 schema.sql。

启动还需要本地 `data/admin-password.json`：包含 salt、hash、time、memory、threads，字节字段由 JSON 编码为 Base64；目前固定为 16 字节盐、32 字节哈希、time=2、memory=19456（KiB）、threads=1，使用 Argon2id。文件缺失或格式/参数错误时启动失败，不自动创建默认密码。开发阶段可使用本地实验生成的样例记录；已实现显式 init-password 命令，当前终端输入仍会回显且按空白分词，只用于开发样例；真实密码使用前需完成输入改进。记录不能含明文密码且已被 Git 忽略；不要提交或贴出真实凭证。路由已注册，但测试使用独立样例配置，不代表本地密码记录已初始化。

```sh
go test ./...
go vet ./...
curl -i http://127.0.0.1:8080/api/course-editions
curl -i http://127.0.0.1:8080/api/course-editions/1/items
```

前端在另一个 WSL 终端运行：

```sh
cd ~/blog_project/frontend
VITE_DATA_SOURCE=api npm run dev
```

打开 `/learning` 并展开课程清单。浏览器请求 `5173/api/...`，Vite 将其代理到 Go 的 8080；两个服务需要同时运行。

站长录入友链的 `POST /api/admin/friends` 和审核、下架、恢复、删除共用的 `PATCH /api/admin/friends/{id}` 要求有效管理员会话，并校验浏览器发送的 `Origin`。Go 启动时读取 `BLOG_ADMIN_ORIGIN`，默认允许 `http://127.0.0.1:5173`。若管理页使用其他地址，在启动 Go 时指定浏览器地址栏中的协议、主机和端口，例如 `BLOG_ADMIN_ORIGIN=http://127.0.0.1:5175 go run .`。不要带路径、末尾斜杠或使用代理转发的目标地址。来源缺失或不匹配会返回 403。

登录后用 `GET /api/admin/friends` 查看管理列表，按编号倒序排列。可用 `?status=pending` 筛选待审申请，其他可选值为 `approved`、`rejected` 和 `disabled`。省略参数可查看全部状态，空值、重复或未知状态返回 400。待审记录的 `expires_at` 为创建后 7 天，过期记录自动隐藏。其他状态的 `expires_at` 为 `null`。响应包含 `id` 和 `version`，不含待审 IP 标识或邮件通知字段。

发送 `PATCH` 时，把管理列表中的 `id` 填入路径，把读取到的 `version` 原样放入 JSON。审核、下架或恢复成功后版本加一，接口返回 200 和更新后的管理记录。

- 审核未到期的 `pending` 申请时，发送 `{"action":"approve","version":1}` 通过并发布，或发送 `{"action":"reject","version":1}` 拒绝。两种操作都会清空待审 IP 标识和下次提醒时间。
- 下架编号 7、版本为 3 的已发布友链时，向 `PATCH /api/admin/friends/7` 发送 `{"action":"disable","version":3}`，成功后状态变为 `disabled`，版本为 4。复核后向同一路径发送 `{"action":"restore","version":4}`，成功后恢复为 `approved`，版本为 5。
- 如果确认要永久删除这条已下架的记录，可在版本为 4 时选择 `{"action":"delete","version":4}`。只有 `disabled` 记录可删。提交成功返回 200 和删除前的管理记录，版本仍为 4。管理页应移除该行。重复删除或尝试恢复该编号返回 404。删除不会清理其他记录，同站有新的待审或已发布记录也不影响删除。

其他 `action` 值返回 400。记录不存在或已清理返回 404。状态或版本不匹配、待审已满 7 天但记录仍在库中，均返回 409 `friend_link_conflict`。恢复时同站已有有效待审或已发布记录则返回 409 `site_already_exists`。遇到 409 应刷新管理列表并重新核对，避免自动换成最新版本重试。

### 访客申请

`POST /api/friend-applications` 需要 [friend_links 表](../frontend/README.md#友链管理与公开展示)。请求使用 JSON，必填 `name`、`url`、`friend_url`，可选 `icon_url`。即使带管理员 Cookie，也只会创建待审申请。

在服务端配置 `BLOG_FRIEND_IP_SECRET`，将独立随机生成的 32 字节密钥编码为 64 个十六进制字符。重启时沿用同一密钥，有待审记录时更换会使同一 IP 的标识发生变化。密钥不要写入仓库、日志或前端。缺失或无效时只暂停申请，公开列表和管理接口仍可使用。

取得可信来源后，Go 在读取正文前检查最近 60 秒的请求。每个 IP 最多放行 10 次，格式错误和重复申请都计数。超限时返回 429 `rate_limited`，`Retry-After` 给出向上取整的等待秒数。被限流的请求不会延长等待时间，也不会进入数据库。

每个 Go 进程最多记录 4096 个来源的短时计数，重启后清零。请求到达时，若距上次全表清理已满一分钟，就移除最后一次放行已满 60 秒的来源。表满且有新来源请求时，一到最早可能腾出位置的时间就再检查一次。若仍满，仅新来源收到 503 `applications_unavailable`，已有来源继续使用各自的剩余额度。没有请求时不运行清理任务。

申请通过限流和校验后，写事务先清理满 7 天的待审记录。同 IP 已有待审时返回 429 `ip_pending`，其余 IP 在全站已有 3 条待审时收到 503 `applications_unavailable`。暂停申请时也返回 503。还有名额时，新申请和已有待审或已发布的同站请求都返回 202 `{"result":"received"}`。同站请求不覆盖资料、不续期、不占新名额。

Go 启动时读取 `BLOG_TRUST_PROXY`，用它决定从哪里取得申请者的 IP。

- 本地直连或使用 Vite 时，保持未设置或设为 `false`。Go 只用连接对端的地址，忽略 `X-Forwarded-For`。通过同一 Vite 代理的浏览器可能共用待审名额。
- 访客直接访问本机 Caddy，由它单层转发给 Go 时，设为 `true`。申请接口只信任直连地址为 `127.0.0.1` 的代理，要求恰好一条 `X-Forwarded-For`，内容为单个 IP。地址不可信、缺少转发头、携带端口、网卡标识或多个地址时，本次申请返回 503。IPv4 及其 IPv6 映射写法共用同一名额。
- 开关按 Go 的 `strconv.ParseBool` 解析，也可用 `1` 和 `0`。显式空值或无法解析的值会记录启动提示并暂停新申请，公开列表和站长管理仍可用。

回环地址只能说明连接来自本机。开启前要确认能直连 Go 端口的进程都可信，且 Caddy 会覆盖访客自带的转发头。若增加 CDN 或其他代理，需重新核对转发链。[公网配置片段](../deploy/Caddyfile.public)为友链增加列表 GET/HEAD 和申请 POST，实际启用与回退见[友链部署步骤](../deploy/friend-links.md)。

## 文件职责

| 文件 | 职责 |
| --- | --- |
| `main.go` | 打开并检查数据库、启动 HTTP 服务 |
| `models.go` | 课程和学习项结构体、JSON 字段映射 |
| `store.go` | 参数化 SQL、结果读取、排序与课程新增事务 |
| `course_import.go` | 课程 JSON 结构检查、文本规范化和 v1 输入校验 |
| `handlers.go` | 注册路由、解析路径 ID、选择 HTTP 状态码 |
| `request.go` | 核对管理页来源，校验本机代理转发的访客地址，检查 JSON 请求的 Content-Type 并按指定上限读取正文 |
| `friend_link.go` | 规范化和校验友链资料，生成站点标识和待审 IP 标识 |
| `response.go` | 共用 JSON 响应输出，统一设置 `Cache-Control: no-store`。已判定为 400 的输入错误可调用 `writeValidationError(w, code, err)`，仅通过 `validationDetails()` 提供可公开的字段和规则 |
| `password.go` | 加载管理员密码记录、校验密码（记录须先通过加载校验） |
| `password_test.go` | 临时记录上的密码校验和启动失败检查 |
| `session.go` | 创建、校验和删除会话；校验与删除共用 token 长度检查和摘要计算 |
| `session_test.go` | 会话匹配、到期边界和数据库错误的回归测试 |
| `middleware.go` | 检查会话后才允许调用下游 handler |
| `middleware_test.go` | 权限拦截、数据库故障和有效会话仅放行一次的检查 |
| `login_handler_test.go` | 经实际路由验证登录响应、Cookie 与失败不创建会话 |
| `auth_routes_test.go` | 登录状态查询、Cookie、受保护修改、公开读回、退出/旧 Cookie 拒绝及 404/405 的集成测试 |
| `handlers_test.go` | 临时数据库上的接口和迁移回归测试 |

`application` 保存共享的 `*sql.DB` 连接池、管理员密码记录和友链申请密钥。服务的 SQLite 连接都启用外键检查，并设置 `busy_timeout(1000)`，让短暂的锁冲突有约 1 秒的等待时间。申请写入遇到锁超时或提交失败时返回 500，不会报告队列已满或申请成功。

## 表结构、开发样例和迁移

数据库列使用 `learning_items.course_edition_id`；Go 字段为 `CourseEditionID`，JSON 保留前端约定的 `edition_id`。`position` 决定显示顺序，相同时按 `id` 排序。

空库脚本中的 `kind` 允许 `lecture`、`lab`、`homework`、`project`；Lab 是独立学习项，沿用三种状态及现有读取/单项更新逻辑，不新增实验表。工作库已通过迁移 004 更新 CHECK 约束，允许写入 Lab。

- `schema.sql`：为**空数据库**创建课程版本、课程分组、学习项和管理员会话四张表；不是升级已有库的脚本。
- `seed.example.sql`：在新建结构中先插入 CS168 样例课程，再插入三条明确标记的开发学习项；不是可重复执行的导入器。
- `migrations/001_rename_course_edition_id.sql`：仅为仍有 `edition_id` 列的旧库执行一次，保留数据重命名该列。已迁移的库不要重复执行。
- `migrations/002_add_admin_sessions.sql`：仅对已有课程表、缺少 admin_sessions 的数据库执行一次。已在临时库验证保留课程数据并支持会话创建/校验；应用到工作库前先备份，用 sqlite3 -bail 执行，不重跑整份 schema/seed。
- 数据库文件和 SQLite 日志不提交 Git；结构和样例脚本提交 Git，以便重建。

2026-11-10：空库结构已增加 `course_groups`，以及学习项的 `item_key`、`source_url`、`group_id`，详细关系见设计文档。组和学习项的稳定 key 在各自课程版本内唯一；学习项只能引用同一课程的组。旧开发样例允许 `item_key=NULL`，正式导入必须校验非空 key；无分组用 `group_id=NULL`，无资源链接用空字符串。这段是初始结构记录；2026-11-17 已通过下方 004 升级工作库，导入核心接口也已完成，前端预览确认仍待接通。

**当前工作库已完成课程外键列名迁移并有三条样例；会话表迁移 002 已由用户执行并于 2026-11-08 只读确认，不要重跑整份建表或样例脚本。** 可先查询：

```sh
sqlite3 -header -column data/blog.db 'SELECT id, course_edition_id, kind, title, status, position FROM learning_items ORDER BY position, id;'
```

如需验证全新初始化，在临时目录创建另一个数据库，不覆盖当前数据：

```sh
demo_dir=$(mktemp -d)
sqlite3 -bail "$demo_dir/blog.db" < schema.sql
sqlite3 -bail "$demo_dir/blog.db" < seed.example.sql
sqlite3 -header -column "$demo_dir/blog.db" 'SELECT * FROM learning_items;'
```

脚本中的 `PRAGMA foreign_keys = ON` 只对执行它的连接生效。Go 连接字符串使用 `_pragma=foreign_keys(1)`，由驱动为每个新连接启用外键检查；启动时读取并记录开关。已在临时库验证两个独立连接均启用并实际执行外键约束，不能依赖之前 CLI 开过开关。

## 已过时标记迁移（003）

本版本读取接口需要 `learning_items.is_outdated` 列。新库由 schema.sql 创建；已有库须先核对并执行 `migrations/003_add_learning_item_outdated.sql` **一次**。用户已执行此迁移，2026-11-17 已只读确认实际列存在，当前工作库不要重复执行；尚未升级的旧库读取新版 API 会报缺少列。

在 WSL 的 backend 目录，先停止 Go 服务并检查 `sqlite3 data/blog.db 'PRAGMA table_info(learning_items);'`。仅当表存在且缺少该列时，备份后执行：

```sh
backup_path="data/blog.before-003-$(date +%Y%m%d-%H%M%S).db"
sqlite3 -bail data/blog.db ".backup '$backup_path'"
sqlite3 -bail data/blog.db < migrations/003_add_learning_item_outdated.sql
sqlite3 -header -column data/blog.db 'SELECT id,title,status,position,is_outdated FROM learning_items ORDER BY position,id;'
sqlite3 data/blog.db 'PRAGMA foreign_key_check;'
```

旧记录默认标记为 0，ID、位置、状态不变；外键检查应无输出。此脚本只增加一个布尔列，兼容旧开发表及已有导入字段的表，**不会补齐尚未迁移的 Lab/key/链接/分组结构**。不能把执行 003 当作工作库已可正式导入课程，也不能对新建完整 schema 再执行 003。数据库和备份不提交 Git。

## 课程导入结构迁移（004）

2026-11-17 已在工作库执行并验证。**当前工作库不要再执行 003 或 004。** 备份为 `data/blog.before-004-20261117-164703-718351.db`（仅本地、0600 权限）。与备份比较确认课程、旧学习项的所有旧列、管理员会话均未改变；`quick_check` 为 `ok`，`foreign_key_check` 无违规。没有读取或修改管理员密码文件，没有导入正式课程。

[migrations/004_add_course_import_structure.sql](migrations/004_add_course_import_structure.sql) 用于已经完成 001/002/003、仍只有七列学习项且没有 `course_groups` 的旧库。它创建分组表，将学习项复制到完整的新表，再替换旧表，补齐 Lab 约束、稳定 key、资源链接和同课程分组外键。当前结构没有指向学习项的其他外键，也没有其视图、触发器或自定义索引，因此迁移保持外键开启；若自行增加过这些对象，必须先调整脚本，不能直接套用。

旧项 ID、状态、位置和过时标记原样保留。新字段为 `item_key=NULL`、`source_url=''`、`group_id=NULL`，不根据标题或位置猜测稳定 key。工作库三条测试项仍保留，**结构升级不等于旧项已配对或真实课程已导入**；其清理或映射另行确认。

以下命令仅供迁移另一份符合前提的旧库时使用，在 WSL 的 `backend/` 目录执行。先停止应用并检查结构；事务保证失败不会留下半张新表，备份用于迁移后的人工恢复需求。

```sh
sqlite3 -readonly data/blog.db 'PRAGMA table_info(learning_items);'
sqlite3 -readonly data/blog.db '.schema'
# 确认符合前提后再执行；&& 确保备份失败时不会继续迁移。
(umask 077
 backup_path="data/blog.before-004-$(date +%Y%m%d-%H%M%S-%N).db"
 sqlite3 -bail data/blog.db ".backup '$backup_path'" &&
 sqlite3 -bail data/blog.db < migrations/004_add_course_import_structure.sql)
sqlite3 -readonly data/blog.db 'PRAGMA quick_check; PRAGMA foreign_key_check;'
```

执行方式必须在首个错误处停止：独立 CLI 用 `-bail`，出错后退出连接会回滚尚未提交的事务；Go 中执行则应检查错误并显式回滚。脚本故意不用 `IF NOT EXISTS` 掩盖不符合前提的结构，重复执行会报错。不要删除数据库后重建，也不要把整份 `schema.sql` 当作迁移。

## GitHub 仓库表迁移（006）

2026-11-26 23:28（北京时间），工作库 `backend/data/blog.db` 已执行 [迁移 006](migrations/006_add_repositories.sql)。2026-11-27 只读复核时，`repository` 表有 0 行。首次管理员同步会填充仓库数据。

以下是本次执行记录，命令都在 WSL 的 `~/blog_project/backend` 目录运行。006 对同一个库只执行一次。

```sh
# 1. 迁移前查看表名、库完整性和外键。原有 6 张表，没有 repository。
sqlite3 -readonly -bail data/blog.db '.tables' 'PRAGMA integrity_check;' 'PRAGMA foreign_key_check;'

# 2. 用 SQLite 自带的 .backup 创建快照并检查备份。
set -e
umask 077
backup_path=$(mktemp data/blog.before-006-20261126-XXXXXXXX.db)
sqlite3 -readonly -bail data/blog.db ".timeout 5000" ".backup '$backup_path'"
test -s "$backup_path"
stat -c '%n %a %s' "$backup_path"
sqlite3 -readonly -bail "$backup_path" 'PRAGMA integrity_check;' 'PRAGMA foreign_key_check;'

# 3. .read 执行文件内的 SQL；mode=rw 要求工作库已存在。
sqlite3 -bail 'file:data/blog.db?mode=rw' '.timeout 5000' '.read migrations/006_add_repositories.sql'

# 4. 查看新表定义和行数，再检查整个工作库。
sqlite3 -readonly -bail data/blog.db '.tables' '.schema repository' 'SELECT count(*) FROM repository;' 'PRAGMA integrity_check;' 'PRAGMA foreign_key_check;'
```

备份文件为 `data/blog.before-006-20261126-4wS24Cu8.db`，权限 `0600`。`integrity_check` 返回 `ok`，`foreign_key_check` 返回 0 行。还将工作库的新表定义与内存中执行 `schema.sql` 得到的定义逐字比较，两者一致。

原有六张表逐表比对了建表语句和数据摘要。`.sha3sum` 让 SQLite 对表数据计算校验值，整个检查只输出表名和比对结果。

```sh
set -e
backup_path='data/blog.before-006-20261126-4wS24Cu8.db'
for table_name in admin_sessions contribution_calendar course_editions course_groups day learning_items; do
  before=$(sqlite3 -readonly -bail "$backup_path" ".schema $table_name" ".sha3sum $table_name")
  after=$(sqlite3 -readonly -bail data/blog.db ".schema $table_name" ".sha3sum $table_name")
  test "$before" = "$after"
  echo "$table_name OK"
done
```

迁移完成时六项均为 `OK`。之后正常的业务写入会改变相应表的数据摘要。

## 读取接口

- `GET /api/course-editions`：200 JSON 数组，无课程时为 `[]`。
- `GET /api/course-editions/{id}/items`：200 JSON 数组；ID 非法为 400，课程不存在为 404，已存在课程没有学习项为 200 `[]`，数据库故障为 500 通用 JSON 错误。内部错误细节只写服务端日志。

每项返回 `is_outdated` 布尔值：缺席于最近一次成功导入为 true，再次出现相同 key 时恢复 false。标记改变也计为 updated；相同文件再次导入为 unchanged。标记与 status 独立，管理员仍可编辑其学习状态；不会删除、重置或重新排列保留项。

完整字段约定见 [设计文档](../docs/design.md)。后端不回退模拟数据。

## 课程导入开发进度（2026-11-17）

2026-12-08：现有接口已接入 `/studio/import` 的新课程流程。登录后可直接选文件、预览并确认保存。相同来源的网页更新仍待差异预览。[操作指南](../docs/course-import-guide.md#5-通过-ssh-隧道导入线上课程)

管理员保护的 `POST /api/course-imports` 接收课程 JSON 正文，限制 1 MiB，依次解析结构、规范化文本、校验内容，然后在一个事务中新增或更新课程、分组和学习项。成功返回 `{"import":"created"}`、`{"import":"updated"}` 或 `{"import":"unchanged"}`。具体状态码和错误字段见 [设计文档](../docs/design.md#课程导入校验与新增接口2026-11-12)；输入格式仍以 [AI 规范](../docs/course-import-ai-spec.md) 为准，风格约定见 [代码风格](../docs/coding-style.md)。

本阶段行为测试使用临时库。工作库结构已迁移，但旧 CS168 三条测试项仍无稳定 key，同课程重导入会被明确拒绝；应先另行确认旧测试项处理方式。前端 `/studio/import` 尚未连接此接口，不要向现有测试课程直接试导入或重跑 schema.sql。重复导入按 source_url 和课程内 key 合并，保留已有 ID/学习状态，新增项为未开始；输入 position 决定匹配项和新增项的顺序，缺失旧项保留。读取错误处理及旧 NULL key 拒绝提示已完成；缺失旧项保留原 position 并标记已过时，再出现时解除标记。旧测试项处理、预览确认和前端接入是后续任务。review_notes 只用于输入核对，目前不写入数据库。

## 认证开发进度

2026-11-10 前端保存接入：管理页为 **http://127.0.0.1:5173/studio/progress**（API 模式）。登录后下方选择课程、调整单项并点击保存，调用现有 PATCH 接口；没有新增或修改核心 Go 实现。真实浏览器经 Vite 连接当前 Go routes，使用新建临时 SQLite/样例密码验证撤销不写入、保存 200、公开读回、刷新保留、退出后修改 401；关闭并重新连接数据库后目标状态保留，其他条目不变。没有读取真实密码或操作工作库，工作环境保存效果待用户验收。操作及 Network 检查见 [前端说明](../frontend/README.md#管理员入口与状态保存)。

2026-11-09 前端认证接入：API 模式 `/studio/progress` 已调用登录、状态查询与退出接口。真实浏览器经独立 Vite 代理连接当前 Go routes 的临时服务，使用新建临时 SQLite 和样例密码验证 Cookie 自动保存/清除、刷新恢复和退出后旧 token 失效；没有读取真实密码或操作工作库。用户随后已报告实际登录成功；此阶段尚未提供学习状态编辑，最新保存进度见上条。

2026-11-09：用户完成 `GET /api/admin/session`，有效会话返回 200 和 authenticated=true，缺失/无效/过期会话返回 200 和 authenticated=false，数据库故障为 500；不会创建、续期或清除会话。writeJSON 当前对所有 JSON 响应统一设置 no-store，包括公开课程接口；以后需要公开数据 HTTP 缓存时再细分。实际路由的临时库回归验证状态分支、响应头、查询不改会话、登录/过期/退出前后的状态变化及受保护写接口仍返回 401，go test ./... 与 go vet ./... 通过。契约见 [设计文档](../docs/design.md#登录状态查询2026-11-09)；此后端验证阶段尚未接前端，未启动浏览器或改工作数据库；后续联调见上方最新记录。

2026-11-09：用户完成 `POST /api/admin/logout`，删除当前数据库会话后清除浏览器 Cookie；没有 Cookie、未知或过期会话及重复退出均可成功，不要求先通过 requireAdmin。数据库失败返回通用 500 并记录日志。接口契约见 [设计文档](../docs/design.md#退出登录2026-11-09)。新增回归直接查询临时数据库确认删除，验证其他会话不变、旧 Cookie 无法继续修改、Cookie 清除属性及删除故障。`go test ./...` 和 `go vet ./...` 通过；未修改工作数据库，未做浏览器退出验收。

2026-11-07：实际 routes() 已注册 POST /api/admin/login 和 PATCH /api/learning-items/{id}/status；后者由 requireAdmin 保护，两个 GET 仍公开。登录响应为 authenticated 布尔值及会话 Cookie。临时数据库集成测试验证登录 → 携带 Cookie 修改 → 公开读回；缺失、未知或过期会话均不能修改，数据库故障返回通用 500。无匹配路径由 ServeMux 返回 404，方法不匹配返回 405。

仓库 Go 测试不启动工作目录的 main 服务，也不初始化或迁移工作库；上述真实浏览器验证另启动隔离的临时 HTTP 服务。2026-11-08 用户已自行初始化密码文件，只读检查确认存在、权限为 0600、记录格式符合约定；用户随后报告登录成功，Codex 未读取真实密码。会话表迁移 002 已提供且临时库验证通过，工作库已由用户执行迁移并于 2026-11-08 只读确认。密码输入不回显、请求体限制、来源/CSRF 防护和登录限流仍待完成。当前 Secure=false 仅对应本地 HTTP，正式 HTTPS 部署需启用 Secure。

## 开发阶段密码初始化

从 backend 目录执行 `go run . init-password`，交互输入一个不含空白的开发样例密码。需要 data 目录已经存在；该分支不连接数据库、不启动服务器。当前使用 fmt.Scan，会回显输入且按空白分词；真实密码输入方式尚未完成。

命令使用 16 字节随机盐和现有 Argon2id 参数，JSON 记录写入 data/admin-password.json。通过 O_CREATE|O_EXCL 拒绝覆盖已有文件，权限为 0600；打开失败不注册关闭操作，写入/关闭失败返回失败。编译后的程序成功退出码为 0，读取输入或初始化失败为 1。写入中途失败可能留下不完整文件，当前不会自动删除或覆盖它。测试只创建临时样例，不生成实际管理员密码。

2026-11-08 迁移后验证：工作库 quick_check 为 ok、外键检查无违规。复制工作库到临时目录，使用样例凭证与随机本地端口的 HTTP 测试服务器，验证公开读取、登录、客户端自动携带 Cookie、受保护修改、读回、过期拒绝和重连持久化全部通过。工作库数据未变化。此证据不代表真实管理员密码匹配或浏览器登录/前端保存已验收，也不是工作目录 main 服务的启动验收。
