# 个人博客需求文档（Personal Blog Requirements）

> **版本 / Version**：v0.1.1（初版，排版调整 / initial draft, formatting revision）　**日期 / Date**：2026-10-21
>
> **状态 / Status**：草稿，极不成熟，后续将大幅调整。 / Draft; very immature and subject to major revision.
>
> **文档负责人 / Owner**：待填写 / TBD　**评审人 / Reviewer**：前辈 / Senior colleague
>
> **本文档 / About**：中英双语对照。中文为原始需求，英文为逐段翻译，紧随其后以引用块呈现；代码、字段名、URL 和专有名词保持原文不译。 / Bilingual document. Chinese is the source text; the English translation follows each paragraph in a blockquote. Code, field names, URLs, and proper nouns remain unchanged.
>
> **阅读方式 / Reading guide**：先看中文，再看紧随其后的英文译文。本文档用于与前辈对齐需求边界、技术方案和后续分工，未确定的事项集中在第 6 节，欢迎直接批注。 / Read the Chinese first, then the English translation immediately below it. This document aligns scope, technical approach, and division of work with my senior colleague. Open questions are collected in Section 6; inline comments are welcome.

---

## 1. 背景与目标（Background and Goals）

### 1.1 背景（Background）

这是一个部署在公网服务器上的个人博客，也是我目前第一个可以称为“项目”的作品。它首先是一个公开的个人主页：访问者应能快速了解我是谁、正在学习什么、做过哪些项目，并能方便地跳转到 GitHub 查看代码和更多内容。

> This is a personal blog deployed on a public server and, at present, my first piece of work that qualifies as a "project." Its primary role is a public personal homepage: visitors should quickly understand who I am, what I am learning, and what I have built, and should be able to jump to GitHub for code and further details.

本版本只覆盖首页的个人展示能力，以及“公开课列表 → 课程详情页”的初步交互。课程详情页的完整设计、博客文章功能等不在本次范围内，具体边界见第 3 节。

> This version covers only the personal presentation on the homepage and the initial "course list → course detail page" interaction. The full design of the course detail page, blog article functionality, and similar areas are outside the current scope; see Section 3 for the exact boundary.

### 1.2 目标（Goals）

- **身份展示**：在首页清晰展示头像和姓名。

> - **Identity**: Clearly present the owner's avatar and name on the homepage.

- **学习轨迹**：展示学过的公开课和当前进度，并可进入课程详情页。

> - **Learning journey**: Show completed or ongoing public courses and current progress, with access to a course detail page.

- **项目经历**：展示做过的项目，并链接到对应的 GitHub 仓库。

> - **Portfolio**: Show projects and link each one to its GitHub repository.

- **GitHub 活跃度**：展示 GitHub Contribution Graph，体现近期活跃度。

> - **GitHub activity**: Display the GitHub Contribution Graph to show recent activity.

- **可持续更新**：课程、项目和个人资料可以随进展持续更新。

> - **Maintainability**: Courses, projects, and profile information can be kept up to date over time.

### 1.3 成功标准（Success Criteria）

- 新访客无需额外说明，就能理解首页四个内容区块的含义。

> - A first-time visitor can understand all four content sections without further explanation.

- 所有外部链接都能跳转到正确目的地。

> - All external links resolve to the correct destinations.

- 第三方服务异常时，首页仍能正常浏览。

> - The homepage remains usable when a third-party service fails.

- 个人资料和内容可以在不破坏页面结构的前提下更新。

> - Profile information and content can be updated without breaking the page structure.

---

## 2. 用户与权限（Users and Permissions）

### 2.1 角色（Roles）

**访客（Visitor）**

访客是未登录的普通访问者，可以浏览所有公开内容，并点击跳转到外部链接。

> A visitor is an anonymous user who can view all public content and follow external links.

**管理员（Admin）**

管理员是站点所有者，目前仅我一人。管理员拥有访客的全部权限，并可修改头像、姓名等管理内容。

