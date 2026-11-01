# 个人博客开发交接

> 更新时间：2026-11-01。
> 用途：让 VS Code / WSL2 中的 Codex 接续当前开发；本文件实际位于项目根目录。
> 旧对话的实验结果依然按“用户报告”记录；本轮已访问 WSL 仓库，实现前端并执行检查。区分两类证据，不重做已经完成的学习任务。

## 2026-11-01 当前阶段：字段迁移、动态学习项接口和同包拆分已完成

- 用户要求修正 edition_id/course_edition_id 混用、补课程建表 SQL，并询问动态路由、重复代码优化及文件拆分。以用户已写的四个函数为基础完成本轮修改；核心后端长期仍由用户主写，本轮直接修改不等于已独立掌握这些新概念。
- 分支 `feat/course-items-api` 承载本轮完整改动，不合并、不推送。后端源码、模块依赖、schema/seed、迁移脚本、测试和说明首次纳入 Git；`backend/.gitignore` 排除数据库及日志，experiments/ 不纳入本轮提交。
- 修改前源码及数据库备份位于 `/tmp/blog-course-items-before-yy3k97wz`（临时本地备份，不在 Git 中）。对实际 blog.db 在事务内执行保留数据的列重命名，逐值对比全部课程及学习项、执行 foreign_key_check/integrity_check 并重连验证：原有课程和三条学习项完整保留，外键列现在为 `course_edition_id`。
- `schema.sql` 现在包含两张表，seed 先建样例课程再插入学习项，均供新数据库初始化；既有库仅执行一次对应迁移，不能重复导入 seed。迁移脚本为 `backend/migrations/001_rename_course_edition_id.sql`，已在临时库测试。
- Go 字段 `CourseEditionID` 通过 `json:"edition_id"` 保持现有前端约定。修正用户 SQL 中 CHECK 误用、position 拼写及 SQL 中直接写 Go 变量名的问题，采用 `WHERE course_edition_id = ?` 单独传参，按 position,id 排序。
- 路由使用 `GET /api/course-editions/{id}/items`，处理函数从 `r.PathValue("id")` 取得字符串并转换、检查正整数。区分 400 非法 ID、404 课程不存在、200 空数组及 500 通用错误，内部错误仅记录日志。
- 同一 package main 按 main/models/store/handlers/response 文件拆分，使用 application 保存一次打开的 sql.DB 连接池，通过方法接收者复用；writeJSON 提取共用响应代码。没有引入框架、ORM 或多层跨包结构。启动目录为 backend，使用 `go run .`，数据库改为相对路径 data/blog.db 且仍为只读。
- 实际验证：`go test ./...`、`go vet ./...`、构建通过。测试涵盖不同课程筛选、排序号并列、JSON 字段兼容、空课程列表/空学习清单、非法 ID/不存在课程/数据库关闭、迁移保留数据及外键拒绝错误写入。测试只写临时数据库。
- 临时启动新编译的 Go 服务，使用实际 blog.db 请求两个接口均为 200；学习项返回三条记录，通过现有前端 validateEditions/validateItems 校验；实际 HTTP 非法 ID 为 400、不存在课程为 404。测试服务结束后已关闭。本轮未启动 Vite 或浏览器验收展开后的画面，也未重跑无改动的前端 E2E。
- 下一步先带用户阅读 handlers.go 的路径参数、store.go 的参数化筛选和 application 方法接收者；用户在两个终端重启 Go 和 API 模式前端，检查展开课程的真实请求及三列清单。不要自动推进管理写入、进度算法或认证。

## 2026-11-01 历史阶段：学习项表和三条开发样例已建立

