# gulfcode 博客前端

> 新工作台已成为 `/` 首页。旧公开首页与全站搜索侧栏已移除；`/preview` 旧链接自动跳转。管理页入口为 **http://127.0.0.1:5173/studio/progress**，目前首页不放入口，可收藏该地址。实际交互范围见 [视觉与交互设计](../docs/frontend-interaction-design.md)。

Vue 3 前端。展示名为 `gulfcode`，GitHub 账号为 `gulfcode-cn`。前端核心目录在这里，Go 和 SQLite 位于 `backend/`。API 模式已接入贡献日历、公开项目时间轴、仓库同步与勾选、课程读取、管理员登录与退出、学习项状态保存、新课程导入和[友链管理与公开展示](#友链管理与公开展示)。mock 模式保留独立的本地编辑与导入原型。

## 本地启动

在 **WSL 普通终端**中执行：

```sh
cd ~/blog_project/frontend
npm install
npm run dev
```

打开终端打印的 `http://127.0.0.1:5173/`。该终端需要持续运行，按 `Ctrl+C` 停止。端口已占用时会明确报错，不会悄悄改端口。

构建与启动服务是两步：`npm run build` 只生成 `dist/`，不会启动 5173。查看构建产物请运行：

```sh
npm run build
npm run preview
```

打开终端打印的地址，默认 `http://127.0.0.1:4173/`，终端保持运行。`npm run dev` 则通常使用 5173 并实时更新源码。`npm run preview` 与旧 `/preview` 路由无关；前者是启动预览服务器的命令。修改源码后，产物预览需要重新构建。部署时由静态服务器提供 `dist/`，并将 `/project` 等前端路由回退到 `index.html`；本轮没有部署。

本轮实际开发环境：Node.js 24.13.0、npm 11.6.2。Vite 8 需要 Node.js 20.19+ 或 22.12+；依赖版本固定并保存于 `package-lock.json`。

## 当前页面与交互

- `/` 使用深浅两套海图等深线。中央是原像素头像、弧形姓名、单弧和 Mail 圆点。四张入口卡在手机上排为两列。底栏显示北京时间与输入方式。[桌面实图](../docs/references/workspace-v2-desktop-home.png) · [手机实图](../docs/references/workspace-v2-mobile-home.png)
- `/project`：当前项目目录、内容搜索、可拖动缩放的水面时间轴与 README 阅读窗口。点击侧栏项目或按 Enter 可打开详情。API 模式只展示已勾选的仓库，以创建时间排序，详情包含简介、语言、仓库与 GitHub README 入口。mock 模式沿用附带 README 和目录的本地快照。头像缩小平移到左上，环绕姓名同步展开。
- `/learning`：课程版本与学习清单；`?course=id` 在新外壳内显示课程详情占位。沿用已有 mock/API 数据边界。侧栏按课程 → 类别文件夹 → 具体学习项展开，点击学习项会定位并高亮对应行；清单按 Lectures / Labs / Homework / Projects 纵列排列，无实验或作业时省略对应列；窄屏在清单内部横向滚动。
- `/blog` 暂无文章，手记封面旁的「浏览项目」打开 Project。
- `/friend` 展示已发布的友链。桌面端可在 [ASCII 水面](../docs/frontend-interaction-design.md#friend-桌面端)上拖动头像，悬停或聚焦展开卡片。手机保持原卡片列表。目录和搜索结果可定位卡片，点击卡片在新标签页打开主页。空列表保留双岛插画，Mail 仍在原地打开。API 模式可打开「申请友链」，复制本站资料、填写并提交申请。
- About、Mail、README、终端均可拖动、关闭及最小化到底栏。标题栏支持 Alt + 方向键移动；README 恢复阅读位置，终端最小化保留输入。窗口状态仅在本次页面会话中保留。
- Project 贡献图位于水面下方，独立于时间轴拖动和缩放。点节点会触发短暂水下光圈。悬停、点击和键盘聚焦可查看日期与次数，方向键或 hjkl 移动，Home / End 到首尾。小屏可局部横向滚动。
- 贡献图默认从今年 1 月 1 日显示到 UTC 今天。桌面从右侧切换年份，手机从图表上方切换。往年显示完整日历年。mock 模式标注样例，API 模式用同一份 Go 快照切换年份。
- 首页四个主入口为 Project / Blog / Learning / Friend，下方 Mail / About me 打开窗口。首页头像打开 About，内页头像回首页；轨道支持连续加减速、暂停与点击坠入。About 固定资料头，仅详细介绍滚动，隐藏词揭开后会话内保持显示。
- Mail 和 About 显示 `hi@gulfcodecn.com`。Mail 支持复制地址，两个窗口均可通过 `mailto:` 调起邮件应用。站主已配置该地址的邮件转发。Bilibili 地址在 `src/config/site.js` 配置为 `https://space.bilibili.com/418181563`。
- Normal/Command 叠卡切换，装饰终端支持 `cd`、`exit`、Tab 补全，成功导航后退出 Command。`hjkl` 空间选中、Enter 激活，输入时保留正常打字；Esc 返回上一页，无站内历史时回首页，首页无历史不跳走。终端无圆角输入框，使用跟随编辑位置的闪烁块状光标；Tab 直接填入完整候选，多匹配时连续 Tab 轮换，Shift+Tab 离开输入。

- `/preview`、`/preview/:section`：自动跳到对应的新地址，并保留查询参数。`/courses/:id` 跳到 `/learning?course=id`。未知页面仍显示 404。
- `/studio/progress`：API 模式登录后选择课程、逐项保存状态到 Go；mock 模式仅撤销或应用到本次预览。
- `/studio/projects`：API 模式登录后可同步 GitHub 公开仓库，勾选或取消会立即保存。mock 模式使用独立演示清单。
- `/studio/friends` 在 API 模式下支持登录后直接发布、按状态查看、审核申请、下架和恢复。mock 模式只显示如何进入 API 模式，访客页显示标明样例的空列表，不提供申请入口。
- `/studio/import`：API 模式下，登录、选择 v1 JSON、预览并确认新增课程，网页中的同版本更新待接入差异预览。mock 模式支持文件选择、拖放、示例下载、可编辑预览、重复版本差异、取消与确认。
- 界面支持中文/英文切换；语言与主题偏好保存到 `localStorage`，业务数据不存入其中。
- 导航栏太阳表示当前浅色，点击切到深色并变成月亮；点击月亮切回浅色。覆盖首页、课程占位页、管理原型及错误页。

mock 模式中的管理改动存于页面内存，刷新会恢复样例。该模式的 Project 时间轴使用 2026-10-26 的本地快照。API 模式的时间轴、侧栏、搜索和项目窗口共享同一份访客仓库列表。

总进度的权重与总体状态规则仍待确认，因此课程总体进度显示占位，不计算虚构的百分比。课程学习、HW、Project 各项状态可以独立查看和编辑。当前样例只覆盖少量交互，不是完整 CS168 清单。

主题首次访问默认浅色，不自动跟随系统；手动选择后站内跳转、刷新与再次访问均保留同一来源下的选择。当前实现使用 `gulfcode-theme` 保存 `light` / `dark`，在 Vue 加载前恢复，避免深色访问先闪白。存储被禁用时仍可切换，但刷新恢复浅色。按钮支持 Tab 聚焦、Enter/空格激活，中文与英文标签均说明当前主题及切换动作。切换主题不会丢失尚未应用的表单修改，也不会请求后端。

当前公开页面使用约 420ms 的整体颜色缓动，保留减少动态效果支持。旧版视觉过程作为历史记录保存在设计文档，已经不再是公开首页。

## 对接 Go 只读接口

默认使用 `mock`（样例）模式。准备对接时：

```sh
cd ~/blog_project/frontend
cp .env.example .env.local
```

将 `.env.local` 改为：

```dotenv
VITE_DATA_SOURCE=api
GO_API_TARGET=http://127.0.0.1:8080
```

`GO_API_TARGET` 改成实际 Go 服务地址，重新启动 `npm run dev`。浏览器只请求相对路径，由 Vite 代理到 Go：

```text
GET /api/course-editions
GET /api/course-editions/{id}/items
GET /api/github/contributions
GET /api/github/repositories/gulfcode-cn
GET /api/friends
```

字段遵循 [现有系统设计](../docs/design.md)。没有新增后端路由。列表成功时必须返回 JSON 数组，空列表为 `[]`；学习项必须属于请求的课程版本。接口模式中的错误会显示错误与重试入口，**不会回退为样例并假装读取成功**。请求默认 10 秒超时，属于当前前端实现设置，并非产品性能承诺。

打开 `/project`，在浏览器 Network → Fetch/XHR 中输入 `contributions` 并刷新。访客可以看到同源 GET 请求，开发时通常经过 5173 的 Vite 转发到 8080 的 Go。打开 **Response** 查看以下字段。

- 首次同步前，Go 返回 `{"calendar":null,"days":[]}`。页面显示空状态和 GitHub 主页链接。
- 成功同步后，`calendar.coveredFrom` 与 `coveredThrough` 是已覆盖的首尾日期，决定有哪些往年可选。`syncedAt` 是同步时间。数据库只存有贡献的日期，覆盖范围内缺少某天即为 0。范围外日期以斜纹标记为“尚未同步”。摘要合计仅包含所选年份内已同步的日期。
- 请求失败或 JSON 格式异常时，日历区提供重试。项目时间轴仍可操作。浏览器只读本地接口，后台同步由 Go 调度。

若已有开发库尚缺 `contribution_calendar` 和 `day`，接口会返回 500。备份后从 `backend/` 对该库执行一次 `sqlite3 -bail data/blog.db < migrations/005_add_contribution_calendar_day.sql`；使用最新 `schema.sql` 创建的新库已含这两张表。Go 服务读取已有快照无需令牌，后台拉取新的贡献日历才需要服务端环境变量 `BLOG_GITHUB_TOKEN`。

## 友链管理与公开展示

本地 Go 需要 `friend_links` 表。新库的 `schema.sql` 已包含该表。已有开发库可在 WSL 的 `backend/` 目录用 `sqlite3 -readonly data/blog.db ".tables"` 查看。仅当已有 `repository` 且缺少 `friend_links` 时，先备份再执行一次[迁移 007](../backend/migrations/007_add_friend_links.sql)。以下命令针对本机开发库。

```sh
cd ~/blog_project/backend
sqlite3 -readonly data/blog.db ".backup 'data/blog.before-007-$(date +%Y%m%d-%H%M%S).db'" &&
  sqlite3 -bail data/blog.db < migrations/007_add_friend_links.sql
```

从 `backend/` 运行 `go run .`，在另一个 WSL 终端从 `frontend/` 运行 `VITE_DATA_SOURCE=api npm run dev`。打开[友链管理页](http://127.0.0.1:5173/studio/friends)登录。管理写入校验浏览器地址栏的来源，换主机名或端口时需同步设置 [BLOG_ADMIN_ORIGIN](../backend/README.md#启动和检查)。

测试访客申请前先在服务端配置 [BLOG_FRIEND_IP_SECRET](../backend/README.md#访客申请)。缺少密钥时仍能展示和管理友链。打开浏览器开发者工具的 Network，选 Fetch/XHR，过滤 `friend`。浏览器向 5173 发请求，开发时 Vite 转交给 8080 的 Go。使用 Vite 时让 Go 的 `BLOG_TRUST_PROXY` 保持未设置或设为 `false`。此时 Go 按直连地址识别来源，本机经同一 Vite 代理访问的浏览器可能共用待审名额。

| 操作 | 请求和可观察的结果 |
| --- | --- |
| 登录后打开或刷新管理列表 | `GET /api/admin/friends` 读取管理记录。状态筛选在这份列表上进行，不额外发送请求。 |
| 填昵称、HTTPS 主页并直接发布 | 图标与对方友链页可选，预览只展示文字。`POST /api/admin/friends` 返回 201 后重新读取列表。 |
| 从访客页申请 | 填写昵称、HTTPS 主页、友链页和可选的图标地址。`POST /api/friend-applications` 返回 202 和 `{"result":"received"}` 时显示「申请已收到」。重复申请不会覆盖原资料，公开列表保持不变。 |
| 点击待审核数量、核对回链后通过或拒绝 | 管理页展示截止时间，主页和友链页的主机名不同时提示核实归属。确认后 `PATCH /api/admin/friends/{id}` 发送 `approve` 或 `reject` 及当前版本。成功时用响应中的新状态和版本更新本行。 |
| 下架或恢复 | `PATCH /api/admin/friends/{id}` 只发送操作和当前版本。下架采用响应中的新记录，恢复后重读列表以同步过期清理。409 或结果不明时只重读，由站长核对后决定下一步。 |
| 永久删除已下架的记录 | 点击「删除」核对记录编号和主页地址。按 Esc 或点击「取消」可退出。确认后向同一条 `PATCH /api/admin/friends/{id}` 路由发送 `delete` 和当前版本。200 响应包含删除前的记录，版本保持不变。核对响应后只移除对应编号，保留筛选和录入草稿。404、409 或结果不明时重读列表，不自动重发删除请求。 |
| 打开[公开友链页](http://127.0.0.1:5173/friend)或切回该标签页 | `GET /api/friends` 只返回已发布站点的 `name`、`url`、`icon_url`。站点数、卡片、目录与搜索同时更新。搜索只筛选本页已读取的昵称和主页。 |

提交失败时保留表单。429 `ip_pending` 提示本网络已有待审申请，频率限制时可显示 `Retry-After` 给出的等待时间。新来源遇到限流表满、待审名额已满和申请暂停都返回 503 `applications_unavailable`，使用同一条提示。可在窗口内打开 Mail。最小化或在申请窗口按 Esc 可暂存本页草稿，关闭窗口或刷新页面后不保留。

联调时在两个管理标签页打开同一条待审记录。在第一个标签页通过，第二个仍用旧版本拒绝时应看到 409 提示。若申请已过期也会返回 409，记录已被清理则返回 404。管理页会重读列表，不会重发审核决定。切回访客页检查通过的站点出现在卡片、目录和搜索中。

## 仓库管理与访客联调

启动 API 模式的前后端后，打开 [仓库管理页](http://127.0.0.1:5173/studio/projects)。开发库需已有迁移 006 的 `repository` 表。登录后点击“同步公开仓库”，新仓库默认未勾选。勾选一项，再用未登录的浏览器打开 [Project](http://127.0.0.1:5173/project)，取消勾选后刷新访客页即可看到它消失。允许全部取消。

打开开发者工具的 Network，选 Fetch/XHR，在过滤框输入 `repositories`，可以看见以下请求。

| 页面操作 | 请求 | 可观察结果 |
| --- | --- | --- |
| 登录后打开仓库管理页 | `GET /api/admin/github/repositories` | 全部已同步仓库及各自的 `selected`，未登录返回 401 |
| 点击同步 | `POST /api/github/repositories/gulfcode-cn/sync` | Go 从 GitHub 拉取列表入库，前端重读管理列表 |
| 勾选或取消 | `PATCH /api/github/repositories/select/{id}` | 每次请求翻转一次。即使响应丢失，前端也只重读列表来核对状态 |
| 打开或刷新公开 Project | `GET /api/github/repositories/gulfcode-cn` | 只读取 SQLite 中已选仓库，零选中返回 `[]` |

仓库同步使用匿名 REST 请求，GitHub 限流或同步失败时保留上次成功的数据。访客浏览页面、搜索和勾选操作只访问本站。公开接口提供仓库元数据，README 正文与源文件可在仓库外链中阅读。

## 管理员入口与状态保存

保持 Go 服务运行，从本目录用 `VITE_DATA_SOURCE=api npm run dev` 启动前端，打开 **http://127.0.0.1:5173/studio/progress**。这是供人操作的前端页面；`/api/admin/...` 是页面调用的 Go 接口，不能用它替代管理页。首页目前没有管理链接，可直接收藏地址；若修改了 Vite 端口，地址中的 5173 也要相应调整。

mock 模式仍为原有演示管理页，不请求认证接口。管理员使用已有密码，无需重新初始化；页面不保存密码或 token 到 localStorage/sessionStorage，Cookie 交给浏览器管理。

| 页面操作 | 请求 | 观察结果 |
| --- | --- | --- |
| 打开、刷新或重新聚焦窗口 | GET /api/admin/session | 200 和 authenticated 布尔值，查询故障显示状态无法确认与重试 |
| 输入密码并点击登录或按 Enter | POST /api/admin/login | JSON 正文只有 password；200 后显示已登录，401 提示密码错误；提交完成清空密码输入 |
| 点击退出登录 | POST /api/admin/logout | 200 后显示未登录；失败显示状态无法确认，重试查询，不假装退出成功 |
| 登录后选择课程 | GET /api/course-editions 和 GET /api/course-editions/{id}/items | 读取课程及该课程的学习项；出错可重试，不回退样例 |
| 修改下拉选项、点击该项保存 | PATCH /api/learning-items/{id}/status | 正文如 {"status":"completed"}；200 且响应状态一致后显示已保存 |

验证认证时，在 Network 选择 Fetch/XHR 并过滤 `/api/admin/`。验证保存时改为过滤 `/status`，点击保存后查看请求：方法为 PATCH，Payload（请求正文）只有 status，成功响应为 200 和相同状态的 JSON。浏览器 Request URL 是 5173，由 Vite 转发至 Go 的 8080。认证响应必须含布尔类型 authenticated；HTTP 错误、连接失败及返回数据格式错误分开提示，不回退样例。

保存操作：登录 → 向下滚动到“学习进度” → 选择课程版本 → 调整某个条目的状态 → 点击这一行的“保存”。下拉选项只是草稿，右侧状态标签仍显示最后确认的值；“撤销”不发写请求。保存成功后，公开 `/learning` 页共享新状态；刷新会重新从 Go 读取。保存中禁止重复提交和切换课程；有未保存修改时，离开或切换课程会提示。请求失败保留草稿，401 会重新检查会话并提示登录；重新登录后可继续保存。草稿不写浏览器存储，确认离开或刷新可能丢弃草稿。

代码阅读顺序：`StudioAuth.vue` 的 submitLogin → `lib/api.js` 的 loginAdmin/requestJson → Go handleAdminLogin → JSON 响应 → 组件的 status → 模板切换登录/退出按钮。组件 `<script setup>` 保存状态与事件函数，`<template>` 根据状态展示控件，样式在 `styles/studio.css`。

状态保存链路：`StudioProgress.vue` 的 save → `useBlog.js` 的 saveItemStatus → `api.js` 的 updateItemStatus → Go requireAdmin / handleUpdateCourseItemStatus → store 更新 SQLite → 返回状态 → 更新共享数据与状态标签。此轮未改变 Go 接口、表结构或总进度算法。

2026-11-09 认证阶段验证：`npm test`、`npm run build` 及 13 项相关浏览器测试通过。另使用真实 Vue/Vite、当前 Go routes 和临时 SQLite/样例密码，实际浏览器验证错密码提示、正确登录、HttpOnly Cookie 自动保存、刷新恢复、退出清除 Cookie、旧 token 查询为 false；窄屏无横向溢出，无浏览器运行时错误。测试服务随后关闭，未读取真实密码或写入工作数据库。用户已报告登录成功。

2026-11-10 保存阶段验证：`npm test`、`npm run build` 和 17 项相关 Chromium 用例通过，覆盖保存/撤销、错误保留草稿、失效重登、重复提交保护、离开提示、手机与双主题。另用真实浏览器 → Vite → 当前 Go routes → 新建临时 SQLite，验证保存 200、公开 GET 读回、刷新保留、退出后 PATCH 401；关闭并重新连接 SQLite 后目标状态保留且其他项未变。样例凭证和临时服务均与工作环境隔离；没有读取真实密码或写工作库。已查看桌面双主题/手机截图；截图环境缺少中文字形，中文显示以用户浏览器验收为准。本轮未重跑全部历史浏览器用例，用户的工作库保存与界面体验待验收。

## 资料与代码位置

| 位置 | 用途 |
| --- | --- |
| `src/config/site.js` | 展示名、GitHub 用户名、简介和头像路径 |
| `public/avatar.png` | 当前 GitHub 公开头像的本地副本；可自行替换 |
| `src/views/` | 首页、课程占位、管理页与不存在页面 |
| `src/components/` | 课程卡片、时间轴、浮动窗口、目录搜索和导入预览等 |
| `src/composables/useBlog.js` | 样例状态与读取接口之间的边界 |
| `src/lib/api.js` | 课程读取、管理员认证和单项状态保存请求、超时和响应检查 |
| `src/lib/friends.js`、`src/composables/useFriendForm.js` | 友链接口及响应检查、两种表单共用的输入和长度校验 |
| `src/components/WorkspaceFriendApplication.vue` | 复制本站资料、提交访客申请和处理回执 |
| `src/components/WorkspaceFriends.vue`、`src/components/StudioFriends.vue` | 公开卡片与图标回退、管理表单与状态操作 |
| `src/lib/contributions.js` → `src/components/WorkspaceContributions.vue` | 请求贡献快照、按覆盖范围补出逐日格子，显示在 Project 时间轴下方 |
| `src/components/StudioAuth.vue` | 管理页登录卡片、状态查询、错误提示与退出 |
| `src/components/StudioProgress.vue` | API 模式学习项草稿、逐项保存、撤销与错误提示 |
| `src/components/StudioCourseImport.vue` | API 模式课程文件预览与确认新增 |
| `src/composables/useLanguage.js` | 中英文界面文案 |
| `src/composables/useTheme.js`、`index.html` | 主题切换、本地偏好及首屏恢复 |
| `src/data/demo.js` | 明确标注的开发样例 |
| `src/style.css`、`src/styles/studio.css` | 页面样式与响应式布局 |

新增运行依赖只有 Vue 和 Vue Router；后者负责独立课程 URL 和页面导航。Vite 与 Vue 插件用于开发和构建，Playwright 只用于开发时的浏览器检查。没有引入 UI 组件库、业务状态库或后端框架。

## 课程导入

启动 API 模式的前端并登录管理页，然后从任意目录选择 v1 JSON。预览显示课程信息、分类数量、分组、缺失链接和核查说明。需要调整时，在本机修改文件再选择。点击确认时，前端先向 Go 读取最新课程列表，已存在相同来源 URL 或列表读取失败时停止提交。新增文件通过 `POST /api/course-imports` 作为 JSON 正文提交，由 Go 校验并写入 SQLite。[打开 `/studio/import`](http://127.0.0.1:5173/studio/import)

线上库继续通过已有 SSH 隧道访问，从本机以 API 模式运行 Vite。操作步骤与课程准备资料见下列文档。

- [给 AI 的 JSON v1 输出规范](../docs/course-import-ai-spec.md)：字段、稳定 key、分组、来源与疑点说明，以及完整示例。
- [给管理员的文件输入操作指南](../docs/course-import-guide.md)：准备 JSON、通过 SSH 隧道连接线上 Go，以及在网页确认导入。
- [独立 v1 格式示例](../docs/examples/course-plan-v1.example.json)：虚构课程，可用于格式检查。

### Mock 原型格式

以下是旧原型的演示格式。API 模式的正式清单使用上面的 v1 规范。[演示 JSON](public/examples/course-plan.json)

```json
{
  "course_name": "Example Course",
  "edition_label": "Demo edition",
  "source_url": "https://example.org/course",
  "groups": [{ "key": "project-1", "title": "Project 1" }],
  "items": [
    {
      "key": "project-1a",
      "kind": "project",
      "title": "Project 1A",
      "group_key": "project-1",
      "source_url": ""
    }
  ]
}
```

- `key` 是原型内匹配重复导入项的稳定标记。当前 Go 只读接口未增加这个字段。
- `groups` 是结构分组；学习项通过 `group_key` 引用，分组自身不增加计分项。
- `kind` 只允许 `lecture`、`lab`、`homework`、`project`；来源链接可空，缺失会提示人工核对。
- 首次导入的学习项全部为 `not_started`，不采用文件携带的历史状态。
- 完全相同的 `source_url` 视为同一版本；显示新增、内容变更与保留状态数量。相同 `key` 保留已有状态与编号，文件里缺失的旧项也保留，避免原型静默删除学习进度。
- 取消、文件解析失败或校验失败不修改演示数据；所有应用动作仅修改内存。
- 为限制浏览器预览工作量，当前限制文件 1 MiB、学习项 1–1000 项。这是原型保护设置，不代表最终上传规则。

## 构建与检查

当前路由迁移验证（2026-10-26）：`npm test`、`npm run build` 通过；移除旧设计专属用例、迁移保留功能并新增正式路由兼容检查后，**37 项 Chromium 端到端测试全部通过**。另启动 `npm run preview -- --port 4173 --strictPort`，实际验证 dist 中五个公开路由及刷新、旧链接带查询参数跳转、桌面/手机布局，无浏览器运行时错误。下方 44 项及更早结果为迁移前的历史记录，不是当前用例总数。


```sh
cd ~/blog_project/frontend
npm test
npm run build
```

浏览器检查首次需要安装测试浏览器：

```sh
npx playwright install chromium
npm run test:e2e
```

测试默认自行启动 5173 和 5174 两个临时 Vite 服务，结束后清理。已有预览占用端口时，使用 `PLAYWRIGHT_PORT=5183 PLAYWRIGHT_API_PORT=5184` 隔离测试，无需停止原服务。测试仅为本机回环地址补充代理绕过设置，不改变全局代理。部分 Linux 环境还需要 Playwright 提示的系统库。

早期 Codex 会话曾将浏览器下载到临时目录。只有该目录仍存在且需要复用时，才使用下面的覆盖；正常安装后直接运行 `npm run test:e2e`：

```sh
PLAYWRIGHT_BROWSERS_PATH=/tmp/blog-playwright npm run test:e2e
```

检查范围包括：课程展开与占位路由、双语切换与刷新、头像失败、键盘查询贡献、状态撤销/应用、仓库空选择、导入错误/取消/重复版本、接口正常/空数据/失败/重试；主题键盘切换、刷新保存、Vue 加载前恢复、存储禁用降级，以及两种主题在 320、360、768、1440 像素下的页面溢出检查。截图生成在忽略提交的 `test-results/` 中。

浏览器检查环境为 Linux 中的 Playwright Chromium 156.0.8078.4；WSL 截图使用可读的 Windows Microsoft YaHei 字体（临时 fontconfig 配置，不将字体打包入网站）。这不等于 Windows 实机浏览器或 Firefox、Safari、Edge 已通过验收。Go 真实接口、GitHub 同步和部署仍未验证。

2026-10-25 实际执行结果：`node tests/contracts.test.js` 的 5 项检查通过，`npm run build` 成功，`npm run test:e2e` 的 11 项浏览器检查通过。已人工查看桌面深色首页、手机浅色首页与手机深色导入表单截图。临时测试浏览器若被清理，重新执行安装命令；本次测试还设置了 `FONTCONFIG_FILE=/tmp/blog-qa-fonts/fonts.conf` 来使用 WSL 可读的中文字体。

同日主题缓动增补：重新构建成功，执行 `npm run test:e2e -- --grep 'theme|storage'`，5 项相关检查通过。新增检查采样过渡中的实际颜色，验证页面与页头同步、快速反向切换、减少动态效果，以及原有主题保存和两种主题的响应式布局。当前共 12 项浏览器用例，本轮仅重跑上述 5 项相关检查；切换的主观舒适度等待用户实际预览反馈。

随后 Apple 参考首页阶段：重新构建并运行完整浏览器检查，12 项全部通过；新配色同步到首屏主题恢复及断言。实际查看了桌面深浅色与手机首页截图，主观视觉方向仍待用户评价。此次没有增加依赖或改动后端。

毛玻璃导航阶段：构建成功，重跑主题颜色过渡和双主题响应式共 2 项浏览器检查通过；另在 1440/360 像素、深浅两色下滚动检查并截图，确认只有 site-header 使用背景模糊。本轮不声称完整用例或其他浏览器再次通过。

新视觉第一阶段（同日）：构建与 `npm test` 通过；`workspace.spec.js` 的 4 项 Chromium 检查全部通过，另有 2 项旧首页与旧主题回归通过。本轮未重跑全部旧用例，未验证其他浏览器或真实 Go 联调。截图及已知阶段边界见视觉文档第 11 节。

新工作台交互阶段（2026-10-26）：构建与 `npm test` 通过。分批执行 12 项新工作台检查与 3 项相关旧页面/接口回归，合计 15 项不同用例通过；最后对身份迁移和首页入口补跑通过。覆盖窗口拖动/最小化/恢复/关闭与焦点、README 阅读位置、终端输入与补全、课程占位、抽屉、箭头光效、主题及手机布局。未重跑全部历史用例，未验证真实 Go 联调或其他浏览器。截图见视觉文档第 12 节。

使用反馈修正（同日，最新）：底栏布局、当前页目录、三列清单、半透明窗口、真实仓库入口、水面节点拖动/缩放及 Esc/终端编辑均已更新。构建、`npm test` 通过；工作台 21 项用例与 3 项旧首页/只读接口回归分批通过，共 24 项不同用例。覆盖无 Homework、手机键盘访问远端节点、减少动态效果和全程底栏位置采样。截图见视觉文档第 13 节。早先广泛 grep 同时选中了旧 `/` 侧栏焦点循环用例，该旧用例失败，本轮未改动其实现，不声称全部历史检查通过。

目录与内容搜索修正（2026-10-26，最新）：新增 `useWorkspaceSearch.js` 与结果列表，共享侧栏和正文匹配范围。搜索涵盖未展开学习项及当前项目的日期/README/目录名；使用已有只读接口，不请求新搜索 API。新增 6 项目录与搜索用例、17 项既有交互用例全部通过（23 项）。已查看桌面目录、搜索、选中行和手机布局，无浏览器运行时错误。未重跑全部旧页面检查；本轮 `npm run build` 与 `npm test` 均通过。

端到端回归修复（2026-10-26，当前验证结果）：已复现并修复旧 `/` 侧栏的 Tab 焦点逸出。`SiteExplorer` 在首尾循环 Tab / Shift+Tab，每次按键重新读取可见、可用的控件，适配搜索结果变化；Esc 关闭和焦点恢复保持原行为。原用例增加反向遍历，新增搜索有结果、无结果及清空后的首尾循环检查。全量运行还发现底栏采样可能早于懒加载路由挂载，现等待底栏可见再保存引用，保留全程同一元素、位置稳定和可见性断言。最终全部 **44 项 Chromium 用例通过**，`npm test`、`npm run build` 通过；上述历史侧栏失败已解决。没有新增依赖或改动后端，其他浏览器和真实 Go 联调仍未验证。

本轮全量复现命令（WSL，`frontend/`；使用默认安装的 Chromium）：

```sh
PLAYWRIGHT_PORT=5183 PLAYWRIGHT_API_PORT=5184 npm run test:e2e
```

```sh
PLAYWRIGHT_PORT=5183 PLAYWRIGHT_API_PORT=5184 FONTCONFIG_FILE=/tmp/blog-qa-fonts/fonts.conf PLAYWRIGHT_BROWSERS_PATH=/tmp/blog-playwright npm run test:e2e -- tests/browser/workspace-directory-search.spec.js tests/browser/workspace-interactions.spec.js
```

本轮相关回归命令（WSL，`frontend/`）：

```sh
PLAYWRIGHT_PORT=5183 PLAYWRIGHT_API_PORT=5184 FONTCONFIG_FILE=/tmp/blog-qa-fonts/fonts.conf PLAYWRIGHT_BROWSERS_PATH=/tmp/blog-playwright npm run test:e2e -- --grep 'workspace|homepage, course route|API mode uses agreed reads|API failures can retry'
```

在已安装依赖的 WSL 工程中运行 `npm run dev`，打开 `http://127.0.0.1:5173/`；终端需持续运行。若默认端口被占用，可运行 `npm run dev -- --port 5175` 并打开对应地址。此次检查用的临时服务在结束时停止，没有部署。

复现新首页浏览器检查（项目根目录下已有临时浏览器缓存的本次 WSL 环境）：

```sh
cd ~/blog_project/frontend
FONTCONFIG_FILE=/tmp/blog-qa-fonts/fonts.conf PLAYWRIGHT_BROWSERS_PATH=/tmp/blog-playwright npm run test:e2e -- --grep workspace
```

新界面由 `src/views/WorkspaceHomeView.vue`、`WorkspaceIdentity.vue`、`WorkspaceContent.vue`、`WorkspaceWindow.vue`、`WorkspaceDirectory.vue`、`ProjectTimeline.vue`、`TerminalCommandLine.vue`、`WorkspaceReadme.vue` 及 `workspace.css` / `workspace-interactions.css` 组成，通过路由元数据隔离旧外壳。主题沿用现有偏好存储，但使用 `toggleSoftTheme()`，不调用圆形截图揭幕。临时字体/浏览器路径不是项目依赖；其他环境按上面的安装与测试说明配置。

`npm run build` 生成 `dist/`；`npm run preview` 可以本地检查构建产物。生产部署仍待后续设计：静态服务需要为页面路由回退到 `index.html`，并将 `/api/` 单独交给 Go，避免把 HTML 当作接口结果。当前没有执行部署。

本轮新增验证（2026-10-27）：`npm test` 与构建通过；完整 Chromium 回归 44/45 通过，修正一项贡献图测试的自动滚动观察条件后，贡献图 4 项专项通过（其余 41 项此前已通过）。覆盖 About 固定头部、滚动与最小化、轨道交互、头像返家、贡献图键盘、独立缩放、波纹、手机溢出与 API 无快照状态。截图位于 `test-results/profile-*.png`、`test-results/contributions-*.png`，为不提交的本地产物。

## 已过时学习项（2026-11-17）

API 返回 `is_outdated: true` 的学习项在清单、目录、搜索结果和管理员列表标注“已过时 / Outdated”，标题弱化但不隐藏或禁用；原学习状态仍可查看和编辑。相同 key 再次导入后，服务端解除标记，重新读取清单即可更新显示。标签和学习进度互不替代，现有排序、类别计数及总体进度占位保持不变。

在 mock 导入原型中移除旧项再确认，可演示过时标记，重新加入相同 key 可演示恢复。API 模式的网页支持新增课程，重复导入的过时标记与恢复行为由 Go 负责。[数据库迁移说明](../backend/README.md)