> The admin is the site owner; currently, I am the only one. The admin has all visitor permissions and can edit the avatar, name, and other managed content.

### 2.2 权限原则（Permission Principles）

- 所有写操作必须在服务端鉴权，不能只靠前端隐藏按钮。

> - All write operations must be authorized on the server; hiding UI controls is not sufficient.

- 访客无需注册或登录即可浏览全部公开内容。

> - Visitors can view all public content without registering or signing in.

- 管理员权限的具体实现方式（登录方式、会话管理等）待确认，见第 6 节 Q1。

> - The exact admin authentication mechanism (sign-in method, session management, etc.) is TBD; see Section 6, Q1.

---

## 3. 范围（Scope）

### 3.1 本期范围（In Scope）

- 首页展示头像和姓名，且两者可由管理员修改。

> - Avatar and name on the homepage, both editable by the admin.

- 首页展示公开课列表和学习进度，并可跳转到课程详情页。

> - A list of public courses and learning progress on the homepage, with navigation to a course detail page.

- 首页展示项目区块；当前没有项目时展示空状态，后续可追加项目并链接 GitHub。

> - A projects section on the homepage with an empty state while there are no projects; projects can be added later with GitHub links.

- 首页展示 GitHub Contribution Graph，并自动获取较新的数据。

> - A GitHub Contribution Graph on the homepage, populated with reasonably fresh data.

- 基础的非功能要求：安全、响应式、可维护、异常降级。

> - Basic non-functional requirements: security, responsiveness, maintainability, and graceful degradation.

### 3.2 暂不在本期范围（Deferred or Out of Scope）

- 课程详情页的完整内容和视觉设计（本期可先提供占位页）。

> - The full content and visual design of the course detail page (a placeholder page is acceptable in this version).

- 课程详情页中资源链接、学习进度分享等功能的最终形态。

> - The final form of resource links and learning-progress sharing on the course detail page.

- 博客文章的发布、编辑、评论、搜索等功能（本稿尚未定义）。

> - Blog article publishing, editing, comments, search, and related features (not yet defined in this draft).

- 访客账号体系、多用户注册和登录。

> - Visitor accounts, multi-user registration, and sign-in.

- 项目数据从 GitHub 自动同步（是否采用待确认，见第 6 节 Q8）。

> - Automatic project synchronization from GitHub (TBD; see Section 6, Q8).

---

## 4. 功能需求（Functional Requirements）

优先级定义：

- **P0 — 必须有**：首个可上线版本必须具备。

> - **P0 - Must have**: Required for the first shippable version.

- **P1 — 应该有**：强烈建议同期完成。

> - **P1 - Should have**: Strongly recommended for the same iteration.

- **P2 — 可以有**：后续迭代实现。

> - **P2 - Could have**: To be implemented in a later iteration.

### FR-1 个人资料展示与修改（Profile Display and Editing）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

在首页显著位置展示当前头像和姓名（或昵称）。两者均可修改，但只有管理员可以修改；具体修改方式（站内管理表单、配置文件、Git 提交等）尚待确认。

> Display the current avatar and name (or nickname) prominently on the homepage. Both are editable, but only by the admin; the exact editing method (an in-site admin form, a configuration file, a Git commit, etc.) is TBD.

访客只能查看。头像缺失或加载失败时应显示默认占位，不能出现破图。

> Visitors can only view them. If the avatar is missing or fails to load, a fallback must be shown instead of a broken image.

#### 验收标准（Acceptance Criteria）

- **AC-1.1** 首页展示当前头像和姓名。

> - **AC-1.1** The homepage displays the current avatar and name.

- **AC-1.2** 头像缺失或加载失败时显示默认占位（如姓名首字母），不出现破图。

> - **AC-1.2** If the avatar is missing or fails to load, a fallback (e.g., initials) is shown; no broken image appears.

