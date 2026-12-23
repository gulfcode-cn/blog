# Gulfcode · 代码海湾

我用 **Vue 3、Go 和 SQLite** 搭建了 [gulfcode.cn](https://gulfcode.cn/)，记录自己学过的计算机公开课和写过的项目。

- **[学习清单](https://gulfcode.cn/learning)**　查看 CS 61B、CS 168 的总体进度，展开清单可直接跳到对应的讲座、实验、作业和项目资料。
- **[项目时间轴](https://gulfcode.cn/project)**　拖动水面、缩放时间轴，点击节点查看项目简介和 GitHub 仓库。下方的贡献图可以按年份回看。

[![代码海湾首页，像素头像和四个入口位于可交互的海图中央](docs/references/workspace-v23-depth.png)](https://gulfcode.cn/)

喜欢用键盘的话，可以在[首页](https://gulfcode.cn/)点击左下角的 **Normal**，输入 `cd le`，按 `Tab` 补全为 `cd learning`，再按 `Enter` 进入学习清单。按 `Esc` 返回上一页。

## 数据怎么更新

**课程表变了，做过的实验还能保留进度吗？** 我在管理页导入课程 JSON，逐项记录学习状态。收到同一课程网址的更新时，Go 后端按 `item_key` 匹配学习项。只要标识相同，实验改名或调换顺序后仍会保留进度。移出课程表的学习项会标为「已过时」，不再计入总进度。

**隔了几周才推送代码，贡献图还能补上吗？** 后端每天按月分批向 GitHub 重新查询历史贡献，补上 GitHub 后来计入的记录。所有批次都成功后，才在一次 SQLite 事务里更新快照。中途失败时，访客仍能看到上一份完整数据。

网站部署在阿里云 ECS。Caddy 提供前端静态文件，并将公开查询和[友链申请](https://gulfcode.cn/friend)转发给 Go 后端。我通过 SSH 隧道进入管理页，更新学习进度、选择要展示的仓库。systemd 负责运行 Go 服务和定时备份 SQLite 数据库。

## 本地预览

安装 Node.js 24 后，在刚克隆的仓库根目录运行下面三条命令。默认预览使用样例数据，只启动前端就能体验。

```sh
cd frontend
npm ci
npm run dev
```

打开 [http://127.0.0.1:5173](http://127.0.0.1:5173/)。样例模式下的编辑保存在内存里，刷新页面即可还原。

[前端与 API 联调](frontend/README.md) · [Go 后端与 SQLite](backend/README.md) · [课程导入指南](docs/course-import-guide.md) · [构建与部署](deploy/README.md)
