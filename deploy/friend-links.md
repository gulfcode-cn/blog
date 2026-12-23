# 友链版本上线与回退

目标是从 0.4.0 升级到 0.5.0。由站主在 ECS 操作。邮件提醒暂缓，记得在 7 天内通过私有后台审核。每一步先核对结果，出错时保留当前终端和回退信息。

## 1. 在 ECS 做只读检查

在 WSL 执行 `ssh -o ClearAllForwardings=yes server`。下列命令在 ECS 的 Bash 中运行。无需提供密钥、完整环境变量、Cookie 或数据库内容。

```bash
uname -m
previous=$(readlink -e /opt/gulfcode/current)
printf 'Previous release: %s\n' "$previous"
cat /opt/gulfcode/current/dist/release-id.txt
ls -1 /opt/gulfcode/releases
systemctl is-active gulfcode.service caddy.service
systemctl show gulfcode.service -p User -p WorkingDirectory -p EnvironmentFiles
command -v caddy sqlite3 openssl
sudo sha256sum /usr/local/sbin/gulfcode-install-release
db=/var/lib/gulfcode/data/blog.db
sudo -u gulfcode sqlite3 -readonly -bail "$db" '.tables'
ss -lnt 'sport = :8080'
df -h /opt/gulfcode /var/lib/gulfcode
```

