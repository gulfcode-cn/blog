# 项目交接：管理页认证已接入，等待第一阶段界面验收

> 更新：2026-11-09（Asia/Shanghai）。本文件只保存当前状态和下一步，不作为聊天流水账。
> 历史细节保留在 Git 历史与专题文档中；接续时先读 AGENTS.md，再核对工作区。

## 1. 阶段结论与当前任务

- **2026-11-09 最新进度：** 用户完成 POST /api/admin/logout 和 deleteAdminSession，并将校验/删除共用的长度检查与摘要计算抽为 hashSessionToken。已自行修正布尔判断取反、错误包装和日志；退出不套 requireAdmin，直接按摘要 DELETE，成功后统一清除 Cookie。Codex 仅补注释、gofmt、在现有 auth_routes_test.go 增加正式回归和同步文档，未代写核心业务。go test ./...、go vet ./... 通过：直接查询临时库确认会话删除、其他会话不变、旧 Cookie 修改被拒绝且学习项不变；无 Cookie、未知、过期、异常长度及重复退出成功，数据库关闭或 DELETE 失败返回 500、不清 Cookie、不终止进程。未写工作数据库，未验证真实管理员密码或浏览器退出。
- **2026-11-09 登录状态查询完成：** 用户实现 GET /api/admin/session，缺失/无效/过期会话统一 200 authenticated=false，有效会话 200 true，数据库故障 500 通用错误。查询不设 Cookie、不创建/续期/删除会话。用户将 no-store 放在共用 writeJSON，目前所有 JSON 接口均禁止 HTTP 缓存，公开数据以后再按需细分。Codex 仅补注释、gofmt、扩展已有 auth_routes_test.go 和文档；go test ./...、go vet ./... 通过。临时库直接核对会话数与到期时间不变，覆盖错误 Cookie/异常长度/未知/过期/数据库故障，并串联登录后 true、过期/退出后 false；受保护写接口仍拒绝未登录请求。未改工作库，未做浏览器验收。
- **2026-11-09 前端认证接入：** 用户报告从浏览器访问 5173/api/admin/session 得到预期 JSON，代理链路已由用户验证。Codex 在 feat/admin-login-ui 分支新增 StudioAuth 卡片，API 模式 /studio/progress 调用真实登录/查询/退出接口，mock 管理原型保持独立。组件挂载和窗口重新聚焦时查状态，认证失败不回退样例，密码提交后清空且不写页面存储，浏览器管理 Cookie；当前没有学习状态写入界面。npm test、npm run build 与 13 项相关浏览器用例通过，另以真实 Vue/Vite、现有 Go routes、临时 SQLite/样例密码实际验证登录 Cookie、刷新恢复、退出清除及旧 token 失效。没有读取真实密码或改工作库，临时服务已关闭。
- **当前下一步：** 用户先在现有前后端服务下打开 http://127.0.0.1:5173/studio/progress（API 模式），验收登录卡片与 Network 中的认证请求；收到反馈后再接单项状态保存，不一次叠加后续阶段。前端由 Codex 实现，核心后端继续由用户主写。密码终端输入改进、请求体/来源保护和登录限流仍待完成，不把当前联调通过当作可公网部署。此前迁移和密码初始化已完成，不重复安排。

- **2026-11-08 最新验证：** 用户报告已执行迁移 002；Codex 只读确认工作库存在与约定一致的 admin_sessions 字段，quick_check=ok，foreign_key_check 无违规。使用 SQLite backup 将工作库复制到 /tmp，只在副本中通过现有 initPassword 创建样例凭证并加载；基于当前 app.routes() 启动 httptest 的随机本地端口 HTTP 服务。真实 HTTP 客户端验证公开 GET 200、匿名修改 401、错密码 401、样例登录 200 和 Cookie 属性、Cookie jar 自动携带凭证后修改 200、公开读回仅目标项改变、过期后 401 且数据不变，以及重连数据库仍保存状态。测试前后工作库三张表的数据指纹一致，没有修改真实密码或工作数据。未运行工作目录的 main 服务、未验证真实管理员密码匹配、未操作浏览器或完成前端登录/保存联调。

