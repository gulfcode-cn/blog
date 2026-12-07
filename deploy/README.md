# Gulfcode 部署与运维

## 公网首发与运维待办

本节落实[需求 NFR-1、NFR-6、NFR-9](../docs/requirements-v0.5.md#5-非功能需求non-functional-requirements)，沿用[系统设计中的接口约定](../docs/design.md#4-给前后端共同使用的最小接口约定)。私有预演的历史操作保留在下方。最新已核对的 ECS 版本与权限见[交接记录](../handoff.md)。

### P0 · 公网首发前验收

- [ ] **数据可恢复（阶段 1 和 3）。** 以 `gulfcode` 身份在线备份 `blog.db`，验证完整性和外键。在独立副本试恢复，核对课程、学习项和仓库选择并记录恢复耗时。首发前留一份已验证的备份到 ECS 以外的受控位置。确认私有配置如何恢复，管理员密码可重设，也可单独保留加密的摘要文件。恢复旧库时按流程使旧管理员会话失效。备份目录在发布树之外。[SQLite Online Backup](https://www.sqlite.org/backup.html)
- [ ] **域名、ICP备案展示与 HTTPS（阶段 4）。** 域名已就绪，ICP备案仍在审核（站主反馈）。审核期间先完成私有环境验收。首发前确认实际访问的主机名及其 DNS 记录，只有 IPv6 已配置且可达时才添加 AAAA。备案审核通过后，在首页底部中央展示网站备案号并链接工信部备案管理系统。由 Caddy 启用 HTTPS，实测证书、HTTP 跳转和站点直达路由。[工信部备案管理办法第十三条](https://wap.miit.gov.cn/zcfg/xxtxl/art/2024/art_7e48434c08c24131b4b7eecfca5b2b6c.html) · [Caddy Automatic HTTPS](https://caddyserver.com/docs/automatic-https)
- [ ] **网络和管理边界（阶段 4）。** 对照阿里云安全组、主机防火墙和实际监听端口。公网入口只暴露 Caddy 的 HTTP/HTTPS，SSH 保留管理来源限制，Go 继续监听 `127.0.0.1:8080`。复用私有预演已有的访客 GET/HEAD 白名单，公网验证 `/studio`、管理 API 及 `/api/admin/` 之外的写入路由也被拒绝。管理界面如需启用，使用独立回环入口经 SSH 隧道访问，验证登录、退出、会话失效与匿名写入拒绝。凭据、令牌和会话值不进入访问日志或发布构建。现有 Cookie 的 `Secure` 为 `false`，按回环 HTTP 通道验收，若管理入口改为 HTTPS 则同步更新登录和清除 Cookie 的属性。
- [ ] **发布、回滚与重启（阶段 3 和 4）。** 记录当前与上一发布组合，演练原子切换 `current`，复查标识、页面和接口。若后端二进制变化，需重启 Go 并验收。如新版本含迁移，先备份并核对新旧程序支持的数据库结构，应用回滚时单独判断是否需要恢复数据及损失哪些新写入。首发前安排一次受控重启，确认 Go、Caddy、数据与管理员访问都可恢复。
- [ ] **公网验收（阶段 4）。** 在外部网络检查 DNS、HTTPS、访客页面、真实接口、管理隔离和错误响应。保留可用的 SSH 管理通道、查看 systemd 日志和检查可用磁盘的方式。复用[需求成功标准](../docs/requirements-v0.5.md#13-成功标准success-criteria)的访客试用要求，记录结果及实际验收环境。

### P1 · 稳定性、安全与运维保障

- [ ] **自动备份（阶段 2）。** 先跑通一次手动备份与副本恢复，再由站主编写 Shell，使用独立 `systemd` oneshot 服务和 timer。手动触发同一 service。考虑将 `OnCalendar` 与 `Persistent=true` 配合，补跑停机错过的任务。服务账号只获得必需的读写路径，Go 的写入范围继续限制在 `data/`。[systemd.timer](https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html)
- [ ] **备份保留与异地复制（阶段 2）。** 初案每周一份、滚动保留 30 天。目录名建议带类型、UTC 秒级时间和防碰撞后缀，如 `manual-2026-12-04-06-23-45Z.a1b2c3`。先在备份目录生成临时快照，校验成功后在同一文件系统改名发布，再清理过期的自动备份。手动和迁移前快照分开保留，最后一份已验证副本保留至可替换。优先量一下「最多接受丢多少学习进度」，再确定频率。记录成功备份的时间与大小、失败状态、可用磁盘及异地副本的新鲜度；用一次实际取回验证异地副本。[NIST RPO](https://csrc.nist.gov/glossary/term/recovery_point_objective) · [NIST RTO](https://csrc.nist.gov/glossary/term/recovery_time_objective)
- [ ] **日常运维（阶段 3 和 4）。** 验证轮转与磁盘使用上限，补备份失败提醒和定期恢复练习。按实际风险复审 systemd 加固。清理旧版本时，先列出当前、回滚、保留和测试中的 release，再从这些目录的链接找出仍被引用的 build。先只打印候选，核对后手动清理。

### P2 · 上线后的工程化

- [ ] **发布标准化（阶段 5）。** 固定构建与校验和、发布清单、发布前检查和发布后探测，再把反复做过的步骤写成脚本。先保留人工确认与回滚，之后再评估 CI/CD、监控和故障提醒。

练习顺序采用「权限盘点和手动在线备份 → 独立副本恢复 → 最小发布与回滚演练 → 公网验收」。域名和备案可提前处理。自动备份、定时清理、异地同步自动化和 CI/CD 可以沿此顺序继续迭代。

面向中国内地开通网站后，记下实际开通日期，并在 30 日内办理公安联网备案。审核通过后按要求在网页底部展示公安备案信息。[阿里云公安联网备案说明](https://help.aliyun.com/zh/icp-filing/basic-icp-service/the-public-security-network-for-record-and-cancellation)

## ECS 私有预演记录

把本站作为静态文件、Go 程序和 SQLite 三部分部署。前端在 WSL 用 `VITE_DATA_SOURCE=api npm run build` 生成静态文件，Go 在 `backend/` 用 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o blog .` 构建 Linux 程序。ECS 的 `uname -m` 为 `aarch64` 时改用 `GOARCH=arm64`。

预演包内的 `release/site/` 是前端构建产物，`release/blog` 是后端程序，`rehearsal-data/blog.db` 是单独准备的验收数据。预演库有 CS168 清单、三个选中仓库和贡献快照，课程进度为导入初始状态。工作库、开发凭证和会话保留在本机。

## 1. 上传到 ECS

在 WSL 终端查看 ECS 架构，再用 `scp` 通过 SSH 传输预演包。以下命令假设别名为 `server`，且终端当前目录有预演包。

```sh
ssh server 'uname -m; command -v caddy openssl curl'
scp gulfcode-rehearsal-linux-amd64.tar.gz server:~/
```

## 2. 在服务器启动

在 ECS 的 SSH 终端执行。选用能运行归档内二进制的系统架构，确认 `127.0.0.1:8080` 和 `127.0.0.1:18081` 都有空位。Go 从当前工作目录读取 `data/`，所以先切到新建的预演目录。`openssl` 为预演临时生成随机密码，Go 在这个目录生成摘要文件。

```sh
umask 077
rehearsal_dir=$(mktemp -d "$HOME/gulfcode-rehearsal.XXXXXX")
tar -xzf "$HOME/gulfcode-rehearsal-linux-amd64.tar.gz" -C "$rehearsal_dir"
cd "$rehearsal_dir"
mkdir data
install -m 600 rehearsal-data/blog.db data/blog.db
openssl rand -hex 32 | ./release/blog init-password
env -u BLOG_GITHUB_TOKEN ./release/blog
```

另开一个 ECS SSH 终端，进入上一步 `mktemp` 创建的同一目录后启动 Caddy。Caddy 提供页面文件，把四条访客查询转给 Go。页面刷新时会由 `index.html` 接手路由。管理页与写入接口在这份站点配置中返回 404。

```sh
export BLOG_REHEARSAL_SITE="$PWD/release/site"
export XDG_CONFIG_HOME="$PWD/.config"
export XDG_DATA_HOME="$PWD/.local/share"
caddy validate --config release/Caddyfile.rehearsal --adapter caddyfile
caddy run --config release/Caddyfile.rehearsal --adapter caddyfile
```

## 3. 从本机查看

回到 WSL 再开一个终端执行下面的命令，保持该终端打开。浏览器访问 `http://127.0.0.1:18081/project` 和 `/learning`，SSH 把请求送到服务器上的 Caddy。

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:18081:127.0.0.1:18081 server
```

检查项目节点、贡献热力图、课程清单和强制刷新。可在浏览器 Network 面板核对 `/api/course-editions` 返回 200 和 JSON，`/api/admin/session` 返回 404。退出预演时分别在 Go、Caddy 和隧道终端按 `Ctrl+C`。

这轮预演所需的网页端口均监听服务器的 `127.0.0.1`。公网首发再根据地域与已确定的域名配置解析和 HTTPS，并单独初始化持久化数据与凭据。
