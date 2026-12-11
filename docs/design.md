# 个人博客最小系统设计：公开课学习清单

> 版本：v0.2.4；日期：2026-11-10。
> 用途：课程清单与管理员单项状态保存的设计、编码任务和验证边界。
> 本文件位于 WSL 项目的 docs/design.md；本次更新记录前端原型、主题与真实后端的边界。
> 依据：用户已确认决定、requirements-v0.5.md 及实际仓库。未实现的后端设计不记为完成。

> 最新视觉进度（2026-10-26）：新工作台内页、身份迁移、抽屉、键盘导航和 Mail / README / 终端窗口已提供预览，详见 [视觉与交互设计](frontend-interaction-design.md) 第 14 节及前端 README 的验证记录。真实内容与后端仍按原边界推进，视觉效果待用户反馈；下文早期视觉实现为历史记录。

> 2026-11-01：课程列表已通过真实 Go/Vite 联调；学习项查询与接口已在用户初稿上修正并拆分文件，数据库外键列已迁移为 course_edition_id，JSON 仍使用 edition_id。检查证据与学习进度见 [handoff.md](../handoff.md)，启动、初始化和迁移说明见 [后端 README](../backend/README.md)。前端仍默认 mock，需要以 API 模式启动；管理写入等后续功能尚未完成。

> 2026-11-10：API 模式 `/studio/progress` 已提供管理员登录、退出与单项状态保存，并在临时库完成真实浏览器联调。下文带日期的早期验证按当时范围理解。

> 2026-11-24：Project 贡献日历已接入公开快照接口，见第 4 节。时间轴的仓库列表仍由本地文件提供。

## 1. 第一个交付目标

在 Vue 的 `/learning` 页面中，展示 SQLite 中维护的课程版本，展开后看到该版本的学习项及状态。刷新页面会重新读取后端数据。

链路为：Vue 页面 → Go 只读接口 → SQLite → JSON → 页面展示。

这是一部分公开课展示功能，不代表完整 FR-2 已验收。本切片先交付：
- 课程版本列表，以及每个版本独立的学习清单。
- 课程卡片在清单折叠时显示总体百分比和状态。计分与数据约定见 `GET /api/course-editions`。
- 回放/课程学习、Lab、HW、Project 四类条目的名称和状态。
- 正常、加载、空数据、读取失败及重试行为。
- 课程名称链接与展开清单按钮分开；课程名称仍可进入占位页。

本切片后续再接入：
- 管理界面的认证和单项真实保存已接入，见第 6 节；课程文件导入、GitHub 同步、文章与视频仍待完成。
- 项目/章节的完整层级与父子计分粒度。当前开发样例不决定这些规则。

数据来源先使用少量、明确标注的开发样例；不把部分样例声称为完整课程或真实学习进度，也不要求开发者逐条手工录入整门公开课。正式清单仍按已约定的 AI 整理文件、预览后导入方向推进。

## 2. 当前实现选择

- 后端继续使用已跑通的 Go net/http、database/sql、modernc.org/sqlite；这是本切片的起点，后续根据实际问题调整。
- JSON 沿用当前 Go 1.27.3 实验中的 encoding/json/v2。
- 后端由开发者编写核心实现，Codex 提供讲解、任务拆分、局部提示和审查。前端交给 Codex，按本文件中的数据约定开发。
- 前端使用已确认的 Vue；本次授权实现采用 JavaScript、Vite 8、Vue Router 4，依赖锁定在 frontend/package-lock.json。属于本轮实现选择，不追溯声称用户此前逐项选定。
- 实验代码保留在 experiments/ 供参考。正式代码从本切片需要的模型和接口组织，不把实验数据库直接当正式业务数据库。

建议的最小位置；实际仓库已有等价布局时沿用：

~~~text
blog_project/
├── AGENTS.md
├── README.md
├── docs/
│   ├── requirements.md
│   ├── research.md
│   └── design.md
├── backend/
│   ├── main.go
│   ├── go.mod
│   ├── go.sum
│   ├── schema.sql
│   ├── seed.example.sql
│   └── data/blog.db
├── frontend/
└── experiments/
~~~

目录按任务逐步建立，不一次生成空壳。schema.sql 保存建表语句，seed.example.sql 保存可复现的开发样例；运行时数据库及其日志文件不提交 Git。当前不定义生产数据目录或部署方案。

## 3. 两张表及其关系

一个课程版本可以有多个学习项；每个学习项归属一个版本。不同年份的版本拥有各自的学习项和状态。

### course_editions：一行代表一个具体课程版本

| 字段 | 含义与约束 |
| --- | --- |
| id | SQLite INTEGER PRIMARY KEY；站内关联和 URL 使用的内部编号，新增时可由 SQLite 分配 |
| course_name | 课程名称，TEXT NOT NULL，例如 CS168 |
| edition_label | 版本的展示标签，TEXT NOT NULL，例如 Spring 2025 |
| source_url | 用户选定的往年归档或镜像 URL，TEXT NOT NULL UNIQUE |

依据用户已明确接受的版本识别方式，一个选定归档 URL 对应一个版本。内部 id 用于关联和本站路径，名称修改不改变它。本轮 UNIQUE 约束只判断 URL 字符串是否相同，不声称能自动识别镜像、重定向或同一个网站未来的内容变化。

