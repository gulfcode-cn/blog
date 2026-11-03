# 项目交接：课程只读接口阶段收尾

> 更新：2026-11-03（Asia/Shanghai）。本文件只保存当前状态和下一步，不作为聊天流水账。
> 历史细节保留在 Git 历史与专题文档中；接续时先读 AGENTS.md，再核对工作区。

## 1. 阶段结论与当前任务

- **课程列表和学习项的只读后端实现已完成，浏览器展开学习清单的最终验收待用户确认。** 不能因此宣称整个后端或需求文档中的 M2/M3 已完成。
- 本轮仅整理文档、计划下一阶段；没有改动 Go/前端逻辑或数据库，也没有重新运行功能测试。
- 下一轮第一步：确认 API 模式下 `/learning` 展开 CS168 后，请求 `/api/course-editions/1/items` 返回 200，响应是三条样例，页面分三列显示对应名称和状态。若用户已明确反馈完成，不重复要求证明。
- 收尾后建议进入“单条学习项状态持久化修改”；分步教学与边界见 [设计文档第 6 节](docs/design.md#6-实现顺序与当前编码任务)。这是计划，不是已经实施的写接口。

## 2. 工作区与 Git

- 仓库：`/home/crop/blog_project`，WSL2；当前分支 `feat/course-items-api`，实现提交 `5c0351b`。本分支未合并、未推送，不自动合并。
- 当前用户未提交修改：`backend/main.go` 新增 SQL/Go/JSON 三种字段名的注释；本轮不覆盖、不夹带提交。`experiments/` 未跟踪，不纳入文档提交。
- 数据库及日志被 `backend/.gitignore` 排除，不能提交；不要重复执行已有库的 seed 或迁移脚本。
- 已有本地提交授权；仍不自动推送、合并或部署。上一轮用户直接授权的接口修正和重构已经结束，后续核心后端恢复用户主写。

## 3. 实际实现与数据

- Go `net/http` + `database/sql` + `modernc.org/sqlite`；JSON 使用实际项目中的 `encoding/json/v2`。当前 go.mod 为 Go 1.27.3，SQLite 驱动 v1.61.0；先核对环境，不因旧印象替换库或升级依赖。
- 同一 `package main`：main 启动、models 定义数据、store 查询、handlers 路由/参数、response 输出。`application` 保存共享 `*sql.DB`；运行时以只读模式打开 `data/blog.db`，没有写接口。
- `GET /api/course-editions` 返回课程数组；`GET /api/course-editions/{id}/items` 用 PathValue/Atoi 取正整数 ID，参数化查询并按 position,id 排序。非法 ID 400；不存在课程 404；存在课程无学习项 200 `[]`；内部故障 500 通用 JSON 错误。
- 命名已确定：数据库 `course_edition_id` → Go `CourseEditionID` → JSON `edition_id`。前端仍校验 `edition_id`，不要误作遗留错误全局替换。
- 2026-11-03 只读核对：course_editions 有 CS168 Spring 2025（id=1）；learning_items 有 3 条开发样例，ID 1/2/3 分别为 lecture/not_started/position=1、homework/in_progress/2、project/completed/3，均属于课程 1。
- `schema.sql` 为新库创建完整两表；`seed.example.sql` 先插入课程再插入三条学习项，不可重复执行。当前 blog.db 已迁移为新列名，不要重新初始化。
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
| 2026-11-03 本轮 | 代码差异、文档与数据库只读核对；本次文档检查 | 未重跑测试、未启动服务、未更新数据 |

以前的前端测试与视觉记录见 Git 历史/专题文档，不将模拟 HTTP 拦截测试当作真实 Go 联调。启动端口不能假定仍在运行。

## 6. 学习进度和下一轮节奏

- 用户亲写过单行/多行数据库查询、HTTP 初稿、schema/seed；错误由提示后自行修正或在明确授权时由 Codex 修正。不要重安排完整入门实验。
- 用户已正确回答：`abc` ID 转换失败返回 400，不调用数据库；各 handler 共享数据库资源，而非每请求关闭数据库。
- 已讲解但不据此记为全部独立掌握：Query 零行不等于错误、课程存在性检查、路径参数、JSON 标签、SQL 文件与数据库区别、外键检查按连接生效、同包拆文件、方法接收者、连接池与 rows 生命周期。
- 已澄清：defer 在所在函数返回时执行；强制终止不保证执行。优雅停机属于后续工程化事项，不为此扩大当前任务。
- 用户反馈一次改动太多难以消化：以后区分必要修复和可选重构，沿一个请求讲解，每轮只安排一个小目标；不要同时重构、换目录、加接口和新业务。
- 下一阶段首个编码练习：仅在临时库探索单条状态 UPDATE、WHERE 和影响行数，再由用户写 Go 更新函数。不要直接生成整个写入链路。

## 7. 保持的需求与未决事项

- 单项状态为 not_started / in_progress / completed；0/0.5/1 分值已确认，总进度权重、空类别、父子计分和总体状态仍未定。单项状态更新不需要先发明总进度算法。
- 先实现本地函数与临时库验证；实际 HTTP 写接口、请求体、鉴权、前端确认/取消和错误回显应在下一阶段相应步骤设计。管理员认证未定，不能把原型接成公开可写服务。
- 导入路线：聊天 AI 整理课程文件 → 站内预览修正并确认导入 → 后续再做站内 URL 提取。贡献图优先官方 GraphQL 每日入库，访客只读快照；仓库同步和选择另行推进。
- 需求入口 [requirements-v0.5.md](docs/requirements-v0.5.md)、技术依据 [research.md](docs/research.md)、接口设计 [design.md](docs/design.md)。不复制完整规范或把计划标成完成。