- **AC-1.3** 只有管理员可以发起修改；访客界面不出现编辑入口。

> - **AC-1.3** Only the admin can initiate edits; no edit entry is shown to visitors.

- **AC-1.4** 管理员保存新的头像或姓名后，刷新首页可以看到新值。

> - **AC-1.4** After the admin saves a new avatar or name, a page refresh shows the new value.

- **AC-1.5** 任何未授权的修改尝试都在服务端被拒绝，而不是仅靠隐藏入口。

> - **AC-1.5** Any unauthorized modification attempt is rejected server-side, not merely hidden in the UI.

- **AC-1.6** 个人资料在服务重启或重新部署后仍然保留。

> - **AC-1.6** Profile data persists across service restarts and redeployments.

- **AC-1.7** 姓名不能为空且有长度限制；头像需校验文件类型和大小（具体限制待定）。

> - **AC-1.7** The name must be non-empty and length-limited; the avatar file type and size must be validated (limits TBD).

- **AC-1.8** 修改头像或姓名不影响首页其他内容。

> - **AC-1.8** Changing the avatar or name does not affect other homepage content.

### FR-2 公开课与学习进度（Public Courses and Learning Progress）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

首页展示我学过的公开课列表，以及每门课当前的学习进度。每门课都是可交互的，点击后跳转到该课程的详情页。

> The homepage lists the public courses I have taken and my current progress in each. Each course is interactive; selecting it navigates to that course's detail page.

详情页用于分享课程本身的资源和我自己的自学资料，例如课程官网、B站上带精翻字幕的视频链接，并持续展示我的学习进度。该页面的完整设计后续再补，本期只需保证入口和基本跳转可用。

> The detail page will share course resources and my own study materials—for example, the official course website and Bilibili videos with carefully translated subtitles—and will keep my learning progress up to date. The full design of this page will be defined later; this version only needs a working entry point and basic navigation.

课程与进度数据的维护方式待定，初期可能由管理员手动更新。

> How course and progress data is maintained is TBD; initially the admin may update it manually.

#### 验收标准（Acceptance Criteria）

- **AC-2.1** 首页展示课程列表，每项至少包含课程名称和当前进度。

> - **AC-2.1** The homepage lists courses; each item shows at least the course name and current progress.

- **AC-2.2** 进度展示形式（百分比、章节、状态标签等）待定，但必须一致且易于理解。

> - **AC-2.2** The progress format (percentage, chapter, status label, etc.) is TBD but must be consistent and easy to understand.

- **AC-2.3** 点击课程可以导航到对应详情页，并支持键盘操作。

> - **AC-2.3** Selecting a course navigates to its detail page, and the interaction is keyboard-accessible.

- **AC-2.4** 本期详情页至少展示课程名称并能返回首页；完整内容可以后续补充。

> - **AC-2.4** In this version, the detail page shows at least the course name and allows returning to the homepage; full content may follow later.

- **AC-2.5** 没有课程时展示明确的空状态，而不是空白或报错。

> - **AC-2.5** When there are no courses, a clear empty state is shown instead of a blank area or an error.

- **AC-2.6** 课程或进度更新后，首页与详情页展示的数据保持一致。

> - **AC-2.6** After a course or its progress is updated, the homepage and detail page show consistent data.

- **AC-2.7** 每个详情页有独立 URL，可直接访问和刷新，不出现 404。

> - **AC-2.7** Each detail page has its own URL and survives direct access and refresh without a 404.

- **AC-2.8** 资源链接（官网、B站等）本期可以预留位置，不要求完整实现。

> - **AC-2.8** Resource links (official site, Bilibili, etc.) may be reserved as placeholders in this version; full implementation is not required.

### FR-3 项目展示（Project Portfolio）

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

首页展示我做过的项目。目前我还没有项目，因此本期以空状态为主；后续有进展时可以逐步追加。

> The homepage shows the projects I have built. I currently have none, so this version focuses on the empty state; projects can be added over time as I make progress.

