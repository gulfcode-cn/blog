# 个人博客需求文档（Personal Blog Requirements）

> **版本 / Version**：v0.5.7（补充 Lab 学习项 / lab learning items）　**日期 / Date**：2026-11-10
>
> **状态 / Status**：核心需求与当前阶段边界已明确，足以进入 UI 原型；完整业务实现仍需收口第 9 节的计算与展示规则。本稿未标记为已批准的完整开发基线。 / Core needs and current phase boundaries are clear enough for UI prototyping. Resolve Section 9 calculation/display rules before full business implementation. This is not marked as an approved full development baseline.
>
> **文档负责人 / Owner**：站点所有者（本人） / Site owner　**评审 / Review**：AI 辅助评审；最终需求取舍由站点所有者确认。 / AI-assisted review; final requirements decisions belong to the site owner.
>
> **本文档 / About**：中英双语对照。中文为原始需求，英文为逐段翻译，紧随其后以引用块呈现；代码、字段名、URL 和专有名词保持原文不译。 / Bilingual document. Chinese is the source text; the English translation follows each paragraph in a blockquote. Code, field names, URLs, and proper nouns remain unchanged.
>
> **阅读方式 / Reading guide**：中文为准，保留需求编号。第 3 节定义阶段边界，第 6 节记录决策，第 9 节区分原型前、业务实现前及后续阶段的事项；历次变更见第 10 节。 / Chinese is authoritative; IDs are retained. See Section 3 for phase scope, Section 6 for decisions, Section 9 for prototype/implementation/later-stage gates, and Section 10 for history.

---

## 1. 背景与目标（Background and Goals）

### 1.1 背景（Background）

这是一个部署在公网服务器上的个人博客，也是我目前第一个可以称为“项目”的作品。它首先是一个公开的个人主页：访问者应能快速了解我是谁、正在学习什么、做过哪些项目，并能方便地跳转到 GitHub 查看代码和更多内容。

> This is a personal blog deployed on a public server and, at present, my first piece of work that qualifies as a "project." Its primary role is a public personal homepage: visitors should quickly understand who I am, what I am learning, and what I have built, and should be able to jump to GitHub for code and further details.

当前先完成主页和管理界面原型；管理员登录在 UI 和技术栈确认后讨论，文章与视频放到后续阶段。课程详情暂为占位页。本稿同时记录后续真实数据接入和内容发布目标，不把它们全部列为当前原型交付。

> First complete homepage and admin UI prototypes. Discuss sign-in after UI/stack confirmation; defer articles and videos. Course details remain placeholders. This draft also records later integration and publishing goals without requiring them all in the prototype.

### 1.2 目标（Goals）

- **学习目标**：独立完成需求分析、技术调研、系统设计、关键后端实现、测试与 Linux 部署，能够解释关键设计及取舍。前端可较多借助 AI，后端核心学习与决策由本人主导；不为学习强行增加产品功能。

> - **Learning goal**: Independently carry out requirements analysis, technology research, system design, core backend implementation, testing, and Linux deployment, and explain key design choices. AI may assist more with the frontend; the owner leads backend learning and decisions. Learning does not require adding unnecessary product features.

- **资源约束**：已有阿里云 2 核 2GB；Go、SQLite 和 Vue 已确认（Vue 按此前建议使用 Vue 3）。本轮前端实现采用 JavaScript、Vite 与 Vue Router，依据及边界见 research.md；后端框架与部署继续按对应阶段讨论。

> - **Resources**: Existing 2-core, 2GB server; Go, SQLite, and Vue are confirmed (Vue 3 as previously proposed). The frontend implementation uses JavaScript, Vite, and Vue Router; see research.md for rationale and boundaries. Discuss backend frameworks and deployment in their respective phases.

- **身份展示**：在首页清晰展示头像和姓名。

> - **Identity**: Clearly present the owner's avatar and name on the homepage.

- **学习轨迹**：总览显示百分比与课程状态；课程回放/章节、HW 和 Project 都属于学习进度，按各学习项状态汇总的具体规则待确认。

> - **Learning journey**: Show percentage/course status. Lectures/chapters, HW, and projects all count toward progress; confirm state-based aggregation rules.

- **项目经历**：优先通过 GitHub 官方 API 读取公开仓库数据，只展示本人选中的仓库。

> - **Portfolio**: Prefer official GitHub APIs for public repository data and show only owner-selected repositories.

- **GitHub 活跃度**：展示 GitHub Contribution Graph，体现近期活跃度。

> - **GitHub activity**: Display the GitHub Contribution Graph to show recent activity.

- **可持续更新**：课程、项目和个人资料可以随进展持续更新。

> - **Maintainability**: Courses, projects, and profile information can be kept up to date over time.

### 1.3 成功标准（Success Criteria）

评审约定：需求按阶段验收。原型完成不等于数据库、同步任务或鉴权已实现；未确认的进度表达、上传限制和技术选择不视为已批准。

> Review convention: accept requirements by phase. Prototypes do not prove database, sync, or authentication integration. Unconfirmed progress formats, upload limits, and technologies are not approved.

- 新访客无需额外说明，就能指出身份、课程、项目、GitHub 活跃度四个区块各自表达什么；上线前邀请至少 1 位未参与开发的人试用并记录反馈。

> - A first-time visitor can identify the purpose of the identity, courses, projects, and GitHub activity sections without explanation. Before release, ask at least one person uninvolved in development to try the site and record feedback.

- 已配置的外部链接与预期目的地一致；验收时逐一检查，无公开仓库的项目不生成仓库链接。不承诺外部站点持续可用。

> - Configured external links match their intended destinations and are checked individually at acceptance. Projects without public repositories have no repository link. Continuous availability of external sites is not guaranteed.

- 第三方服务异常时，首页仍能正常浏览。

> - The homepage remains usable when a third-party service fails.

- 原型阶段个人资料本地修改；正式管理阶段通过 UI 保存后，重新加载可见。业务数据不因重新发布页面代码而丢失。

> - Edit profile data locally during prototyping. In functional administration, UI saves appear on reload. Redeploying page code preserves business data.

---

## 2. 用户与权限（Users and Permissions）

### 2.1 角色（Roles）

**访客（Visitor）**

访客是未登录的普通访问者，可以浏览所有公开内容，并点击跳转到外部链接。

> A visitor is an anonymous user who can view all public content and follow external links.

**管理员（Admin）**

管理员是站点所有者，目前仅本人；角色不以站内登录系统已存在为前提。当前原型不实现登录，头像和姓名由本人本地修改，课程进度管理 UI 保留。正式开放网页写入、发布或上传前完成服务端鉴权。

> The sole admin is the owner; the role exists before sign-in. The prototype has no sign-in, with local profile edits and a course-progress admin UI. Complete server-side authentication/authorization before public web writes, publishing, or uploads.

### 2.2 权限原则（Permission Principles）

- 无登录的原型若公开演示，只开放读取；管理界面使用样例或本地预览，不开放未鉴权的公网写接口。正式阶段所有资料、进度、仓库选择、文章与视频写操作仅管理员可执行。

> - Public demos without sign-in are read-only. Admin prototypes use samples or local previews, with no unauthenticated public write APIs. Functional profile, progress, repository-selection, article, and video writes are admin-only.

- 访客无需注册或登录即可浏览全部公开内容。

> - Visitors can view all public content without registering or signing in.

- 管理员登录方式等 UI 和技术栈确认后讨论；此事与后台访问 GitHub 所需令牌是两个问题。

> - Discuss admin sign-in after UI/stack confirmation; it is separate from any token needed by GitHub sync.

---

## 3. 范围（Scope）

### 3.1 当前阶段（Current Phase）

**已确认**：先做主页与管理界面原型，包括身份、课程、选中项目、贡献图、中英切换，以及课程进度编辑、仓库选择的 UI。头像和姓名在本地修改，课程详情可跳转到占位页。

> **Confirmed**: Build homepage/admin prototypes first: identity, courses, selected projects, contributions, language switching, progress editing, and repository selection. Edit profile data locally and link courses to placeholders.

原型可使用样例数据，但应区分已接入与未接入的能力；不把样例或模拟保存当作真实同步和持久化通过验收。

> Samples are allowed, with integrated and unintegrated behavior distinguished. Samples or simulated saves do not pass sync or persistence acceptance.

### 3.2 后续真实数据与管理（Real Data and Administration）

**已确认需求**：贡献数据每日同步一次存入数据库，访客访问只读数据库；项目优先官方 API，展示由本人选择。课程进度由管理员通过 UI 手动修改并保存。登录稍后讨论，正式公网写入在服务端鉴权完成后启用。

> **Confirmed needs**: Daily contribution sync into a database, database-only visitor reads, official repository APIs and owner selections, and manual admin UI progress saves. Discuss sign-in later; authenticate before public writes.

课程清单导入路线已确认：AI 在聊天中整理文件，博客负责上传预览与确认入库；站内 URL 自动提取留待后续。M0 演示流程，M3 接入权限与真实保存。

> Course-plan importing is confirmed: AI in chat prepares files and the blog handles upload/preview/confirmation. In-site extraction is deferred. M0 demonstrates the flow; M3 integrates authorization and persistence.

### 3.3 后续内容发布与排除项（Later Publishing and Exclusions）

**已确认方向**：文章和视频放到后续阶段；只有管理员可以上传、修改、发布。视频上传是期望能力，大小、格式、总配额和存储方式尚未定义。

> **Confirmed direction**: Defer articles and videos; only the admin may upload, edit, or publish. Video upload is desired, with size, format, quota, and storage undecided.

不自动加入访客账号、多管理员、评论、搜索或完整课程资源详情；文章按原文展示，不自动翻译；不自动展示所有 GitHub 仓库。