- **2026-11-08 当前任务：** 用户已自行初始化第一份管理员密码；只读检查确认文件存在、权限 0600、JSON 参数及字节长度符合约定，未验证真实密码匹配。用户随后编写 migrations/002_add_admin_sessions.sql，Codex 仅补末尾换行，在已有 handlers_test.go 增加临时库迁移回归：课程与学习项响应逐值保持不变、空会话表创建成功、迁移后可创建并校验会话；go test ./... 与 go vet ./... 通过。没有向工作库执行迁移。当时待应用工作库；用户随后执行并经只读确认，见最新验证记录。后续继续本地真实登录和前端联调；密码及会话 token 不应输出到对话。

- **2026-11-08 当前阶段：** 用户修正初始化命令的输入指针、成功/失败分支、盐长度、写入错误、防覆盖、非零退出码及 defer 位置。Codex 仅 gofmt 整理格式，在已有 password_test.go 补充初始化可读可验证、0600 权限、拒绝覆盖、空密码/缺失目录测试。go test ./...、go vet ./... 通过；真实编译产物在临时目录验证成功退出 0，文件已存在/目录缺失/无输入退出 1，失败不打印成功或多余 Close 错误。没有模拟 Close 本身失败，未执行工作目录初始化或迁移。当前 fmt.Scan 会回显并按空白分词；下个小任务建议改进终端输入，再处理工作库会话表迁移。
- 测试与 SQL 布局讨论：当前仍保持 Go 同包源码/测试并排；.vscode/settings.json 仅本地折叠显示，受全局 Git ignore 排除。用户希望将来改善仓库目录浏览；先跑通登录保存，随后再集中整理包和 SQL 路径，未执行目录重构。

- **最新：2026-11-05 正式密码模块验证通过。** 用户修正相对路径并让 verifyPassword 返回 bool；仍有打印匹配结果的调试行，属于可后续删除的输出，不影响校验。Codex 仅整理 Go 格式、补充正式功能测试和文档，未代写下一阶段认证逻辑。go test ./... 与 go vet ./... 均通过；临时样例覆盖正确/错误/空密码、损坏/缺字段/未知字段/非法参数或盐长度、缺失文件、校验不改文件，临时数据库验证启动遇到缺失/非法记录返回错误。未读取真实凭证、未改工作数据库、未验证有效配置下的 HTTP 启动。
- **2026-11-06 会话创建阶段完成：** 用户完成 schema.sql 中的 admin_sessions 表定义，以及 session.go 的 createAdminSession。生成 32 字节安全随机数，编码成十六进制 token；对 token 文本计算 SHA-256，将摘要与 24 小时后的 Unix 秒数入库，返回原始 token。前轮临时数据库检查通过：两次 token 不同、摘要可查、原始 token 未入库、到期时间正确，数据库关闭时返回错误与空 token。本轮仅整理格式、同步进度并提交快照；未修改工作数据库。
- **2026-11-06 登录 handler 阶段完成：** 用户完成 handleAdminLogin 并修正成功响应的 authenticated 布尔值；Codex 按授权整理错误提前返回、统一 invalid_json/invalid_credentials/internal_error 并修正日志拼写。新增 login_handler_test.go，在临时数据库直接调用 handler：成功返回 200、Cookie 与入库摘要/有效期一致；错误密码不创建会话，非法 JSON 和数据库失败不设置 Cookie；正式 POST /api/admin/login 仍为 404。go test ./...、go vet ./... 均通过，未操作浏览器或工作数据库。
- **2026-11-07 会话校验阶段完成：** 用户修正 validateAdminSession 的 WHERE token_hash = ?、无效会话返回 false/nil，以及其他数据库错误的传播。保留用户 if/else if 组织方式，仅 gofmt 整理格式；新增 session_test.go。go test ./... 与 go vet ./... 通过：有效/未知 token（含其他有效会话存在的情况）、空/短/长 token、空表、过期/刚好到期、数据库关闭错误，以及创建后立即校验均覆盖。仅使用临时库，未改工作数据库。
- **2026-11-07 权限中间件阶段完成：** 用户完成 requireAdmin，修正 Cookie 名称、统一 unauthorized 错误码并记录数据库错误日志。Codex 仅 gofmt 整理格式、补充 middleware_test.go，未改核心逻辑。go test ./... 与 go vet ./... 通过：缺失/空/短/未知/过期 token 和错误 Cookie 名称均返回 401 且不调用 next；数据库故障返回 500 且不放行；有效会话恰好调用一次 next 并保留其响应。仅在临时库调用函数，未启动 HTTP 或操作浏览器。
- **2026-11-07 实际路由接入：** 用户在 routes() 注册 POST /api/admin/login 和受 requireAdmin 保护的 PATCH /api/learning-items/{id}/status。Codex 按授权更新旧 404 测试：登录用配置了样例密码的 app，经实际路由验证；匿名写请求预期 401。新增集成测试验证登录 Cookie → 修改 → 公开读回、重复修改、非法状态不改数据、未知/过期 token 拦截、数据库故障，以及 404/405。go test ./... 与 go vet ./... 通过；没有启动真实 HTTP 服务、操作浏览器或修改工作数据库。
- 下一步补齐本地运行配置和入口保护。2026-11-07 只读检查确认工作库还没有 admin_sessions，data/admin-password.json 不存在。新增表迁移 002 已完成，用户已应用工作库并经只读检查确认。2026-11-08 用户完成同一 Go 程序的 init-password 命令，继续采用 JSON 存储；曾讨论存入 SQLite，但未实施存储迁移。显式初始化拒绝覆盖已有文件，检查写入和 defer Close 的错误，失败退出码为 1。请求体限制、来源/CSRF 防护、登录限流及浏览器联调尚未完成。两个 GET 保持公开，登录不要求已有会话。临时密码实验继续仅保留本地。