- 用户已完成 `backend/schema.sql` 中的 `learning_items` 定义并执行建表，完成 `backend/seed.example.sql` 中的三条 INSERT。已在内存数据库验证表约束和样例脚本；正式数据库此前只有课程 1，学习项为空。
- 本轮用户授权执行样例导入。Codex 开启当前写连接的外键检查，在事务内确认学习项表仍为空，执行用户脚本，验证三条数据和 `foreign_key_check` 后提交；重新建立只读连接确认已持久化。三条记录均属于 edition_id=1：Lecture 1/not_started/position=1，Homework 1/in_progress/2，Project 1/completed/3；标题均带“开发样例”。没有重复插入、改列名或代写 Go 核心逻辑。
- 用户建议把数据库列 `edition_id` 改为 `course_edition_id`，已讨论该名字更明确；尚未执行迁移。当前数据库、schema、seed、前端 JSON 校验仍使用 `edition_id`。建议数据库/Go 字段更名时保留现有 JSON `edition_id` 映射；是否同时调整接口字段尚未确认，不把建议记为已实施。
- `schema.sql` 目前仅含学习项表；后续应补课程版本表，先父表后子表。样例脚本目前依赖课程 1 已存在，并非完整从零初始化脚本，不能重复执行或误当幂等导入。
- 下一教学目标：由用户编写按课程版本 ID 查询学习项的 Go 函数，使用参数化 WHERE 和 ORDER BY position,id，再接 `GET /api/course-editions/{id}/items`。接口需要区分课程不存在与课程存在但清单为空；当前尚未实现。
- 本轮验证为实际 SQLite 写入与重连读取，不代表学习项 HTTP 或前端展开已接通。仅提交本交接文档；未跟踪的 backend/、experiments/ 和数据库不包含在提交中。

## 2026-10-31 历史阶段：课程列表真实接口已接通，下一步建立学习项表

- 用户已在 Network 观察到 `/learning` 文档请求、304 状态和 HTML 响应；已讲解页面请求与数据请求、mock 模式、Vite 开发服务/代理/构建的区别。用户表示理解，不据此记为已独立完成 API 排错。
- 用户新增 `backend/main.go`、`go.mod`、`go.sum`，实现 `readCourseEditions()`；首稿 SQL 表名/列名有误，并在 Query 失败后调用 nil rows 的 Err，已复现 panic 并讲解原因，由用户自行修正。
- 本次实际执行 `cd backend && go run .` 成功，输出 `[{ID:1 CourseName:CS168 EditionLabel:Spring 2025 SourceURL:https://sp25.cs168.io/}]`。源码已包含正确查询、Query/Scan/遍历错误检查、db/rows 关闭和非 nil 空切片初始化。未改数据库；未实际测试空表或故障注入，不把正常读取通过当作全部边界通过。
- 用户已实现 JSON 字段标签、`handleCourseEditions` 和 HTTP 启动；读取失败返回 500 通用 JSON 错误并记录内部日志。期间已讲解函数注册/回调、监听主机端口与 URL 路径的区别；Codex 按用户要求仅补充处理函数注释。
- 用户报告课程列表联调成功；本次独立请求 Vite 的 `http://127.0.0.1:5173/api/course-editions` 得到 200、application/json 和真实 CS168 数组，检查 Vite 提供的模块确认 `VITE_DATA_SOURCE=api`。此前变量拼成 SOURSE 导致 mock，后端未运行导致代理 502，已排除。本次未自动操作浏览器验证画面，未测试空表/故障响应，不能扩大验证结论。
- 本次只读核实数据库仍只有 `course_editions`，没有 `learning_items`。下一小任务由用户按 docs/design.md 第 3 节在 `backend/schema.sql` 起草学习项建表语句，理解 edition_id 外键、kind/status 检查约束及 position 排序；先审查草稿，再执行建表和少量开发样例。随后实现 `GET /api/course-editions/{id}/items`，不一次代写数据库和处理函数。
- `backend/`、`experiments/` 仍是用户未跟踪文件，本次文档提交不包含这些目录及数据库。下文第 4 节读取任务和第 5 节课程列表接口已完成正常路径；第二个学习项接口未完成。

## 2026-10-28 历史阶段：课程列表的前后端协作教学