这个博客部署在公网服务器上，在我的角度已经可以算作第一个项目；等它的代码仓库公开后，可以作为第一个项目加入展示。

> This blog is deployed on a public server, so from my perspective it already counts as my first project. Once its repository is public, it can be listed as the first project.

我的大部分项目会发布在 GitHub 上，因此用户点击项目时，应跳转到对应的 GitHub 仓库。

> Most of my projects will be published on GitHub, so selecting a project should open its GitHub repository.

#### 验收标准（Acceptance Criteria）

- **AC-3.1** 当前没有项目时，展示明确的空状态文案，页面布局不塌陷。

> - **AC-3.1** With no projects, a clear empty-state message is shown and the page layout remains intact.

- **AC-3.2** 有项目时，每项至少展示项目名称、简短描述和 GitHub 链接。

> - **AC-3.2** With projects, each item shows at least the project name, a short description, and a GitHub link.

- **AC-3.3** 点击项目默认在新标签页打开对应的 GitHub 仓库。

> - **AC-3.3** Selecting a project opens its GitHub repository in a new tab by default.

- **AC-3.4** 项目可以通过数据配置或管理入口追加，无需重写页面结构。

> - **AC-3.4** Projects can be added through data configuration or an admin entry without rewriting the page structure.

- **AC-3.5** 博客自身的仓库公开后，可以作为一个项目展示。

> - **AC-3.5** Once the blog's own repository is public, the blog can be listed as a project.

- **AC-3.6** 若项目没有公开仓库，则不展示无效链接（具体展示方式待定）。

> - **AC-3.6** If a project has no public repository, no broken link is shown (exact treatment TBD).

- **AC-3.7** 项目卡片在桌面和移动端均可正常阅读。

> - **AC-3.7** Project cards remain readable on both desktop and mobile.

### FR-4 GitHub Contribution Graph

**优先级**：P0（必须有）。

> **Priority**: P0 (Must have).

#### 需求描述（Description）

在首页展示我的 GitHub 个人主页 Contribution Graph（贡献热力图），用于体现近期活跃度。数据需要自动更新，看起来需要调用 GitHub 相关接口。访客无需登录 GitHub 即可查看。

> Display the Contribution Graph (contribution heatmap) from my GitHub profile on the homepage to show recent activity. The data must update automatically, which likely requires calling a GitHub-related API. Visitors should be able to view it without signing in to GitHub.

“实时”的具体含义（刷新频率、缓存时长、是否在页面打开期间自动刷新）待确认，见第 6 节 Q6。

> The exact meaning of "real-time" (refresh frequency, cache duration, and whether to refresh while the page is open) is TBD; see Section 6, Q6.

#### 验收标准（Acceptance Criteria）

- **AC-4.1** 使用配置的 GitHub 用户名，展示最近 12 个月的贡献热力图。

> - **AC-4.1** Render the last 12 months of contributions for the configured GitHub username.

- **AC-4.2** 每个日期格可通过悬停或点击查看日期和贡献数。

> - **AC-4.2** Hovering over or tapping a cell shows its date and contribution count.

- **AC-4.3** 页面重新加载时能取得更新后的数据；具体更新窗口按第 6 节约定执行。

> - **AC-4.3** Reloading the page fetches updated data; the refresh window is defined in Section 6.

- **AC-4.4** GitHub 接口不可用或触发限流时，展示缓存数据及最后更新时间，或展示降级占位；页面其他部分不受影响。

> - **AC-4.4** If the GitHub API is unavailable or rate-limited, show cached data with a last-updated time, or a graceful fallback; the rest of the page is unaffected.

- **AC-4.5** 若需要访问令牌，令牌仅保存在服务端，不进入前端代码、网络响应或代码仓库。

> - **AC-4.5** If an access token is required, it stays server-side and never appears in frontend code, network responses, or the repository.

