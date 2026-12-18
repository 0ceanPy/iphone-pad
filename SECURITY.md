# Security · 安全说明

## Reporting a problem

Use GitHub's **Report a vulnerability** option under Security if available. Otherwise open an issue asking for a private contact channel. Do not publish exploit steps, QR codes, pairing pages, clipboard contents, private keys or session data. Share the affected version, platform and connection mode privately.

## Data and trust boundaries

- A paired browser can control the desktop. Use a private network and verify the HTTPS certificate fingerprint. Never forward the service port to the internet. Direct mode exposes traffic and allows a network attacker to replace the page.
- No shared secret belongs in the source tree. The app generates pairing credentials and session tokens at runtime. Under `~/Library/Application Support/PocketPad/` on macOS or `%APPDATA%\PocketPad\` on Windows, each mode stores the selected address and paired public key. HTTPS also stores a private key in `server.pem`. Keep the entire directory private.
- The phone stores the device signing key, shortcuts and saved addresses in browser storage. Switching computers passes the previous origin in a URL fragment. It does not transfer the pairing key. Revoke the device from the tray if the phone is lost.
- Clipboard reads require a separate desktop grant. Turn it off after use. Media details can be sent while the media panel is open. Avoid sharing screenshots of these panels.

## 安全报告与数据保护

如仓库的 Security 页面提供 **Report a vulnerability**，请私下报告。否则请在 Issue 中仅请求私密联系方式。请勿公开漏洞利用步骤、配对页面、二维码、剪贴板、私钥或会话数据。请通过私密渠道提供版本、系统和连接模式。

- 已配对浏览器可以控制电脑。请核对 HTTPS 证书指纹，不要将端口映射到公网。HTTP 直连可能被窃听或篡改。
- 配对凭据及会话令牌由程序运行时生成。上文列出的系统用户配置目录保存地址和设备公钥。HTTPS 模式的 `server.pem` 包含私钥。不要提交或分享整个配置目录。
- 手机浏览器保存设备签名密钥、快捷键和电脑地址。切换时网址片段会带上上一台电脑的地址，不传递配对密钥。手机丢失后请立即从托盘撤销设备。
- 读取电脑剪贴板需单独授权，用后请关闭。媒体面板打开时可能传输曲目信息，请留意截图内容。