- 用户确认前端初版阶段结束，开始由本人主导核心后端。初版指现有交互与页面骨架；课程详情仍占位、Blog/Friend 尚无真实内容，管理保存/鉴权、GitHub 同步、部署未完成。前端继续由 Codex 实现和配合联调。
- 本次只读核对：当前 `master` 的合并提交为 `15a0c9e`，四个功能提交已通过 `--no-ff` 合入；功能分支保留，未推送/部署。`backend/`、`experiments/` 仍未纳入 Git，本轮不提交其中内容。
- `backend/` 当前只找到 `data/blog.db`，未找到正式 Go 源码、go.mod 或 schema.sql。使用 SQLite 只读连接核实，现有表只有 `course_editions`，一条记录为 `1 / CS168 / Spring 2025 / https://sp25.cs168.io/`。没有执行写入，也没有运行或验证真实 Go 课程接口。
- 实验仍有 `/hello` 和 `/learning-item`；它们不是课程列表的 `/api/course-editions`。旧入门实验无需重做；不能把实验中单条任务读取记为正式课程接口完成。
- 实际页面是 `/learning`：`main.js` 路由 → `WorkspaceHomeView.vue` 外壳 → `WorkspaceContent.vue` 课程区 → `CourseCard.vue` 卡片。课程区立即调用 `useBlog.loadEditions()`；`useWorkspaceSearch` 从共享 `state.editions` 得出当前筛选结果，外壳将其传给课程区和侧栏。
- 数据开关在 `useBlog.js`：只有 `VITE_DATA_SOURCE=api` 才读接口，否则为 mock。仓库仅找到 `.env.example`，不将它视为自动生效的 `.env`，也不推断用户所有终端的启动环境。mock 课程来自 `data/demo.js` 的 `demoEditions`，不是数据库；页面 CS168 与数据库同名并不能证明联调成功。
- api 分支经 `lib/api.js` 请求 `GET /api/course-editions`，校验状态、Content-Type、JSON、字段/ID 后放入同一个状态对象，失败不回退样例。开发代理默认把浏览器同源 `/api` 转到 `127.0.0.1:8080`，路径不变。展开学习清单或搜索学习项会用第二个读取接口 `/api/course-editions/{id}/items`，留到后续功能讲解。
- 本次教学范围：课程对象/列表、.vue 逻辑/模板/CSS 分工、默认样例如何进入卡片、对应 Go 约定、Network 的观察方式与三类故障。仍待用户实践并反馈，不记为已掌握。长期偏好已合并到 AGENTS.md 第 4.1 节。
- 当前小练习：打开 `/learning` 的 Network，刷新后筛选 `course-editions`；结合页面“样例”提示与启动模式解释是否有请求。下一项核心后端任务仍为第 4 节的 `readCourseEditions()`，再接列表 HTTP 返回；本轮不代写。
- 排期仅为规划估算：假设每周 10–15 小时有效投入、沿现有设计并边做边学，首个课程列表真实读取约 8–16 小时；含学习项的只读课程功能累计约 20–35 小时；含真实数据、单管理员管理/导入、GitHub 同步及基础部署备份的首期累计约 100–180 小时。文章/视频和完整课程内容系统不在此范围，未确定的鉴权/进度规则可能增加时间；完成前两项后按实际速度重估，不视为工期承诺。
- 本轮验证限于源码/配置/接口约定对照、只读数据库核实及文档检查；未重跑前端测试，不新增“真实联调通过”的结论。

## 2026-10-27 新增进度

最新小改进：贡献格子 hover 时日期/贡献数在指针旁浮动显示，边缘自动换侧；键盘/触屏也可查看。构建及 6 项贡献图浏览器检查通过。详见视觉文档第 16 节末尾。

当时开发分支 `feat/profile-and-contributions`（现已合入 master）：首页四个主入口、次级 Mail / About、头像返回/打开 About、异速轨道与坠入邮件已实现；About 只有下半区滚动，最小化保留状态。第一阶段构建和 26 项相关浏览器检查通过，本地提交 `df15547`；用户反馈后的次级入口/弹窗字号与 Friend 完整头部图标为 `f011e20`。水下贡献图已完成样例预览，真实贡献数据未接入。详见视觉文档第 15–16 节。后端与 experiments 未改动。

贡献阶段实际验证：`npm test` / 构建通过，完整浏览器回归 44/45 通过；修正新测试的自动滚动观察条件后，4 项贡献图专项全通过，其余 41 项此前已通过。mock 图明确为合成样例，api 无快照只显示占位，未新增 API。用户尚未验收贡献图审美；下一步收集预览反馈，或按教学分工推进真实后端，不擅自生成同步逻辑。

## 0. 本轮前端进度与接续入口

- Git 协作新约定：用户授权按完整逻辑改动主动做本地提交，并结合实际操作讲解提交、分支命名及合并；长期规则见 AGENTS.md 第 6 节。推送、合并和改写历史仍需明确授权。不要因该约定重拆已有历史。

### 历史阶段：新版工作台迁为正式首页，旧公开设计已移除

