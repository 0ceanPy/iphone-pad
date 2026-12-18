# Contributing · 贡献指南

Keep changes focused. Include a regression test for fixes and describe which operating systems and connection modes you tested. Use synthetic addresses and credentials in tests. Never attach pairing screenshots or machine-specific configuration.

请让每次修改聚焦一个问题。修复缺陷时附上回归测试，说明已验证的系统与连接模式。测试使用虚构地址和凭据，请勿附上配对截图或本机配置。

## Checks · 验证

Run from the repository root on a Mac with Go, Xcode Command Line Tools and Node.js 22. The last two commands check Windows code without running it.

在安装 Go、Xcode 命令行工具和 Node.js 22 的 Mac 上，从仓库根目录执行。最后两条命令静态检查 Windows 代码。

```sh
go mod verify
go test -race ./...
go test -race -tags direct ./...
go vet ./...
node --test gestures.test.cjs remote.test.cjs
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=arm64 go vet -tags direct ./...
```

For input changes, verify pairing, reconnect, key release and device switching with a test document. Report security issues using [SECURITY.md](SECURITY.md).

修改输入逻辑后，请用测试文档验证配对、重连、松键和切换电脑。安全问题按[安全说明](SECURITY.md)反馈。