- **课程列表和学习项的只读后端实现已完成，浏览器展开学习清单的最终验收待用户确认。** 不能因此宣称整个后端或需求文档中的 M2/M3 已完成。
- 用户报告 SQL 修改练习成功，并亲写、按审查提示修正了 `updateCourseItemStatus`。Codex 整理该函数风格并新增临时库测试。随后用户完成可写连接配置并修正 Scan 指针、PRAGMA 拼写；本次验证没有修改工作数据库。
- 用户已完成状态更新处理函数，在临时 HTTP 路由和临时数据库中验证通过；实际 routes() 已新增登录和受保护写接口，前端保存未接入；分步范围见 [设计文档第 6 节](docs/design.md#6-实现顺序与当前编码任务)。
- 先前待确认的浏览器验收仍保留：API 模式展开 CS168 后，items 请求 200、三条 JSON 与页面名称和状态一致；用户本轮确认的是 SQL 修改成功，不能代替浏览器验收。

## 2. 工作区与 Git

- 仓库：`/home/crop/blog_project`，WSL2；当前分支 `feat/admin-login-ui`，从 `feat/admin-password` 的 `2b2b06b` 创建，承载认证前端接入；后端退出提交 `08376ac`、状态查询提交 `2b2b06b`。当前分支及其父任务分支未合并、未推送，不自动合并。
- `backend/main.go` 的字段命名注释已随 cdaf48d 提交；本次纳入用户 store.go 中的缺失学习项注释。未跟踪文件以 git status 为准，不夹带无关工作。
- 数据库及日志被 `backend/.gitignore` 排除，不能提交；不要重复执行已有库的 seed 或迁移脚本。
- 已有本地提交授权；仍不自动推送、合并或部署。上一轮用户直接授权的接口修正和重构已经结束，后续核心后端恢复用户主写。

## 3. 实际实现与数据

- Go `net/http` + `database/sql` + `modernc.org/sqlite`；JSON 使用实际项目中的 `encoding/json/v2`。当前 go.mod 为 Go 1.27.3，SQLite 驱动 v1.61.0；先核对环境，不因旧印象替换库或升级依赖。
- 同一 `package main`：main 启动、models 定义数据、store 查询、handlers 路由/参数、response 输出。`application` 保存共享 `*sql.DB`；main 使用 `file:data/blog.db?mode=rw&_pragma=foreign_keys(1)` 打开现有库，每个新连接启用外键检查；启动用 Scan(&foreignKeys) 读取并记录开关。已注册登录与受保护的状态修改路由。
- `store.go` 新增更新方法：校验正整数学习项 ID 和三种状态，参数化 UPDATE，检查 Exec/RowsAffected 错误；零行返回 sql.ErrNoRows，重复设置当前状态成功。非法状态返回统一错误值 errInvalidStatus，handler 通过 errors.Is 映射为 400，不重复校验状态、不比较错误提示文字。目前仅在测试的可写临时库调用。
- `GET /api/course-editions` 返回课程数组；`GET /api/course-editions/{id}/items` 用 PathValue/Atoi 取正整数 ID，参数化查询并按 position,id 排序。非法 ID 400；不存在课程 404；存在课程无学习项 200 `[]`；内部故障 500 通用 JSON 错误。
- 命名已确定：数据库 `course_edition_id` → Go `CourseEditionID` → JSON `edition_id`。前端仍校验 `edition_id`，不要误作遗留错误全局替换。
- 2026-11-03 只读核对：course_editions 有 CS168 Spring 2025（id=1）；learning_items 有 3 条开发样例，ID 1/2/3 分别为 lecture/not_started/position=1、homework/in_progress/2、project/completed/3，均属于课程 1。
- `schema.sql` 为新库创建两张课程表和 admin_sessions 表；`seed.example.sql` 先插入课程再插入三条学习项，不可重复执行。当前 blog.db 已迁移为新列名，不要重新初始化。
- `migrations/001_rename_course_edition_id.sql` 仅对旧列名数据库执行一次。迁移保留记录、更新外键；此前临时备份为 `/tmp/blog-course-items-before-yy3k97wz`，不保证永久存在。
- 启动/测试/临时库重建命令见 [backend/README.md](backend/README.md)。Go 必须从 backend 运行 `go run .`，不能只运行 main.go；源码改变需重启。Vite 和 Go 需要两个独立运行的进程。

## 4. 前端数据链与其他功能边界

- `/learning` → WorkspaceHomeView → WorkspaceContent → CourseCard。课程区调用 useBlog.loadEditions；useWorkspaceSearch 从共享状态生成筛选结果，再传给卡片。
- 默认 mock；启动 `VITE_DATA_SOURCE=api npm run dev` 后读取真实接口（SOURCE 曾误拼成 SOURSE，现已讲清）。API 失败不回退样例。
- 展开按钮 → loadItems(course.id) → api.getItems → Vite `/api` 代理到 Go 8080 → JSON 校验 → 三类学习项和状态显示。课程列表与展开清单是两个请求；同一页面会缓存已加载结果。
- 前端启动和 API 约定见 [frontend/README.md](frontend/README.md)；最新视觉规则见 [frontend-interaction-design.md](docs/frontend-interaction-design.md)，不用已删除的 frontend-visual-direction.md。
- 前端初版已完成：主题平滑切换、头像迁移/轨道、目录与搜索、键盘交互、可拖动/最小化窗口、项目时间轴与贡献图交互。Project 数据仍为本地仓库快照，贡献图仍是明确样例，真实 GitHub 同步未完成。
- Blog/Friend 内容与课程详情仍有占位，`/studio` 为本地状态原型；没有正式管理保存、认证或发布能力。头像名 gulfcode，GitHub gulfcode-cn；Bilibili 418181563，Mail 暂定 hi@gulfcode.com。

## 5. 验证证据边界

| 日期/来源 | 已验证内容 | 不代表什么 |
| --- | --- | --- |
| 2026-10-31 用户反馈及实际请求 | API 模式课程列表经 Vite 得到 Go 的 200 JSON | 不代表学习项页面当时已接通 |
| 2026-11-01 实际执行 | `go test ./...`、`go vet ./...`、构建通过；临时库覆盖筛选/排序/JSON/空列表/400/404/500/迁移及外键 | 不代表所有浏览器或生产部署已验收 |
| 2026-11-01 实际执行 | 迁移后数据逐值一致，外键和完整性检查通过，重连确认持久化；新库 schema+seed 可重建 | 不是 Go 状态更新功能已完成 |
| 2026-11-01 实际 HTTP | 新编译 Go 读实际 blog.db，两接口 200；学习项三条通过现有前端校验函数；实际 400/404 正确 | 未自动操作浏览器展开清单；验证服务已关闭 |
| 2026-11-03 更新函数审查 | `go test ./...` 通过；新测试验证三种状态、重复更新、其他记录不变、重连持久化、非法输入、无匹配 ID、数据库关闭错误；既有测试也通过 | 不代表正式写连接、HTTP 写接口或前端保存已完成；未写工作数据库 |

本次连接配置验证：从 main.go 读取实际连接字符串，仅替换为临时库路径；两个同时占用的连接均返回 foreign_keys=1，且都拒绝无效外键插入；合法更新成功、另一个连接读到更新、失败插入未增加记录、缺失数据库被 mode=rw 拒绝。`go test ./...` 通过（缓存结果）。未启动实际 HTTP 服务或写入工作数据库。

2026-11-03 处理函数验证：新增 status_handler_test.go，使用仅测试注册的 PATCH /api/learning-items/{id}/status 路由；三种状态、重复请求、非法 ID、缺失/非法状态、错误/空/未知字段/错误类型/多值 JSON、缺失项、数据库关闭均验证响应正文和状态码。数据库可读时同时确认成功只改目标状态、失败不改数据；实际 routes() 的 PATCH 请求保持 404 且不写入。go test ./... 通过。没有启动服务或改工作数据库。

以前的前端测试与视觉记录见 Git 历史/专题文档，不将模拟 HTTP 拦截测试当作真实 Go 联调。启动端口不能假定仍在运行。

## 6. 学习进度和下一轮节奏

- 用户亲写过单行/多行数据库查询、HTTP 初稿、schema/seed；错误由提示后自行修正或在明确授权时由 Codex 修正。不要重安排完整入门实验。
- 用户已正确回答：`abc` ID 转换失败返回 400，不调用数据库；各 handler 共享数据库资源，而非每请求关闭数据库。
- 已讲解但不据此记为全部独立掌握：Query 零行不等于错误、课程存在性检查、路径参数、JSON 标签、SQL 文件与数据库区别、外键检查按连接生效、同包拆文件、方法接收者、连接池与 rows 生命周期。
- 已澄清：defer 在所在函数返回时执行；强制终止不保证执行。优雅停机属于后续工程化事项，不为此扩大当前任务。
- 用户反馈一次改动太多难以消化：以后区分必要修复和可选重构，沿一个请求讲解，每轮只安排一个小目标；不要同时重构、换目录、加接口和新业务。
- SQL 修改练习由用户报告成功；Go 更新函数由用户完成并根据提示修正错误传播、成功返回和缺失记录错误。用户已修正并完成写连接配置。处理函数也由用户完成，按提示修复响应后缺少 return、错误分类及状态码；用户主动选择复用 store 校验，已引入统一错误值并正确使用 errors.Is。用户已选择本站管理员密码登录，并明确会话和 Cookie 是知识盲区；先用现有状态更新请求讲解登录状态如何传递，随后安排密码校验小任务，不自动生成整套认证。

2026-11-04 早前已记录登录方式并讲解会话/Cookie；最新密码实验修改及验证见下条。

2026-11-04 密码实验：用户完成初稿，Codex 按授权修正保存/读取/比较后，额外添加了命令行模式并提交；用户明确反馈过度工程化且不应提交临时练习。本轮取消实验目录 Git 跟踪，文件保留本地，简化为单文件中的 createRecord 开关；移除助手附加的 README 和局部忽略文件。此前临时目录验证结果只证明实验流程，不代表正式认证已完成。以后临时教学实验保持最小且默认不提交，见 AGENTS.md。正式登录尚未实现。

## 7. 保持的需求与未决事项

- 用户确认上线目标：先完成真实 GitHub 同步，再考虑上线；不采用先以本地项目配置和贡献图占位上线的缩减建议。贡献同步成功入库、失败保留快照及访客只读需按现有需求验收。
- 单项状态为 not_started / in_progress / completed；0/0.5/1 分值已确认，总进度权重、空类别、父子计分和总体状态仍未定。单项状态更新不需要先发明总进度算法。
- 先实现本地函数与临时库验证；实际 HTTP 写接口、请求体、鉴权、前端确认/取消和错误回显应在下一阶段相应步骤设计。登录方式已确定为本站管理员密码；会话已使用 SQLite 保存摘要和 24 小时到期时间，权限中间件与实际路由已实现，本地运行配置、入口保护及浏览器联调仍待完成，不能把原型接成公开可写服务。
- 导入路线：聊天 AI 整理课程文件 → 站内预览修正并确认导入 → 后续再做站内 URL 提取。贡献图优先官方 GraphQL 每日入库，访客只读快照；仓库同步和选择另行推进。
- 需求入口 [requirements-v0.5.md](docs/requirements-v0.5.md)、技术依据 [research.md](docs/research.md)、接口设计 [design.md](docs/design.md)。不复制完整规范或把计划标成完成。