- 本轮验证：`npm test`、`npm run build` 通过，迁移后的完整 **37 项 Chromium 测试通过**；旧界面专属用例已移除，保留功能的检查已迁到新版路由。产物预览五个公开路由与刷新、兼容跳转、桌面/手机布局通过，无运行时错误。
- 本轮启动的产物预览位于 `http://127.0.0.1:4173/`，供用户查看；不保证会话结束后长期存活。服务未运行时，在 `frontend/` 执行 `npm run preview`。新版迁移已本地提交为 `5ef67a1`，前端初始实现提交为 `dc3db89`；未推送、未部署。

- 用户在第一阶段后明确要求继续其他页面，并追加 Mail 弹窗、全部窗口拖动/关闭/最小化、首页完整路径光效与 Bilibili 入口。本轮已按该授权完成一轮交互预览；下一轮先根据用户实际体验调整，不自行叠加新的视觉方向。
- 最新追加修正：Project 侧栏激活会直接打开对应 README；Learning 类别是可展开的文件夹，叶子学习项可定位并高亮。当前页搜索已有结果列表和 Enter/点击跳转，覆盖未展开学习项以及项目日期、README、目录名；API 读取失败显示不完整和重试。不要再退回“只过滤名字”或“点击侧栏只聚焦节点”的行为。详见视觉文档第 14 节。
- `/` 为新版首页；`/project`、`/learning`、`/blog`、`/friend` 使用同一外壳。旧 `/preview` 及其栏目链接自动跳转，保留查询参数；`/courses/:id` 转到 `/learning?course=id`。已实现头像迁移与姓名展开、抽屉、当前栏目指示、局部搜索、`hjkl` 和 Enter、底部输入方式提示、420ms 整体主题缓动。主色 `#39C5BB`，多区块玻璃，不用背景图。
- Mail 就地打开，地址暂定 `hi@gulfcode.com`；仅复制/调起邮件应用，收信能力未验证。Bilibili 图标连接用户提供的 `https://space.bilibili.com/418181563`，配置在 `frontend/src/config/site.js`。
- Mail、README、终端可拖动或 Alt + 方向键移动、关闭、最小化到底栏。README 恢复阅读位置；终端最小化保留 Command 和草稿。装饰终端仅支持 `cd`、`exit`、Tab 补全；成功导航自动关闭并恢复 Normal。
- 最新反馈已修正：底栏全程保持位置；侧栏只列当前页目录，全站导航位于右上；Learning 展开为 Lectures / Homework / Project 三列，无作业时省略中列；窗口明确半透明。Project 改为可拖动缩放的水面时间轴，悬停/焦点放大、点击下沉回弹，已按用户要求删除左右移动按钮。
- Project 使用 `workspace-projects.json` 中三个已核实公开仓库的本地快照（2026-10-26），显示仓库创建日期和醒目的仓库链接。两个仓库没有根 README，显示真实目录与缺失说明；并非自动 GitHub 同步，旧管理原型不管理这份快照。Learning 详情仍占位，Blog/Friend 尚无真实内容。旧公开首页、课程独立页面、全站搜索侧栏和演示日历已移除；管理原型保留于 `/studio`。没有修改后端/API/数据库、增加依赖、推送或部署。
- Esc 已改为返回站内上一页，无历史内页回首页；终端草稿保留，输入法组词不抢 Esc。无边框命令行与块状光标已实现，修复旧管理页输入样式导致的纵向偏移；Tab 填入完整候选并轮换，Shift+Tab 离开输入。
- 前一轮回归修复（历史，SiteExplorer 现随旧设计移除）：旧 `/` 的 `SiteExplorer` 已补齐 Tab / Shift+Tab 首尾焦点循环，动态搜索结果与无结果状态均覆盖。底栏测试改为等懒加载路由中的底栏出现再开始采样，避免初始引用为空；保留返回首页全程元素不重建、位置稳定的断言。
- 前一轮实际验证（路由迁移前，2026-10-26）：完整 Chromium 端到端检查 **44 项全部通过**（原 43 项加 1 项搜索焦点回归），构建与 `npm test` 通过。此前记录的旧侧栏焦点失败已修复；其他浏览器与真实 Go 联调未验证。复现命令见 [前端 README](frontend/README.md)。
- 本地查看：`frontend/` 下运行 `npm run dev`，打开 `http://127.0.0.1:5173/`。`npm run build` 只生成 dist；查看产物需再执行 `npm run preview`（默认 4173），与旧 `/preview` 路由无关。最新截图为 `docs/references/workspace-feedback-*.png`；具体实现与边界见 [视觉与交互设计](docs/frontend-interaction-design.md) 第 14 节，第 11–13 节为之前阶段记录。
- `docs/frontend-visual-direction.md` 已被用户删除，不恢复，不采用《学习年鉴》。长期协作以 AGENTS.md 为准，后端下一任务仍由开发者主写。