- **AC-4.6** 热力图在移动端可读，或提供适合小屏的替代展示。

> - **AC-4.6** The heatmap is readable on mobile, or a small-screen alternative is provided.

- **AC-4.7** 提供图表的文字说明或替代文本，便于无障碍访问。

> - **AC-4.7** Provide a text description or alternative for accessibility.

- **AC-4.8** GitHub 用户名和展示范围（至少最近 12 个月）可配置。

> - **AC-4.8** The GitHub username and displayed range (at least the last 12 months) are configurable.

---

## 5. 非功能需求（Non-Functional Requirements）

- **NFR-1 安全**：所有管理操作在服务端鉴权；访客无法通过直接调用接口修改数据。全站使用 HTTPS。密钥、令牌和数据库凭据不得出现在前端代码或仓库中。若支持头像上传，需校验类型和大小并安全存储。

> - **NFR-1 Security**: All admin operations are authorized server-side; visitors cannot modify data by calling APIs directly. The site uses HTTPS. Secrets, tokens, and database credentials never appear in frontend code or the repository. If avatar upload is supported, file type and size are validated and files are stored safely.

- **NFR-2 性能**：首页不应被 GitHub 接口阻塞；外部数据可异步加载或使用服务端缓存。头像等图片应优化，避免明显的布局抖动。具体性能指标待定。

> - **NFR-2 Performance**: The homepage must not be blocked by the GitHub API; external data may load asynchronously or use server-side caching. Images such as the avatar should be optimized to avoid obvious layout shift. Specific performance targets are TBD.

- **NFR-3 可靠性**：GitHub 接口失败、超时或限流时，页面正常显示并给出降级内容，不得白屏或把错误直接暴露给访客。

> - **NFR-3 Reliability**: When the GitHub API fails, times out, or is rate-limited, the page still renders with fallback content; no blank screen or raw error is exposed to visitors.

- **NFR-4 响应式**：在手机、平板和桌面浏览器上均可正常使用；主要支持最新两个大版本的 Chrome、Firefox、Safari 和 Edge。

> - **NFR-4 Responsiveness**: Usable on mobile, tablet, and desktop; support the latest two major versions of Chrome, Firefox, Safari, and Edge.

- **NFR-5 无障碍**：使用语义化 HTML；关键交互支持键盘；图片提供 alt 文本；贡献热力图提供文字摘要或替代内容；颜色对比度满足基本可读性。

> - **NFR-5 Accessibility**: Use semantic HTML; key interactions are keyboard-accessible; images have alt text; the contribution heatmap has a text summary or alternative; color contrast meets basic readability.

- **NFR-6 可维护性**：课程、项目、资源链接等数据与页面代码分离；新增课程或项目不需要改动页面结构；配置项集中管理。

> - **NFR-6 Maintainability**: Course, project, and resource data is separated from page code; adding a course or project does not require changing the page structure; configuration is centralized.

- **NFR-7 隐私**：只展示公开信息；GitHub 令牌使用最小权限，且不在前端暴露。

> - **NFR-7 Privacy**: Display public information only; use a GitHub token with minimal permissions and never expose it on the frontend.

- **NFR-8 SEO 与分享**：首页具备标题、描述和 Open Graph 元信息，便于分享时生成预览；具体文案后续确定。

> - **NFR-8 SEO and Sharing**: The homepage has a title, description, and Open Graph metadata for share previews; exact copy is TBD.

- **NFR-9 部署**：部署在现有公网服务器上，支持 HTTPS；重新部署不丢失管理数据。

> - **NFR-9 Deployment**: Deploy to the existing public server with HTTPS; redeployment does not lose managed data.

---

## 6. 待确认问题（Open Questions）

### Q1 管理员如何登录？（How does the admin sign in?）

管理员登录方式待定。它决定管理端的安全模型和实现成本；候选方案包括单管理员密码账号、GitHub OAuth 和服务器层认证。

