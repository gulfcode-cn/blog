# 项目交接：Lab 类型已补充，课程导入与工作库迁移仍待完成

> 更新：2026-11-10（Asia/Shanghai）。只保存当前状态、证据边界和下一步；历史细节见 Git 历史及专题文档。接续时先读 AGENTS.md，再核对实际工作区。

## 1. 当前阶段和下一步

- **最新 Lab 增补：** 用户提醒正式课程还有 Lab，并提供 CS61B 镜像作为参考；已实际读取页面，标题为 CS61B Spring 2021，Lab 栏含 Debugging、BSTMap、HashMap 和项目相关实验。空库 schema 的 kind 扩为 lecture/lab/homework/project，不新增实验表。AI 规范、虚构示例和文档同步；保留正式实验，附属 Setup 不重复列项，不因正式 Lab 标题含 Setup 而排除。未生成完整 CS61B 清单，CS168 的 30 项清单不变。
- 前端类型列表集中在 lib/learning-kinds.js，公开清单、侧栏目录、搜索、API 响应校验、mock 导入预览与状态管理均支持 Lab。显示顺序 Lectures / Labs / Homework / Projects，无 Lab/HW 时省略对应列；现有三种状态与总体进度未定的边界不变。当前工作库仍是旧 CHECK，尚不能写 lab；迁移需与此前新增 key/链接/组的结构一起单独处理。

- 用户已完成课程/学习项读取、单项状态更新、管理员密码初始化/校验、会话创建/校验、权限中间件、登录/退出/会话查询及实际路由注册。核心后端默认由用户主写；最新一轮用户明确授权修改 schema.sql，已补充空库结构，未修改工作数据库。
- **最新结构任务：** schema.sql 新增 course_groups 和 learning_items.item_key/source_url/group_id，分别约束课程内 key 唯一、同课程组关联；开发记录允许 item_key 为 NULL，正式导入仍须验证非空合法 key。修正用户初稿的 `source_url TEXT NOT NOT`，将学习项 group_key 改为内部 group_id；已有课程/会话列不变。对应工作库迁移与导入逻辑尚未完成，不在工作库执行整份 schema。
- 用户正在修改 models.go、handlers.go、store.go 中的导入结构和函数，仍未完成；本轮保持这些未提交 Go 改动原样，不将它们纳入结构提交。下一步先继续完成输入结构与校验，再单独准备迁移和入库；本轮没有审查或验收其导入函数。
- 用户已报告实际登录成功，并指出不知道管理页入口、无法修改学习项。上一阶段前端已接入单项真实保存；固定入口 **http://127.0.0.1:5173/studio/progress**（API 模式），首页目前不放管理链接，建议收藏。页面路径与 `/api/admin/...` 接口路径要区分。
- 登录后下方选择课程，改一项状态并点击该行“保存”，才发 PATCH；选择只是草稿，撤销不写入。成功后更新确认标签和公开学习页共享数据，失败保留草稿；401 重新检查会话、重登后可继续保存。保存中禁止重复提交/切换课程/站内离开，有草稿时离开或刷新提示。
- **当前任务（2026-11-10）：** 已编写 [AI 规范](docs/course-import-ai-spec.md)、[操作指南](docs/course-import-guide.md) 与 [虚构 JSON 示例](docs/examples/course-plan-v1.example.json)。用户核对初稿后确认个人计划排除 Homework，并明确将 Project 1A/1B、3A/3B 分别合并成完整项目，每个项目只记录一个状态。[CS168 Spring 2025 清单](docs/courses/cs168-spring-2025.json) 已调整为 27 次 Lecture、3 个 Project、0 项 Homework，共 30 项，groups 为 []。此文件尚未正式入库，不能称为官网全部要求的副本；筛选原因、A/B 覆盖范围及链接保留在 review_notes。
- Lecture 内容及顺序、Project 2 保持不变；新完整项目 key 为 project-1 和 project-3，不再输出原 A/B 项。后续重复整理沿用这份个人范围与 key 基线，不自动补回 HW 或拆分 A/B。AI 规范、操作指南和需求 AC-8.3 已同步允许用户明确选择整项目或子项粒度；其他课程仍支持 Homework 与分组。没有编写导入代码、迁移或修改工作库。
- 用户明确：现有 CS168 三条开发样例只是测试数据，不是真实学习进度，不需将其状态迁入正式清单。记录仍在工作库里，本轮未清理；首次正式导入前单独核对清理范围，不将旧无 key 的条目自动配对，不动认证记录。
- **下一步：** 用户已确认清单范围和项目粒度，后续从 Go 输入数据结构与校验函数这一项小任务开始，不自动写完整入库逻辑。接着再做迁移、事务保存、差异预览/重复导入与前端联调。仍不拿开发样例推断学习状态；其他 review_notes 不因本次确认而全部视为已核查。单项保存的工作环境体验尚无新增验收反馈。
- 后续仍先课程导入，再做真实 GitHub 贡献/仓库同步。用户上线目标未变，不采用占位上线的缩减方案。导出页面修正后的 JSON 是操作指南中的待审便利性建议，不记为已有功能或已确认需求。