### 历史原型记录（以下视觉决策已被新方案取代）

- 最新视觉阶段：用户喜欢毛玻璃，但要求一个画面只出现一处。当前仅公共顶部导航使用轻透模糊，其他卡片和管理控件保持实色；深浅主题适配，不支持或减少透明度时回退实色。接下来先让用户滚动页面评价强度，不自行增加第二处毛玻璃。
- 毛玻璃阶段验证：构建成功，2 项相关浏览器检查通过；桌面与手机的深浅两色均已滚动截图并确认只有导航启用背景模糊。

- 用户授权 Codex 完成前端，要求极简、减少鸡汤语录；明确不参考 docs/frontend-visual-direction.md 的《学习年鉴》。最新反馈指出开放列表方案过于简化，改以 Apple 的简洁和科技质感为参考。
- 展示名 gulfcode，GitHub 连接核实的账号 gulfcode-cn；本地头像为公开头像副本，仓库与贡献图仍是标明的样例。
- frontend/ 为 Vue 3 + JavaScript + Vite 8 + Vue Router 4 原型：首页、课程占位、管理进度/仓库/导入预览均已实现。见 [启动及实现说明](frontend/README.md)。
- 新增 FR-9 深浅主题：太阳表示浅色，点击变月亮并切深色，反之亦然。主题与语言保存到浏览器 localStorage；课程和管理修改仅在内存。主题默认浅色，刷新前置恢复；存储禁用仍可切换。
- 主题已改为约 520ms 颜色缓动，支持快速反向切换、减少动态效果偏好，首屏恢复不动画。之后每个视觉阶段都给用户看效果，由用户提出审美调整。
- 缓动阶段验证：重新构建成功，5 项主题/存储/响应式相关浏览器检查通过，包含真实中间颜色采样。用户尚未评价过渡节奏，下一步先收集体验反馈，不自行扩大视觉改动。
- 最新首页阶段：实际研究 Apple 官网及官方设计视频文字稿，采用居中大字号姓名、冷灰/炭黑配色、蓝色操作与有层次的内容表面；具体研究记录见 docs/research.md 第 10 节。此阶段等待用户查看效果，不能标为视觉方案已验收，也不自行继续重做管理页。
- 最新首页验证：构建成功，完整 12 项 Chromium 浏览器检查通过；已查看桌面深浅色和手机截图。仍未进行真实 Go 联调或其他浏览器验收。
- api 模式只调用已约定两个 GET，失败不回退样例；没有新建 Go 接口、认证或持久写入。前端响应拦截测试不代表真实接口联调完成。
- 本轮实际验证：构建成功、5 项接口/导入检查及 11 项 Chromium 浏览器检查通过；两种主题覆盖 320/360/768/1440 像素，并查看中文截图。尚未验证其他浏览器与真实 Go 联调，复现命令见前端 README。未提交、推送或部署。
- 本轮只读确认 backend/data/blog.db 是 SQLite，course_editions 已有 CS168 Spring 2025；未发现正式 Go 模块、main.go 或 schema.sql。本轮未修改数据库、实验代码或核心后端。
- 下一项后端任务仍为第 4 节 readCourseEditions()，由开发者主写；随后对接现有前端。不要重复安排已完成的入门实验或重新建已有表。

## 1. 协作方式

长期规则见项目根目录 AGENTS.md。

用户是大二学生，有 C++、Java、Python 和课程项目经验，但 Go、SQL、Web 后端刚入门。项目同时为了实际使用和学习独立后端开发。