暂把课程名称放在版本记录中，允许同名课程有多个版本，不增加单独的课程目录实体。NOT NULL 只禁止 NULL，不代表能阻止空字符串；导入/写入功能再处理空白和 URL 合法性，不擅自加入尚未批准的长度上限。

### learning_items：一行代表该版本的一项学习任务

2026-11-17，以下结构已写入空库 schema.sql，工作库也已完成 003/004。004 保留旧记录重建学习项表，补齐 Lab、学习项 key、资源链接和分组。旧三条测试项仍为 NULL key，未自动配对或清理。迁移步骤与验证见 [后端说明](../backend/README.md)。

2026-12-08，清单读取接口返回 `is_outdated` 和 `source_url`。`item_key` 和 `group_id` 用于数据库内部关联。

| 字段 | 含义与约束 |
| --- | --- |
| id | INTEGER PRIMARY KEY |
| course_edition_id | INTEGER NOT NULL；引用 course_editions.id；JSON 字段保留 edition_id |
| kind | TEXT NOT NULL；仅 lecture、lab、homework、project |
| title | TEXT NOT NULL；原始任务名称 |
| status | TEXT NOT NULL；仅 not_started、in_progress、completed；初始化样例以外的首次导入默认 not_started |
| position | INTEGER NOT NULL，默认 0；非负排序号，相同排序号按 id 排序 |
| is_outdated | INTEGER NOT NULL DEFAULT 0，限 0/1；API 返回布尔值；缺失旧项标记过时，同 key 再出现解除标记，与 status 独立 |
| item_key | TEXT；文件中 items[].key，同课程版本内唯一；仅兼容旧开发记录时允许 NULL，非 NULL 时不允许空白，正式导入必须提供合法 key |
| source_url | TEXT NOT NULL，默认空字符串；单项资源链接，与课程版本来源 URL 区分 |
| group_id | INTEGER，可为 NULL（不分组）；与 course_edition_id 一起引用 course_groups 的同课程组 |

### course_groups：一行代表一个课程版本中的分组

| 字段 | 含义与约束 |
| --- | --- |
| id | INTEGER PRIMARY KEY；内部组编号 |
| course_edition_id | INTEGER NOT NULL；引用 course_editions.id |
| group_key | TEXT NOT NULL；文件中 groups[].key，非空白，与 course_edition_id 联合唯一 |
| title | TEXT NOT NULL；组的展示名称 |

组不带学习状态，不重复计分。导入时在当前版本内把 group_key 转为 group_id；不分组时不新增组记录。`UNIQUE(course_edition_id,id)` 为学习项的联合外键提供唯一目标；联合外键同时验证课程与组，拒绝跨课程关联。删除已被引用的组或课程会被拒绝，不自动级联删除进度。完整 key 格式、URL、标题及非空组等文件规则仍由待实现的导入校验处理，数据库约束不等于完整文件校验。

status 对应已确认的 0/0.5/1 分值；当前不冗余保存总百分比。lecture 在本切片表示课程学习项，后续章节容器与 Project 子阶段不应和它们的计分叶子项重复计分。

