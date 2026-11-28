# ECS 私有预演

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