- 后端核心逻辑默认由用户写，Codex 讲解、提示、审查和排错。先解释当前功能的用途、必需的新语法与少量验收条件，再让用户动手；按需给局部示例，不默认生成完整业务实现。
- 用户明确要求直接实现、修复或完整参考实现时，执行该任务范围内的请求；授权不会因换一轮对话失效。
- 前端可由 Codex 主要实现；收到具体前端任务后直接推进，遵循已约定 API。
- 当前已经进入正式博客后端开发。新知识随实际功能学习，不再安排一轮独立入门实验。每次说明代码在真实功能中起什么作用。
- 读取代码、诊断环境、任务范围内的常规检查等无需逐项确认。审查默认先反馈具体问题与最小修改方向。
- 保护用户未提交的改动，不擅自覆盖或删除数据；任务范围内可按 AGENTS.md 主动本地提交，推送、合并与部署须有对应授权。区分用户报告成功与本次实际验证。

## 2. 项目与已确认决定

项目目录：/home/crop/blog_project/，主要开发环境为 WSL2；用户提供的发行版名称为 Ubuntu-24.04，用户名 crop。实际环境由接收方核对。

- 后端 Go；数据库 SQLite；前端 Vue。本轮前端实现使用 JavaScript、Vite 和 Vue Router，未引入 TypeScript；这是授权范围内的实现选择，不追溯声称用户此前逐项选定。
- 首个功能继续采用实验已用过的 net/http、database/sql、modernc.org/sqlite；JSON 沿用用户 Go 1.27.3 实验中的 encoding/json/v2。先读取实际 go.mod、代码和 go version，不因旧印象判定该包不可用，也不擅自升级依赖或加入框架、ORM。
- 部署资源为阿里云 2 核 2GB。Caddy、systemd 等部署选择后续再讨论。
- 首期主页包含身份、公开课、选定的 GitHub 项目和贡献图；管理界面先做原型。管理员登录在 UI 与技术栈确认后讨论，当前不接通公开可写接口。
- 界面中文/英文可切换，课程名称和文章按原文展示，暂不自动翻译。文章发布与视频上传属于后续阶段，仅管理员有发布权限。
- 课程版本采用用户选定的往年归档或镜像 URL 识别；数据库另用内部整数 id 关联。source_url 字符串唯一，不声称能自动识别不同镜像、重定向或内容更新。
- 学习进度包括课程学习、HW、Project。单项状态 not_started / in_progress / completed 对应 0 / 0.5 / 1；类别权重、总体状态、空类别、舍入与父子项计分粒度仍待确定，不自行采用 30/30/40 或所有条目等权。
- 为减少手动录入整门课程，已同意后续由聊天 AI 根据版本 URL 整理结构化文件，站内预览、修改、确认后导入；站内粘贴 URL 自动提取再后续升级。
- GitHub 贡献图优先官方 GraphQL，项目优先官方 API；每日同步入库，访客读数据库。同步失败保留旧快照。此功能尚未实现。

相关正式文档优先读取仓库现有版本：README.md、docs/requirements.md、docs/research.md、docs/design.md。旧设计里的“当前任务：建表”是当时的安排；最新进度以本交接、用户反馈和代码核对为准。需求文件可能被重命名，先查找，不用旧草稿覆盖更新的内容。

## 3. 已有学习与实际进度

### 3.1 入门实验：已经结束，保留作参考

目录曾使用 experiments/http-hello/ 和 experiments/sqlite-hello/。SQLite 实验数据库为 experiments/sqlite-hello/progress.db，表为 learning_items。

用户已亲写并运行：
- Go 读取 SQLite 中一条记录，返回结构体与 error。
- 参数化查询、QueryRow(...).Scan(...)、无记录与一般错误处理。
- net/http 注册处理函数，返回 JSON；用户明确报告 /learning-item 已得到 200。

用户已接触 :=、nil、多返回值、结构体、defer、参数占位符和 HTTP 响应流程，但仍可能需要用具体代码解释。切片、append、多行查询与 rows 的遍历是刚介绍的新知识，不能当成已经掌握。

曾有代理导致本地 curl 返回 502，绕过代理后用户报告 200。需要复查本地请求时可用 curl --noproxy '*'，不要求为此修改全局代理。不要因为旧错误重新阻塞开工。

原助手没有独立运行这些实验，也未收到 404、500、Go 写入持久化全部通过的证据。

### 3.2 正式后端：课程版本表已建立并读到样例

用户最初提供的建表字段为：
- id INTEGER PRIMARY KEY
- course_name TEXT NOT NULL
- edition_label TEXT NOT NULL
- source_url TEXT NOT NULL UNIQUE