course_edition_id 建立外键，删除版本时先拒绝存在学习项的删除，不默认级联删除进度。实施时要在每个实际用于写入的 SQLite 连接上开启并验证外键；仅写 REFERENCES 不足以保证约束生效。[SQLite 外键说明](https://www.sqlite.org/foreignkeys.html)

现有数据库通过 `ALTER TABLE learning_items RENAME COLUMN edition_id TO course_edition_id` 保留记录迁移；新数据库使用完整 `backend/schema.sql`。Go 的 `CourseEditionID` 使用 `json:"edition_id"` 标签，数据库改名不改变现有前端接口契约。

## 4. 给前后端共同使用的最小接口约定

只读接口使用 GET，成功响应的 Content-Type 为 application/json。以下两个课程接口使用整数 id 和小写下划线字段名，集合直接返回 JSON 数组，空集合返回 []。

### GET /api/course-editions

返回已配置的版本，按 id 升序。没有版本时返回 200 和 []。

2026-12-10 确认并接入总体进度。每个当前学习项等权，未开始、进行中、已完成分别计 0、0.5、1，得分之和除以当前项数再乘 100。已过时项仍出现在清单中，分组只用于组织条目，两者均不参加统计。没有当前学习项时，`progress` 为 `null`。所有当前项均未开始时状态为 `not_started`，全部完成时为 `completed`，其余为 `in_progress`。服务端读取课程时计算进度，页面最多显示一位小数，未完成时最高显示 99.9%。

~~~json
[
  {
    "id": 1,
    "course_name": "CS168",
    "edition_label": "Spring 2025",
    "source_url": "https://sp25.cs168.io/",
    "progress": {"percentage": 50, "status": "in_progress"}
  }
]
~~~

### GET /api/course-editions/{id}/items

按版本读取学习项，按 position、id 升序。已知版本尚无学习项时返回 200 和 []；不能和“不存在该版本”混为一谈。

~~~json
[
  {
    "id": 1,
    "edition_id": 1,
    "kind": "lecture",
    "title": "开发样例 Lecture 1",
    "status": "in_progress",
    "position": 0,
    "is_outdated": false,
    "source_url": ""
  }
]
~~~

`source_url` 来自该学习项保存的资源地址，默认是空字符串。Learning 清单把具有有效 HTTP(S) 地址的标题显示为外链，附外链图标并在新标签页打开。地址为空、无效或旧版响应省略字段时，标题保留普通文本。侧边目录和搜索结果继续在站内定位对应学习项。

| 情况 | 状态码与响应 |
| --- | --- |
| id 不是合法正整数 | 400，{"error":"invalid_edition_id"} |
| 没有该版本 | 404，{"error":"course_edition_not_found"} |
| 数据库等内部故障 | 500，{"error":"internal_error"}；具体原因记在服务端日志 |

第二个接口要确认版本是否存在，再处理空清单。业务错误先处理并结束当前请求，成功才写任务 JSON；JSON 写出失败只记录日志，不再追加另一份响应。路由层默认的 404/405 可以沿用 net/http 行为，前端按状态码处理。

### GET /api/github/contributions

访客进入 Project 时读取 SQLite 为 `gulfcode-cn` 保存的快照。响应例（示例数字）：

```json
{
  "calendar": {"coveredFrom":"2026-11-21","coveredThrough":"2026-11-23","syncedAt":"2026-11-23T18:00:00Z"},
  "days": [{"date":"2026-11-22","contributionCount":3,"contributionLevel":"SECOND_QUARTILE"}]
}
```

这份响应中，21 日和 23 日均为 0，22 日有 3 次贡献，24 日尚未同步。首次同步前返回 200 和 `{"calendar":null,"days":[]}`，数据库读取失败返回 500 和 `{"error":"internal_error"}`。前端默认显示今年 1 月 1 日至 UTC 今天，其他年份按日历年显示。可选往年由覆盖范围决定，切换时从已有快照提取所选年份的格子和合计。访客读接口不触发后台同步。

后台任务成功后间隔 24 小时，从 `2025-10-17` 起重新查询 `gulfcode-cn` 的全部历史。`syncContributionCalendar` 接收起止时间，按月分批，请求使用 UTC。下一批从零点开始，上一批截止到前一天的最后一秒。

所有响应收到后，用一个 SQLite 事务验证日期连续、覆盖正数记录、删除变为零的记录，并更新覆盖范围与 `synced_at`。任意一批读取或保存失败都保留原快照。重试间隔为 15 分钟，从历史起点重新查询，连续失败五次停止并记日志。`covered_through` 表示已保存范围的末日，日常调度按最后一次完整成功的 `synced_at` 计算。

### GET /api/github/repositories/gulfcode-cn

访客可直接读取 SQLite 中 `gulfcode-cn` 已勾选的公开仓库。成功返回 200 和 JSON 数组，字段为 `id`、`name`、`html_url`、`created_at`、`description` 和 `language`。没有选中项时返回 `[]`。数据库读取失败时返回 500 和 `{"error":"internal_error"}`，具体原因写入服务端日志。仓库同步由独立操作触发。

### GET /api/admin/github/repositories

仓库管理页凭管理员会话读取 SQLite 中 `gulfcode-cn` 的全部已同步仓库。每个对象沿用访客接口的六个字段，并在同一层增加布尔字段 `selected`，供前端设置复选框。即使全部未勾选，也会列出每个候选仓库。尚无仓库时返回 200 和 `[]`。会话缺失或无效时返回 401，数据库读取失败时返回 500 和 `{"error":"internal_error"}`。

### POST /api/github/repositories/gulfcode-cn/sync

管理员用现有会话 Cookie 发起同步，无需请求正文。后端读完 GitHub 返回的所有页，再将完整列表写入 SQLite。事务提交后返回 200 和 `{"synced":true}`。无有效会话时返回 401；抓取或保存失败时返回 500 和 `{"error":"internal_error"}`，保留上次成功的数据。同一进程内多个仓库同步请求依次执行。

### PATCH /api/github/repositories/select/{id}

管理员用会话 Cookie 切换一个仓库的展示状态，无需请求正文。每次成功请求将 `gulfcode-cn` 对应仓库的 `selected` 翻转一次，返回 200 和 `{"selected_status_changed":true}`。该布尔值表示切换成功。两次成功请求会回到原状态。响应丢失时，管理页可重新读取管理员仓库列表，用 `selected` 核对实际勾选状态。

未登录返回 401。ID 必须是正的 64 位整数，否则返回 400 和 `invalid_repository_id`。该账号下找不到仓库时返回 404 和 `repository_not_found`。数据库故障返回 500 和 `internal_error`。

## 5. 前端交接范围

- 使用上述同一份 JSON 示例做初期 mock，显式区分开发样例与后端真实读取；接口就绪后替换数据来源。
- 课程名、版本标签与原始任务名称按原文展示。界面及三种状态标签提供中英文切换，不自动翻译课程原文。
- 课程名链接进入对应的占位页；独立按钮展开清单。先用首页卡片展开区作为可调整的原型布局，不提前扩展完整课程资源详情页。
- 展开后按 kind 分组；每个版本独立处理加载、空清单、失败与重试。无任何课程时显示课程区空状态。
- 使用相对路径访问 /api/。本地若前后端端口不同，通过前端开发代理转发到 Go 服务，工具确定时再配置；不为此随意放开所有跨域来源。
- 前端不另写业务后端，只接入已确认并实现的 API；登录与单项保存沿用第 6 节契约，不生成伪造的总体百分比。

## 6. 实现顺序与当前编码任务

1. 已建立两张表及三条开发学习项，完整 schema/seed 可用于空数据库重建；已有数据库已保留数据迁移外键列名。
2. 开发者完成课程列表与学习项初稿；本次按授权修正查询、动态路由并拆分为同包文件，复用连接池与 JSON 响应。多行查询仍分别保留具体 Scan，方便阅读。[Go 查询说明](https://go.dev/doc/database/querying)
3. 两个只读接口均已实现；课程不存在、空清单、非法参数和内部错误的验证证据见 handoff.md。临时数据库测试不替代真实浏览器验收。
4. 已讲解路径参数 → 参数化 SQL → JSON 映射、方法接收者和连接池；用户已正确解释非法参数提前返回及共用数据库资源。当前收尾是确认 API 模式展开学习清单的浏览器表现，不能把讲解或自动测试等同于独立掌握和视觉验收。
5. 用户已完成单条学习项状态更新函数，临时库验证通过；可写连接与外键检查已验证，HTTP 和前端保存仍按下表分步推进。总进度算法、完整管理、导入另行安排。

已存在的表样例输入：
- course_name：CS168
- edition_label：Spring 2025
- source_url：https://sp25.cs168.io/

建表与样例现状：完整 schema.sql 和 seed.example.sql 已能在临时空数据库重建两张表和三条学习项。样例课程显式使用 id=1 以固定关联，学习项 ID 由 SQLite 分配；真实数据仍由数据库管理编号。当前工作库已经初始化并迁移，不再要求重复建表/导入。约束与接口测试证据见 handoff.md，不将未执行的独立场景记作通过。

建表需要的语法仍是已接触的 CREATE TABLE、INTEGER PRIMARY KEY、TEXT、NOT NULL；新增 UNIQUE 表示该列不能出现重复值。[SQLite 建表说明](https://www.sqlite.org/lang_createtable.html)

### 状态更新教学进度与后续计划

2026-11-03：用户报告 A 的 SQL 修改练习成功；B 的 Go 更新函数已由用户编写并按审查提示修正。Codex 整理风格并补充临时库测试，`go test ./...` 通过：三种状态、重复设置、目标以外记录不变、重连持久化、非法输入、无匹配 ID 和数据库错误均覆盖。B 的连接配置随后由用户完成：main 使用 mode=rw 与 _pragma=foreign_keys(1)，启动查询并记录开关。按实际连接参数在临时库验证两个独立连接均启用并执行外键约束，合法更新成功，缺失数据库报错；没有改动工作库数据。C 的状态更新 handler 随后由用户完成并经临时 HTTP 路由测试；正式路由未注册、鉴权未实现，D 未实现。

目标：开发者能实现并解释“修改某个学习项的状态，重新读取仍能看到新状态”，先完成数据访问函数，再设计 HTTP 和管理界面的保存行为。每次只推进一行中的一个小任务，给用户编写和反馈的空间。

| 顺序 | 用户任务与新知识 | 可观察的验收 |
| --- | --- | --- |
| 收尾 | 两个服务同时运行，Network 查看课程展开请求 | GET items 为 200，三条 JSON 与三列名称/状态一致；用户确认后关闭只读切片验收 |
| A | 在独立临时数据库练习 UPDATE、WHERE、影响行数 | 仅目标项状态变化，其他记录不变，重连后仍保留；无匹配 ID 与 SQL 执行错误能区分 |
| B | 用户编写 Go 单条状态更新函数；学习 Exec、RowsAffected、输入校验和写连接配置 | 三种合法状态可保存；非法状态不写入；不存在项有明确结果；用临时库验证失败不修改其他数据 |
| C | 用户编写状态修改处理函数与管理员鉴权 | 实际路由已注册并由 requireAdmin 保护，临时库集成测试通过 |
| D | Codex 配合前端保存，用户验收 | API 模式已接入逐项保存；撤销不写、错误保留草稿、刷新读回及临时库真实浏览器验证通过，工作环境效果待用户验收 |

当前接口契约（2026-11-07 已注册实际路由，由 requireAdmin 保护）：`PATCH /api/learning-items/{id}/status`，JSON 正文为 `{"status":"completed"}`。成功返回 200 和目标状态，重复设置相同状态也成功；非法 ID 为 400 invalid_item_id；JSON 解码失败为 400 invalid_json；缺失/非法状态为 400 invalid_status；无对应项为 404 learning_item_not_found；其他更新错误为 500 internal_error。状态合法性由 store 统一检查并返回 errInvalidStatus，handler 使用 errors.Is 映射响应。临时库测试验证响应和实际数据变化；匿名或无效会话由中间件返回 401，会话查询故障返回 500。数据库迁移与密码初始化已完成；正式运行前仍需补齐入口保护，请求体大小限制、Content-Type 处理及状态更新内部错误日志尚未完成。

本计划不是授权直接生成 B–D 的核心后端。当前共享连接池已允许读写并为每个新连接启用外键检查，HTTP 层已注册登录和受保护写路由；写行为仍仅在临时库验证，不默认用工作库反复试错。管理员基本认证已实现，公网运行前仍需完成入口保护和正式配置。单项状态修改不依赖总体百分比，暂不加入未确认的权重和聚合规则。

### 管理员登录方向（2026-11-04）

已确认：采用本站管理员密码登录，管理员仅站点所有者，不采用第三方登录。认证核心继续由用户主写。建议通过服务端会话记录登录状态、浏览器 Cookie 携带随机会话凭证；本轮先讲解登录、后续请求、过期和退出的数据流，不将讲解记为用户已独立掌握。2026-11-05：用户已完成正式 password.go，使用 golang.org/x/crypto/argon2 v0.58.0；启动从 data/admin-password.json 加载盐、哈希及固定计算参数，记录无效则启动失败，加载结果保存在 application 中。verifyPassword 对已通过加载校验的记录返回 bool，使用 ConstantTimeCompare 比较；具体格式见 backend/README.md。2026-11-08 用户实现同程序 init-password 命令：输入样例密码后生成盐与哈希，以排他创建方式写入 JSON，检查写入/关闭错误并通过 main 返回失败退出码；当前 fmt.Scan 的回显和空白分词限制仍待改进，用户随后在工作目录初始化凭证，只读检查验证记录格式和文件权限，未验证真实密码匹配。2026-11-06：用户已在 schema.sql 定义 admin_sessions(token_hash TEXT PRIMARY KEY, expires_at INTEGER NOT NULL)，并完成 createAdminSession：32 字节安全随机数编码为十六进制 token，对 token 文本计算 SHA-256 摘要入库，设置 24 小时有效期，成功返回原始 token，数据库失败返回错误与空 token。仅在临时数据库验证；2026-11-08 已提供迁移 002 并在临时库验证课程数据不变、会话创建和校验可用；用户随后执行迁移，2026-11-08 只读确认工作库表结构及完整性检查通过。工作库副本上的真实 HTTP 请求验证登录 Cookie、受保护修改、公开读回、过期拒绝和重连持久化；只用样例密码，未修改工作数据，真实密码与浏览器联调仍待用户验收。登录 handler 随后已由用户完成，Codex 按授权整理风格并补测试。接口 POST /api/admin/login（初期直接调用测试，现已注册实际路由）：请求 password，成功 200 {"authenticated":true} 并设置 admin_session Cookie（Path=/、HttpOnly、SameSite=Strict、MaxAge=86400，本地 HTTP Secure=false）；非法 JSON 400 invalid_json，密码不匹配 401 invalid_credentials，创建会话失败 500 internal_error。失败均不设置 Cookie。2026-11-07：用户完成 validateAdminSession，按 token 文本摘要精确查询到期时间；长度不符、无记录及过期返回 false/nil，其他数据库错误向上传递。临时库回归覆盖未知 token 不误用其他会话、过期边界及数据库错误，创建与校验可衔接。用户随后完成 requireAdmin 中间件：从 admin_session Cookie 取 token，缺失/无效返回 401 unauthorized，数据库故障记录日志并返回 500 internal_error，有效会话才调用下游 handler。临时库测试验证拦截分支不调用下游、有效会话恰好放行一次且保留下游响应。2026-11-07 用户完成实际路由注册；已通过 app.routes() 集成测试验证登录、Cookie、受保护修改与公开读回，并更新原有未注册路由的测试预期。下阶段处理工作库迁移、密码输入改进、入口保护及浏览器联调。请求体限制、来源/CSRF 防护和登录限流仍未实现；课程列表和学习项 GET 保持公开。

### 退出登录（2026-11-09）

用户已完成 `POST /api/admin/logout`，直接注册处理函数，不套 requireAdmin：退出需要允许无效或过期会话清理浏览器 Cookie。

- 读取 admin_session Cookie；有 Cookie 时对 token 文本计算 SHA-256 十六进制摘要，按 token_hash 参数化 DELETE，不预先查询，也不要求会话未过期。长度不为 64 时直接结束删除函数；没有匹配记录同样成功。校验与删除共用 hashSessionToken，其布尔返回值只表示长度符合约定，不表示会话有效。
- 成功返回 `200 {"authenticated":false}`，通过 Set-Cookie 清除 admin_session：Path=/、不设置 Domain、Value 为空、Go MaxAge=-1，HttpOnly/SameSite=Strict/本地 Secure=false 与登录一致。没有 Cookie、未知 token、过期或重复退出都走成功响应。
- 数据库删除失败时记录服务端日志，返回 `500 {"error":"internal_error"}`，不清除 Cookie、不终止进程；只注销当前 token，其他会话不变。
- 临时库实际路由回归已通过：直接核对会话行删除、旧 Cookie 重放被拒绝且学习项不变、其他会话保持原样，覆盖缺失/异常长度/未知/过期/重复退出，以及数据库关闭和 DELETE 被拒绝。现有登录与权限测试、go vet 均通过；不代表浏览器退出已验收。

### 登录状态查询（2026-11-09）

用户已完成 `GET /api/admin/session`，处理函数为 handleRequestAdminStatus，直接注册，不套 requireAdmin。读取 admin_session Cookie，复用 validateAdminSession；不接收密码，不创建、续期或删除会话，也不发送 Set-Cookie。

| 情况 | 响应 |
| --- | --- |
| 有效会话 | `200 {"authenticated":true}` |
| 缺少 Cookie、长度不符、未知或过期 token | `200 {"authenticated":false}` |
| 数据库查询故障 | `500 {"error":"internal_error"}`，细节只记录在服务端日志 |

200 表示成功查明状态，不代表获得写权限；PATCH 仍由 requireAdmin 保护，未登录返回 401。用户在 writeJSON 中统一设置 `Cache-Control: no-store`，因此当前所有经该函数输出的 JSON（含公开课程及错误响应）都禁止 HTTP 缓存；将来启用公开数据缓存时再分别配置，不改变前端已有内存缓存逻辑。

已在临时库经实际 routes() 验证有效/缺失/未知/过期/异常长度/错误 Cookie 名称及数据库故障，核对响应头、JSON 和会话记录/有效期不变；串联登录后 true、过期或退出后 false，并验证受保护写请求继续拒绝失效 Cookie。go test ./... 与 go vet ./... 通过。此后端验证阶段未操作真实浏览器或工作数据库；后续前端登录和保存联调见下文。

### 前端认证接入（2026-11-09）

API 模式在 /studio/progress 使用 StudioAuth 登录卡片；mock 管理原型仍独立。首次挂载、刷新或窗口重新聚焦时查询会话；未知状态不能假装成未登录，提供错误提示和重试。密码以 JSON POST 提交，保持原始空格、不写浏览器存储，提交完成清空输入；Cookie 由浏览器经同源请求自动处理。登录/退出响应也校验 authenticated 布尔值，网络或响应异常显示状态无法确认，防止假报成功。请求进行中禁止重复提交，输入与按钮可用键盘操作，沿用亮暗主题并尊重减少动态效果设置。

此阶段通过相关 13 项浏览器回归和隔离环境中的真实 Vue → Vite → Go → SQLite 登录流程。用户随后已报告登录成功，并反馈缺少状态编辑入口；保存功能见下节。未修改核心 Go 实现、真实凭证或工作数据。密码输入改进、请求体限制、来源保护和登录限流仍待完成。

### 前端单项状态保存（2026-11-10）

管理入口为 `/studio/progress`，目前首页不提供链接，使用说明与完整本地地址固定在前端 README。mock 继续使用内存原型；API 模式登录后挂载 `StudioProgress.vue`，重新读取课程和学习项，按 lecture / lab / homework / project 分组。

- 下拉选择只修改草稿；每项分别保存或撤销。保存调用已有 `PATCH /api/learning-items/{id}/status`，仅发送 status，不发送整个学习项对象。
- 200 响应中的 status 必须与请求一致，才更新 useBlog 共享数据和确认状态标签；公开学习页因此同步显示。刷新重新从 Go 读取，不把本地草稿当作持久化。
- 保存进行中禁止重复提交、切换课程和站内离开；有草稿时离开、刷新或切换课程提示。取消不会发写请求。
- 网络故障、500 或异常成功响应均保留草稿并说明结果尚未确认；401 重新查询会话并提示重新登录，重登后可继续保存。退出/状态未知时编辑锁定，草稿仅保留在当前页面内存。
- 未新增后端路由、表结构、依赖或总体进度算法。课程导入和项目管理暂未在 API 模式提供。

`npm test`、构建及 17 项相关 Chromium 用例通过；真实浏览器经独立 Vite 代理与当前 Go routes/临时 SQLite 验证保存、撤销、公开读回、刷新及退出后的权限拦截；数据库重新连接后仅目标项改变且结果保留。只用样例凭证和新建临时库，未读真实密码或写工作库；全部历史浏览器用例未重跑，工作环境保存及视觉效果待用户验收。

下一步建议先完成课程文件导入，再接真实 GitHub 贡献/仓库同步。导入前需确认服务端输入格式、稳定标识和重复导入规则；前端已有预览格式只是原型，不自动升级为后端契约。核心后端继续由用户分步实现。

### 课程文件导入 v1 文档（2026-11-10，规范先行）

Lab 增补（2026-11-10）：用户提供的 [CS61B Spring 2021 镜像](https://cs61b-backup.zhuiguang.tech/) 日程独立列出 Debugging、BSTMap、HashMap 等实验，也列出服务于 Project 的 Lab。`kind` 增加 `lab`，继续存 learning_items，沿用三种状态；既不强行归为 Homework，也不与 Project 自动合并。前端读取校验、mock 导入预览、目录、搜索和状态编辑同步支持；公开清单按 Lectures / Labs / Homework / Projects 排列，无实验或作业时省略对应列。空库脚本已放行 lab，实际工作库的旧 CHECK 约束尚未迁移。没有生成完整 CS61B 清单或替 CS168 添加实验，也未定义总体权重。

用户要求先编写给 AI 的输出规范，以及给管理员的文件输入操作指南。本轮完成以下文档，供审阅并作为后续实现依据；没有实现导入接口、迁移表结构或修改工作数据库。

- [AI 输出规范](course-import-ai-spec.md) 是文件字段与内容整理规则的统一来源，包含 format_version、课程版本信息、单层分组、稳定 key、学习项及 review_notes；[虚构示例](examples/course-plan-v1.example.json) 与规范中的完整 JSON 一致。
- [输入操作指南](course-import-guide.md) 区分现在可做的文件准备、旧 mock 演示和未来正式导入步骤。前后端实现需随后适配 v1；现有原型会丢弃新增的格式版本/核查说明，不能宣称已支持本规范。
- 文件不含数据库编号或个人状态；同版本同 key 保留编号和状态，新 key 默认未开始，缺失旧项保留并显示差异。具体数据库迁移和 HTTP 接口契约在后续小任务中设计，不据此直接生成完整后端。
- 用户已确认现有 CS168 三条记录只用于测试，不代表真实学习进度，不需要将其状态迁入正式课程。正式导入前另行核对测试数据的清理范围；本轮没有执行清理，也不自动映射到正式条目。
- 用户进一步确认 CS168 的个人学习范围：排除暂时无法取得题目的六项 Homework，保留 27 次 Lecture；原 Project 1A/1B 和 3A/3B 分别合并为 Project 1 和 Project 3，加上 Project 2，共三个完整项目，每个只有一个状态。A/B 内容仍包含在项目内，说明与链接保存在 review_notes；不再输出子项或父组，groups 为 []。这是首次入库前的文件调整，尚未写库，不提供自动合并已有状态的逻辑。其他课程仍支持 Homework 和分组；总体进度算法未因本次选择而确定。

### 课程导入校验与新增接口（2026-11-12）

用户亲写课程输入结构、基础校验、管理员路由和事务保存后，明确授权 Codex 完成剩余输入校验及配套测试。新模块 `backend/course_import.go` 负责结构解析、规范化和规则校验；handler 依次调用，存储层不重复执行整套校验。没有新增依赖、修改表结构或迁移真实数据库。

- `POST /api/course-imports`：管理员会话必需，请求正文为一个 v1 课程 JSON 对象，不是文件名或本地路径。读取正文时限制 **1 MiB**，包括 JSON 前后的空白；不依赖 Content-Length。2026-11-15 更新：成功返回 `200 {"import":"created"}`、`{"import":"updated"}` 或 `{"import":"unchanged"}`，分别表示首次新增、已有内容更新、内容无变化。
- JSON 解析拒绝非法语法、类型错误、额外/重复字段、非法 UTF-8、BOM 和第二个 JSON 值；原始字段检查拒绝缺失字段、null 对象/字段/数组元素。允许空值的字段仍须显式提供 `""` 或 `[]`。
- 文本去除首尾空白后用于校验和保存；URL 不改写协议、路径、转义、查询顺序、末尾斜杠或片段，key 不自动变小写，不重排数组。
- 规则覆盖版本、课程必填文本、1–1000 项、key 格式/各数组内唯一性、合法类别、非空标题/说明、URL 结构、组引用和非空组。学习项空 URL 须有以 `[key]` 开头且含非空解释的 review_note；仅检查说明存在，真实性和充分性仍由管理员判断。没有访问课程网站、自动删除条目或推断进度。
- 失败响应：未登录/无效会话 `401 unauthorized`；JSON 解析错误 `400 invalid_json`；结构或内容违规 `400 invalid_course_import`，带 `field`（下标从 0 开始）和 `message`；正文超限 `413 course_import_too_large`；未分类的保存故障 `500 internal_error`。SQL 细节只在服务端记录。

输入错误响应示例：

```json
{"error":"invalid_course_import","field":"items[2].kind","message":"must be lecture, lab, homework or project"}
```

使用真实临时 SQLite 的测试覆盖结构、边界、规则、管理员路由、规范化后的写入与公开读回、重连后的持久化、未知组和 SQL 故障的整批回滚；配套 JSON 示例和现有 CS168 文件仅解析/校验，不导入真实工作库。

2026-11-15：用户实现重复导入主流程，按相同 source_url 定位课程、课程内 key 定位分组/学习项；更新内容和输入 position，保留已有 ID/状态，新项为 not_started。缺失旧项/分组保留，仅记录服务器日志；缺失旧项的排序策略尚未确定。正式测试已同步三个结果，覆盖重复无变化、内容/顺序更新、新增有组/无组项、分组切换、跨课程隔离、缺失项身份/进度保留，以及更新过程中失败的整批回滚。后端 go test ./... 和 go vet ./... 通过，但**读取循环的完整错误处理、读写分离、旧 NULL item_key 的明确提示仍待收尾；预览确认、工作库迁移和前端接入未完成**，不等同于课程导入全部验收。

2026-11-16 读取与复用收尾：分组 Scan、两个读取循环 Err 已检查；旧 NULL item_key 使用 sql.NullString 读取后明确拒绝重导入，提示先迁移旧记录，不猜测对应关系。统一复用分组 ID 解析和新学习项插入；新增临时库回归验证旧 NULL key 导致整批回滚且进度不变。后端测试与静态检查通过；读取完成后再写入的结构整理仍未执行。

2026-11-17 存储整理验收：分组与学习项各自先读入切片、检查读取错误并关闭结果集，再比较和写入；仍共享 storeCourse 的同一个事务。局部 itemWithPosition 保留真实数据库位置，不改变导入 JSON 格式；更新保留已有状态，SQL 失败向上传播并整批回滚。清理旧注释与重复错误检查，正式测试补充第二项 UPDATE 失败后的整批回滚。完整后端测试与静态检查通过。本轮核心存储及整理阶段完成，以下缺失项标记、预览、迁移和前端接入继续作为后续范围。

2026-11-17 已过时标记已实现：每次成功导入按同课程的稳定 key 比较，缺失旧项保留 ID、状态、position 并设置 is_outdated=1；再次出现则恢复为 0，新项默认 0。标记变化计入 updated，重复同一文件返回 unchanged；整个操作仍在原事务内，任何写入失败都会回滚标记与内容。旧 NULL key 仍明确拒绝，不自动配对。输入 JSON v1 不接受 status 或 is_outdated，这两个字段由服务端管理。

公开 GET items 返回 is_outdated 布尔值。前端学习清单、目录、搜索和管理员列表显示“已过时 / Outdated”标签并弱化标题，仍保留可见的学习状态、键盘定位及管理员状态编辑；搜索支持“已过时 / outdated”。不新增总体进度计算，不改变现有排序或类别计数。前端兼容旧响应省略该字段（按 false 处理），但显式非布尔值视为协议错误。mock 导入也标记/恢复，仍只是本地原型；API 导入预览未接入。

迁移 003 仅添加带默认值和 0/1 约束的列，适用于已有 learning_items 表；完整新库直接使用 schema。已在临时库验证；用户随后执行 003，2026-11-17 已核对并执行 004，工作库结构已升级；操作及旧 NULL key 边界见 backend/README.md。

## 7. 进度与完成边界

截至 2026-11-03，两个只读接口的代码阶段完成：2026-11-01 已运行 Go 测试、静态检查和构建，并通过真实数据库 HTTP 响应与现有前端数据校验；临时库测试覆盖空结果、非法参数、404/500、排序、筛选和迁移。课程列表真实 Vite 联调已验证，学习项展开的浏览器最终验收仍待用户确认。最新更新函数及其验证见第 6 节，状态修改 handler 已有临时路由验证，实际服务仍无 HTTP 写路由。

本切片完成时，应能从干净的本地开发数据库初始化课程与样例，通过两个接口和 Vue 页面读回；不同版本互不混入学习项，空列表与不存在版本表现正确，重启仍能读取数据。它不代表已完成整体进度算法、管理写入、导入、GitHub 或生产部署。

## 8. 旧前端原型与主题实现记录（2026-10-25）

本节保留早期实现依据。用户随后明确用自己的草图重做视觉，取消单处毛玻璃限制，首页主题控制放在右下区域；旧版居中大字号姓名、蓝色强调及顶部单处玻璃不再作为后续目标。工作区还存在此前侧栏、搜索和圆形主题揭幕的中间实现，验证与文档未完全收尾，不能视为新版已验收。新版设计以独立视觉文档为准。

本轮已在 frontend/ 实现首页、课程占位页、管理原型（学习进度、仓库选择、文件预览）及 404。用户进一步明确希望参考 Apple 的简洁与科技质感，已替换前一版过度简化的开放列表表现；当前首页方案待用户预览反馈，参考依据见 research.md 第 10 节。docs/frontend-visual-direction.md 中《学习年鉴》仍未采用。展示名 gulfcode，连接核实的 GitHub 用户名 gulfcode-cn；样例仓库与贡献图不代表账号真实活动。

默认 mock 模式，业务修改仅存在内存；api 模式只调用第 4 节约定的两个 GET 接口，隐藏管理入口，直接访问管理页也不提供写入。接口失败不回退样例。原型导入 JSON 与差异策略见 [前端说明](../frontend/README.md)，不据此扩展后端表或接口。

FR-9 主题按钮放在公共导航栏：浅色显示太阳、深色显示月亮，点击切到另一种主题。用 html 的 data-theme 和语义化 CSS 变量覆盖页面、表单、状态、贡献色阶和焦点；设置 color-scheme 使日期和下拉控件跟随主题。主题首次默认浅色，由 localStorage 的 gulfcode-theme 保存；index.html 在应用加载前恢复，useTheme.js 负责后续切换。非法值或存储不可用回退浅色，禁用存储不妨碍当前页切换。该偏好不改变语言、业务数据或未提交表单，不增加后端请求、认证或数据库字段。

主题及响应式检查覆盖公开页与管理原型，实测环境、命令与未验证边界见前端 README；真实 Go 联调仍是下一阶段。

主题过渡增补：只有手动切换时临时添加 theme-transition，启用约 520ms 的颜色缓动，结束后清理以恢复正常悬停反馈。快速反向点击重置清理计时，不锁定按钮；初次恢复不触发动画。系统 prefers-reduced-motion 为 reduce 时缩短过渡。每个前端视觉阶段完成后提供可操作预览，等待用户审美反馈再推进下一阶段。

毛玻璃阶段：用户要求同一视觉画面只保留一处相关效果，方案选定全站公共 site-header。仅该表面启用 backdrop-filter（24px 模糊、125% 饱和度），浅色底不透明度 72%、深色 76%，随主题平滑变色；其他内容面板仍为实色。@supports 提供不支持时的实色回退，减少透明度或强制颜色时关闭模糊。参数是当前试用选择，具体视觉效果待用户预览反馈；不扩大到课程、项目和管理表单。