> How the admin signs in is TBD. It determines the admin security model and implementation effort; options include a single password-protected admin account, GitHub OAuth, and server-level authentication.

### Q2 头像和姓名如何修改？（How are the avatar and name edited?）

头像和姓名的修改方式待定。它影响使用体验、存储方式和部署流程；候选方案包括站内管理表单（上传文件或填写 URL）、配置文件和 Git 提交。

> How the avatar and name are edited is TBD. It affects UX, storage, and deployment workflow; options include an in-site admin form (file upload or URL), a configuration file, and Git commits.

### Q3 管理数据存储在哪里？（Where is managed data stored?）

管理数据的存储方式待定。它影响数据持久化、备份和迁移；候选方案包括数据库、JSON 或配置文件和 Git 仓库。

> Where managed data is stored is TBD. It affects persistence, backup, and migration; options include a database, a JSON or configuration file, and a Git repository.

### Q4 课程与进度如何维护？（How are courses and progress maintained?）

课程与学习进度的维护方式待定。它决定“实时分享进度”的实现方式和更新成本；候选方案包括管理员手动编辑、外部数据源，以及按章节或百分比记录。

> How courses and learning progress are maintained is TBD. It determines how progress sharing works and the update cost; options include manual admin editing, an external data source, and recording by chapter or percentage.

### Q5 课程详情页包含什么、何时实现？（What is on the course detail page, and when?）

课程详情页的内容范围和实现时机待定。它决定本期是否需要占位页以及后续范围；候选方案包括本期仅占位、资源链接优先和进度时间线。

> The content scope and timing of the course detail page are TBD. They determine whether a placeholder is needed now and what follows; options include a placeholder only for this version, resources first, and a progress timeline.

### Q6 “实时”如何定义？（How is "real-time" defined?）

“实时”的具体定义待定。它影响接口调用频率、缓存策略和复杂度，适用于学习进度和贡献图；候选方案包括每次访问时获取、定时刷新和页面内轮询。

> The exact definition of "real-time" is TBD. It affects API frequency, caching, and complexity for both progress and the contribution graph; options include fetching on each visit, periodic refresh, and in-page polling.

### Q7 贡献图的数据源是什么？（What is the contribution data source?）

贡献图的数据源待定。GitHub REST API 不直接提供个人主页热力图，方案涉及令牌、限流和可靠性；候选方案包括 GitHub GraphQL API、第三方贡献图服务和定期快照。

> The contribution data source is TBD. The GitHub REST API does not directly expose the profile heatmap, and any approach involves tokens, rate limits, and reliability; options include the GitHub GraphQL API, a third-party contributions service, and periodic snapshots.

### Q8 项目数据如何维护？（How is project data maintained?）

项目数据的维护方式待定。它影响新增项目的成本和展示字段的一致性；候选方案包括手动配置或管理表单，以及 GitHub API 自动同步。

> How project data is maintained is TBD. It affects the cost of adding projects and field consistency; options include manual configuration or an admin form, and automatic synchronization through the GitHub API.

### Q9 站点界面使用什么语言？（What language does the site UI use?）

站点界面语言待定。它影响页面文案、内容组织和国际化工作量；候选方案包括仅中文、仅英文和中英双语切换。

> The site UI language is TBD. It affects copy, content structure, and i18n effort; options include Chinese only, English only, and a bilingual toggle.

### Q10 博客文章功能是否在范围内？（Are blog posts in scope?）

本稿没有定义文章发布、编辑、评论和搜索，这是潜在的大范围扩展。需要决定本期是否完全不做，或后续单独定义。

> This draft does not define article publishing, editing, comments, or search; this could significantly expand scope. We need to decide whether to leave it out of this version entirely or define it separately later.

### Q11 技术栈和部署有什么约束？（What are the tech stack and deployment constraints?）

技术栈和部署约束待定，需要结合前辈的经验、现有服务器环境和后续分工确定。可以沿用现有服务器，也可以在评审时另行确定。

