# Gulfcode 项目交接

> 更新于 2026-12-26（Asia/Shanghai）。接续时先读 AGENTS.md，再核对实际仓库。

## 当前状态

**2026-12-26，已下架友链的永久删除已在本地接通，尚未部署。** 开发者在原管理接口增加了 `delete`，Codex 审查时修正了读回、提交和同站误拦截。删除成功返回[删除前的记录](backend/README.md#启动和检查)。[管理页](frontend/README.md#友链管理与公开展示)只在已下架记录旁显示删除按钮，确认区展示编号和完整主页。前端核对响应中的原版本及站点，按编号移除该行，不自动重试删除。站主负责部署，之后再处理推送。

前端单测、API 和样例模式构建通过。Chromium 使用 API 构建产物、本机 Go 和临时 SQLite 验证了两个同名站点只删除所选旧地址、刷新后新地址仍公开，以及两个管理标签页对已删除记录和旧版本分别收到 404、409。已查看中英文、明暗主题和窄屏截图，未访问线上库。

后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 验证了删除旧地址后新地址仍公开、重复删除返回 404、旧版本返回 409。存储层另测了提交失败回滚。两个先读后写的事务曾争抢写锁，现仅在同一服务进程内串行执行恢复与删除。临时库并发重复删除、删除与恢复各测 75 轮，每轮仅一次成功。

**2026-12-25，桌面端 Friend 水面已纳入 0.5.1（`beed080`）。** `feat/friend-ascii-water` 采用确认的第五版[交互设计](docs/frontend-interaction-design.md#friend-桌面端)。手机和无悬停能力的触屏设备保持原卡片列表。沿用公开友链接口，后端、数据库和申请流程未变。

前端 3 组单测、API 模式构建和默认单进程 104 项 Chromium 测试通过。另用本地 Go、临时 SQLite 和 Vue 验证单站点、8 个站点、搜索和目录定位。390 px 宽、同一条友链和相同主题下，友链内容区截图与 `master`（`44b7e1b`）逐字节相同。浏览器测试用本地图标和拦截的外链目标核对新标签页行为。

**2026-12-23，友链 0.5.0 已上线，公网验收通过。** 站主在 ECS 完成备份，确认迁移 007 的校验结果，从 0.4.0 切换至 0.5.0（`22cea96`），验证 Go 回环请求依次返回 200、400、503，启用新 Caddy 配置并确认服务运行。线上库已执行 007，后续发布跳过该迁移。保留 0.4.0 和原配置供[回退](deploy/friend-links.md#回退)。

Codex 从公网读到 `22cea96-api`。友链列表 GET 返回 200 和 `[]`，HEAD 返回 200。申请接口 POST 空对象返回 400 `invalid_input`，GET 返回 404。`/api/admin/friends`、`/api/admin/session`、`/studio/friends` 的公网 GET 均返回 404。Chromium 验证了桌面和 390 像素宽的申请窗口、2 门课程、首门课程的 30 个学习项、3 个仓库和贡献图。从宽屏缩窄时展开的侧栏会遮挡申请按钮，收起后可操作。窄屏首次加载默认收起。

下一步由站主通过 [WSL 隧道](docs/course-import-guide.md#5-通过-ssh-隧道导入线上课程)登录私有 `/studio/friends`，核对待审列表。邮件提醒暂缓，需在申请满 7 天前手动审核。未在正式库创建测试申请，首次真实申请时再核对待审隐藏和审核结果。贡献图快照时间为 2026-12-23 14:30:13（北京时间），早于 Go 重启，新 GitHub 令牌仍待下一次同步验证。

## 友链开发与发布预演

友链开发已开始。开发者在 [新库结构](backend/schema.sql) 和 [增量迁移 007](backend/migrations/007_add_friend_links.sql) 中加入了 `friend_links` 和两个部分唯一索引。已有 `repository` 的库只需要新增友链结构。Codex 补了[建库和迁移测试](backend/friend_links_migration_test.go)。临时库验证两条路径的结构一致，原有 7 张表的样例数据和外键检查正常。公开查询 SQL 只返回已发布记录，下架后重连仍不可见。后端测试和 `go vet` 通过。

开发者写了 `publicFriendLink` 和公开读取方法初稿。Codex 在审查时修正了 SQL 子句顺序、状态拼写、倒序、`Scan` 对应关系和遍历结束后的错误检查，补充了[读取测试](backend/store_test.go)。临时 SQLite 验证了空列表、状态筛选、排序、图标可空、下架后重连、缺表及遍历中断。另行检查了 JSON 编码，后端测试和 `go vet` 通过。

2026-12-16，开发者接通了 [GET /api/friends](backend/handlers.go)。Codex 补了服务端错误日志和[接口测试](backend/handlers_test.go)，读取失败时保留 500，响应统一为 `{"error":"internal_error"}`。临时 SQLite 和本机 HTTP 实测空列表、四种状态中只公开已发布站点的三个字段、下架后重连、HEAD 无正文、POST 返回 405。缺表时仅服务端记录了一次具体错误。后端测试和 `go vet` 通过。

站长录入的[存储方法](backend/store.go)已通过临时库测试。开发者拆分站长录入和共用插入，Codex 修正了 SQL 参数、Unix 秒和事务归属。外层 `adminInsertFriendLink` 检查提交结果，内层 `insertFriendLink` 只执行写入，三个邮件字段使用默认值。用预先给定的 `siteKey` 调用存储方法后，本机 `GET /api/friends` 能读回原始主页。已测同键冲突不覆盖、外层回滚和提交失败。后端测试和 `go vet` 通过。

开发者将友链输入规范化和校验交给 Codex。[输入处理](backend/friend_link.go)和[测试](backend/friend_link_test.go)已完成。站长用 `readFriendLinkInput(w, r)`，访客用 `readFriendApplication(w, r)` 额外要求友链页。两者都限制正文、严格解析 JSON、校验四个字段并根据主页生成 `SiteKey`，不会访问站外。用模拟请求读入资料后，直接调用站长存储方法写入临时 SQLite，本机 HTTP 实测 `GET /api/friends` 保留原始跳转地址。中文域名换用对应的 ASCII 写法重复录入时，原记录不变。后端测试、`go vet` 和模块校验通过。

2026-12-18，开发者接入 [POST /api/admin/friends](backend/handlers.go)，复用 `requireAdmin`、输入校验和站长存储方法，并把输入出错后的 `return` 移到了 `switch` 外。Codex 补了[管理页来源配置](backend/README.md)、这条路由的来源校验、错误响应、日志和[测试](backend/handlers_test.go)，新增成功改为 201。临时 SQLite 和本机 HTTP 实测登录、默认来源和自定义端口、401/403/400/413/415 均未写入、201 后公开读回以及缺表返回 500。后端测试和 `go vet` 通过。

开发者在 [adminInsertFriendLink](backend/store.go) 的事务内先清理满 7 天的待审记录，再用 `SELECT EXISTS` 检查同站冲突。Codex 修正了存储错误被同名局部变量遮蔽导致的空日志，统一冲突错误码并补充测试。临时 SQLite 和本机 HTTP 实测，已发布或有效待审的同站录入返回 409 `site_already_exists`，过期待审、已拒绝或已下架的同站可新建并返回 201。缺表返回 500，服务端记录一次具体错误。[存储测试](backend/store_test.go)验证了到期前 1 秒、恰好满 7 天和插入失败时的回滚。当前遇到冲突会回滚本次对其他过期待审记录的清理。后端测试和 `go vet` 通过。

开发者接通了带会话校验的 [GET /api/admin/friends](backend/handlers.go)，把 `newFriendLink` 移到存储层。Codex 修正了图标与友链页的读取顺序，让管理响应排除 IP 标识，补上编号、版本、待审截止时间和状态筛选。未传 `status` 时按编号倒序返回所有可见记录，传入时只接受一个有效状态。满 7 天的待审记录仅在查询时隐藏。另把站长写入的 `defer tx.Rollback()` 恢复到事务开启后，解决冲突返回时连接未释放的问题。临时 SQLite 和本机 HTTP 验证了权限、筛选、字段、缺表错误和公开列表。[存储测试](backend/store_test.go)验证到期边界和读取不删除。后端测试和 `go vet` 通过。

2026-12-19，开发者写了下架路由、事务、按原状态和版本更新以及受影响行数判断。Codex 修正了 SQL 拼写，按[接口约定](backend/README.md)校验操作、版本、来源和请求正文，在同一事务内读回管理记录并区分 404 和 409，补了[路由测试](backend/handlers_test.go)。后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 实测两次读到版本 1，下架后版本为 2，公开列表隐藏该项。测试中用 SQL 模拟恢复到版本 3，旧版本 1 仍被拒绝，刷新后用版本 3 下架得到版本 4。已讲解版本校验，下一步可由开发者在恢复操作中练习。

友链录入和下架现共用 [readJSONBody](backend/request.go)，由调用方传入 8 KiB 上限并解析 JSON。其他接口保持原有读取规则。后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 实测两条路由均接受 8192 字节的合法正文，8193 字节返回 413，媒体类型错误返回 415，JSON 语法错误返回 400。

开发者写了[恢复友链的存储方法](backend/store.go)并提取过期清理。Codex 修正了表名，复用同站检查以覆盖待审和已发布两种冲突。先核对目标状态和版本，再清理过期申请，避免将仍存在的错误状态误判为缺少记录。清理随站长录入或恢复事务提交，待审按创建时间满 7 天，已拒绝暂按初稿的更新时间满 30 天。[存储测试](backend/store_test.go)覆盖了冲突、过期边界和重连读回。后端测试和 `go vet` 通过。临时 SQLite 实测更新失败会回滚清理。本机 HTTP 录入、下架后，直接调用存储方法恢复到版本 3，管理和公开接口均可读回。

2026-12-20，Codex 将下架和恢复共用的条件更新、行数检查和读回提取为 [updateFriendLinkStatus](backend/store.go)，事务仍由调用方管理。[下架测试](backend/handlers_test.go)改用恢复存储方法。后端测试和 `go vet` 通过。临时库实测同一事务内下架再恢复后可以整体回滚，本机 HTTP 验证恢复后公开列表可见，旧版本下架返回 409。

开发者在 [PATCH /api/admin/friends/{id}](backend/handlers.go) 合并了下架和恢复，按 `action` 分发。Codex 清理了两个旧处理函数，修正动作提示和日志，更新了[路由测试](backend/handlers_test.go)。后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 实测同一路径下架再恢复，版本从 1 变为 2、3，重连后公开列表先隐藏再显示。状态或版本冲突和同站冲突分别返回 409 `friend_link_conflict` 与 409 `site_already_exists`。旧试验路径 `/api/admin/friends/restore/{id}` 返回 404。

2026-12-20，Codex 接通了 [Vue 友链管理和公开展示](frontend/README.md#友链管理与公开展示)。`/studio/friends` 复用管理员会话，支持文字预览、直接发布、状态筛选、下架和恢复。`/friend` 的卡片、计数、目录和搜索共用公开列表。前端单测、API 模式构建、94 项 Chromium 测试通过。另用 Chromium 经 Vite 访问真实 Go 和临时 SQLite，验证登录、发布、下架、恢复、退出、两标签页旧版本冲突和重复录入，重连查到版本 3。用临时数据补齐另外三种状态，实测同站待审时恢复返回 409，访客看不到未发布记录。已查看桌面和手机宽度截图，界面体验待开发者确认。

课程导入和友链共用 [writeValidationError](backend/response.go) 输出 400，只有实现 `validationDetails()` 的错误才提供字段和规则。访客申请读取失败可直接调用 `writeFriendLinkInputError`，保留 413 和 415。开发者正在编写申请处理和存储函数，本次用 Go 的 `-overlay` 隔离这两处未完成的草稿。其余代码通过后端测试和 `go vet`，临时 SQLite 与本机 HTTP 验证了已注册接口的错误响应。

所有待审申请都需站长审核。`preparedFriendLink` 只保留校验后的资料和站点标识。管理页已有主页和友链页原始地址，若要提示主机名差异，可在审核时比较。隔离上述草稿后，后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 实测站长可录入跨主机友链页，非法地址返回 400，待审样例仅管理列表可见。

友链写入改用结构体嵌入。`preparedFriendLink` 嵌入 `friendLinkImport`，可以直接读取 `link.FriendURL`。`newFriendLink` 嵌入 `preparedFriendLink`，站长录入直接传入 `link`，资料和 `SiteKey` 一起传递。访客申请仍由开发者编写。隔离两处草稿后，后端测试和 `go vet` 通过。本机 HTTP 与临时 SQLite 实测站长录入返回 201，同站重复录入返回 409，管理和公开列表字段保持不变。

2026-12-22，开发者完成了[访客申请](backend/README.md#访客申请)的直连 IP 规范化、HMAC、计数和同站去重。Codex 审查时修正了无效密钥的处理和公开错误码，复现并发写锁冲突后为共享 SQLite 连接池设置 1000 毫秒锁等待。后端测试、`go vet` 和[申请竞态测试](backend/friend_application_test.go)通过。临时 SQLite 和真实本机 HTTP 验证了无效密钥只暂停申请、重启后同 IP 仍受限和到期释放。并发争最后一个名额、同 IP 投不同站和不同 IP 投同站各测 10 轮，均只新增一条记录。持续锁忙返回 500，没有误报成功。

2026-12-22，开发者把下架、通过、拒绝合并到同一套带版本的更新逻辑，恢复保留同站检查。Codex 审查时补上事务提交，统一用 Unix 秒判断审核期限，移除审核前的清理。后端测试和 `go vet` 通过。临时 SQLite 和本机 HTTP 验证了审核后释放 IP 名额、过期未清理返回 409、已清理返回 404、提交失败保持待审。并发通过和拒绝同一版本共测 10 轮，每轮仅一次成功。

2026-12-22，Codex 接通了 [Vue 访客申请和私有审核](frontend/README.md#友链管理与公开展示)。`/friend` 的申请窗口支持复制本站资料、校验输入、保留失败草稿和打开 Mail。`/studio/friends` 显示待审数量、截止时间和跨主机提示，通过与拒绝都需确认。前端单测、两种模式构建和 100 项 Chromium 测试通过。另用 API 构建产物、真实 Go 和临时 SQLite 验证申请、同 IP 限制、同站去重、满队列、通过与拒绝、两个标签页旧版本冲突及过期拒绝更新。切回访客页只看得到通过的站点。已检查桌面和手机布局，视觉体验待开发者确认。

2026-12-22，开发者为访客申请加入[本机单层代理开关](backend/README.md#访客申请)。Codex 修正了 `BLOG_TRUST_PROXY=false` 仍开启信任的问题，补齐地址校验和[回归测试](backend/friend_application_test.go)。后端测试、`go vet` 和相关竞态测试通过。用七种配置启动 Go 验证了开关取值和配置错误只暂停新申请。临时 SQLite 联调中，直连和 Vite 模式忽略自带转发头。通过本机临时 Caddy 用两个不同回环地址依次申请，再由第一个地址重试，分别返回 202、202、429，重连读到两个不同的待审 IP 标识。ECS 代理链仍待上线前核对。

2026-12-22，开发者给[访客申请](backend/friend_link.go)加入了每个 IP 最近 60 秒最多放行 10 次的限流逻辑。Codex 修正了首次写入未初始化的 map、循环删除越界、固定等待秒数、正文校验早于限流和写完 429 仍入库的问题。临时 SQLite 和真实本机 HTTP 验证超限只返回一段 JSON、带 `Retry-After` 且不写库。直连、Vite、临时 Caddy 各并发发送 40 次同来源无效 JSON，各有 10 次返回 400、30 次返回 429。

开发者确认由 Codex 补齐[限流表容量和回收](backend/README.md#访客申请)。每个进程最多记录 4096 个来源，随请求回收闲置满 60 秒的来源。表满后保留已有计数，仅新来源收到 503。后端测试、`go vet`、10 轮[限流竞态测试](backend/friend_application_test.go)、前端单测、API 构建和 7 项友链浏览器测试通过。本机 Caddy 联调中，4095 个来源入表后再由 40 个新来源争最后一个位置，1 次 202、39 次 503，重连临时 SQLite 后仅 1 条待审记录。Chromium 以 375 像素宽度访问构建产物，真实满表响应显示服务繁忙，保留草稿且不自动重发。

2026-12-22，开发者决定暂缓邮件提醒，先部署友链。**站主操作 ECS，Codex 负责本地预演、打包和分步指导。** 发布前从公网读到 `752509f-api`，`GET /api/friends` 为 404。上次只读检查开发库有 `repository`，尚无 `friend_links`。开发库与线上库的迁移状态分开核对。

本地发布预演已通过。用 [release.sh 的 --local 选项](deploy/release.sh)打包，在 0.4.0 临时样例库备份、迁移 007 后通过安装器切换前后端。手动启动临时 Go 进程，未重启系统服务。[公网片段](deploy/Caddyfile.public)和[预演配置](deploy/Caddyfile.rehearsal)仅额外放行列表 GET/HEAD 和申请 POST。回环 Caddy 与真实 Go 验证了原有四条查询、管理路径隔离、来源区分、限流、停用申请和重启后待审名额。Chromium 用 390 像素宽度提交，私有 Vite 登录审核后公开可见。回退旧 Go 和访问规则后保留 3 条友链，原 7 张表样例不变。后端测试、go vet、友链竞态测试、23 项前端单测与 100 项 Chromium 测试通过。邮件关闭期间需在 7 天内手动审核。过期记录仍随相关写事务清理，独立定时清理暂缓。

## 上一版公网发布

站主已完成新版上线，本阶段告一段落。2026-12-12 从公网读取 `/release-id.txt` 得到 `752509f-api`。该提交在 `3cc77c4` 基础上增加了服务端安装脚本和部署说明，两次提交的前后端源码相同。合并后的源码已通过 Go 测试、`go vet`、前端单测、API 模式构建和 87 项 Chromium 测试。下次发布可从[构建、上传与安装步骤](deploy/README.md#从-wsl-构建打包并上传)接续。

公网 Chromium 实测 Learning 的两门课程显示 0% 和 93%，展开第一门课可见 30 个资源链接。Project 默认从 2026 年 1 月 1 日显示至当日，切换到 2025 年后可查看完整日历年。公开仓库接口返回 3 个仓库，`/studio` 和 `/api/admin/session` 均返回 404。

本次公开贡献快照覆盖 2025-10-17 至 2026-12-11，最后同步时间为北京时间 12 月 11 日 14:28:44。仅凭这份快照无法确认新版首次全量同步是否完成。本次 SSH 会话未通过公钥认证，未独立核对 ECS 的 `current` 目标和 systemd 单元。下次例行运维可查看全量同步与每周备份的执行记录。以下为历史记录。

## 公网首发与运维练习

**ECS 私有入口曾验收 `0.2.0`。** 该发布的前端为 `f85c8d6`，Go 为 `d85c289`，上一版 `0.1.0` 保留。Caddy 返回正确版本标识，四个访客 API 和五个页面通过 HTTP 验收。通过 SSH 隧道实测新版四个插画交互、30 条真实学习项和 3 个仓库。Go 监听回环 `8080`，Caddy 私有入口监听回环 `18082`，该入口的 `/studio`、`/api/admin/session` 均返回 404。两项 systemd 服务均运行且已启用开机启动。

**手动备份、独立副本恢复和 ECS 外副本已验收（站主反馈）。** 实测 `/var/lib/gulfcode` 为 `root:root 0755`，其下 `data/` 和 `backups/` 均为 `gulfcode:gulfcode 0700`。Go 以 `gulfcode:gulfcode` 运行，`UMask=0077`，沙箱只放行 `data/` 写入。目录内普通文件的权限由站主核对。生产库沿用 `DELETE`，出现读写锁竞争后再用副本评估 WAL，并核对 Go 驱动和运维 CLI 的 SQLite 版本。独立副本的 `.restore` 命令耗时约 0.013 秒，完整性检查通过，站主随后确认恢复完成。站主另将一份正式快照下载到工作电脑的 WSL 家目录，确认 SHA-256、数据库完整性和外键检查均通过。[首发与运维待办](deploy/README.md#公网首发与运维待办)

**阶段 2 单次备份及退出清理已通过 WSL 临时库验证。** `deploy/backup-sqlite.sh` 接收源库和备份根目录，只读生成临时快照，验证后才改名为带 UTC 时间和随机后缀的正式归档。站主已亲自跑通正常备份，并用无效 SQLite 文件复现清理前的临时目录残留。脚本现通过 Bash 退出处理清理本次临时目录。实测复制、校验和归档出错时均清理临时目录，保留原退出码和旧备份。模拟清理失败时会额外记录错误。

**ECS 正式库已通过 systemd 手动备份（站主操作，日志确认）。** `gulfcode-backup.service` 先用恢复副本演练，坏库测试由 systemd 记录 `status=1/FAILURE`。切到 `/var/lib/gulfcode/data/blog.db` 后，12 月 6 日 22:22 的日志确认脚本在 `/var/lib/gulfcode/backups/` 发布了正式快照，单次服务正常退出。站主确认已生效的配置为 `ProtectSystem=strict` 和 `ReadWritePaths=/var/lib/gulfcode/backups`，且 `NeedDaemonReload=no`。

**每周备份 timer 已通过 WSL 静态校验，ECS 下次触发时间已核对（站主反馈）。** 站主选定 `Asia/Shanghai` 每周日 04:00，`deploy/gulfcode-backup.timer` 通过同名 service 触发备份，并用 `Persistent=true` 补触发错过的计划。已用 `systemd-analyze calendar` 核对三个连续触发时间，并以临时的同名 oneshot service 通过 `systemd-analyze verify`。ECS 的 `NEXT` 与计划一致，首次自动触发和保留规则待验收。

**ECS 受控重启验收已通过（站主反馈）。** 重启后 SSH 可重新登录，Go、Caddy 和备份 timer 自动恢复。下次备份时间符合计划，私有 Caddy 入口返回原有课程数据。首次按计划触发的备份待核对日志。

**`gulfcode.cn` 的 ICP 和公安备案已通过（站主提供结果）。** 前端显示备案站名「代码海湾」和两个备案链接。API 模式构建、2 项单测和 80 项 Chromium 测试通过。公网 Caddy 片段为 `deploy/Caddyfile.public`，本地合并草稿通过静态校验，并用回环环境验证访客只读白名单、管理路由拒绝和 `www` 跳转。

**2026-12-08 首次接入公网时发现 `0.2.1` 使用了样例构建。** 两个域名的 A 记录和受信任的 HTTPS 通过，五个访客入口可访问，四个公开接口返回数据库数据，管理页、会话查询及无凭据的无效学习项写入探测均返回 `404`。但 `release-id.txt` 为 `32f9a41` 时，浏览器仍看到样例标记且未发出课程请求。线上 HTML 与后来生成的 WSL 样例构建一致，与之前打包的 API 构建不同。

**公网首发 `0.2.2` 已通过技术验收。** 站主切换到校验过的 `32f9a41-api` 前端包。公网版本号已核对，HTTP 返回 `308`，`www` 用 `301` 跳到主域名且保留路径和参数，管理页和会话接口仍返回 `404`。用 1440 和 390 像素 Chromium 访问公网，确认备案页脚可见，浏览器请求真实 API 并显示 1 门课程、30 条学习项、3 个仓库和已有贡献快照。待记录独立访客试用反馈，并另行验收 GitHub 自动同步。[首发切换](deploy/README.md#gulfcodecn-首发切换)

**公网 `0.3.0` 已验收课程资源链接。** 切换 `current` 后，Go 因新发布目录中的后端软链接命名错误而返回 `203/EXEC`，公网课程 API 返回 502。站主改正链接并确认服务为 `active`。随后从公网用 Chromium 确认 Learning 加载 `f3e9d71` 的 API 模式前端资源，CS 61B 接口返回 200，57 项资源链接均渲染，点击 Lab 在新标签页打开对应地址，公网 `/studio/import` 仍为 404。以后启动 Go 前，用 `readlink -e /opt/gulfcode/current/gulfcode` 确认目标存在，再以服务账号检查执行权限。

**新课程导入已接入本机 API 模式的 Studio。** 密码重设由站主在 ECS 完成。需要新增课程时，使用 SSH 隧道和本机 Vite 打开 `/studio/import`，登录后直接选择任意本机目录里的 v1 JSON。先看浏览器预览，再由现有 Go 接口校验、保存。确认时查询最新课程列表，已存在同来源 URL 时停止提交，网页更新待接入服务端差异预览。站主的课程文件由站主确认后导入。[网页导入步骤](docs/course-import-guide.md#5-通过-ssh-隧道导入线上课程)

在 WSL 用 API 构建和真实 Go 对临时 SQLite 导入了站主的 CS 61B Spring 2021 文件。已核对选择文件不提交、确认后写入一门课与 57 项「未开始」，以及 Learning 刷新后读回。Go 测试、前端单测和 API 构建均通过，83 项 Chromium 测试通过。此次联调的写入仅发生在临时库。

后续修复文件窗口关闭时的竞态。浏览器重新获得焦点后会检查会话，文件预览独立读取并滚到课程标题，提交按钮等待会话检查完成。修复前后用延迟会话响应复现并验证，用 CS 61B 文件在 390 像素视口核对 57 项预览。8 项 Studio 浏览器测试、前端单测和 API 构建通过。

**Learning 清单已接入学习项资源链接。** 现有 Go 清单接口从 SQLite 返回 `source_url`，有有效 HTTP(S) 地址的标题在新标签页打开资源。目录和搜索先在清单定位并聚焦标题，空地址或旧版接口缺字段时显示普通文本。以 CS 61B 清单导入临时 SQLite，核对 57 项的接口地址与文件一致，在 390 像素 Chromium 验证 Lab 和 Project 跳转目标。Go 测试、前端单测和 API 构建通过，21 项相关 Chromium 回归通过。上线需同时发布前端和 Go 二进制，沿用已迁移的数据库。

**2026-12-10 接入 Learning 总体进度。** 站主确认当前学习项等权，已过时项保留在清单但不计分。`GET /api/course-editions` 按课程实时汇总百分比与状态，无当前项时返回 `progress: null`。卡片折叠时已有概览，Studio 成功保存后再次进入 Learning 会重新读取。使用临时 SQLite、实际 Go 和 API 构建在桌面与 390 px Chromium 验证 0%、93%、空清单以及保存后 100%。上线需同时更新 Go 和前端，沿用现有数据库。 [接口约定](docs/design.md#get-apicourse-editions)

**2026-12-10 排查贡献图。** 贡献 API 与匿名 GitHub 资料页在 2026-01-01 至 2026-12-10 的 344 天逐日一致，合计 103。站主怀疑截图中多出来的贡献来自私有仓库，可用登录和匿名视图中的同一天进一步核对。

临时 SQLite 和模拟 GitHub 复现了独立的同步缺陷。旧日期从零变为三次贡献时，下一轮只从 `covered_through` 开始查询，结果仍为零。显式重新查询该日期后入库为三次。后续已采用每日全量复核，详见[同步约定](docs/design.md#get-apigithubcontributions)。

## Sol 6.2 从这里开始

**访客插画 v2.3 已接入。** 首页等深线支持探测、落针和撤针，CS168 地球支持投影旋转和快甩惯性，Blog 手记支持翻封面，Friend 支持双岛回声。交互状态留在 Vue。预览使用 `VITE_DATA_SOURCE=mock npm run dev -- --port 5193`。操作和实装截图见[访客插画记录](docs/frontend-interaction-design.md#v23-访客插画)。

2026-12-11 修复了地球在指针采样稀疏时丢失快甩惯性的问题。Chromium 回归用同一组移动和松手时间复现了旧版停住、新版继续转动的差异，并单独检查切换主题后聚焦地球、按 Home 回到西经 34°。原先那次 Home 超时的原因仍未确认。[地球手势回归](frontend/tests/browser/workspace-illustrations.spec.js)

已在 Chromium 跑通四个离线样稿。API 模式生产构建、2 项前端单测和 79 项 Chromium 回归均通过。实装检查覆盖桌面、390 px 触屏和 320 px 布局、快拖后截停、连续触发、切页、深浅主题和减少动态效果。320 px 手机模拟中，纵滑首页插画可滚动，纵滑地球不改变角度。读屏反馈通过浏览器无障碍树核对。

**访客页面 v2.1 已实现，待站主先看首页头像。** 本地分支 `feat/workspace-v2` 沿用原像素头像和逐字展开的姓名。先对照[桌面首页](docs/references/workspace-v2-desktop-home.png)、[手机首页](docs/references/workspace-v2-mobile-home.png)和[Command](docs/references/workspace-v2-desktop-command.png)。在 `frontend/` 运行 `VITE_DATA_SOURCE=mock npm run dev -- --port 5175` 可亲手试轨道停转、Mail 和 About。栏目改动与深浅色规范见[访客设计记录](docs/frontend-interaction-design.md#v21-访客页面)。

v2.1 的 API 构建在本机通过原 Go 服务读取工作库。浏览器核对了课程、学习项、公开仓库与贡献快照四个 GET，均返回 200。库中 CS168 有三条开发学习项，公开仓库列表为空，贡献图使用已保存的快照。预览里的三个仓库来自 mock 模式。

前端单测和 API 模式生产构建通过，完整 Chromium 回归 74 项通过。用例覆盖手机点击圆点透明区域、键盘与鼠标各自聚焦、减少动态效果、浮窗回焦，以及 Project 和 Learning 深浅切换的中间帧。

**2026-12-01 ECS 发布组合与 Go 服务隔离已验收。** ECS 的 `current` 指向 `releases/0.1.0`，后端链接解析到 `builds/backend/d85c289/gulfcode`。站主完成 sudo 确认后，[加固配置](deploy/gulfcode.service.d/20-hardening.conf)已生效，远端文件与仓库校验和一致。`systemd-analyze security gulfcode.service` 从 `9.2 UNSAFE` 降到 `5.8 MEDIUM`。核对了实际进程的权限上限与默认文件权限，以及服务视角下 `/opt/gulfcode` 只读、`/var/lib/gulfcode/data` 可读写。以服务账号在同一挂载空间内用独立临时 SQLite 库验证了写入与读回。经 Caddy 的 `/project`、`/learning` 和课程 JSON 接口均返回 200。

**2026-11-28 ECS 私有预演已运行。** 站主确认前端效果，选用 SSH 别名 `server`，域名与备案就绪前先走 SSH 隧道。站主调整 SSH 防火墙来源并解锁本机密钥后，已连接 Fedora 44 x86-64 ECS。预演包和便携 Caddy 经 `scp` 上传到独立目录 `~/gulfcode-rehearsal.eEFJ0Z`，两份校验和均匹配。Go 和 Caddy 以当前账户启动，分别监听服务器 `127.0.0.1:8080` 和 `127.0.0.1:18081`，日志及 PID 文件在该目录中。复连后确认仍运行，预演目录权限为 0700，库文件和独立管理员密码摘要为 0600。

WSL 本地 SSH 隧道仅转发 `127.0.0.1:18081`。Chromium 经隧道核对了三个 GitHub 项目、CS168 的 30 个学习项和贡献快照，四个公开接口返回 200，管理入口和写接口返回 404。Windows 回环请求也实测得到 200。服务器的公网网站端口与系统服务未改动。等待站主查看，正式域名和公网发布后续处理。[私有预演说明](deploy/README.md)

**2026-11-28 本地真实接口验收。** `5175` 是美术样例。`5173` 以 `VITE_DATA_SOURCE=api` 代理到 Go 的 `8080`，读取 `backend/data/blog.db`。四个公开 GET 均返回 200，并通过 Chromium 核对界面。工作库有 47 条非零贡献日记录，覆盖至 2026-11-24。仓库表为空，Project 显示空状态。Learning 正常读出 CS168 Spring 2025 的三条旧开发样例，均无稳定 key。工作库只做了公开读取，启动时跳过贡献后台同步。

另在临时 SQLite 通过现有管理接口导入 [CS168 清单](docs/courses/cs168-spring-2025.json)，验证新增和重复导入结果。从 GitHub 实际同步了五个公开仓库，在临时库勾选此前美术预览使用的三个仓库。`5176` 的 API 预览与本地 API 构建产物均通过 Chromium 检查，涵盖节点、README 链接、27 节课与 3 个项目的显示和热力图的日期提示。所有导入项为初始状态，仅用于验收。`go test ./...`、`go vet ./...`、`npm test` 和 `VITE_DATA_SOURCE=api npm run build` 均通过。等待站主查看，并确定发布时的课程与仓库内容。

**2026-11-27 Project 第一轮反馈已处理。** 站主取消了标题旁的装饰图形、节点两侧的双弧和局部水线高光。时间轴和贡献图共用一块玻璃，项目名的字重高于创建日期。鼠标悬停或键盘聚焦时节点仍会放大，点击后详情窗等节点完成第一次回弹再打开。系统开启减少动态效果时，激活节点立即打开详情。侧栏等区域的亮暗过渡统一为 420ms，后续造型等站主提供设计。

本机预览以 `VITE_DATA_SOURCE=mock npm run dev -- --port 5175` 启动，在 `/project` 可看到三个样例项目。按 Tab 进入节点，用方向键或 `h/l` 选择，按 Enter 或点击节点打开详情。

第一轮预览通过前端单测、API 模式构建和 67 项 Chromium 回归。另实测亮暗切换时节点位置一致，详情打开前可见下沉和回弹，关闭详情后焦点回到节点。也检查了减少动态效果、单项目、390px 窄屏和回弹期间由侧栏打开另一项目。

反馈修订通过前端单测、API 模式构建和 68 项 Chromium 回归。同步过渡用例检查了侧栏、玻璃、文字、水线、节点、贡献格和底栏等 12 处的时长、缓动及中间色。

Learning 反馈补修了课程卡片、学习清单、状态标签及课程详情的亮暗过渡。它们沿用工作台的 420ms 缓动。样例预览位于同一服务的 `/learning`，可展开 CS168 清单后切换主题观察。前端单测及 API 构建通过，21 项相关 Chromium 用例分批通过，Learning 与 Project 的中间帧检查各连续通过两次。

站主提供的 [初音点阵画](frontend/src/assets/sidebar-braille.txt) 放在共用侧栏的目录末尾、路径标记上方。按原稿加大了点阵行高。桌面有空位时靠底部显示，目录较长时随侧栏向下滚动即可看到。移动抽屉布局隐藏点阵画，亮暗颜色沿用工作台的过渡节奏。

侧栏把手按站主提供的动效故事板调整，随抽屉在搜索框右端与主面板路径前双向移动。可在 `/project` 看展开、收起和再次展开的效果，设计见 [侧栏抽屉](docs/frontend-interaction-design.md#43-侧栏抽屉收放)。

### 首轮设计依据

站主希望在上线前，让人更容易从界面认出他喜欢初音未来，同时保留 gulf code 个人博客的极简气质。美术预览沿用 `feat/github-repositories` 上的功能基线 `aa5ec69`。仓库管理和公开时间轴已经联通 Go，基线通过了真实 GitHub 同步、SQLite 重启读回和 67 项浏览器回归。

**站主已经确认的偏好**

- 以初音苍绿 `#39C5BB` 为主色，黑白支撑明暗，紫色用于时间卡等少量细节。喜欢 VS Code 式的圆角透明玻璃分区、清晰的主次和克制的光效。当前方案使用纯色背景与玻璃层次。
- 流畅度优先。头像从首页迁移到左上，底栏持续可见，亮暗切换柔和。鼠标悬停和键盘选中应给出同等清楚的反馈。Project 节点按下会回弹，水下贡献图可以响应涟漪；拖动或缩放时间线时，头像大小与贡献格位置保持稳定。减少动态效果时也能看清选中项。完整约定见[视觉与交互设计](docs/frontend-interaction-design.md)。
- 站主希望逐阶段看效果、亲自给审美反馈。角色立绘、标志或具体装饰图形均待他选定；现阶段已经确定的是增强初音辨识度。

**第一轮的原始建议**

先做 `/project`。当前单项目画面里，栏目标题和下方贡献区很容易先被看到，仓库名与日期都偏小。可以让项目名更醒目，日期收成次要一行，并调整首个节点与头像的距离。水面和贡献区可试用同一块玻璃，悬停或键盘聚焦时，只点亮选中节点附近的一段青绿水线。若想让初音元素比配色更直观，可另试一个小细节，例如让节点旁两笔收尖的曲线呼应双马尾轮廓。这个图形仅是探索方向。

第一阶段建议用同一个项目做亮、暗两张对照，再用多个节点检验名字是否拥挤，附一个可操作的本地预览让站主亲手试回弹。等他确认辨识度、亮度和动效节奏，再考虑延伸到首页及管理页。可直接对照[本轮之前的单项目实图](docs/references/project-before-miku-polish.png)和[早期深色构图](docs/references/workspace-two-project-dark.png)。前一张使用联调临时库，贡献图显示首次同步前的空状态。

**复现和改动入口**

- WSL 中运行 `cd ~/blog_project/frontend`，再运行 `VITE_DATA_SOURCE=mock npm run dev`，在终端打印的地址打开 `/project`。这里有三个本地仓库节点和样例贡献图，适合比较配色与密度。需要单节点、空列表或真实接口验收时可用浏览器测试数据或临时 SQLite。真实管理入口是 `/studio/projects`。工作库的对外展示选择由站主决定。[联调说明](frontend/README.md#仓库管理与访客联调)
- 看[主题与玻璃配色](frontend/src/styles/workspace.css)、[水线和节点](frontend/src/components/ProjectTimeline.vue)、[节点标签与焦点样式](frontend/src/styles/workspace-interactions.css)。时间轴和热力图通过 [WorkspaceContent.vue](frontend/src/components/WorkspaceContent.vue) 传递点击位置。热力图的格子与光圈见[贡献图组件](frontend/src/components/WorkspaceContributions.vue)和[对应样式](frontend/src/styles/workspace-contributions.css)。
- 用户的布局草图在原 WSL 的 `/mnt/c/Users/25633/Desktop/web design.fig`，其中 `project page_02` 给出热力图位置。换工作区时可先用上面的仓库内参考图。回归入口为[时间轴交互测试](frontend/tests/browser/workspace-interactions.spec.js)、[贡献图测试](frontend/tests/browser/workspace-contributions.spec.js)和[仓库联调测试](frontend/tests/browser/studio-repositories.spec.js)。

## 1. 当前阶段和下一步

- **2026-12-10 贡献图新增年份选择。** Project 默认显示本年 1 月 1 日至 UTC 今天，通过桌面右侧或手机顶部按钮查看完整往年。前端一次读取访客快照，切换时按年份更新格子和合计。用线上公开历史快照回放，桌面双主题与 390 px 手机均显示年份选择，2026 年合计 103，2025 年已同步范围合计 1。 [交互设计](docs/frontend-interaction-design.md#16-2026-10-27-project-水下贡献图)
- **2026-12-10 贡献图改为每日全量复核。** 站主选定从 `2025-10-17` 开始按月重查历史。所有批次拉取成功后在同一事务中更新逐日记录、覆盖范围和 `synced_at`，失败按原间隔从头重试。临时 SQLite 与模拟 GitHub 验证全量 14 批、6 月旧记录从 2 更新为 3 并由访客接口返回、贡献归零、失败保留旧快照。后端测试、`go vet` 与 Linux amd64 构建通过。待部署后验收首次真实全量同步。 [同步约定](docs/design.md#get-apigithubcontributions)
- **2026-11-27 仓库管理与公开 Project 前端。** API 模式的 `/studio/projects` 登录后读取候选仓库，可手动同步及逐项勾选。每次写操作后重新读取勾选状态，响应丢失也只重读。公开 `/project` 的时间轴、目录、搜索及详情共享访客列表，README 正文在 GitHub 阅读。入口与 Network 观察方法见 [前端 README](frontend/README.md#仓库管理与访客联调)。工作库的首次同步和实际展示选择留给站主。
- **2026-11-27 管理员仓库列表。** 开发者完成按账号查询与受会话保护的路由，Codex 修正返回结构的 JSON 字段和遍历错误的传递。管理端现在可以读取全部候选及其 `selected` 状态。临时 SQLite 和本机 HTTP 验证了未登录返回 401，勾选第二个仓库后管理端仍看到两个，访客看到的从一个变为两个。后端测试和 go vet 通过。下一步是把管理页的列表、同步和勾选操作接入现有接口，并让 Project 时间轴读取访客列表。工作库首次仓库同步仍待执行。
- **2026-11-27 复核工作库迁移 006。** 已在 11 月 26 日 23:28 备份并升级本地数据库，新增空表 `repository`。建表定义与新库一致，原有六张表的结构与数据校验值均与备份相同；库完整性和外键检查通过。备份位置和实际命令见 [后端迁移记录](backend/README.md#github-仓库表迁移006)。首次同步与管理端全部候选仓库查询仍待完成。
- **2026-11-26 仓库勾选。** 管理员可经 PATCH 切换本站账号的仓库展示状态。Codex 修正更新 SQL、ID 校验及错误映射。真实本机 HTTP 与临时 SQLite 验证勾选后访客列表出现、取消后消失、两个并发成功切换回到原状态。后端测试和 go vet 通过。管理员查询全部可选仓库与前端勾选接入仍待完成。
- **2026-11-26 管理员仓库同步。** 开发者将完整抓取与事务保存串联，并新增 POST 路由。Codex 接入会话校验，修正失败响应并保护并发同步的写入顺序。真实 HTTP 请求以测试会话调用同步，匿名读取 GitHub 后写入临时 SQLite 共 5 个仓库，首次同步选中 0 个。已验证访客 401、成功 200、抓取或保存失败 500 并保留旧数据、重叠请求保留较新列表；后端测试和 go vet 通过。工作库只读检查仍缺 `repository` 表，本地使用同步前需迁移 006。管理页按钮与仓库勾选持久化仍待接入。
- **2026-11-26 仓库访客接口。** 开发者接入 `GET /api/github/repositories/gulfcode-cn`，Codex 统一了读取失败的错误码与日志。临时 SQLite 与本机 HTTP 请求验证了选中仓库、空列表及缺表故障，路由回归测试覆盖账号与勾选过滤，后端测试与 go vet 通过。管理端同步及 Project 前端接入仍待完成。
- **2026-11-26 已勾选仓库查询。** `readGitHubRepositories(login)` 按账号读取已勾选的仓库，无记录时返回空切片。开发者补上 SQL 账号条件，Codex 移除了函数入口写死账号的判断。临时 SQLite 验证账号隔离、空列表、字段映射和读取异常，后端测试与 go vet 均通过。下一步由访客 HTTP handler 指定博客账号并返回查询结果。
- **2026-11-26 仓库存储。** 开发者完成 `saveRepositories`，按 GitHub ID 更新仓库并保留勾选，在同一事务中清理该账号已从完整公开列表中消失的仓库。006 在临时 SQLite 库验证，与新建库表结构一致。专项复测覆盖改名、时间戳、空列表、读取错误、写入回滚及提交失败。隔离未完成的读取函数和路由草稿后，存储提交的后端测试及 go vet 通过。本轮仅在临时库执行 006。下一步完成访客查询，只返回指定账号已勾选的仓库；抓取与保存的调用、只读接口和前端接入仍待完成。
- **2026-11-25 公开仓库读取。** 在开发者写的单页请求和仓库结构体基础上，Codex 按授权接入分页。`fetchGithubRepositories` 沿 GitHub 的 `rel="next"` 链接读取所有页，任意一页失败即返回错误和 nil。8 项受控用例覆盖空列表、100/101 个仓库、分页失败及异常链接；完整后端测试与 go vet 通过。本轮真实匿名请求返回 HTTP 403，限额剩余 0。下一步是把完整列表写入 SQLite，并保留管理员独立维护的勾选状态。
- **2026-11-24 首次真实同步已验证。** 开发者在 Project 页看到了真实热力图。只读核对工作库：`gulfcode-cn` 的覆盖范围为 2025-10-17 至 2026-11-24，最后同步于北京时间 2026-11-24 23:36:09；页面显示窗口 2025-11-25 至 2026-11-24 的数据库合计为 102，与截图一致。下一步是读取公开仓库列表，并为项目时间轴接入管理员选中的仓库。
- **2026-11-24 工作库已迁移 005。** 已备份到 `backend/data/blog.before-005-20261124-232452-mlfo9fiy.db`，再执行迁移。与备份双向比较，原有四张表的结构和数据一致，完整性和外键检查通过。首次同步前通过 Vite 访问工作库的贡献接口返回 200 和 `{"calendar":null,"days":[]}`。
- **2026-11-24 Project 前端。** API 模式进入 `/project` 后从本站 Go 读取贡献日历。已通过浏览器 → Vite → Go → 临时 SQLite 验证首次无快照、同步区间全零、有贡献、部分覆盖及排除一年前的记录。仓库列表同步是独立待办。
- **2026-11-24 访客只读接口。** `GET /api/github/contributions` 公开读取 SQLite 中的覆盖日期、同步时间和贡献日。首次同步前返回 `{"calendar":null,"days":[]}`。同步过且全为零时，`calendar` 包含覆盖日期，`days` 仍为空数组。
- **2026-11-24 后台同步。** 服务启动时从环境读取 `BLOG_GITHUB_TOKEN`，提供令牌时启动同步任务。正常同步间隔为 24 小时。分月回填中断后等待 15 分钟，从 SQLite 已覆盖的最后一天重试；整轮成功后恢复每日调度。连续失败 5 次后任务停止。已用临时 SQLite、模拟时钟和模拟 GitHub 验证这些行为，真实 GitHub 调度联调待补。
- **2026-11-22 增量同步。** 首次从 `initialFrom` 建立覆盖范围，之后从 `covered_through` 当天 UTC 零点重新查询。已有账号的保存操作要求新旧区间至少重叠一天；事务内校验逐日连续，正数覆盖写入、零值删除。已验证上游失败保留覆盖范围、旧日期解析错误及数据库查询失败。
- **2026-11-21 历史记录：** 开发者确认长期保留逐日贡献，默认仍展示最近 12 个月。当前按天存储与增量同步处于开发中。开发者于 2026-11-22 确认首次回填从 2025-10-17 开始，对应本人第一次 GitHub 提交；跨年的历史需要按 API 请求范围分段同步。
- **当前任务（2026-11-17）：** 用户明确结束课程存储/迁移阶段，要求转向 GitHub API。按新决定先做贡献日历，再做仓库同步，不以课程导入产品流程尚未完成阻塞切换。旧测试项处理、导入差异预览/确认与前端导入仍为待办，不记为已验收。新分支 feat/github-contributions 从 feat/course-import-migration 的 a659d89 创建；不合并、不推送。用户已用本地 curl 获得 gulfcode-cn 的 viewer.login。
- **2026-11-19 Go 客户端：** 用户完成 fetchGithubLogin 初稿，Codex 按授权修正响应错误处理。9 个模拟响应场景及后端测试、go vet 已通过。用户随后用 curl 查询了 gulfcode-cn 的 2026-11-08 至 2026-11-14 日历并提供截图（七天均为零贡献）。用户写完日历响应结构，模拟响应解码已验证。
- **2026-11-20 贡献日历：** 用户完成 fetchContributionCalendar。七个模拟响应覆盖零贡献周、空用户、部分数据伴随 GraphQL 错误、HTTP 失败伴随日历、无效凭证、网关 HTML 及缺少周数据。后端测试与 go vet 通过。Codex 已用 Go 函数向 GitHub 实发同一周的查询，收到 401 Bad credentials；测试进程未配置 BLOG_GITHUB_TOKEN，已确认真实 HTTP 错误处理。开发者随后在配置令牌的本机终端运行 TestLiveGitHubContributionCalendar 并反馈通过。测试核对了 11 月 8–14 日的七个日期及逐日贡献数之和与日历总数一致；本次未提供逐日输出。下一项开发是 SQLite 快照；每日更新与前端接入待完成。

- **最新迁移（2026-11-17）：** 用户要求补齐工作表并编写迁移脚本。已确认其自行执行 003；Codex 在 feat/course-import-migration（从 feat/outdated-learning-items 的 35ce9c1 创建）新增 004，保留旧记录重建 learning_items，补齐 Lab/key/source_url/group_id 和 course_groups。先验证临时库，再检查无 Go 8080 监听/数据库占用，备份并执行工作库迁移。备份 backend/data/blog.before-004-20261117-164703-718351.db，0600、Git 忽略。与备份双向比较课程、学习项旧列和会话均无差异；quick_check=ok，外键无违规。未读密码文件或输出真实会话凭证，未导入正式课程。旧三条 CS168 测试项保留为 NULL key，不自动映射/删除，同课程重导入仍会明确拒绝。下一步先确认这些测试项处理范围，再接真实导入预览/确认和前端。不要重跑 003/004/schema/seed。

- **最新功能（2026-11-17）：** 用户明确授权 Codex 完成“已过时”功能。分支 feat/outdated-learning-items 从 feat/course-import 的 dbd6e75 创建。schema 增加独立 is_outdated 0/1 列，迁移 003 只增列、保留旧数据；同课程缺失 key 标记、再次出现恢复、新项默认 false，状态/ID/缺失项 position 保留，标记变化返回 updated、重复文件 unchanged。GET items 返回布尔值，前端清单/目录/搜索/管理员列表显示标签且不禁用状态编辑，搜索支持“已过时/outdated”；mock 导入同步标记与恢复，仍是本地原型。没有新增总体进度计算或修改排序。
- **当前阶段完成（2026-11-17）：** 用户完成分组和学习项的先读后写：各自读入切片、检查 Scan/Err、显式关闭 rows 并保留 defer 兜底，再比较更新。学习项以局部 itemWithPosition 保留数据库真实 position；更新保留已有状态并传播 Exec 错误。四处回归均已修复。Codex 删除被替代的注释代码和重复 Err 检查，补充位置说明、关闭/更新的英文错误上下文并运行 gofmt；正式回滚测试新增第二项 UPDATE 失败场景，验证此前课程、分组和第一项更新均撤销。实际完整 go test ./...、go vet ./...、git diff --check 通过，仅使用临时 SQLite，未访问工作库。课程新增/重导入核心存储与本轮整理可以结束，不再为了风格安排重复重构；整个导入产品流程尚未完成。
- **上一轮已验证基线（2026-11-16）：** 用户修正两个 rows.Err()，实际捕获并传播迭代错误；KeyToID 和 insertCourseItem 的复用、未知分组错误分类已通过回归。Codex 补充分组 Scan 检查及 NULL key 分支的明确非 nil 错误（此前仍为 return false, err），提示先迁移旧记录；新增正式测试验证 NULL key 导入失败、先前元数据/分组更新回滚、原记录 key/内容/已完成状态与记录数量保持不变。已删除五段被替代的注释代码并运行 gofmt；后端 go test ./...、go vet ./... 通过。测试仅使用临时 SQLite，未访问或迁移工作库。
- **迁移边界（最新）：** 工作库已完成 003/004；结构迁移不等于旧测试项已清理、稳定 key 已映射或课程已正式导入。下方较早日期的“待迁移”是历史证据，不再作为当前任务。
- **最新进度（2026-11-15）：** 用户实现同 source_url 的新增/更新分支、同课程 key 匹配、保留旧项状态与 ID、分组同步和 position 更新；返回 created/updated/unchanged。Codex 本轮同步 course_import_test.go 的返回值/响应预期，将重复导入失败的旧用例替换为正式重导入回归测试 course_reimport_test.go；覆盖无变化、内容/排序更新、中间插入有组/无组项、分组切换、跨课程隔离、缺失旧项身份/状态保留、更新失败的整批回滚。实际执行后端 go test ./...、go vet ./... 通过，测试只用临时 SQLite，不代表工作库已迁移或浏览器联调成功。
- **下一阶段边界：** 过时标记的持久化/API/前端已完成；管理员导入差异预览、确认流程、测试课程清理和前端导入接入仍待完成；完整导入结构已由 004 迁移。缺失项保留原 position，不移到末尾；类别计数继续包括保留项，总体进度计算尚未定义。下一轮建议进入真实导入预览/确认契约，不重做已完成的存储练习。
- 用户要求英文文案修复由 Codex 承担并反馈；教学分工和授权记录见 AGENTS.md。
- **最新导入进度（2026-11-12）：** 用户亲写输入结构、基础校验、管理员路由和新增事务后，明确授权 Codex 完成剩余校验、规范化、请求大小限制及配套测试。新增 course_import.go 集中解析/规范化/校验，保留 handler 组织调用、store 执行 SQL 的分工；同包跨文件调用，不在 store 重复整套规则。errInvalidCourseImport 仍保留供错误分类，输入错误带字段路径/说明，内部错误由 handler 记录一次。
- POST /api/course-imports 已检查 1 MiB、JSON 必填/非 null/未知/重复字段、版本、1–1000 项、各数组 key 格式/唯一性、类别、标题、URL、分组引用/非空组、说明。文本去首尾空白，保持 URL 身份和数组顺序；空资源 URL 要有以 [key] 开头的非空核查说明，仅检查存在，不判断内容真实性。响应 400 invalid_json/invalid_course_import、413 course_import_too_large、401 unauthorized、500 internal_error；字段错误可带 field/message。具体约定见 design.md 的课程导入校验与新增接口段落。
- 原新增事务保留：取课程与组 ID、映射 group_key、无组写 NULL、按数组下标保存 position、新项 not_started、失败整批回滚。2026-11-12 校验阶段尚不支持重复导入；此后用户实现的工作区更新逻辑见上方最新审查。**预览确认、工作库迁移与前端导入仍未完成，未真实导入课程。**
- 新增 docs/coding-style.md，集中记录轻量格式、命名、中文注释、英文错误、分层日志及测试约定，AGENTS.md 链接引用，不复制业务规则或改变核心后端默认由用户主写的分工。
- **最新 Lab 增补：** 用户提醒正式课程还有 Lab，并提供 CS61B 镜像作为参考；已实际读取页面，标题为 CS61B Spring 2021，Lab 栏含 Debugging、BSTMap、HashMap 和项目相关实验。空库 schema 的 kind 扩为 lecture/lab/homework/project，不新增实验表。AI 规范、虚构示例和文档同步；保留正式实验，附属 Setup 不重复列项，不因正式 Lab 标题含 Setup 而排除。未生成完整 CS61B 清单，CS168 的 30 项清单不变。
- 前端类型列表集中在 lib/learning-kinds.js，公开清单、侧栏目录、搜索、API 响应校验、mock 导入预览与状态管理均支持 Lab。显示顺序 Lectures / Labs / Homework / Projects，无 Lab/HW 时省略对应列；现有三种状态与总体进度未定的边界不变。当前工作库仍是旧 CHECK，尚不能写 lab；迁移需与此前新增 key/链接/组的结构一起单独处理。

- 用户已完成课程/学习项读取、单项状态更新、管理员密码初始化/校验、会话创建/校验、权限中间件、登录/退出/会话查询及实际路由注册。核心后端默认由用户主写；最新一轮用户明确授权修改 schema.sql，已补充空库结构，未修改工作数据库。
- **最新结构任务：** schema.sql 新增 course_groups 和 learning_items.item_key/source_url/group_id，分别约束课程内 key 唯一、同课程组关联；开发记录允许 item_key 为 NULL，正式导入仍须验证非空合法 key。修正用户初稿的 `source_url TEXT NOT NOT`，将学习项 group_key 改为内部 group_id；已有课程/会话列不变。对应工作库迁移与导入逻辑尚未完成，不在工作库执行整份 schema。
- 本轮提交范围包含用户此前亲写的导入基础、Codex 补齐的校验、正式测试和对应文档；只在现有 feat/course-import 上本地提交，不合并或推送，不把当前通过当作整个导入产品流程验收。
- 用户已报告实际登录成功，并指出不知道管理页入口、无法修改学习项。上一阶段前端已接入单项真实保存；固定入口 **http://127.0.0.1:5173/studio/progress**（API 模式），首页目前不放管理链接，建议收藏。页面路径与 `/api/admin/...` 接口路径要区分。
- 登录后下方选择课程，改一项状态并点击该行“保存”，才发 PATCH；选择只是草稿，撤销不写入。成功后更新确认标签和公开学习页共享数据，失败保留草稿；401 重新检查会话、重登后可继续保存。保存中禁止重复提交/切换课程/站内离开，有草稿时离开或刷新提示。
- **当前任务（2026-11-10）：** 已编写 [AI 规范](docs/course-import-ai-spec.md)、[操作指南](docs/course-import-guide.md) 与 [虚构 JSON 示例](docs/examples/course-plan-v1.example.json)。用户核对初稿后确认个人计划排除 Homework，并明确将 Project 1A/1B、3A/3B 分别合并成完整项目，每个项目只记录一个状态。[CS168 Spring 2025 清单](docs/courses/cs168-spring-2025.json) 已调整为 27 次 Lecture、3 个 Project、0 项 Homework，共 30 项，groups 为 []。此文件尚未正式入库，不能称为官网全部要求的副本；筛选原因、A/B 覆盖范围及链接保留在 review_notes。
- Lecture 内容及顺序、Project 2 保持不变；新完整项目 key 为 project-1 和 project-3，不再输出原 A/B 项。后续重复整理沿用这份个人范围与 key 基线，不自动补回 HW 或拆分 A/B。AI 规范、操作指南和需求 AC-8.3 已同步允许用户明确选择整项目或子项粒度；其他课程仍支持 Homework 与分组。没有编写导入代码、迁移或修改工作库。
- 用户明确：现有 CS168 三条开发样例只是测试数据，不是真实学习进度，不需将其状态迁入正式清单。记录仍在工作库里，本轮未清理；首次正式导入前单独核对清理范围，不将旧无 key 的条目自动配对，不动认证记录。
- **本轮分工与下一步：** 用户亲写重复导入业务、两个辅助函数以及分组/学习项读取生命周期整理，Codex 负责审查、正式回归、英文错误文字及文档收尾。已验证当前实现；下一轮不重开已完成的练习。前端提示可由 Codex 实现，新增核心后端业务仍由用户主写。
- 原计划先课程导入再 GitHub；2026-11-17 用户已明确调整顺序，当前先做真实 GitHub 贡献/仓库同步，导入剩余事项保留。用户上线目标未变，不采用占位上线的缩减方案。导出页面修正后的 JSON 是操作指南中的待审便利性建议，不记为已有功能或已确认需求。

## 2. 工作区与 Git

- 仓库 `/home/crop/blog_project`，WSL2。课程导入父分支 `feat/course-import`，从 `feat/study-status-ui` 的 `e75ae44` 创建，用于课程导入阶段，先提交规范与示例。祖先提交：`e75ae44` 前端单项保存、`f2afcdd` 前端认证、`2b2b06b` 会话查询、`08376ac` 退出会话。
- 当前工作分支 `feat/github-repositories` 从 `feat/github-contributions` 的 `01d0099` 创建，用于公开仓库同步。已有本地提交授权；推送、合并和部署需另行确认。
- 数据库、凭证、日志、构建产物和临时测试不纳入提交。`backend/main.go` 的用户命名注释已提交；以后相关任务别漏掉用户新增的必要注释。
- Go 测试仍和源码同包并排；VS Code 折叠只是本地显示设置。用户希望以后集中整理目录，但当前不顺手进行重构。

## 3. 实际后端与数据约定

- Go net/http + database/sql + modernc.org/sqlite，JSON 使用 encoding/json/v2；当前 go.mod 为 Go 1.27.3。按实际环境继续，不因旧印象升级或替换库。
- 同一 package main：main 启动；models 定义课程数据；store 读写；handlers 路由/参数；response 输出；password 密码；session 会话；middleware 权限。application 共享数据库和启动时加载的密码记录。
- 从 backend 运行 `go run .`，监听 127.0.0.1:8080；不能仅运行 main.go。连接串 `file:data/blog.db?mode=rw&_pragma=foreign_keys(1)`，每个连接启用外键检查；源码修改需重启 Go。
- 工作库已完成列名迁移 001、会话表迁移 002、过时标记 003 和导入结构 004，管理员密码也已由用户初始化。不要重复执行 schema、seed、迁移或 init-password；不要读取/输出真实密码记录、Cookie 或 token。
- 命名：数据库 course_edition_id → Go CourseEditionID → JSON edition_id。学习项状态 not_started / in_progress / completed。课程及学习项仍是少量开发数据，不能声称完整课程或真实进度。
- GET `/api/course-editions`、GET `/api/course-editions/{id}/items` 公开读取；合法空列表 `[]`，非法 ID 400、不存在课程 404、数据库故障 500。学习项按 position,id 排序。
- PATCH `/api/learning-items/{id}/status` 由 requireAdmin 保护，正文只有 status，成功 200 `{"status":"completed"}`；无效会话 401、非法 ID/JSON/状态 400、无对应项 404、内部错误 500。store 统一验证状态，handler 不重复业务判断；参数化 UPDATE，检查 RowsAffected，相同状态重复保存也成功。
- POST `/api/admin/login` 收到 password，正确后创建会话并 Set-Cookie，200 authenticated=true；POST `/api/admin/logout` 撤销当前会话并清 Cookie，200 false，缺失/无效会话退出也成功，不套 requireAdmin；GET `/api/admin/session` 有效会话 200 true，缺失/无效/过期 200 false，故障 500，不创建/续期会话。
- Cookie 为 admin_session、Path=/、HttpOnly、SameSite=Strict、24 小时；本地 HTTP Secure=false。服务端只存 token 文本的 SHA-256 摘要和到期时间，原始 token 由浏览器管理。writeJSON 当前对所有 JSON 响应设置 no-store。
- 密码文件 `backend/data/admin-password.json` 已忽略且 0600；Argon2id。终端输入仍用 fmt.Scan，会回显且按空白分词；请求体/来源保护、限流和正式运行配置尚未完成，当前不等于可公网部署。

## 4. 前端数据链与边界

- 默认 mock；真实模式在 frontend 运行 `VITE_DATA_SOURCE=api npm run dev`。浏览器请求 5173 的 `/api`，Vite 代理到 Go 8080。两个进程都要运行，端口状态不能假设；API 失败不回退样例。
- 公开课程链：`/learning` → WorkspaceHomeView → WorkspaceContent → CourseCard；useBlog.loadEditions/loadItems → api.js → Go → JSON 校验 → 共享状态 → 卡片。课程列表和学习清单是两个请求；已加载内容可命中内存缓存。
- 认证：StudioAuth 的状态与 busy 事件传给 StudioView；首次访问/窗口聚焦查询会话。密码不写浏览器存储，提交后清空；Cookie 自动随同源请求发送。
- 保存：StudioProgress.save → useBlog.saveItemStatus → api.updateItemStatus → 现有 Go PATCH；仅验证成功响应后改共享状态。管理页首次挂载强制重新读取，草稿只在组件内存，退出后锁定但不丢弃同页草稿。样式在 styles/studio.css。
- mock 管理原型仍独立；API 模式的仓库管理页可同步及勾选仓库，课程导入界面仍待接入。课程总体百分比和总体状态仍不计算。
- 公开视觉初版已有主题缓动、身份迁移/轨道、目录与搜索、键盘、窗口、项目时间轴和贡献图交互。Project 时间轴在 API 模式展示 SQLite 中已选仓库，mock 模式沿用本地仓库快照。贡献图在 mock 模式显示样例，在 API 模式读取 Go 保存的日历。Blog/Friend 内容及课程详情仍有占位。
- 名称 gulfcode，GitHub gulfcode-cn，Bilibili 418181563。2026-11-30 站主确认使用已配置邮件转发的 `hi@gulfcodecn.com`。启动与操作见 [frontend/README.md](frontend/README.md)，视觉规则见 [交互设计](docs/frontend-interaction-design.md)。

## 5. 验证证据

- 2026-11-27 仓库联调通过。匿名 REST 限额耗尽时 GitHub 返回 403，响应头显示 60 次/小时、剩余 0。北京时间 21:17 额度重置后，独立管理员浏览器经 Vite → Go 从真实 GitHub 同步 5 个仓库至临时 SQLite，初始均未勾选。选中 `CS61B-sp21-lab4` 后刷新管理页并重启 Go，独立访客浏览器读到 1 个项目、正确的创建日期及仓库链接。取消勾选后访客读到 0 个。写入为 1 次 POST 和 2 次 PATCH，均返回 200。另用受控响应验证失败保留快照、响应丢失只重读与会话失效。前端单测、API 构建、后端测试及完整 Chromium 回归 67 项通过。手机管理页与桌面项目页截图位于 `frontend/test-results/repository-manager.png`、`frontend/test-results/repository-project.png`。没有操作工作库。

- 2026-11-24 贡献图接入：前端单元测试 16 项、API 模式构建、后端测试及最终完整 Chromium 回归 65 项通过。修正了贡献图测试冻结时钟导致的键盘事件问题；另一次全量回归中，Learning 搜索的既有 Enter 定位用例偶发失败，全量重跑通过。使用临时 SQLite 测试数据实际通过 Vite 和 Go 验证了三次 200 响应、逐日查询和年度合计，浏览器未向 GitHub 发请求。效果图在 `frontend/test-results/contributions-api-fixture.png`。

- 2026-11-17 迁移 004：完整后端 go test ./...、go vet ./... 和 git diff --check 通过。新增正式测试在临时旧库验证学习项全部旧字段及课程/虚构会话保留、Lab/同课程 key 唯一/同课程组外键等约束、迁移后正式导入流程可用、旧 NULL key 继续拒绝；使用实际 sqlite3 -bail 子进程验证换表后提交前故障会回滚，以及重复迁移拒绝且数据不变。随后工作库经备份实际执行 004，双向 EXCEPT 比较旧列、课程和会话无差异，quick_check=ok、foreign_key_check 无违规。没有改前端或做新浏览器联调。

- 2026-11-17 已过时标记：后端完整 go test ./... 和 go vet ./... 通过；覆盖缺失/恢复/重复幂等、ID/状态/位置保留、公开 JSON 布尔值、独立状态更新、关闭重连持久化、标记及恢复失败回滚、后续插入失败撤销标记、跨课程隔离、003 默认值与数据/外键保留及非法标记拒绝。前端 npm test、npm run build 通过；14 项相关 Chromium 用例通过（learning-outdated、studio-progress、workspace-directory-search），验证双主题桌面/390px 手机、目录/搜索/键盘定位、状态保存及恢复标记。浏览器使用拦截 API，后端使用临时 SQLite，不称为真实工作库或 Vue-Go 联调。已查看桌面浅色与手机深色截图；测试环境中文字形不足，效果截图采用英文，中文标签有行为断言。截图在 frontend/test-results/learning-outdated-*，测试产物不提交。
- 2026-11-12 完整输入校验轮：新增正式 backend/course_import_test.go；go test ./...、go vet ./...、git diff --check 通过。覆盖所有必填字段的缺失/null、未知/重复字段、语法/类型/UTF-8/BOM/多 JSON 值、key/类别/标题/URL/分组/核查说明、0/1/999/1000/1001 项、规范化后重复 key、URL 身份及数组顺序保留。路由测试使用临时 SQLite 和 createAdminSession 生成的测试 Cookie（不是浏览器登录），验证未登录、400 字段反馈、无 Content-Length 正文的精确 1 MiB/多 1 字节边界、规范化写入、公开 GET、关闭并重连后持久化。SQL 故障、未知组引用和重复课程保存失败均验证无部分写入；内部错误正文不泄露 SQL。两份文档 JSON 仅解析/校验，未写工作库；未运行前端或浏览器测试。
- 2026-11-12 注释与错误文字整理：工作区后端 go test ./...、go vet ./... 通过；git diff --check 通过。临时副本 /tmp/blog-validator-review-qyo2339s 的专项检查覆盖有组/无组保存、展示顺序与初始状态、未知组引用返回 400 且三张表全部回滚、空对象返回 400 不写库、版本/空白文本/0/1/999/1000/1001 项边界、JSON 错误、保存故障、未登录和错误请求方法。HTTP 专项的合法请求直接调用 handler，未登录/错误方法走 routes；未声称真实浏览器联调。临时测试未加入仓库，真实工作库和凭证未读取或修改。
- 2026-11-10 Lab 增补：`npm test`、`npm run build` 通过；初轮 14 项相关 Chromium 用例通过，窄屏样式修正后的扩展回归 16 项中 15 项通过，既有“搜索后 Enter 定位”一次未展开清单，随后单独连续 3 次通过，尚无稳定复现或已修复结论。新用例覆盖四类别顺序、无 Lab 隐藏、实验目录/中英关键词搜索/键盘定位、窄屏及 mock 导入编辑；API 浏览器保存使用拦截响应，不记为实际 Go 联调。隔离副本 `/tmp/blog-labs-check-zmdo_m1a`（HEAD 后端加本轮 schema/tests）`go test ./...` 通过，临时 SQLite Lab 可读取和更新、未知 kind 被拒绝。未执行工作库迁移或用户未完成的 Go 导入代码。AI 示例与 JSON 文件一致，需求文档保留 CRLF。
- 最终 Lab 专项 4 项再次通过。已检查 1440px 桌面和 390px 手机截图；测试环境缺少中文字形，截图切为英文便于查看，中文标签/搜索仍有行为断言。效果在 frontend/test-results/workspace-labs-labs-have-t-294ff-yboard-accessible-directory/labs-desktop.png 与 labs-mobile.png（测试产物不提交，后续运行可能覆盖），实际审美待用户反馈。
- 2026-11-10 空库结构轮：将 HEAD 中已提交的后端代码复制至 `/tmp/blog-schema-check-q7144noo`，仅覆盖本轮 schema.sql 和 handlers_test.go，`go test ./...` 通过。覆盖链接/组编号读回、无分组与旧样例兼容、同版本 key 重复拒绝、跨版本同 key 允许、跨课程/不存在组拒绝、引用中组/课程删除拒绝。既有排序测试改用显式插入列，兼容新增列。此结果不包含用户尚未完成的 Go 导入代码，不代表当前工作树导入功能已通过；未执行工作库迁移或真实导入。
- 2026-11-10 个人范围调整：一次性检查确认 27 次 Lecture + 3 个完整 Project，共 30 项，无 Homework、父组或 A/B 子项；27 次 Lecture 的字段及相对顺序、Project 2 均与修改前一致。JSON 结构、key 唯一性、项目链接、空组引用、示例一致性及文档相对链接通过检查；需求文档保留既有 CRLF 换行，使用识别 CR 行尾的 diff 检查。没有改运行代码、执行真实导入或写工作库，本轮未重跑应用测试。
- 2026-11-10 首份清单阶段（历史）：曾实际读取 Spring 2025 归档资料，按主日程整理 38 项并核对项目分组，通过一次性格式检查。官方公告提供 HW1/2/4/5/6 的 Gradescope 入口，实际点击要求登录，未取得题目正文；HW3 未找到可确认资源链接。Project 1B 日程错链采用同站实际说明页，初稿核查说明记录了 Guest Lecture 和 HW6 截止冲突。用户随后选择个人范围，最新 30 项文件替代该初稿；未执行真实导入或数据库操作。
- 2026-11-10 导入规范文档轮：JSON 示例可解析、与规范内完整示例一致，key 唯一且组引用有效，新文档相对链接存在，git diff --check 通过。没有真实课程提取、v1 校验器实现、导入 API、数据库迁移或工作数据清理；纯文档未重跑应用测试。不把示例检查等同于课程内容真实或已可入库。
- 前期后端：go test ./... 与 go vet ./... 通过，临时库覆盖读取、排序、错误分支、更新持久化、迁移、外键、认证/退出/状态查询及受保护路由。2026-11-08 只读确认工作库迁移和完整性，副本真实 HTTP 验证未改工作数据。
- 2026-11-09：前端认证 npm test、build、13 项相关浏览器回归通过；真实 Vue/Vite → Go routes → 临时 SQLite/样例密码验证登录、刷新、退出与旧 token 失效。用户随后报告实际登录成功。
- **2026-11-10 保存阶段实际执行：** npm test、npm run build、17 项相关 Chromium 用例通过（frontend.spec.js、studio-auth.spec.js、studio-progress.spec.js）。覆盖保存/撤销、确认状态与草稿分离、共享公开状态、错误/异常响应/断网、会话失效重登、并发按钮保护、切换/离开提示、手机与双主题。
- 另以当前后端源码副本、样例密码和新建临时 SQLite 启动独立 Go HTTP 服务/Vite；真实浏览器登录、撤销不写、保存 200、公开 GET 读回、刷新保留、退出后 PATCH 401；关闭并重新连接数据库后仅目标状态改变。没有读取实际凭证或修改工作库，没有更改核心 Go 实现。
- 已查看桌面双主题和手机布局截图，无页面运行时错误、360px 无溢出。临时环境缺中文字形，用户浏览器中文效果待验收。临时服务已关闭；测试材料在 `/tmp/blog-study-save-q7xahktb`，不保证永久保留，不提交。
- 没有重跑全部历史浏览器用例、其他浏览器或生产部署；工作库中的实际保存与视觉效果待用户验收。早前自动审批曾因额度失败，本轮同一审批流程已通过并完成验证，不再阻塞。

## 6. 学习进度与未决需求

- 用户已亲写读取/更新/认证核心，并能解释非法参数提前拦截、共享数据库生命周期；不要重排整套入门练习。已讲解的语法不等同于全部独立掌握。
- 用户前端基础为零；沿一个实际功能带读，解释概念后再用代码。之前已安排 Network 中观察单项 PATCH 与刷新读回；当前导入校验已按明确授权交给 Codex 完成，用户已练习基础条件/边界/错误分类；不将 Codex 完成的严格 JSON 解析和剩余校验记为用户已独立掌握。已讲解并由用户实现事务 Begin/Commit/defer Rollback、分组 key 到 ID 映射、SQL NULL、同包跨文件调用；用户现已完成重复导入与先读后写整理并通过回归。
- 用户曾反感临时密码实验过度工程化和纳入提交；以后临时练习保持最小且默认仅本地，遵循 AGENTS.md。
- 单项分值 0/0.5/1 已确认；总体权重、空类别、父子计分及总体状态未定。保存单项不需要先定总进度算法。
- 导入路线：聊天 AI 整理课程文件 → 站内预览修正确认 → Go 入库；URL 自动提取以后做。贡献图优先官方 GraphQL 每日入库，访客只读快照，失败保留上次成功结果；仓库同步/选择另行推进。
- 需求 [requirements-v0.5.md](docs/requirements-v0.5.md)、技术依据 [research.md](docs/research.md)、接口 [design.md](docs/design.md)。核心后端继续由用户主写，Codex 提供小任务、提示、审查和排错；前端按小阶段由 Codex 实现。