核对 x86_64、两个服务 active、Go 仅监听 127.0.0.1:8080、数据目录正确、已有 `repository`、无 `friend_links`，且版本目录 0.5.0 尚未占用。记下旧版本路径。已迁移的库要核对表和两个索引，跳过重复迁移。若安装器缺失或版本不同，先核对[安装步骤](README.md#从-wsl-构建打包并上传)。

## 2. 在 WSL 上传已经验过的包

准备好的上传目录包含 Linux amd64 压缩包及同名 `.sha256`、迁移 007、公网 Caddy 片段和辅助文件校验清单。重新构建时在仓库根目录执行下列命令。已有上传目录时跳过这个代码块。

```bash
bash deploy/release.sh --local 0.5.0
# 将下面的包路径改为刚刚打印的 Local package。使用同一提交的配置和迁移。
bundle=/tmp/gulfcode-release.0.5.0.XXXXXX/gulfcode-0.5.0-linux-amd64.tar.gz
kit=$(mktemp -d /tmp/gulfcode-friends-0.5.0.XXXXXX)
cp -- "$bundle" "$bundle.sha256" backend/migrations/007_add_friend_links.sql deploy/Caddyfile.public "$kit/"
(cd "$kit" && sha256sum 007_add_friend_links.sql Caddyfile.public > deploy.sha256)
```

在 WSL 设置 `kit` 为实际上传目录。先在 ECS 确认 `~/Downloads` 存在且没有同名子目录。若缺少 Downloads，可在 ECS 执行 `mkdir -p ~/Downloads`。

```bash
(cd "$kit" && sha256sum -c deploy.sha256 && sha256sum -c gulfcode-0.5.0-linux-amd64.tar.gz.sha256) &&
  scp -o ClearAllForwardings=yes -r "$kit" server:Downloads/
```

回到第 1 步的 ECS 终端，换成这次上传的真实目录名。以下操作都从这个目录执行。

```bash
cd ~/Downloads/gulfcode-friends-0.5.0.XXXXXX
bundle=gulfcode-0.5.0-linux-amd64.tar.gz
sha256sum -c deploy.sha256 && sha256sum -c "$bundle.sha256"
```

三个文件均应显示 OK。归档清单供安装器再次核验，迁移和 Caddy 片段单独操作。

## 3. 在 ECS 准备配置，暂不切换

确认访客直达这台 Caddy，前面没有 CDN 或其他代理。本机只有可信进程能直连 Go。核对现有配置没有信任外部转发头或重复定义友链环境变量。Caddy 默认忽略请求中自带的转发头，参见[反向代理默认行为](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults)。

以下命令仅用于首次配置。沿用 Go 的[环境变量接口](../backend/README.md#访客申请)，由 root 在服务器上单独生成并保存密钥。后续发布复用同一文件。若已存在则停下核对，避免同一来源的待审标识在重启后改变。环境变量对进程可见，勿输出完整服务环境。[systemd 配置说明](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html#EnvironmentFile=)

```bash
sudo bash -eu <<'ROOT'
envfile=/etc/gulfcode-friends.env
dropin=/etc/systemd/system/gulfcode.service.d/30-friends.conf
for file in "$envfile" "$dropin"; do
  if [[ -e $file || -L $file ]]; then echo "Already exists: $file" >&2; exit 1; fi
done
mkdir -p /etc/systemd/system/gulfcode.service.d
set -C
umask 077
key=$(openssl rand -hex 32)
[[ $key =~ ^[0-9a-f]{64}$ ]]
printf 'BLOG_TRUST_PROXY=true\nBLOG_FRIEND_IP_SECRET=%s\n' "$key" > "$envfile"
unset key
umask 022
printf '[Service]\nEnvironmentFile=%s\n' "$envfile" > "$dropin"
ROOT
```

备份完整 Caddyfile。在副本中只修改 `gulfcode.cn` 的访客规则。保留原有全局设置、私有站点、跳转和其他自定义配置。上传的 `Caddyfile.public` 仅供对照，不能覆盖整份配置。

```bash
conf=/etc/caddy/Caddyfile
save=$(sudo mktemp -d /root/gulfcode-0.5.0.XXXXXX)
echo "$save"
sudo cp -a "$conf" "$save/Caddyfile.before"
candidate=$(sudo mktemp /etc/caddy/.gulfcode-0.5.0.XXXXXX)
sudo cp -p "$conf" "$candidate"
cat Caddyfile.public
sudoedit "$candidate"
```

对照上传的片段替换 `@publicRead` 内的正则，确保 `friends` 在最外层括号内。将 `@friendApplication` 与对应的 `handle` 块放在 `@private` 前。友链仅开放列表 GET/HEAD 和申请 POST。用 diff 人工检查改动，记录上面打印的备份目录。diff 退出码 1 代表存在差异。

```bash
sudo diff -u "$conf" "$candidate"
sudo caddy validate --adapter caddyfile --config "$candidate"
sudo systemctl daemon-reload
systemctl show gulfcode.service -p EnvironmentFiles
```

## 4. 备份后执行一次迁移

暂停手工写入。先跑现有备份服务。核对本次成功日志与快照路径，失败就停在这里。

```bash
sudo systemctl start gulfcode-backup.service &&
  sudo journalctl -u gulfcode-backup.service -n 8 --no-pager
```

仅对第 1 步确认过的旧库执行迁移。使用 `mode=rw` 防止路径错误时新建空库。保留旧 Go 运行，迁移只增加表和索引。若锁等待超时，先查原因再核对结构。

```bash
sudo -u gulfcode sqlite3 -bail -cmd '.timeout 5000' "file:$db?mode=rw" < 007_add_friend_links.sql
sudo -u gulfcode sqlite3 -readonly -bail "$db" \
  "PRAGMA integrity_check; PRAGMA foreign_key_check;
   SELECT type, name FROM sqlite_master WHERE tbl_name='friend_links';"
```

应得到 `ok`，无外键错误，另有表 `friend_links` 和索引 `friend_links_one_active_site`、`friend_links_one_pending_ip`。不要对旧库执行 `schema.sql`。

## 5. 切换应用，再开放公网

安装器会切换 `current` 并重启 Go。其内置探测只检查课程接口，需补验友链。运行失败时先核对 current 是否已切换，避免重复安装同一版本。

```bash
sudo /usr/local/sbin/gulfcode-install-release "$PWD/$bundle"
readlink -e /opt/gulfcode/current
cat /opt/gulfcode/current/dist/release-id.txt
curl --noproxy '*' -fsS http://127.0.0.1:8080/api/friends
curl --noproxy '*' -i -H 'Content-Type: application/json' -H 'X-Forwarded-For: 127.0.0.1' \
  --data '{}' http://127.0.0.1:8080/api/friend-applications
curl --noproxy '*' -i -H 'Content-Type: application/json' --data '{}' http://127.0.0.1:8080/api/friend-applications
```

首次列表返回 `[]`。两个空对象均不会入库。模拟本机代理的请求应返回 400 `invalid_input`，缺转发头的直连请求应返回 503。若两次都返回 400，检查代理开关。若均为 503，检查密钥、开关和服务启动日志。

确认候选配置已通过验证、原文件自备份后没有变化。当前部署使用 [admin off](https://caddyserver.com/docs/caddyfile/options#admin)，重启 Caddy 会短暂中断访问。保持 SSH 连接以便回退。

```bash
sudo cmp "$save/Caddyfile.before" "$conf" &&
  sudo caddy validate --adapter caddyfile --config "$candidate" &&
  sudo cp "$candidate" "$conf" &&
  sudo systemctl restart caddy.service &&
  systemctl is-active caddy.service
```

## 6. 从 WSL 验收

```bash
site=https://gulfcode.cn
curl -fsS "$site/release-id.txt"
curl -i "$site/api/friends"
curl -I "$site/api/friends"
curl -i -H 'Content-Type: application/json' --data '{}' "$site/api/friend-applications"
for endpoint in /api/friend-applications /api/admin/friends /api/admin/session /studio/friends; do
  curl -sS -o /dev/null -w "$endpoint %{http_code}\n" "$site$endpoint"
done
```

核对发布标识、列表和 HEAD 均为 200，空对象 POST 为 400，循环里的 GET 均为 404。无效申请只占一次短时限流额度。打开 `/friend`、`/learning`、`/project` 核对真实数据。按[SSH 隧道与本机 Vite 步骤](../docs/course-import-guide.md#5-通过-ssh-隧道导入线上课程)登录 [私有友链管理页](http://127.0.0.1:5173/studio/friends)。首次真实申请时核对来源区分、待审隐藏、审核后可见。无需在正式库创建样例记录。

## 回退

- **只暂停申请**。在当前完整配置的副本中移除 `@friendApplication` 和对应 `handle`，保留 `@publicRead`。重新验证配置、安装并重启 Caddy。检查申请 POST 返回 404、列表仍为 200、私有审核可用。
- **整版回退**。先恢复本次 Caddy 备份，再将应用切回已记录的旧目标。仅适用于已核对的 0.4.0 布局。保留新增表和数据，避免整库回滚覆盖新写入。

```bash
sudo cp "$save/Caddyfile.before" "$conf" &&
  sudo caddy validate --config "$conf" --adapter caddyfile &&
  sudo systemctl restart caddy.service
```

若旧版本路径和两个目标均核对无误，在 ECS 执行下列命令。确认服务正常后复查公开版本与原有查询。

```bash
test "$previous" = /opt/gulfcode/releases/0.4.0 &&
  test -x "$previous/gulfcode" && test -s "$previous/dist/index.html" &&
  next=$(sudo mktemp -d /opt/gulfcode/.rollback.XXXXXX) &&
  sudo ln -s "$previous" "$next/current" &&
  sudo mv -Tf "$next/current" /opt/gulfcode/current &&
  sudo systemctl restart gulfcode.service &&
  curl --noproxy '*' --retry 5 --retry-connrefused -fsS http://127.0.0.1:8080/api/course-editions
```

若故障源于本次新增的 systemd 配置，先把本次新建的 `30-friends.conf` 移入上面记录的备份目录，执行 `sudo systemctl daemon-reload` 后再重启 Go。保留专用密钥，后续启用申请时还会用到。
