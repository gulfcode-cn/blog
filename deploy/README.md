# Gulfcode 部署与运维

从 0.4.0 升级友链版本时，按[友链部署与回退](friend-links.md)操作。此版本需要增量迁移 007、独立的申请密钥和 Caddy 规则。安装脚本只切换应用，不处理这些步骤。

## 公网首发与运维待办

本节落实[需求 NFR-1、NFR-6、NFR-9](../docs/requirements-v0.5.md#5-非功能需求non-functional-requirements)，沿用[系统设计中的接口约定](../docs/design.md#4-给前后端共同使用的最小接口约定)。私有预演的历史操作保留在下方。最新已核对的 ECS 版本与权限见[交接记录](../handoff.md)。

### P0 · 公网首发前验收

- [ ] **数据可恢复（阶段 1 和 3）。** 以 `gulfcode` 身份在线备份 `blog.db`，验证完整性和外键。在独立副本试恢复，核对课程、学习项和仓库选择并记录恢复耗时。首发前留一份已验证的备份到 ECS 以外的受控位置。确认私有配置如何恢复，管理员密码可重设，也可单独保留加密的摘要文件。恢复旧库时按流程使旧管理员会话失效。备份目录在发布树之外。[SQLite Online Backup](https://www.sqlite.org/backup.html)
- [x] **域名、备案展示与 HTTPS（阶段 4）。** `gulfcode.cn` 的 ICP 和公安备案已通过（站主提供结果）。上线首页显示备案站名、备案号和两个查验链接。已从外部验证两个域名的 DNS、受信任的证书以及 HTTP 和 `www` 的跳转。只有 IPv6 已配置且可达时才添加 AAAA。[工信部备案管理办法第十三条](https://wap.miit.gov.cn/zcfg/xxtxl/art/2024/art_7e48434c08c24131b4b7eecfca5b2b6c.html) · [Caddy Automatic HTTPS](https://caddyserver.com/docs/automatic-https)
- [ ] **网络和管理边界（阶段 4）。** 对照阿里云安全组、主机防火墙和实际监听端口。公网入口只暴露 Caddy 的 HTTP/HTTPS，SSH 保留管理来源限制，Go 继续监听 `127.0.0.1:8080`。复用私有预演已有的访客 GET/HEAD 白名单，公网验证 `/studio`、管理 API 及 `/api/admin/` 之外的写入路由也被拒绝。管理界面如需启用，使用独立回环入口经 SSH 隧道访问，验证登录、退出、会话失效与匿名写入拒绝。凭据、令牌和会话值不进入访问日志或发布构建。现有 Cookie 的 `Secure` 为 `false`，按回环 HTTP 通道验收，若管理入口改为 HTTPS 则同步更新登录和清除 Cookie 的属性。
- [ ] **发布与回滚（阶段 3 和 4）。** 已验收私有环境的版本切换与受控重启。首发时记录当前和上一发布组合，复查标识、页面和接口。若后端二进制变化，需重启 Go 并验收。如新版本含迁移，先备份并核对新旧程序支持的数据库结构，应用回滚时单独判断是否需要恢复数据及损失哪些新写入。[私有环境验收结果](../handoff.md#公网首发与运维练习)
- [ ] **公网验收（阶段 4）。** `0.2.2` 已通过公网技术验收，记录见[交接](../handoff.md#公网首发与运维练习)。保留可用的 SSH 管理通道、查看 systemd 日志和检查可用磁盘的方式。待按[需求成功标准](../docs/requirements-v0.5.md#13-成功标准success-criteria)记录独立访客试用反馈。

### P1 · 稳定性、安全与运维保障

- [ ] **自动备份（阶段 2）。** 先跑通一次手动备份与副本恢复，再由站主编写 Shell，使用独立 `systemd` oneshot 服务和 timer。手动触发同一 service。考虑将 `OnCalendar` 与 `Persistent=true` 配合，补跑停机错过的任务。服务账号只获得必需的读写路径，Go 的写入范围继续限制在 `data/`。[systemd.timer](https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html)
- [ ] **备份保留与异地复制（阶段 2）。** 初案每周一份、滚动保留 30 天。目录名建议带类型、UTC 秒级时间和防碰撞后缀，如 `manual-2026-12-04-06-23-45Z.a1b2c3`。先在备份目录生成临时快照，校验成功后在同一文件系统改名发布，再清理过期的自动备份。手动和迁移前快照分开保留，最后一份已验证副本保留至可替换。优先量一下「最多接受丢多少学习进度」，再确定频率。记录成功备份的时间与大小、失败状态、可用磁盘及异地副本的新鲜度；用一次实际取回验证异地副本。[NIST RPO](https://csrc.nist.gov/glossary/term/recovery_point_objective) · [NIST RTO](https://csrc.nist.gov/glossary/term/recovery_time_objective)
- [ ] **日常运维（阶段 3 和 4）。** 验证轮转与磁盘使用上限，补备份失败提醒和定期恢复练习。按实际风险复审 systemd 加固。清理旧版本时，先列出当前、回滚、保留和测试中的 release，再从这些目录的链接找出仍被引用的 build。先只打印候选，核对后手动清理。

### P2 · 上线后的工程化

- [ ] **发布标准化（阶段 5）。** 固定构建与校验和、发布清单、发布前检查和发布后探测，再把反复做过的步骤写成脚本。先保留人工确认与回滚，之后再评估 CI/CD、监控和故障提醒。

练习顺序采用「权限盘点和手动在线备份 → 独立副本恢复 → 最小发布与回滚演练 → 公网验收」。域名和备案可提前处理。自动备份、定时清理、异地同步自动化和 CI/CD 可以沿此顺序继续迭代。

### `gulfcode.cn` 首发切换

1. 在 WSL 的 `frontend/` 运行 `VITE_DATA_SOURCE=api npm run build`，打包并校验这次构建的 `dist`。同一个提交可以生成 API 和样例两种产物，使用如 `32f9a41-api` 的构建标识，上传已校验的归档。沿用 `builds/frontend/<构建标识>/dist` 和 `releases/<版本>/` 的发布布局，复用现有 Go 构建。用私有入口检查首页底部的两个备案链接和 `release-id.txt`，在浏览器打开 `/learning` 确认课程接口有请求且页面显示真实课程，记录切换前的 `current` 目标。
2. 在 DNS 控制台核对 `@` 的 A 记录指向 ECS 公网 IPv4，`www` 可用同一地址的 A 记录或指向主域名的 CNAME。检查阿里云安全组与主机防火墙，网页入口使用 `80/tcp` 和 `443/tcp`。
3. 备份 ECS 的 `/etc/caddy/Caddyfile`。把 [公网片段](Caddyfile.public) 的两个域名块合入候选配置，保留现有 `127.0.0.1:18082` 私有入口和顶部的 `admin off`。在 ECS 用 `caddy validate --config 路径 --adapter caddyfile` 校验整份候选配置。确认 `80/443` 可用后，由站主开放公网入站规则、安装候选配置并重启 Caddy。`admin off` 关闭了常规 reload 使用的管理接口，重启会造成短暂中断。[Caddy admin 设置](https://caddyserver.com/docs/caddyfile/options#admin)
4. 从外部网络检查 `http://gulfcode.cn/learning` 跳到 HTTPS，`https://www.gulfcode.cn/learning?course=cs168` 跳到主域名并保留路径和查询参数。直接访问 `/learning` 应显示真实课程，四条访客查询可用，`/studio`、管理 API 和写入接口应返回 `404`。确认浏览器信任两个域名的证书，并记录实际开通时间。

回退时撤回新增的公网入站规则，恢复备份的 Caddyfile 并重启 Caddy。若需同时回退前端，把 `current` 原子切回切换前的发布组合，再通过私有入口验证版本和课程接口。

公安备案链接和图标的展示按平台说明处理。前端使用 [平台提供的备案图标](https://beian.mps.gov.cn/img/logo01.dd7ff50e.png)，由本站构建一同提供。[阿里云公安联网备案说明](https://help.aliyun.com/zh/icp-filing/basic-icp-service/the-public-security-network-for-record-and-cancellation)

### 从 WSL 构建、打包并上传

在仓库根目录运行以下命令，把 `0.3.1` 换成这次的发布版本。脚本从当前 Git 提交取得前后端构建标识。若前后端目录有未提交的源码变更，先检查 `git status --short -- backend frontend`。旧用法里的两个 Git 哈希仍可传入，用来核对是否与当前提交相符。

```bash
bash deploy/release.sh 0.3.1
```

脚本用已安装的前端依赖构建 API 模式的 `dist/`，生成 `release-id.txt`，并编译 Linux amd64 Go 二进制。包内路径为 `frontend/<提交短哈希>-api/dist/` 和 `backend/<提交短哈希>/gulfcode`。压缩包和 `.sha256` 清单保留在本次的 WSL 暂存目录。

只在 WSL 打包时使用 `bash deploy/release.sh --local 0.5.0`。脚本校验成功后打印 `Local package` 并退出，不连接服务器。省略 `--local` 会自动上传。

看到 `Upload verified` 表示 SSH 别名 `server` 上的本次 `~/Downloads/gulfcode-release.…/` 已收到这两个文件，并通过 `sha256sum -c`。重新运行会创建新的暂存目录。

首次在 ECS 启用服务端安装脚本（或脚本更新后），先从 WSL 上传并由 `root` 安装到 `/usr/local/sbin/`：

```bash
scp deploy/install-release.sh server:~/Downloads/
ssh -t server 'sudo install -o root -g root -m 0755 ~/Downloads/install-release.sh /usr/local/sbin/gulfcode-install-release'
```

之后登录 ECS，传入 `release.sh` 上传的压缩包路径即可完成校验、解压落位、`releases/<版本>` 组装与自检、`current` 原子切换及 `gulfcode.service` 重启与回环接口探测（不含数据库迁移；涉及迁移的版本仍先备份并执行迁移）：

```bash
sudo gulfcode-install-release ~/Downloads/gulfcode-release.0.3.1.xxxxxx/gulfcode-0.3.1-linux-amd64.tar.gz
```

### 重设博客管理员密码

Go 启动时从 `/var/lib/gulfcode/data/admin-password.json` 读取 Argon2id 摘要。忘记密码时，用当前发布的 `init-password` 生成新摘要。这个命令依赖当前目录并拒绝覆盖已有文件，所以在同一数据目录下新建一个受限的临时目录，先生成成功再替换正式凭据。[后端命令说明](../backend/README.md#开发阶段密码初始化)

在 **ECS 的 SSH 终端**执行 `sudo -u gulfcode bash`，然后在该 shell 中运行下面的命令。`read -s` 关闭密码输入回显，`printf` 通过管道把密码传给初始化程序。使用密码管理器生成并保存一个不含空白的新密码。

```bash
(
  set -euo pipefail
  umask 077
  cd /var/lib/gulfcode/data
  reset_dir=$(mktemp -d .password-reset.XXXXXX)
  mkdir "$reset_dir/data"
  cp -p -- admin-password.json "$reset_dir/previous.json"
  cd "$reset_dir"

  IFS= read -r -s -p '新管理员密码: ' new_password
  printf '\n'
  if [[ -z "$new_password" || "$new_password" == *[[:space:]]* ]]; then
    printf '请输入非空且不含空白的密码。\n' >&2
    exit 1
  fi
  printf '%s\n' "$new_password" | /opt/gulfcode/current/gulfcode init-password
  unset new_password

  mv -T -- data/admin-password.json ../admin-password.json
  printf '旧凭据备份位于 %s/previous.json\n' "$PWD"
)
```

看到 `init success!` 和备份路径后，执行 `exit` 回到普通 ECS 用户，再执行 `sudo systemctl restart gulfcode.service`。Go 会加载新摘要，重启期间 API 有短暂中断。`systemctl is-active gulfcode.service` 应返回 `active`。从本机通过 SSH 隧道打开管理页，用无痕窗口验证新密码，或通过导入指南中的登录请求验证。此流程只替换凭据文件，原有管理员会话会按原定时间过期。[私有管理入口](../docs/course-import-guide.md#5-通过-ssh-隧道导入线上课程)

若 Go 重启失败，先查看 `sudo journalctl -u gulfcode.service -n 20 --no-pager`。需要恢复服务时，把 `backup_file` 设为上面打印的旧凭据备份路径，执行 `sudo -u gulfcode mv -T -- "$backup_file" /var/lib/gulfcode/data/admin-password.json`，再重启。确认新密码可用后，可以清理这次生成的临时目录。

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

另开一个 ECS SSH 终端，进入上一步 `mktemp` 创建的同一目录后启动 Caddy。当前[预演配置](Caddyfile.rehearsal)转发四条原有查询、友链列表和访客申请。管理页、管理 API 与其他写入仍返回 404。预演友链时使用已迁移的样例库，并按[访客申请说明](../backend/README.md#访客申请)给预演 Go 进程配置临时密钥和单层代理开关。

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