> The tech stack and deployment constraints are TBD and must account for my senior colleague's experience, the existing server environment, and division of work. We can reuse the existing server or decide during review.

---

## 7. 技术备注（供讨论）（Technical Notes for Discussion）

> 以下内容只是讨论材料，不是最终技术方案。 / The following are discussion notes, not final technical decisions.

### 7.1 Contribution Graph 数据获取（Contribution Graph Data）

- GitHub REST API 不直接提供个人主页的贡献热力图；GitHub GraphQL 的 `contributionsCollection` 可以提供贡献日历数据，但需要访问令牌。

> - The GitHub REST API does not directly provide the profile contribution heatmap. GitHub GraphQL's `contributionsCollection` can provide contribution calendar data but requires an access token.

- 第三方贡献图服务可以省去维护令牌，但会引入额外的可用性、隐私和长期维护依赖，需要评估。

> - Third-party contribution services avoid maintaining a token but add availability, privacy, and long-term maintenance dependencies; these need evaluation.

- 建议在服务端缓存贡献数据（例如 15–60 分钟，具体待定），避免每次访问都请求 GitHub，并展示“最后更新时间”。

> - Cache contribution data server-side (e.g., 15–60 minutes, TBD) to avoid calling GitHub on every visit, and show a "last updated" time.

- 渲染方式可以是自定义 SVG/CSS 网格，不一定需要引入大型图表库；同时提供文字摘要。

> - Rendering can use a custom SVG/CSS grid rather than a large chart library; include a text summary as well.

### 7.2 管理端安全（Admin Security）

- 若采用站内登录，建议使用服务端会话、密码哈希（如 Argon2id 或 bcrypt）、CSRF 防护和登录限流。

> - If in-site sign-in is used, prefer server-side sessions, password hashing (e.g., Argon2id or bcrypt), CSRF protection, and login rate limiting.

- 当前只有一个管理员，不需要多用户和角色系统；但权限校验必须在服务端完成。

> - There is only one admin, so no multi-user or role system is needed; authorization checks must still happen server-side.

- 若采用 GitHub OAuth，需要限制允许登录的 GitHub 账号。

> - If GitHub OAuth is used, restrict sign-in to the owner's GitHub account.

### 7.3 头像存储（Avatar Storage）

- 方案一：站内上传，校验格式（JPEG/PNG/WebP）和大小，使用随机文件名，存储在仓库之外并通过 HTTPS 提供。

> - Option 1: in-site upload with format (JPEG/PNG/WebP) and size validation, random filenames, storage outside the repository, and serving over HTTPS.

- 方案二：只保存外部图片 URL，实现更简单，但对第三方可用性有依赖。

> - Option 2: store only an external image URL; simpler to implement but dependent on a third party.

- 无论采用哪种方案，都需要默认占位图（如姓名首字母）。

> - Either option needs a fallback (e.g., initials).

### 7.4 初步数据实体（供讨论）（Initial Data Entities for Discussion）

| 实体（Entity） | 关键字段（Key Fields） | 说明（Notes） |
| --- | --- | --- |
| Profile | display_name, avatar_url, updated_at | 单例，只保留一份资料。<br>Singleton; only one profile record. |
| Course | title, slug, progress, progress_unit, status, updated_at | `slug` 用于详情页 URL；进度格式待定。<br>`slug` is used in the detail-page URL; progress format TBD. |
| CourseResource | course_id, type, title, url | 详情页资源，后续实现；`type` 可为官网、B站等。<br>Detail-page resources, to be implemented later; `type` may be official site, Bilibili, etc. |
| Project | name, summary, repo_url, tech_stack, sort_order, visible | 项目展示数据；无公开仓库时 `repo_url` 可为空。<br>Project display data; `repo_url` may be empty when there is no public repository. |
| ContributionCache | username, data, fetched_at | 可选的服务端缓存。<br>Optional server-side cache. |