> Visitor accounts, multiple admins, comments, search, and full course resources are not implicitly included. Articles retain their original language without automatic translation. Repositories are not all published automatically.

---

## 4. 功能需求（Functional Requirements）

优先级定义：

- **P0 — 必须有**：所属阶段的必要能力，不表示全部必须在当前原型完成。

> - **P0 — Must have**: Required for the assigned phase, not all in the current prototype.

- **P1 — 应该有**：所属阶段建议完成，排期待确认。

> - **P1 — Should have**: Recommended for its phase, with scheduling to confirm.

- **P2 — 可以有**：后续可选能力，不阻塞当前原型。

> - **P2 — Could have**: Optional future behavior, not blocking prototypes.

### FR-1 个人资料展示与修改（Profile Display and Editing）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

首页展示头像与姓名。当前原型由本人本地修改并发布；未来若支持站内资料编辑，仅管理员可操作，UI 与登录设计稍后讨论。

> Show avatar/name. The owner edits and publishes these locally during prototyping. Future in-site profile editing is admin-only, with UI/sign-in design deferred.

访客只能查看。头像缺失或加载失败时应显示默认占位，不能出现破图。

> Visitors can only view them. If the avatar is missing or fails to load, a fallback must be shown instead of a broken image.

#### 验收标准（Acceptance Criteria）

- **AC-1.1** 首页展示当前头像和姓名。

> - **AC-1.1** The homepage displays the current avatar and name.

- **AC-1.2** 头像缺失或加载失败时显示默认占位（如姓名首字母），不出现破图。

> - **AC-1.2** If the avatar is missing or fails to load, a fallback (e.g., initials) is shown; no broken image appears.

- **AC-1.3** 访客无资料编辑入口；当前不要求登录。管理界面原型不赋予访客真实写入权限。

> - **AC-1.3** Visitors have no profile editor; sign-in is not required for the prototype. Admin prototypes grant no real visitor write access.

- **AC-1.4** 管理员完成内容修改、校验和发布后，重新加载首页可见新头像或姓名；只在本地保存文件不算完成发布。

> - **AC-1.4** After edits are validated and published, reloading the homepage shows the new avatar or name. Saving files locally is not publication.

- **AC-1.5** 无登录公开演示不开放写入；正式管理阶段匿名或非管理员直接调用写接口不能改变数据。

> - **AC-1.5** Public demos without sign-in expose no writes. Functional admin APIs reject anonymous/non-admin mutations.

- **AC-1.6** 使用最新已发布内容重启服务或按既定流程重新部署后，资料保持不变；头像资源也必须保留。主动回滚历史版本不在此保证内。

> - **AC-1.6** Restarting the service or redeploying the latest published content through the defined workflow preserves profile data and avatar assets. Deliberate rollback to an older version is excluded.

- **AC-1.7** 姓名去除首尾空白后为 1–40 个 Unicode 码点；头像使用本项目维护的 JPEG、PNG 或 WebP 文件，单文件不超过 2MiB。发布前校验，失败则保留上一版有效内容；缺失头像按 AC-1.2 降级。上述数值为本次待审建议。

> - **AC-1.7** The trimmed name contains 1–40 Unicode code points. Owner-maintained avatar files use JPEG, PNG, or WebP and are at most 2MiB. Validate before publication; failure preserves the last valid content. Missing avatars fall back under AC-1.2. These limits are proposed for review.

- **AC-1.8** 修改头像或姓名不影响首页其他内容。

> - **AC-1.8** Changing the avatar or name does not affect other homepage content.

### FR-2 公开课与学习进度（Public Courses and Learning Progress）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

首页总览展示课程名称、总体百分比和课程状态，统计课程回放/章节、Lab、HW 和 Project。学习项状态分值已确认：未开始=0、进行中=0.5、已完成=1。首版按当前学习项等权，分组和已过时项不计分。后续未知课程必须能通过新增数据维护，不需要修改页面代码；课程版本模型见 Q4 的待审建议。

> Overviews show course name, percentage, and status across lectures/chapters, labs, HW, and projects. Scores are confirmed: not started=0, in progress=0.5, completed=1. The first version weights current items equally and excludes groups and outdated items. Add future courses through data maintenance without page-code changes; see Q4 for the proposed edition model.

课程详情仍为占位页，只展示名称、待补充提示和返回入口；章节状态列表放在首页展开区或其他位置，留待 UI 讨论，不据此自动扩展为完整课程详情。

> Course details remain placeholders with name, message, and return link. Decide whether chapter statuses appear in a homepage expansion or another location during UI discussion; this does not implicitly expand course details.

课程进度是管理员维护的业务数据，不因 GitHub 每日同步而延迟；正式保存成功后，访客重新加载应读取新进度。原型不声称已实现持久写入。

> Course progress is admin-managed business data, not delayed by daily GitHub sync. After a functional save, reloads show new progress. Prototypes do not claim durable writes.

#### 验收标准（Acceptance Criteria）

- **AC-2.1** 总览显示总体百分比与课程状态；学习清单可辨识回放/章节、Lab、HW 和 Project，各项显示名称和状态；管理原型支持编辑这些状态。清单在公开页面的位置待 UI 确认。

> - **AC-2.1** Show overall percentage/course status and distinguish lecture/chapter, lab, HW, and project items by name/state. Prototype editing for these states. Public list placement awaits UI confirmation.