## 2. 工作区与 Git

- 仓库 `/home/crop/blog_project`，WSL2。当前分支 `feat/course-import`，从 `feat/study-status-ui` 的 `e75ae44` 创建，用于课程导入阶段，先提交规范与示例。祖先提交：`e75ae44` 前端单项保存、`f2afcdd` 前端认证、`2b2b06b` 会话查询、`08376ac` 退出会话。
- 当前分支及父任务分支未合并、未推送。已有本地提交授权；不自动推送、合并、部署或改写历史，提交前核对 git status，避免夹带用户无关修改。
- 数据库、凭证、日志、构建产物和临时测试不纳入提交。`backend/main.go` 的用户命名注释已提交；以后相关任务别漏掉用户新增的必要注释。
- Go 测试仍和源码同包并排；VS Code 折叠只是本地显示设置。用户希望以后集中整理目录，但当前不顺手进行重构。

## 3. 实际后端与数据约定

- Go net/http + database/sql + modernc.org/sqlite，JSON 使用 encoding/json/v2；当前 go.mod 为 Go 1.27.3。按实际环境继续，不因旧印象升级或替换库。
- 同一 package main：main 启动；models 定义课程数据；store 读写；handlers 路由/参数；response 输出；password 密码；session 会话；middleware 权限。application 共享数据库和启动时加载的密码记录。
- 从 backend 运行 `go run .`，监听 127.0.0.1:8080；不能仅运行 main.go。连接串 `file:data/blog.db?mode=rw&_pragma=foreign_keys(1)`，每个连接启用外键检查；源码修改需重启 Go。
- 工作库已完成列名迁移 001 和会话表迁移 002，管理员密码也已由用户初始化。不要重复执行 schema、seed、迁移或 init-password；不要读取/输出真实密码记录、Cookie 或 token。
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
- mock 管理原型仍独立；API 模式未实现课程导入/项目管理，直接访问这两个管理地址暂显示同一认证/进度界面。课程总体百分比和总体状态仍不计算。
- 公开视觉初版已有主题缓动、身份迁移/轨道、目录与搜索、键盘、窗口、项目时间轴和贡献图交互。Project 仍是本地仓库快照；贡献图 mock 为样例，api 为未同步；真实 GitHub 同步未完成。Blog/Friend 内容及课程详情仍有占位。
- 名称 gulfcode，GitHub gulfcode-cn，Bilibili 418181563，Mail 暂定 hi@gulfcode.com。启动与操作见 [frontend/README.md](frontend/README.md)，视觉规则见 [交互设计](docs/frontend-interaction-design.md)。

## 5. 验证证据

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
- 用户前端基础为零；沿一个实际功能带读，解释概念后再用代码。之前已安排 Network 中观察单项 PATCH 与刷新读回；当前先审阅导入规范，之后从 Go 输入结构与校验开始，不同时叠加目录重构和整套新业务。
- 用户曾反感临时密码实验过度工程化和纳入提交；以后临时练习保持最小且默认仅本地，遵循 AGENTS.md。
- 单项分值 0/0.5/1 已确认；总体权重、空类别、父子计分及总体状态未定。保存单项不需要先定总进度算法。
- 导入路线：聊天 AI 整理课程文件 → 站内预览修正确认 → Go 入库；URL 自动提取以后做。贡献图优先官方 GraphQL 每日入库，访客只读快照，失败保留上次成功结果；仓库同步/选择另行推进。
- 需求 [requirements-v0.5.md](docs/requirements-v0.5.md)、技术依据 [research.md](docs/research.md)、接口 [design.md](docs/design.md)。核心后端继续由用户主写，Codex 提供小任务、提示、审查和排错；前端按小阶段由 Codex 实现。
