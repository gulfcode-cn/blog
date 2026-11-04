# 密码哈希持久化实验

从本目录在 WSL 终端运行：

```sh
go run . init
go run . check
go run . check wrong-password
```

`init` 为固定样例密码 `learning-only-password` 生成随机盐及 Argon2id 哈希，保存到当前目录的 `password-record.json`；再次执行会重新生成并覆盖此样例记录。

`check` 默认使用正确的样例密码，输出 `true`；提供 `wrong-password` 时输出 `false`。验证使用文件中的盐和参数，不写文件。命令行密码仅用于样例实验，正式登录不会采用这个输入方式。

记录格式错误、参数不符合实验约定或文件不存在时，程序报告错误并以状态码 1 退出，不自动初始化。旧 `password.txt` 不会被读取或覆盖。JSON 中的字节切片自动使用 Base64 表示。

这是独立 Go 模块中的教学实验，尚未接入正式管理员认证。算法依赖是 `golang.org/x/crypto/argon2`；当前参数固定为 2 轮、19 MiB、并行度 1、16 字节盐、32 字节结果。