- **AC-2.2** 学习项状态为未开始/进行中/已完成，分值分别为 0/0.5/1；百分比为 0–100%。首版无当前项时显示暂无，全部未开始为未开始，全部完成为已完成，其余为进行中。详细约定见 [课程列表接口](design.md#get-apicourse-editions)。

> - **AC-2.2** Item states not started/in progress/completed score 0/0.5/1. Percentages range from 0–100%. The first version shows no progress for an empty current plan, not started when all current items are unstarted, completed when all are complete, and in progress otherwise. See the course list API for the contract.

- **AC-2.3** 点击课程可以导航到对应详情页，并支持键盘操作。

> - **AC-2.3** Selecting a course navigates to its detail page, and the interaction is keyboard-accessible.

- **AC-2.4** 本期详情页展示课程名称、“内容待补充”提示，并提供返回首页入口；不要求资源或进度。

> - **AC-2.4** The detail page shows the course name, a content-coming-later message, and a link back home. Resources and progress are not required.

- **AC-2.5** 没有课程时展示明确的空状态，而不是空白或报错。

> - **AC-2.5** When there are no courses, a clear empty state is shown instead of a blank area or an error.

- **AC-2.6** 正式阶段保存学习项状态后，后端按确认规则计算并返回总览，重新加载一致；课程名与占位页一致，详情仍可暂不展示完整清单。

> - **AC-2.6** After item-state saves, the backend computes the overview under approved rules and returns consistent reload results. Course names match placeholders; full detail lists remain deferred.

- **AC-2.7** 每个已发布课程有独立且唯一的 URL，可直接访问和刷新；不存在的课程 URL 返回明确的不存在页面。修改名称不自动改变 URL。

> - **AC-2.7** Each published course has a unique URL supporting direct access and reload. Unknown course URLs show a clear not-found page. Renaming a course does not automatically change its URL.

- **AC-2.8** Learning 清单中，已有有效 HTTP(S) 资源地址的学习项标题可用鼠标或键盘在新标签页打开原资源。地址为空或无效时显示普通标题。侧边目录和搜索结果继续定位站内清单。

> - **AC-2.8** In the Learning checklist, a title with a valid HTTP(S) resource URL opens the resource in a new tab by mouse or keyboard. Empty or invalid URLs leave the title as plain text. Directory and search results still navigate within the checklist.

- **AC-2.9** 正式阶段校验名称、URL 唯一性和进度值，失败保留旧数据；验证 UI 更新后重启、重新部署仍保留。名称 1–100 码点仍为建议。

> - **AC-2.9** Validate names, unique URLs, and progress; preserve data on failure. Verify UI saves persist across restart/redeployment. The 1–100 code-point name limit remains proposed.

- **AC-2.10** 原型至少演示一门包含课程学习、Lab、HW 和 Project 的课程，以及不同项状态；汇总规则确定后验证全部完成、没有某类别、空清单和新增学习项等场景。分组章节及其子项不得无意重复计分。

> - **AC-2.10** Prototype a course containing lectures, labs, HW, projects, and varied states. After approving rules, verify full completion, absent categories, empty plans, and new items. Avoid unintended double counting of chapter groups and children.

### FR-3 项目展示（Project Portfolio）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

首页只展示本人选择的 GitHub 公开仓库。原型实现卡片、空状态与仓库选择 UI；真实阶段优先使用官方 API 读取名称、简介和链接，选择结果独立保存。

> Display owner-selected public repositories. Prototype cards, empty states, and selection UI. Prefer official APIs for names, summaries, and links; persist selections independently.

这个博客部署在公网服务器上，在我的角度已经可以算作第一个项目；等它的代码仓库公开后，可以作为第一个项目加入展示。

> This blog is deployed on a public server, so from my perspective it already counts as my first project. Once its repository is public, it can be listed as the first project.

仓库元数据来自 API，本站保存哪些仓库被选中；新建仓库不会自动上首页，取消选择后不再展示。

> APIs supply repository metadata; this site stores selections. New repositories do not appear automatically and deselected ones disappear.

#### 验收标准（Acceptance Criteria）

- **AC-3.1** 当前没有项目时，展示明确的空状态文案，页面布局不塌陷。

> - **AC-3.1** With no projects, a clear empty-state message is shown and the page layout remains intact.

- **AC-3.2** 选中的公开仓库显示名称、简介和链接；无简介时显示双语缺省提示。

> - **AC-3.2** Selected public repositories show name, summary, and link; absent summaries use a bilingual fallback.

- **AC-3.3** 点击明确标识的仓库入口，默认在新标签页打开对应 GitHub 仓库；无仓库项目不触发跳转。

> - **AC-3.3** An explicitly labeled repository link opens the matching GitHub repository in a new tab by default. Entries without repositories do not navigate.

- **AC-3.4** UI 可勾选或取消仓库；正式保存后首页只展示选中项；鉴权接入前不在公网开放真实选择写入。

> - **AC-3.4** Select/deselect via UI; functional saves control public visibility. No public selection writes before authentication.

- **AC-3.5** 博客自身的仓库公开后，可以作为一个项目展示。

> - **AC-3.5** Once the blog's own repository is public, the blog can be listed as a project.

- **AC-3.6** 上游明确确认删除或不再公开的仓库不继续展示；普通超时或同步失败不当作删除，保留上次有效公开数据。

> - **AC-3.6** Hide repositories confirmed removed/non-public. Ordinary timeouts/sync failures are not deletion; preserve prior valid public data.

- **AC-3.7** 项目卡片在桌面和移动端均可正常阅读。

> - **AC-3.7** Project cards remain readable on both desktop and mobile.

- **AC-3.8** 验收零选中、多个选中、取消选择、无简介、API 失败和选择持久化；分页不应无提示遗漏可选仓库。仓库元数据每日同步一次为待审建议。

> - **AC-3.8** Verify zero/multiple selections, deselection, absent summaries, API failure, and selection persistence. Pagination must not silently omit repositories. Daily metadata sync is proposed.

### FR-4 GitHub Contribution Graph

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

Project 页面水面时间轴下方展示配置账号的贡献日历（按 2026-10-27 新草图迁移），优先使用 GitHub 官方 GraphQL；真实数据阶段每天获取一次存数据库，访客仅查询数据库。账号、时间范围、认证与统计口径需做小规模验证；若官方方案不能满足已确认要求，再讨论替代。

> Display the configured contribution calendar below the Project timeline, following the 2026-10-27 design update. Prefer official GitHub GraphQL. Fetch daily into a database and serve visitors from it only. Validate account, dates, authentication, and counting. Discuss alternatives only if the preferred source cannot meet approved requirements.

“实时”指每日更新一次，不要求页面内刷新；时区、执行时间和失败补跑策略待设计。此规则不延迟管理员保存的课程进度。

> Real-time means daily sync, without in-page polling. Define timezone, execution time, and missed-run policy later; this does not delay course-progress saves.

#### 验收标准（Acceptance Criteria）

- **AC-4.1** 默认展示最近 12 个月，账号可配置。数据库按账号长期保留已同步的逐日贡献，日期移出展示范围后仍保留；日期边界在数据源验证时确定，不将旧版 UTC 公式视为已确认。

> - **AC-4.1** Show the last 12 months by default for the configured account. Retain synchronized daily contributions for each account after they leave the display window. Validate the date boundaries against the data source.

- **AC-4.2** 每个日期的日期和贡献数可通过鼠标悬停或点击查看；触屏点击可用，并提供可用键盘访问的等价查询方式或逐日文字列表。不能仅展示不可查询逐日数据的图片。

> - **AC-4.2** Dates and counts can be inspected by hover or click, including touch taps. Provide an equivalent keyboard-accessible query or daily text list. An image without inspectable daily data is insufficient.

- **AC-4.3** 每日同步成功后更新数据库快照与最后成功同步时间；访客请求不触发上游访问。首次无数据由初始化或同步任务获取，不由访客代为抓取。

> - **AC-4.3** Daily sync updates the stored snapshot and last-successful-sync time. Visitor requests never fetch upstream; initialize via setup or sync jobs.

- **AC-4.4** 同步失败、超时或限流时保留上次有效数据库快照，显示最后成功同步时间和友好状态；首次无数据则占位并提供 GitHub 主页入口。重启和重新部署保留已存快照，其他区块不受影响。

> - **AC-4.4** Preserve the last valid database snapshot on sync failure, timeout, or rate limits, with timestamp/status. Without a snapshot, show a placeholder and GitHub-profile link. Preserve snapshots across restart/redeployment; other sections remain usable.

- **AC-4.5** 若需要访问令牌，令牌仅保存在服务端，不进入前端代码、网络响应或代码仓库。

> - **AC-4.5** If an access token is required, it stays server-side and never appears in frontend code, network responses, or the repository.

- **AC-4.6** 在小屏可在图表容器内横向滚动，日期和贡献数仍可查询；不得使整个页面横向溢出。

> - **AC-4.6** On small screens the graph may scroll horizontally inside its container, with dates and counts still inspectable. It must not cause whole-page horizontal overflow.

- **AC-4.7** 提供账号、展示日期范围和该范围贡献总数的文字摘要；不可仅靠颜色表达贡献数量。摘要不替代 AC-4.2 的逐日查询。

> - **AC-4.7** Provide a text summary of the account, date range, and total contributions in that range. Counts must not be conveyed by color alone. The summary does not replace AC-4.2’s daily lookup.

- **AC-4.8** 切换账号只读取该账号数据，不将旧账号快照显示为新账号数据；没有快照时显示占位，等待同步。

> - **AC-4.8** Read only the configured account’s snapshot; do not relabel old-account data. Show a placeholder until the new account is synchronized.

- **AC-4.9** 验收同步成功、全零、失败保留快照、首次无数据、无效账号及重启持久化；受控测试确认访客请求不调用 GitHub。原型样例不算通过同步验收。

> - **AC-4.9** Verify success, zero contributions, failure preserving snapshots, no initial data, invalid accounts, and restart persistence. Tests confirm visitors never trigger GitHub calls; prototype samples do not prove sync.

---

### FR-5 中英界面切换（Chinese/English UI）

**优先级**：P0，当前原型及后续阶段；已确认。

> **Priority**: P0 for prototype and later phases; confirmed.

- **AC-5.1** 提供中英切换入口，导航、按钮、状态、空状态与错误提示随之切换；课程名和仓库名称等专有内容可保留原文。

> - **AC-5.1** A visible switch changes navigation, buttons, statuses, empty states, and errors. Proper course/repository names may retain original text.

- **AC-5.2** 不自动翻译文章，文章按原文展示；切换语言不改变业务数据。建议刷新后记住界面语言，待审。

> - **AC-5.2** Articles retain their original language without automatic translation. Switching preserves business data. Remembering the chosen UI language across reload is proposed.

### FR-6 文章发布（Article Publishing）

**优先级**：后续核心目标，当前原型不实现。

> **Priority**: Core later goal, outside current prototypes.

- **AC-6.1** 仅管理员可以上传或编辑、修改和发布文章；访客仅能阅读已发布内容，不能读取草稿或直接调用写接口修改数据。

> - **AC-6.1** Only the admin may upload or edit, modify, and publish articles. Visitors read published content only, without draft access or direct API mutations.

- **AC-6.2** 实现前明确编辑方式、文章列表与正文页、发布状态和渲染规则后补齐验收；保存内容需在重启与重新部署后保留。当前未选择 Markdown 上传或站内编辑中的一种。

> - **AC-6.2** Before implementation, specify editing method, listings/pages, publication states, and rendering. Saved content survives restart/redeployment. Markdown import versus an in-site editor remains undecided.

### FR-7 视频上传（Video Upload）

**优先级**：后续期望能力，排期与限制待定义，当前原型不实现。

> **Priority**: Desired future capability with timing/limits undecided, outside current prototypes.

- **AC-7.1** 仅管理员可以上传、修改和发布视频；访客不能上传，只访问已公开的视频。

> - **AC-7.1** Only the admin may upload, modify, or publish videos. Visitors cannot upload and access only published videos.

- **AC-7.2** 实现前定义格式、单文件大小、总配额、失败处理、播放和备份方式；视频文件与数据库元数据分开保存。不预设转码或直播能力。

> - **AC-7.2** Define formats, file limits, total quota, failure handling, playback, and backups before implementation. Separate media files from database metadata. Transcoding/live streaming are not assumed.

### FR-8 新课程学习清单导入（Course-Plan Import）

**需求目标与已确认路线**：新增课程不逐条抄写清单。初期由 AI 在聊天中根据版本 URL 整理结构化文件，管理员在博客上传、预览、调整并确认导入；后续再升级为站内粘贴 URL 自动提取，不作为当前版本的完成条件。原型先实现界面流程，真实保存随正式管理接入。

> **Goal and confirmed route**: Avoid manual plan transcription. Initially, AI in chat prepares a structured file from the version URL; the admin uploads, previews, edits, and confirms its import. In-site URL extraction is a later upgrade, not current acceptance. Prototype the UI first and integrate real persistence with functional administration.

- **AC-8.1** 初期博客接收整理后的结构化文件，不负责从课程 URL 抓取或调用 AI。文件含版本来源 URL、课程信息、学习项、HW、Project、顺序及已找到的链接；文件格式和字段规范在接口设计中确定，可采用 JSON。

> - **AC-8.1** Initially the blog accepts prepared structured files, without crawling course URLs or invoking AI. Files contain the version source URL, course metadata, learning items, HW, projects, order, and available links. Specify format/schema during interface design; JSON is a candidate.

- **AC-8.2** 选择文件后提供可编辑预览，显示来源、分类数量、分组、缺失链接及需核查信息；未知内容不猜造。可批量接受并修正异常，取消或校验失败不写入数据。

> - **AC-8.2** File selection produces an editable preview with source, counts, groups, missing links, and review flags. Do not invent unknowns. Allow batch acceptance and corrections; cancellation or validation failure writes no data.

- **AC-8.3** 按管理员确认的粒度维护完整 Project 或 A/B 等子项：分开记录时保留父组关系，整项目只记录一个状态时在清单说明中保留子部分覆盖内容与链接，不另列子项或重复父组。不将 Setup、测试和每个导航链接都当独立计分项，避免父子双算。

> - **AC-8.3** Track whole projects or A/B parts according to the owner-approved granularity. Separate parts retain their parent group; a whole-project item has one status and records part coverage and links in its notes, without duplicate parent/child items. Do not score setup, tests or every navigation link separately.

- **AC-8.4** 确认后再保存，首次默认未开始；同一版本重复导入须提供差异且不静默覆盖进度。公开演示无鉴权阶段仅做导入界面原型，正式公网写入遵循管理员权限。

> - **AC-8.4** Persist only after confirmation, initially not started. Reimports show differences without silently overwriting progress. Unauthenticated demos prototype the workflow only; functional public writes remain admin-only.

- **AC-8.5** 同课程重导入缺失旧学习项时保留记录、原学习状态和位置，独立标记“已过时”；同 key 再次出现解除标记。新增项默认未过时，重复同一文件不重复更新。公开清单、目录、搜索和管理页均显示标签，不新增总体进度计算。

> - **AC-8.5** Reimports retain absent items, their progress and position, and mark them outdated independently of learning status. Reappearing keys clear the flag; new items are current. Repeating the same file makes no further changes. Display the label in checklists, directories, search results and the admin editor without introducing aggregate progress calculations.

验证样例：用户提供的 [CS 168 Spring 2025](https://sp25.cs168.io/) 日程包含 27 个编号 Lecture、6 个 HW、3 个 Project 根组，按提交部分列为 1A、1B、2、3A、3B。日程中 1B 的链接误指 Project 2，可与 [1B 正式页面](https://sp25.cs168.io/proj1/proj1b/) 交叉核查。HW 栏可取得名称，但不能因此声称已取得全部作业材料。此为人工辅助核对，不代表通用导入器已实现。

> Validation example: [CS 168 Spring 2025](https://sp25.cs168.io/) has 27 numbered lectures, 6 HW entries, and 3 project groups, listed as 1A, 1B, 2, 3A, and 3B. The calendar mislinks 1B to Project 2; check the [official 1B page](https://sp25.cs168.io/proj1/proj1b/). HW names do not prove access to all materials. This assisted review does not demonstrate an implemented general importer.

2026-11-10 个人范围确认：CS168 Spring 2025 清单排除暂时无法取得题目的六项 Homework，保留 27 次 Lecture；Project 1A/1B 和 3A/3B 分别合并为完整的 Project 1 和 Project 3，加上 Project 2，共三个项目、每个只有一个状态。此个人计划不声称包含官网全部要求；筛选与合并原因写入 review_notes。其他课程仍支持 Homework 和分组，不自动套用本次范围。这是首次入库前的文件调整，不代表已实现导入或数据库条目合并。

> Personal scope confirmed on 2026-11-10: the CS168 Spring 2025 plan excludes six Homework entries whose task materials are currently unavailable to the owner, keeps 27 lectures, and combines Project 1A/1B and 3A/3B into whole Projects 1 and 3 alongside Project 2, with one status per project. It is a personal plan, not a copy of all official requirements; review_notes records the choices. Other courses retain Homework and grouping support. This pre-import file adjustment does not implement importing or database item merging.

2026-11-10 Lab 增补：学习项 kind 新增 lab，与 lecture/homework/project 并列，使用相同三种状态，不新增独立实验表。AI 清单应按选定课程日程保留正式实验；项目相关 Lab 不自动合并进 Project，正式 Lab 不因标题含 Setup 而遗漏。无实验的课程不补造条目；总体权重仍待确认。参考 [CS61B Spring 2021 镜像](https://cs61b-backup.zhuiguang.tech/) 的独立 Lab 栏。当前只扩充空库结构与前端支持，工作库迁移和正式导入尚未完成。

> Lab addition (2026-11-10): add lab alongside lecture/homework/project with the same three states, using the existing learning-item table. Preserve official labs, including project-related labs and formally scheduled setup labs; do not invent labs for courses without them. Aggregate weights remain undecided. The empty-database schema and frontend support are updated; live database migration and importing remain pending.

### FR-9 深浅主题切换（Light/Dark Theme）

**优先级**：P0，当前原型及后续阶段。最新视觉依据为用户的 `web design.fig`、VS Code 分区参考及后续澄清；主色 `#39C5BB`，配合黑白紫。取消单处毛玻璃限制，采用统一的透明圆角分区；当前不使用背景图片。保持简短文案与内容重点，不采用《学习年鉴》。完整视觉与交互约束集中在 [前端视觉与交互设计](frontend-interaction-design.md)，先对齐再分阶段实现。

> **Priority**: P0 for the prototype and later phases. The current direction follows the owner's `web design.fig`, VS Code panel references, and clarifications: `#39C5BB` with black, white, and purple. Multiple consistent translucent rounded panels are allowed; background images are deferred. Keep copy concise and content prominent. The “Learning Almanac” proposal remains excluded. See the linked visual and interaction design; align first, then implement in reviewed stages.

- **AC-9.1** 首页右下区域提供主题按钮，内页保持相应底部控制入口：太阳表示当前浅色，点击后应用深色并显示月亮；月亮表示当前深色，点击后应用浅色并显示太阳。

> - **AC-9.1** A theme button in the lower-right homepage area, with a corresponding bottom control on inner pages, shows the sun in light mode; clicking applies dark mode and shows the moon. Clicking the moon restores light mode and the sun.

- **AC-9.2** 主题覆盖首页、课程占位、管理原型和错误页，以及表单、提示、贡献图和键盘焦点；切换不丢失尚未应用的修改、不改变业务数据、不请求后端。

> - **AC-9.2** Themes cover the homepage, course placeholders, admin prototype, error pages, forms, messages, contribution graph, and keyboard focus. Switching preserves unsaved edits and business data without backend requests.

- **AC-9.3** 当前实现首次默认浅色，手动选择在同一浏览器来源下保存，站内跳转、刷新和再次访问保留；尽早恢复已保存主题，避免深色访问先闪出浅色背景。系统主题不自动覆盖手动选择。

> - **AC-9.3** The current implementation defaults to light on first visit and stores manual preferences for the same browser origin across navigation, reloads, and visits. Restore early to avoid a light flash on dark visits. System preferences do not override manual selection.

- **AC-9.4** 按钮在中英界面均有说明当前主题与切换动作的可访问名称，支持 Tab、Enter 和空格；两种主题满足 NFR-4、NFR-5 的布局、可读性和焦点要求。

> - **AC-9.4** Both UI languages provide an accessible name describing the current theme and action. Support Tab, Enter, and Space. Both themes meet NFR-4/NFR-5 layout, readability, and focus requirements.

- **AC-9.5** 浏览器禁用本地存储时，页面与当前会话中的切换仍正常；无法持久保存时刷新恢复默认浅色。无效偏好也回退浅色，不引起白屏。

> - **AC-9.5** Disabling browser storage does not break rendering or in-session switching; reload returns to light when persistence is unavailable. Invalid preferences also fall back to light without breaking the page.

- **AC-9.6** 手动切换需平滑改变亮暗色调，避免整页突变；背景、文字、边框和贡献图同步过渡，不引起布局跳动。参考 Sharyap 的整体颜色过渡，具体时长由用户预览后反馈调整，不将旧原型的圆形揭幕或 520ms 参数作为固定要求；尊重系统“减少动态效果”偏好。首屏恢复不播放切换动画，连续点击不锁住按钮或回跳旧主题。

> - **AC-9.6** Manual changes smoothly transition the background, text, borders, and contribution graph without layout shifts or abrupt full-page changes. Use Sharyap’s overall color-transition feel and refine timing through owner previews; neither the previous circular reveal nor 520ms trial is a fixed requirement. Respect reduced-motion preferences. Initial restoration does not animate; repeated clicks must not lock the button or restore an outdated theme.

### FR-10 个人工作台视觉与导航（Personal Workspace UI and Navigation）

**状态**：主要交互方向已确认，用户已授权开始实现；首页及内页框架、身份迁移、抽屉、终端与浮动窗口已迁为 `/` 正式前端入口（栏目 `/project`、`/learning`、`/blog`、`/friend`，旧 `/preview` 链接自动跳转，旧公开设计移除）；真实内容与后端尚未全部接入，视觉效果待用户反馈。此节替代旧原型的首页构图、单处玻璃与顶部主题按钮约束；不改变课程计算、认证、数据来源或正式后端接口范围。详细动作、建议参数及待确认项只在 [视觉与交互设计](frontend-interaction-design.md) 中维护。

> **Status**: Core interaction direction is confirmed and implementation is authorized. Homepage and inner-page shells, identity motion, drawer, terminal, and floating windows now use `/` and `/project`, `/learning`, `/blog`, `/friend`; old `/preview` links redirect and the old public design is removed. Real content and backend integration remain incomplete; aesthetic feedback is pending. This supersedes the old homepage composition, single-glass restriction, and top theme-button placement without changing scoring, authentication, data sources, or backend scope. Maintain detailed motion, proposed parameters, and open decisions in the linked design.

- **AC-10.1** 首页保留头像与环绕 `gulf code` 姓名的关系；进入内页时头像缩小平移到左上，姓名从环状展开并同步移到预定位置，过程中无瞬间替换或终点跳动。

> - **AC-10.1** Preserve the homepage avatar and surrounding name. On inner-page navigation, shrink and move the avatar to the upper-left while unfolding and moving the name into its assigned position, without abrupt replacement or landing jumps.

- **AC-10.2** Normal 底卡由 Command 上卡叠放覆盖，再次切换时拿走上卡；Command 打开玻璃终端。仅支持装饰性站内 `cd`、`exit` 和 Tab 补全，不执行真实系统命令；`cd` 导航成功后自动收起终端、恢复 Normal，导航失败保留终端与错误提示。

> - **AC-10.2** Stack the Command card over Normal and remove it on return. Command opens a glass terminal supporting decorative in-site `cd`, `exit`, and Tab completion, with no real system commands. Successful `cd` navigation automatically closes the terminal and restores Normal; failed navigation retains the terminal and error feedback.

- **AC-10.3** 侧栏由 `[<<]` 触发抽屉收起，外露 `[>>]` 可重新打开；不用透明度显隐替代抽屉运动。右上标记独立指向当前栏目，并平滑移动。

> - **AC-10.3** `[<<]` slides the sidebar closed, leaving an external `[>>]` reopen handle. Do not substitute fading for drawer motion. A separate upper-right marker smoothly tracks the active section.

- **AC-10.4** 所有交互控件支持鼠标与键盘；`hjkl` 导航、Enter 激活，悬停与键盘焦点采用统一且克制的光效。输入时正常打字，底栏提示当前输入方式，标准键盘导航仍可用。

> - **AC-10.4** All interactive controls support mouse and keyboard: `hjkl` navigation, Enter activation, and consistent restrained hover/focus feedback. Preserve normal typing in inputs, show the input method in the bottom bar, and retain standard keyboard navigation.

- **AC-10.5** Project 提供带克制流动效果的时间轴；节点悬停/聚焦平滑放大，激活后在时间轴上方的阅读窗口展示 README 和仓库入口，正文在窗口内滚动。窗口可关闭或最小化到底部项目标签，点击标签恢复阅读位置；底部栏继续保留。Learning、Blog、Friend 使用共用分区框架，目录及搜索明确内容范围；样例、未接入和空状态如实标示。

> - **AC-10.5** Project uses a restrained animated timeline with smoothly enlarging hovered/focused nodes, a README window above the timeline, and repository links. The window scrolls internally and can close or minimize to a bottom-bar project tab; restoring it preserves the reading position. Keep the bottom bar. Learning, Blog, and Friend share the panel framework; trees and search state their scope, with honest sample, unavailable, and empty states.

- **AC-10.6** 页面、模式、抽屉和主题切换保持连续、可响应重复操作，尊重减少动态效果偏好。按小阶段提供实际预览，经用户审美反馈后再继续；测试通过不等于视觉已验收。

> - **AC-10.6** Page, mode, drawer, and theme transitions remain continuous and responsive to repeated input, respecting reduced motion. Provide staged previews and obtain aesthetic feedback before further visual stages; passing tests is not visual acceptance.

- **AC-10.7** Mail 在当前页面打开联系窗口，联系邮箱为 `hi@gulfcodecn.com`，提供邮件应用入口与复制地址。Mail、README、终端窗口均可拖动、关闭、最小化到底栏并恢复；键盘提供等价移动操作。README 保留阅读位置；终端最小化保留输入与 Command 状态，关闭则恢复 Normal。不引入真实桌面系统逻辑。

> - **AC-10.7** Mail opens an in-page contact window with `hi@gulfcodecn.com`, a mail-app link, and address copying. Mail, README, and terminal windows support dragging, closing, minimizing to the bottom bar, and restoration, with keyboard movement. README retains scroll; minimizing the terminal retains its input and Command state, while closing returns to Normal. No real desktop-system logic is introduced.

- **AC-10.8** 首页 Project、Blog、Learning、Friend 悬停或键盘选中时，从头像起的完整对应箭头路径发光，保持克制。中央玻璃区底部使用 Bilibili 图标，链接本人主页 `https://space.bilibili.com/418181563`，替换 personal space 字样。

> - **AC-10.8** Hovering or keyboard-selecting a homepage destination lights its full arrow path from the avatar with restrained feedback. Replace personal space at the bottom of the central glass panel with a Bilibili icon linking to the owner's profile at `https://space.bilibili.com/418181563`.

- **AC-10.9** Esc 返回站内上一页；无历史的内页回首页，首页无历史时不离站，输入法组词期间不拦截。终端为无边框命令行，块状光标随插入位置移动；Tab 直接填入完整匹配，多匹配可连续 Tab 轮换，Shift+Tab 离开输入。

> - **AC-10.9** Escape returns to the previous in-site page; a directly opened inner page falls back to home, and home without app history stays put. Respect IME composition. Use a borderless terminal prompt with a caret tracking the insertion point. Tab inserts complete matches and cycles multiple candidates; Shift+Tab leaves the input.

- **AC-10.10** 底栏跨页面保持可见与稳定位置；侧栏仅呈现当前栏目的内容目录，右上导航负责全站栏目。Learning 清单按 Lectures、Labs、Homework、Projects 从左到右纵列排列；无 Lab 或 Homework 时省略对应列，窄屏允许清单内部横向滚动。

> - **AC-10.10** Keep the bottom bar visible and stationary across pages. Sidebars contain the active section's contents; upper-right navigation switches sections. Learning checklists use vertical Lectures, Labs, Homework, and Projects columns from left to right, omitting absent Labs or Homework; narrow screens scroll within the checklist.

- **AC-10.11** Project 节点同时显示时间和名称，时间含义如实标注。节点默认小圆，仅悬停或键盘焦点时放大；点击下沉并回弹。时间线呈水面轻微波动，可拖动与缩放查看节点，头像不随缩放改变大小；保留缩放/复位，删除左右移动按钮。减少动态效果时停止波动与回弹。

> - **AC-10.11** Project nodes display names and truthfully labeled dates. Nodes remain small except on hover or keyboard focus, and dip/rebound on activation. The gently rippling timeline supports dragging and zooming while the avatar retains its size. Keep zoom/reset controls and remove left/right pan buttons. Disable ripples and rebound with reduced motion.

- **AC-10.12** 所有浮动窗口有明显半透明玻璃效果，兼顾正文可读性。README 提供易识别、可直接点击的仓库外链按钮；Project 主内容区不重复放全局已有的 GitHub 图标。未提供 README 时明确说明，不能伪造正文。

> - **AC-10.12** All floating windows visibly use translucent glass while preserving readable text. README provides an obvious clickable repository-link button. Do not duplicate the global GitHub icon in Project content. Clearly indicate missing READMEs instead of fabricating text.

- **AC-10.13** Project 侧栏条目用点击或 Enter 打开对应 README；Learning 的课程与类别为可展开文件夹，叶子学习项可定位并高亮正文。当前页搜索提供结果列表、数量与点击/Enter 跳转，覆盖课程及未展开学习项、项目名/日期/标签/已保存 README/目录名；不跨栏目搜索。读取中与失败状态明确区分，失败可重试且不伪造结果。

> - **AC-10.13** Clicking or pressing Enter on a Project sidebar entry opens its README. Learning courses and categories are expandable folders; leaf entries locate and highlight checklist items. Current-section search shows results, counts, and click/Enter activation, covering courses, collapsed checklist items, project names/dates/tags, saved README text, and directory names. Do not search other sections. Distinguish loading from failures, allow retries, and never fabricate results.

## 5. 非功能需求（Non-Functional Requirements）

- **NFR-1 安全**：无登录公开演示只读；正式写操作服务端鉴权。HTTPS，令牌不进入前端、公开响应、日志或仓库。文章与视频启用前定义输入、上传与内容访问规则。

> - **NFR-1 Security**: Public demos without sign-in are read-only; authenticate/authorize functional writes server-side. Use HTTPS; keep tokens out of frontend code, responses, logs, and repositories. Define input/upload/access rules before publishing features.

- **NFR-2 性能**：访客读取数据库快照，不等待 GitHub；同步任务超时不影响首页其他部分。数据库读取失败需友好降级，不能无限加载。后台超时与具体性能指标待设计，不沿用旧版未确认的 5 秒或 60 分钟建议。

> - **NFR-2 Performance**: Visitors read stored snapshots without waiting for GitHub. Sync timeouts leave other sections usable. Database-read failures have friendly finite fallback. Define job timeouts/targets later; prior 5-second/60-minute proposals are not approved.

- **NFR-3 可靠性**：GitHub 接口失败、超时或限流时，页面正常显示并给出降级内容，不得白屏或把错误直接暴露给访客。

> - **NFR-3 Reliability**: When the GitHub API fails, times out, or is rate-limited, the page still renders with fallback content; no blank screen or raw error is exposed to visitors.

- **NFR-4 响应式**：在 360、768、1440 CSS 像素宽度验收，文字和入口不重叠，无非预期页面横向滚动，图表按 AC-4.6 处理。兼容目标为验收时 Chrome、Firefox、Safari、Edge 最新两个大版本；实际测试必须记录浏览器、版本及设备，未验证环境如实列出，不等同于已通过。

> - **NFR-4 Responsiveness**: Verify at widths of 360, 768, and 1440 CSS pixels with no overlapping text or controls and no unintended page-level horizontal scrolling; handle the graph under AC-4.6. Target the latest two major versions of Chrome, Firefox, Safari, and Edge at acceptance. Record actual browsers, versions, and devices; list unverified environments rather than treating them as passed.

- **NFR-5 无障碍**：使用语义化 HTML；课程、返回和仓库入口可用 Tab 到达、显示焦点并用键盘激活；图片有适当 alt 文本。热力图按 AC-4.2、AC-4.7 提供等价信息。正文与背景对比度至少 4.5:1；状态不得仅依赖颜色。

> - **NFR-5 Accessibility**: Use semantic HTML. Course, return, and repository links are reachable with Tab, have visible focus, and can be activated by keyboard. Images have appropriate alt text. The heatmap provides equivalent information under AC-4.2 and AC-4.7. Body text contrast is at least 4.5:1, and statuses do not rely only on color.

- **NFR-6 可维护性**：页面与业务数据分离，进度与仓库选择通过管理流程更新；源码版本控制，数据库和上传文件单独备份，发布与迁移不覆盖最新业务数据。

> - **NFR-6 Maintainability**: Separate UI/business data; manage progress and selections through administration. Version-control source; back up database/uploads separately. Releases/migrations preserve current business data.

- **NFR-7 隐私**：项目仅展示选中的公开仓库，不展示私有仓库明细。贡献图是否保留 GitHub 已公开的匿名私有贡献计数，选数据源时确认；不假定令牌权限能够过滤所有聚合数据。

> - **NFR-7 Privacy**: Show selected public repositories, not private details. Decide whether to include GitHub’s public anonymous private-contribution counts during source selection; do not assume token permissions filter all aggregates.

- **NFR-8 SEO 与分享**：首页具备标题、描述和 Open Graph 元信息，便于分享时生成预览；具体文案后续确定。

> - **NFR-8 SEO and Sharing**: The homepage has a title, description, and Open Graph metadata for share previews; exact copy is TBD.

- **NFR-9 部署**：开发源码在 WSL2 的 ~/blog_project/，不等于生产数据库位置。默认已有阿里云 2 核 2GB；设计时确定数据库、上传和备份目录。验证业务数据及贡献快照在重启与重新部署后保留，记录恢复流程。

> - **NFR-9 Deployment**: WSL2 ~/blog_project/ locates source, not the production database. Target the existing 2-core, 2GB Alibaba Cloud server. Define database/upload/backup paths and verify persistence/recovery across restart/redeployment.

---

## 6. 用户反馈与待确认项（Owner Feedback and Open Items）

### Q1 管理员如何登录？（Admin Sign-in）

【2026-11-04 已确认】进入正式管理阶段时采用本站管理员密码登录；管理员仍仅站点所有者，不采用第三方登录。原型阶段暂缓登录的安排已结束，开始设计认证；正式公网写入先完成鉴权，不开放匿名管理。会话、Cookie 和具体实现按设计文档分步确定，尚未实现。

> [Confirmed 2026-11-04] Use site-owned administrator password sign-in for the sole owner. Authentication design now begins; public writes require authorization. Session and Cookie details remain to be designed and implemented.

### Q2 头像和姓名如何修改？（Profile Editing）

【已确认】仅本人修改，当前本地维护。未来资料管理可纳入管理员功能。v0.2 上传限制等具体数值仍为建议。

> [Confirmed] Owner-only edits, local for now. Future administration may include profile management; v0.2 file limits remain proposals.

### Q3 管理数据存储在哪里？（Data Storage）

【说明】~/blog_project/ 是源码位置；本问题问课程进度、已选仓库、贡献快照、后续文章等运行数据如何保存和查询，以及重启后怎样保留。数据库不是项目文件夹。

> [Explanation] ~/blog_project/ locates source. This question concerns storage, queries, and persistence of progress, selections, snapshots, and later articles. A database is not the project folder.

【已确认与建议】数据库已选 SQLite；贡献快照需持久保存，课程、学习项及仓库选择等业务记录也采用数据库保存为当前建议。目录、备份和恢复在设计中确定。

> [Confirmed/proposed] SQLite is selected, with durable contribution snapshots. Database storage for courses, learning items, and selections is proposed. Define paths, backup, and recovery during design.

### Q4 课程进度如何维护？（Progress）

【已确认】总体百分比加课程状态，章节旁对应状态；回放、Lab、HW、Project 均计入，状态分值为 0/0.5/1。新增关注：未来课程与同课不同年份版本。版本分组方案、类别权重和公开展示位置仍待审。

> [Confirmed] Overall percentage/course status and chapter statuses across lectures, labs, HW, and projects, with scores 0/0.5/1. Future courses and different editions are new concerns. Edition grouping, category weights, and public placement remain proposals.

#### 早期分类加权方案（未采用）（Earlier Category Weighting Proposal）

建议把课程学习、Lab、HW 和 Project 作为四类学习项：各项先按状态取得分值，再在类别内取平均，最后按类别权重合成总进度。章节若只是容器，不另与子项重复计分。Lab/HW/Project 可关联章节或独立列出，不要求强行一一配对。

> Group lectures, labs, HW, and projects into four categories. Score item states, average within each category, then combine category averages using weights. Chapter containers do not also score alongside their children. Labs/HW/projects may link to chapters or stand independently.

已确认分值：未开始=0、进行中=0.5、已完成=1；进行中按一半属于已接受的粗略估算。课程学习/HW/Project 的 30%/30%/40% 类别权重仍仅供讨论，未获批准。

> Confirmed scores are 0/0.5/1 for not started/in progress/completed, with half credit accepted as an estimate. Lecture/HW/project category weights 30%/30%/40% remain unapproved.

确认课程没有某类别时，按剩余权重归一化；尚未录入不等于确实没有。全部清单为空显示“暂未配置”。只有范围内所有项完成才判定课程完成，不根据舍入后的 100% 判定；新增任务后百分比可能下降。

> Normalize remaining weights only when a category is truly absent; unentered data is not absence. Empty plans show not configured. Completion requires all included items completed, not a rounded 100%. Adding tasks may reduce the percentage.

首期建议只记录人工状态，不接学校自动评测或估算精确工时；学习项的三种状态已确认，必做/选做范围、课程总体和暂停规则仍待确认。

> Initially record manual states without autograder integration or precise effort estimates. Three item states are confirmed; required/optional scope and overall/pause rules remain open.

#### 未来课程与不同版本（建议，待审）（Future Courses and Editions — Proposed）

【用户补充】本人选用的课程具有固定往年归档或社区镜像，接受以所选版本 URL 定位和识别该版本。课程名称和年份标签可从页面整理，核心问题是新增课程时减少章节、HW、Project 的逐项手填；下列版本模型不应增加额外录入负担。

> [Owner clarification] Selected courses have fixed archives or community mirrors; use the chosen version URL to identify that version. Extract names/labels where possible. The core need is to avoid manually entering every lecture, HW, and project; modeling must not add entry burden.

【已确认路线】支持新增未知课程。先在聊天中由 AI 读取版本 URL 并生成清单文件，再由博客上传、预览、修正、确认保存；之后再考虑站内 URL 自动提取。两者是先后阶段，不再作为当前二选一。

> [Confirmed route] Support unknown future courses. First have AI in chat read the version URL and prepare a plan file, then upload, preview, correct, and confirm it in the blog. In-site URL extraction is a later stage, not a competing current choice.

各版本学习清单和进度独立；首次导入默认未开始，不推测本人历史进度。重复导入同版本先做差异预览，不重置已有状态；清单复制若以后实现也须区分结构与学习状态。

> Editions have separate plans/progress. Initial imports default to not started without inferring study history. Reimports preview differences and preserve existing states. Any future copying distinguishes structure from study status.

首页可一张卡片展示一个实际学习版本，标注自动整理的课程名与版本标签及进度；版本 URL 作为选定来源，详情仍占位。当前不增加完整课程目录和自动版本追踪。

> Show one card per tracked edition with extracted course name/label and progress. Use the chosen version URL as source; details remain placeholders. No full catalog or automatic version tracking is added.

仅一个站点所有者、每版一次学习过程时，状态可直接归属该版学习项；暂不新增独立“学习记录”实体。未来需要同版重学并保留多次记录时，再讨论学习记录与内容版本的进一步分离。

> With one owner and one tracked attempt per edition, states can belong to edition items directly. A separate study-attempt entity is unnecessary now; introduce it if repeated attempts with retained history become a requirement.

### Q5 课程详情包含什么？（Course Details）

【已确认】先占位页，名称、提示、返回入口和独立 URL；完整资源与时间线后续再定义。

> [Confirmed] A placeholder with name, message, return link, and direct URL; full resources/timelines are later.

### Q6 “实时”是什么？（Refresh）

【已确认】贡献每日更新一次存数据库；访客只返回库内数据，不抓取 GitHub。失败保留旧快照，首次无数据时占位。执行时区、时间与补跑策略待设计；不把这个周期套用于管理员保存课程进度。

> [Confirmed] Daily database contribution sync; visitors read stored data without GitHub fetching. Preserve snapshots on failure; show placeholders without data. Define timezone/time/missed runs later. Course saves are not gated by this cycle.

### Q7 贡献图数据源是什么？（Contribution Source）

【已确认优先方向】优先使用 GitHub 官方 GraphQL 的 contributionsCollection / contributionCalendar；后台保存访问令牌，按每日同步入库。具体权限、统计和日期口径待验证，不再把数据源当作完全未决定。

> [Confirmed preference] Prefer official GitHub GraphQL contributionsCollection/contributionCalendar, with server-side credentials and daily database sync. Validate permissions, counting, and dates; the source preference is now established.

### Q8 项目数据如何维护？（Projects）

【已确认】优先官方 API 获取仓库元数据，本人选择展示哪些；选择 UI 先做原型，正式选择独立保存，不被同步全量覆盖。仓库数据每日同步是建议，尚未确认。

> [Confirmed] Prefer official metadata APIs with owner-selected repositories; prototype selection first and persist it independently from sync. Daily repository refresh is proposed, not confirmed.

### Q9 界面语言是什么？（Language）

【已确认】中英界面可切换；文章保留原文，不自动翻译，课程名和仓库简介等外部原始内容不承诺双语版本。

> [Confirmed] Chinese/English UI switching, original-language articles without automatic translation. External course names/repository descriptions need not have bilingual versions.

### Q10 文章视频是否在范围？（Publishing）

【已确认】先主页与管理界面原型，文章视频后续加入；上传、修改和发布仅管理员可操作。编辑方式与视频规格在对应阶段前定义，不自动增加评论和搜索。

> [Confirmed] Prototypes first, articles/videos later; uploads/edits/publishing are admin-only. Specify editor/video details before their phase; comments/search are not implicitly included.

### Q11 技术栈约束是什么？（Technology）

【已确认】代码在 WSL2 ~/blog_project/，已有阿里云 2 核 2GB；后端 Go、数据库 SQLite、前端 Vue。当前集中前后端，部署事项后续讨论。

> [Confirmed] WSL2 source, existing 2-core/2GB server, Go backend, SQLite, and Vue frontend. Focus on application choices; defer deployment.

【实现记录，2026-10-25】Vue 3 已确认；本轮授权的前端工作采用 JavaScript、Vite 8、Vue Router 4，未引入 TypeScript。Go HTTP 与数据库沿用当前功能设计，不因前端工具选择改变后端边界。

> [Implementation record, 2026-10-25] Vue 3 is confirmed. The authorized frontend work uses JavaScript, Vite 8, and Vue Router 4, without TypeScript. Go HTTP and database decisions follow the current feature design; frontend choices do not change backend scope.

---

## 7. 技术备注（供讨论）（Technical Notes）

本节包含已确认的 Go、SQLite 与 Vue；其他工具及课程版本模型仍为建议，尚无账号或服务器实测结果。

> Go, SQLite, and Vue are confirmed. Other tools and course-edition modeling remain proposals, without account/server-specific tests.

### 7.1 GitHub 数据（GitHub Data）

贡献优先用官方 GraphQL（已确认），仓库优先用官方 REST。后台校验后更新数据库，失败保留有效结果，访客读取不调用 GitHub。仓库选择独立保存；权限、分页及统计细节在设计中验证。

> Official GraphQL is the confirmed contribution preference; prefer official REST for repositories. Validate before database updates, preserve valid results on failure, and do not call GitHub for visitor reads. Persist selections independently and verify permissions, pagination, and semantics.

### 7.2 数据与资源（Data and Assets）

源码、数据库、媒体和密钥用途不同。业务数据库与上传文件单独持久保存和备份，不当作普通源码提交。数据库保存文章、进度、选择及媒体位置等记录；视频文件放独立持久目录或对象存储。具体位置待设计，不能在重新发布代码时覆盖。

> Source, databases, media, and secrets serve distinct purposes. Persist/back up runtime data and uploads separately from source. Databases hold articles, progress, selections, and media locations; files live in durable directories or object storage. Define locations later and preserve them across releases.

### 7.3 正式管理（Functional Administration）

UI 和技术栈确定后再设计认证、会话和权限。管理操作服务端校验；草稿及未发布视频不能从公开 URL 绕过限制读取。后续定义正文渲染、文件校验与配额，不能只靠隐藏按钮。

> After UI/stack confirmation, design authentication, sessions, and permissions. Enforce admin operations server-side and prevent public URL access to drafts/unpublished videos. Define rendering, file validation, and quotas; hidden buttons are insufficient.

### 7.4 候选数据对象（Candidate Data Objects）

| 对象 / Object | 用途 / Purpose |
| --- | --- |
| Profile | 姓名与头像位置 / Name and avatar location |
| Course / Edition / Chapter / LearningItem（版本模型待审 / edition model proposed） | 课程身份、具体版本、章节与计分项；每版独立进度 / Course identity, edition, chapters/items; independent edition progress |
| RepositorySnapshot | 仓库公开元数据 / Public repository metadata |
| ProjectSelection | 选中项与顺序 / Selections and order |
| ContributionSnapshot | 账号、逐日数据、最后成功同步时间 / Account, daily data, last successful sync |
| Article / Media（后续 / later） | 正文、发布状态、文件位置和大小 / Content, publication state, file location and size |

这不是数据库表的最终设计；字段和关系由本人后续学习与确定。

> This is not a final database schema; the owner will learn and decide fields/relationships later.

### 7.5 官方资料（Official References）

- [GitHub contribution calendar](https://docs.github.com/en/graphql/reference/users#contributioncalendar)
- [GitHub GraphQL authentication](https://docs.github.com/en/graphql/guides/forming-calls-with-graphql)
- [GitHub repository APIs](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user)
- [Go net/http](https://pkg.go.dev/net/http)
- [SQLite appropriate uses](https://www.sqlite.org/whentouse.html)
- [PostgreSQL architecture](https://www.postgresql.org/docs/current/tutorial-arch.html)
- [Vue 3](https://vuejs.org/guide/introduction.html)
- [Caddy HTTPS](https://caddyserver.com/docs/automatic-https)

核对日期：2026-10-23，尚未用目标账号执行 API 查询。

> Checked on 2026-10-23; no queries executed against the target account.

---

## 8. 优先级与里程碑建议（Suggested Milestones）

“先主页与管理原型、后文章视频”及“先 AI 整理文件导入、后站内提取”已确认；以下数据库与管理接入的细分顺序仍是建议。

> Prototype-first, later publishing, and file-import-before-in-site-extraction are confirmed. The detailed database/admin integration sequence remains proposed.

| 阶段 / Phase | 交付 / Deliverables | 边界 / Boundary |
| --- | --- | --- |
| M0 原型 / Prototype | 主页、双语、深浅主题、课程占位、进度编辑、仓库选择及课程导入草稿 UI / Homepage, languages, light/dark themes, course placeholders, progress/selection/import-draft UI | 可使用样例，不声称数据和鉴权已接入 / Samples allowed; no claim of integration/authentication |
| M1 调研设计 / Research/design | HTTP/前端工具、SQLite、GraphQL、进度权重、导入文件规范 / Tools, SQLite, GraphQL, weights, import schema | 核心栈与文件导入路线已定 / Core stack and file-import route confirmed |
| M2 真实数据 / Data integration | 数据库、每日贡献任务、选中仓库与只读接口 / Database, daily sync, selected repositories, read APIs | 验证失败和持久化；访客不抓取 GitHub / Test failure/persistence; no visitor GitHub fetching |
| M3 正式管理 / Administration | 单管理员认证、UI 保存进度与仓库选择、清单文件预览确认入库 / Authentication, progress/selection saves, previewed file imports | 先鉴权再开放公网写入 / Authenticate before public writes |
| M4 文章 / Articles | 编辑发布、列表和阅读 / Editing/publishing/listing/reading | 补齐验收，仅管理员发布 / Complete acceptance; admin-only publishing |
| M5 视频 / Video | 上传与播放 / Upload and playback | 先定规格、配额与存储 / Define specifications, quota, storage first |

完整课程详情另行安排；原型可独立评审，正式数据和管理在对应阶段验收。公网演示与完整上线时间由本人另行确定。

> Schedule full course details separately. Review prototypes independently and accept real data/admin behavior in their phases. The owner decides public-demo and production timing.

---

## 9. 评审与下一步（Review and Next Steps）

### 9.1 已确认（Confirmed）

当前无登录、本地资料修改、总体百分比与课程状态、章节状态管理 UI、课程详情占位、官方 GraphQL 优先且每日入库、访客只读库、官方仓库 API 与选择、中英界面、深浅主题切换、极简视觉方向及后续管理员文章视频。

> Deferred sign-in, local profile edits, overall percentage/course status, chapter-status UI, placeholder details, preferred official GraphQL with daily database sync and database-only reads, official repository APIs/selections, bilingual UI, light/dark switching, minimal design, and later admin publishing.

### 9.2 尚待确认（Open）

已确认 0/0.5/1、Go、SQLite、Vue，以及“聊天中 AI 整理文件 → 博客预览确认导入”的初期路线。业务实现前还需确定类别权重、Project 父子计分粒度和课程总体状态规则；章节清单位置在 UI 原型中决定。文件规范与配套工具属于设计事项，登录和内容发布按后续阶段讨论。

> Scores, Go/SQLite/Vue, and chat-prepared file import are confirmed. Before business implementation, settle category weights, parent/child project scoring, and overall course states. Decide chapter placement during prototyping. File schemas/tools belong to design; sign-in and publishing remain in their later phases.

### 9.3 基线状态（Baseline）

核心功能、角色、技术方向与当前范围足以作为首个 UI 原型的需求依据，可开始原型设计；不要求把数据库表结构或后续视频规格提前写满。精确进度计算及正式写入等能力需在所属阶段补齐验收，不能将原型完成等同于全产品完成。

> Core behavior, roles, stack direction, and phase scope are sufficient for the first UI prototype. Detailed schemas and future video limits need not be settled now. Complete phase-specific acceptance for precise scoring and functional writes; prototype completion is not full-product completion.

### 9.4 原型就绪检查（Prototype Readiness）

当前接续约束：用户已完成主要设计对齐并授权开始实现。第一阶段后用户追加窗口与入口需求并明确要求继续其他页面；本轮已提供 FR-10 工作台交互预览，下一轮按审美反馈调整。

> Current handoff constraint: the owner has aligned the main design and authorized implementation. After stage one, the owner added window and entry requirements and explicitly requested the other pages. The FR-10 workspace interaction preview is now available; refine the next iteration through aesthetic feedback.

**结论：可以进入 UI 原型。**范围已明确到足以画出主页、课程展开/状态清单、管理表单、仓库选择和文件导入预览；使用明确标注的样例数据。章节公开位置由原型比较后确定，不能同时“必须显示”又没有任何可见位置。

> **Conclusion: ready for UI prototyping.** Scope supports homepage, chapter/status lists, admin forms, repository selection, and file-import previews using clearly identified samples. Select public chapter placement through prototype comparison; required lists must have an actual visible location.

| 事项 / Item | 何时收口 / When to resolve |
| --- | --- |
| 类别权重、Project 根组/阶段计分、课程状态及边界规则 / Weights, project granularity, course states and edge cases | 进度业务实现前；原型数值只能作为示例 / Before scoring implementation; prototype values are examples |
| 章节状态清单在哪展示 / Public chapter placement | UI 原型评审时，保持课程详情占位边界 / During prototype review, retaining placeholder detail scope |
| 导入文件字段与校验、Go HTTP/前端配套、数据库表和 API / File schema, tooling, database tables, APIs | 技术设计，不阻塞当前需求范围确定 / Technical design, not a scope-baseline prerequisite |
| 仓库刷新频率、贡献统计与同步执行时间 / Repository refresh, contribution semantics/scheduling | 真实数据接入前 / Before real-data integration |
| 登录、文章、视频及部署细节 / Sign-in, articles, videos, deployment | 已约定的后续阶段，不提前扩入原型 / Agreed later phases, not prototype scope |

M0 验收 FR-1 至 FR-5、FR-8、FR-9、FR-10 的展示与交互原型，以及适用的响应式、键盘和双语表现；不将数据库持久化、真实 GitHub 同步和安全写入判为已实现。M2/M3 验收对应真实行为，FR-6/FR-7 后续独立补齐。此前未明确确认的字段长度等数值仍为建议，可在实现设计中处理，无需为原型逐项先行批准。

> M0 accepts the display/interaction prototypes of FR-1 to FR-5, FR-8, FR-9, and FR-10, including applicable responsive, keyboard, and bilingual behavior. It does not establish database persistence, actual GitHub sync, or secured writes. M2/M3 accept real integration; specify FR-6/FR-7 later. Unconfirmed field limits remain design proposals rather than separate prototype approval gates.

---

## 10. 变更记录（Change Log）

| 版本（Version） | 日期（Date） | 变更（Change） | 作者（Author） |
| --- | --- | --- | --- |
| v0.1 | 2026-10-20 | 初稿：个人资料、公开课、项目展示、Contribution Graph 四项需求。<br>Initial draft: profile, public courses, projects, and the Contribution Graph. | 待填写<br>TBD |
| v0.1.1 | 2026-10-21 | 仅调整双语排版：由分区对照改为逐段对照，内容不变。<br>Bilingual layout only: changed from section-based to paragraph-by-paragraph comparison; content unchanged. | 待填写<br>TBD |
| v0.2（待审 / review draft） | 2026-10-23 | 需求评审修订：消除范围和验收歧义，提出首期维护、进度和贡献图口径，补充学习目标、资源约束及验收场景；尚未批准。<br>Resolve scope and acceptance ambiguity; propose maintenance, status, and contribution behavior; add learning goals, resource constraints, and acceptance scenarios; not yet approved. | AI 辅助修订，站点所有者待审<br>AI-assisted revision; pending owner review |
| v0.3（待审 / review） | 2026-10-23 | 整合 Q1–Q11 与补充反馈：原型优先、每日贡献入库、仓库选择、双语、后续文章视频；解释源码与业务数据区别，技术栈仍待确认。<br>Integrate owner feedback: prototype first, daily snapshots, repository selection, languages, later articles/videos; distinguish source/data; stack unapproved. | AI 辅助，待本人审查 / AI-assisted, pending review |
| v0.3.1（待审 / review） | 2026-10-23 | 明确总体百分比与课程状态、章节状态，以及官方 GraphQL 优先；计算规则和技术栈仍待确认。<br>Confirm combined course/chapter progress and official GraphQL preference; calculation/stack unapproved. | AI 辅助，待审 / AI-assisted, review |
| v0.4（待审 / review） | 2026-10-23 | 确认 Go 与 SQLite；课程进度纳入回放、HW 和 Project，提出未批准的状态加权模型，前端及部署仍待讨论。<br>Confirm Go/SQLite; include lectures/HW/projects and propose unapproved state weighting; frontend/deployment open. | AI 辅助，待审 / AI-assisted, review |
| v0.4.1（待审 / review） | 2026-10-23 | 确认 Vue 与 0/0.5/1 状态分值；提出 Course/Edition 分离、未来新增课程与版本独立进度方案，模型和类别权重待审。<br>Confirm Vue and scores; propose course/edition separation and independent progress; model/weights unapproved. | AI 辅助，待审 / AI-assisted, review |
| v0.4.2（待审 / review） | 2026-10-23 | 修正理解：固定归档 URL 可定位版本，主要痛点为清单录入；新增未批准的导入草稿流程并用 CS168 sp25 核对，未实现导入器。<br>Clarify archive URLs and plan-entry burden; propose draft import, check CS168 sp25; importer not implemented. | AI 辅助，待审 / AI-assisted, review |
| v0.5（原型基线候选 / prototype candidate） | 2026-10-23 | 确认先聊天 AI 整理文件导入、后站内提取；补充阶段验收与剩余决策清单，判定足以进入 UI 原型，未标记完整开发基线获批。<br>Confirm staged importing; add readiness/gates; ready for UI prototype, not approved full implementation. | AI 辅助，待审 / AI-assisted, review |
| v0.5.1（原型增补 / prototype update） | 2026-10-25 | 新增已确认的 FR-9 深浅主题与极简方向；记录前端工具实际选择。未将原型与浏览器模拟接口检查记为真实后端验收。<br>Add confirmed light/dark switching and minimal design; record frontend tool choices without claiming real backend acceptance. | 用户要求，AI 整理 / Owner requested, AI documented |
| v0.5.2（视觉对齐 / visual alignment） | 2026-10-25 | 更新 FR-9，新增 FR-10：以用户草图为依据，明确多区块玻璃、身份迁移、模式卡、抽屉及键盘终端；补充 cd 成功恢复 Normal、README 窗口最小化与阅读位置恢复；仅写文档，尚未按新方案实现。<br>Update FR-9 and add FR-10 for the owner's visual/interaction direction, including Normal after successful cd and README minimization/restoration; documentation only, not implementation. | 用户澄清，AI 整理 / Owner clarified, AI documented |
| v0.5.3（窗口交互 / window interactions） | 2026-10-26 | 新增 AC-10.7/10.8：Mail 原地弹窗、共享窗口拖动/最小化/关闭、首页路径光效与本人 Bilibili 链接；更新交互预览状态，保留真实内容和后端边界。<br>Add in-page Mail, shared window controls, full-path glow and the owner’s Bilibili link; record preview status without claiming content/backend completion. | 用户确认，AI 实现预览 / Owner confirmed, AI implemented preview |
| v0.5.4（体验修正 / interaction feedback） | 2026-10-26 | 新增 AC-10.9–12：Esc、真实命令行补全、稳定底栏、局部目录、三列清单、半透明窗口、项目时间/仓库入口与可缩放水面时间轴；删除左右移动按钮。<br>Add Escape, terminal completion, persistent bar, local contents, checklist columns, translucent windows, dated repository links and a zoomable water timeline; remove pan buttons. | 用户反馈，AI 实现 / Owner feedback, AI implementation |
| v0.5.5（目录与搜索 / contents and search） | 2026-10-26 | 新增 AC-10.13：项目侧栏激活 README、类别文件夹与学习项定位、当前页内容搜索和错误重试；保留原只读接口。<br>Add sidebar README activation, category folders, item location, current-section content search and retry, preserving existing read-only APIs. | 用户反馈，AI 实现 / Owner feedback, AI implementation |
| v0.5.6（范围增补 / scope update） | 2026-11-10 | 确认 CS168 个人计划排除 Homework、按三个完整项目各一个状态维护；允许显式选择整项目或子部分粒度，保留来源关系说明，不改总体进度算法。<br>Confirm the CS168 personal scope and one-status-per-project choice; retain documented part coverage without defining aggregate progress. | 用户确认 / Owner confirmed |
| v0.5.7（Lab 增补 / labs） | 2026-11-10 | 新增 lab 类型，补齐空库约束、前端校验、清单/目录/搜索/状态编辑及 AI 规范；工作库迁移与导入仍待完成。<br>Add labs across the schema, frontend and import specification; live migration/importing remain pending. | 用户要求，AI 实现 / Owner request, AI implementation |

### 2026-10-27 设计补充：身份与 About / Profile and About

已确认：首页四个页面入口为 Project / Blog / Learning / Friend，下方 Mail / About me 打开窗口；首页头像打开 About，内页头像平滑返回首页。弧线与圆点异速旋转，头像悬停加速，圆点悬停暂停并显示邮件图标，点击坠入头像并打开 Mail，随后淡回轨道；键盘等价，减少动态效果时静态可用。About 仅详细介绍区滚动，可拖动、关闭和最小化；隐藏词揭开后本次会话保持显示。

> Confirmed: four main page links plus secondary Mail / About windows. The home avatar opens About; inner avatars return home smoothly. Independent orbit speeds, gradual acceleration, pause-on-focus and Mail plunge/return have keyboard equivalents and reduced-motion fallbacks. About scrolls only its details, supports shared window controls, and retains revealed text during the session.

### 2026-10-27 设计补充：水下贡献图 / Underwater contributions

已确认：最近一年，悬停、点击或键盘查看日期和贡献数；不参与时间轴拖动和缩放。节点下沉回弹的波纹只带来轻微光照变化，格子及命中位置固定。操作提示放在图表下方。此轮为明确标记的前端视觉样例，api 模式无快照时显示占位和 GitHub 入口，FR-4 的每日同步及数据库能力不视为已完成。

> Confirmed: show the last year with inspectable dates and counts, independent of timeline pan/zoom. Node ripples affect light only, keeping cells and hit targets fixed. Place interaction hints below the graph. This phase provides labeled frontend samples and an honest no-snapshot state in API mode; FR-4 daily sync and persistence remain unimplemented.