### 7.5 外部链接（External Links）

- 跳转到 GitHub、课程官网、B站等外部站点时，默认在新标签页打开，并设置 `rel="noopener noreferrer"`。

> - Links to GitHub, official course sites, Bilibili, and other external sites should open in a new tab by default and use `rel="noopener noreferrer"`.

---

## 8. 优先级与里程碑建议（Suggested Priorities and Milestones）

| 阶段（Phase） | 内容（Content） | 备注（Notes） |
| --- | --- | --- |
| M0 需求评审<br>Requirements review | 确认第 6 节的未决问题，冻结首个版本的 MVP。<br>Resolve the open questions in Section 6 and freeze the MVP. | 先对齐范围再开始实现。<br>Align on scope before implementation. |
| M1 基础与个人资料<br>Foundation and profile | 页面骨架、头像和姓名展示、管理员修改、项目空状态。<br>Page skeleton, profile display, admin editing, projects empty state. | 依赖 Q1–Q3 的结论。<br>Depends on Q1–Q3. |
| M2 课程展示<br>Courses | 课程列表、进度展示、详情页占位和跳转。<br>Course list, progress display, placeholder detail page, and navigation. | 依赖 Q4–Q5 的结论。<br>Depends on Q4–Q5. |
| M3 Contribution Graph | 数据获取、缓存、异常降级、移动端适配。<br>Data fetching, caching, graceful degradation, mobile layout. | 技术不确定性最高，建议先做技术验证（spike）。<br>Highest technical uncertainty; run a spike first. |
| M4 课程详情页<br>Course detail page | 资源链接、学习进度分享、完整页面设计。<br>Resource links, learning-progress sharing, full page design. | 后续迭代，设计另行补充。<br>Later iteration; design to be added separately. |

建议实现顺序：M0 → M1 → M2 → M3 → M4。项目空状态实现成本较低，可以在 M1 一并完成；Contribution Graph 建议提前做数据源验证，避免后期返工。

> Suggested order: M0 → M1 → M2 → M3 → M4. The projects empty state is cheap and can be completed in M1; validate the contribution data source early to avoid rework.

---

## 9. 评审与下一步（Review and Next Steps）

### 9.1 建议评审重点（Suggested Review Focus）

- 首个版本的 MVP 是否合理，是否需要进一步缩小范围。

> - Is the first-version MVP right-sized, or should it be narrowed further?

- Q1–Q3：管理端认证、资料修改方式和数据存储。

> - Q1–Q3: admin authentication, profile editing, and data storage.

- Q7：Contribution Graph 的数据源、令牌管理和缓存策略。

> - Q7: contribution data source, token management, and caching.

- Q5：课程详情页的边界和实现时机。

> - Q5: scope and timing of the course detail page.

- Q11：技术栈、部署环境和后续分工。

> - Q11: tech stack, deployment environment, and division of work.

### 9.2 下一步（Next Steps）

- 前辈评审本稿并直接批注未决问题。

> - My senior colleague reviews this draft and comments on the open questions.

- 根据讨论结果更新为 v0.2，冻结首个版本范围。

> - Update to v0.2 based on the discussion and freeze the first-version scope.

- 拆分开发任务，从 M1 开始实现。

> - Break down development tasks and start with M1.

---

## 10. 变更记录（Change Log）

| 版本（Version） | 日期（Date） | 变更（Change） | 作者（Author） |
| --- | --- | --- | --- |
| v0.1 | 2026-10-20 | 初稿：个人资料、公开课、项目展示、Contribution Graph 四项需求。<br>Initial draft: profile, public courses, projects, and the Contribution Graph. | 待填写<br>TBD |
| v0.1.1 | 2026-10-21 | 仅调整双语排版：由分区对照改为逐段对照，内容不变。<br>Bilingual layout only: changed from section-based to paragraph-by-paragraph comparison; content unchanged. | 待填写<br>TBD |