曾误用命令 sqlite3 -column -header schema.sql，把 schema.sql 当成数据库打开，表名最初为 schame_items。助手解释了数据库文件和 SQL 文本文件的区别，并建议将表改名为 course_editions、数据库放到 backend/data/blog.db。

随后用户说已完成，并给出了 SQLite 截图，截图确认：

~~~text
SELECT * FROM course_editions;
id  course_name  edition_label  source_url
1   CS168        Spring 2025    https://sp25.cs168.io/
~~~

2026-10-25 已在实际工作区只读复核：数据库位于 backend/data/blog.db，course_editions 表定义及该样例与截图一致。

尚不能据此确认：
- 当前未发现 schema.sql，不能据旧截图推断已有可重建的 SQL 脚本。
- 保存的建表脚本、样例脚本能否重建当前数据。
- 重复 source_url 与缺少必填字段是否确实被拒绝；用户没展示对应测试输出。
- 当前 backend 中未发现 main.go、go.mod 或多行查询函数。

后续按实际新改动接续，不重复要求用户证明本轮已核实的位置和数据。不要盲目打开不存在的路径创建空数据库，也不要把少量样例表述为完整公开课。

## 4. 下一项后端编码目标：读取课程版本列表

这不是新的准备实验，而是正式博客的第一个数据读取功能。先查已有实现，已写过就审查并从实际断点继续。

由用户实现：

~~~go
func readCourseEditions() ([]CourseEdition, error)
~~~

CourseEdition 字段：
- ID int
- CourseName string
- EditionLabel string
- SourceURL string

查询：

~~~sql
SELECT id, course_name, edition_label, source_url
FROM course_editions
ORDER BY id;
~~~

需要解释并指导用户使用：
1. []CourseEdition 是切片；建立空的非 nil 切片，成功但无数据时保留空列表。
2. append 返回添加后的切片，要保存返回值。
3. db.Query 返回 rows 与 err；成功后 defer rows.Close()。
4. for rows.Next() 循环，在每一轮 Scan 到一个 CourseEdition，检查错误，再加入切片。
5. 遍历结束检查 rows.Err()；成功返回列表与 nil，失败可返回 nil 与 error。

本步验收：在用户现有 Go 项目中调用函数，能读取并打印包含 CS168 的列表，读取/遍历错误会向上传递。Go 模块尚未初始化时，指导必要的项目配置，避免擅自覆盖已有 go.mod 或依赖版本。

本步完成后，再接入下述 HTTP 接口；不要求用户一次写完数据库函数、两个接口与整个前端。

## 5. 紧接着的接口与边界

GET /api/course-editions：
- 成功状态 200，Content-Type: application/json。
- 返回 JSON 数组，按 id 升序；空表返回 []，不是 null，也不是 404。
- JSON 字段：id、course_name、edition_label、source_url；Go 结构体可通过 json 标签映射。
- 内部故障返回 500 和 {"error":"internal_error"}，详细错误在服务端日志中记录。
- JSON 写出失败时记录日志，不在已写出的响应后追加第二份错误响应。

示例：

~~~json
[
  {
    "id": 1,
    "course_name": "CS168",
    "edition_label": "Spring 2025",
    "source_url": "https://sp25.cs168.io/"
  }
]
~~~

第一小轮完成标志：Go 接口确实从 SQLite 读到课程版本列表；将已实现的前端切为 api 模式，打开 `/learning` 可看到该课程。

更完整的首个功能还包括 learning_items 表及 GET /api/course-editions/{id}/items，见 docs/design.md；课程版本列表跑通后再做。已知版本没有学习项返回 200 和 []，不存在版本返回 404。当前不输出未确认算法下的总体百分比。

## 6. 接收方开始时怎么做

1. 确认工作目录、适用的 AGENTS.md、git status；按需读取当前代码与项目文档。
2. 阅读本轮前端 README 和本交接第 0 节，检查自交接后的新改动。数据库位置、表和样例已核实，除非有新变化无需重复要求用户说明。
3. 用几句话说明“已完成什么、当前功能是什么、下一步用户写什么”。如已存在 readCourseEditions，优先审查；不存在则解释必要的新知识并让用户先写。
4. 后续按实际进度更新本交接或仓库已有进度记录，避免多份过期状态并存。

本次交接不要求接收方先全面重写文档、生成整个后端、重选技术栈或完成所有后续功能。
