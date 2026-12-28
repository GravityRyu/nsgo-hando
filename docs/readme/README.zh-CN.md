<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/zh-dark.webp">
    <img src="../../.github/banner/zh-light.webp" alt="Hando — 局域网内的跨平台私密文件互传" width="100%">
  </picture>
</p>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

## FreeBSD amd64

[下载 FreeBSD amd64 社区版](https://github.com/GravityRyu/nsgo-hando/releases/tag/freebsd-0.2026.2-1)，需要 GTK 4.14 或更高版本。请先退出正在运行的 Hando，把 `Hando-0.2026.2-FreeBSD-amd64.tar.gz` 解压到空目录，再进入该目录运行 `./hando`。

如需重新编译或仅为当前用户安装，请参阅 [FreeBSD 指南](../../freebsd/README.md)。下方的版本徽章和安装命令指向上游为其他平台提供的软件包。

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo-hando/releases/latest"><img alt="版本" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo-hando"></a>
  <a href="https://nsgo.dev/zh/hando/docs/"><img alt="文档" src="https://img.shields.io/badge/%E6%96%87%E6%A1%A3-nsgo.dev%2Fhando-0969da"></a>
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://nsgo.dev"><img alt="官网" src="https://img.shields.io/badge/%E5%AE%98%E7%BD%91-nsgo.dev-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="赞助" src="https://img.shields.io/badge/%E8%B5%9E%E5%8A%A9-nsgo.dev-ea4aaa"></a>
</p>

<p align="center">
  在 macOS、Windows、Linux、iOS 和 Android 之间向附近设备发送文件、文件夹和消息，不需要服务器或账号。Hando 使用 LocalSend 协议，可与官方 LocalSend 应用互传。
</p>

<p align="center">
  <img src="../../assets/screenshots/macos-zh-Hans.png" alt="macOS 上的 Hando，附近有几台设备">
</p>

<p align="center">
  <img src="../../assets/screenshots/ios-zh-Hans.png" alt="iPhone 上的 Hando" width="280">
  <img src="../../assets/screenshots/android-zh-Hans.png" alt="Android 上的 Hando" width="280">
</p>

## 功能

- 在局域网中发现附近设备，并能与 LocalSend 设备互传。
- 发送文件、文件夹和文字消息，桌面端也可以从其他应用拖入。
- 使用绑定所选设备的双向 TLS 加密传输，也可用普通 HTTP 兼容旧设置。
- 接收前先询问，或通过快速保存直接接收收藏设备的传输。
- 校验文件，并提供接收 PIN、自定义接收文件夹和传输历史。
- 在 Android 上，可以分别设置发送时选文件的起始位置和接收文件的保存位置。
- Android 版可以跟随系统配色，也可以保留 Hando 绿色。浅色和深色模式可以单独切换。
- 适配桌面和手机，支持浅色和深色，以及英文和简体中文。

## 安装

从[最新版本](https://github.com/nsgo-dev/nsgo-hando/releases/latest)下载适合你设备的安装包：macOS 用 `.dmg`，Windows 用 `-setup.exe`，Linux 用 `.deb`、Arch 包或 AppImage，Android 用 `.apk`，iOS 用未签名的 `.ipa`。也可以在终端中安装：

```sh
# macOS 和 Linux
curl -fsSL https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.sh | sh
```

```powershell
# Windows（PowerShell）
irm https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.ps1 | iex
```

## 开始使用

1. 在两台连接同一 Wi-Fi 的设备上打开 Hando 或 LocalSend。
2. 在 **附近设备** 中选择一台设备。
3. 选择文件或文件夹，或写一条消息，然后按 **发送**。
4. 在另一台设备上接收传输。

[用户指南](https://nsgo.dev/zh/hando/docs/)介绍了各平台的安装、更新、设置、故障排查、LocalSend 兼容性和隐私。

## 开发

Hando 需要 Go 1.27.5 或更高版本。Apple 平台需要 Xcode。构建 Android 版需要 Git 和 JDK 17 或更高版本。将 `ANDROID_HOME` 指向包含 Platform 36、Build Tools 36 或更高版本和 platform-tools 的 Android SDK。

构建目标包含 Android 时，请使用下面的脚本。它会在临时工作区重新编译 NSGo 0.7.0，让系统选择器能打开指定的起始文件夹。开发和测试 Android 版时也请使用 `sh android/nsgo.sh`。

```sh
go tool nsgo dev                    # 在本机运行
go tool nsgo test                   # 无头测试
sh android/nsgo.sh build            # 构建全部目标到 dist/
sh android/nsgo.sh build -target android_arm64 -channel none
sh android/nsgo.sh test -target android -run TestScreenshot
go tool nsgo test -target macos     # 在原生窗口中运行测试
go tool nsgo dev -target ios_simulator
```

修改协议或应用状态前请阅读 [ARCHITECTURE.md](../../ARCHITECTURE.md)，工作规则见 [AGENTS.md](../../AGENTS.md)。用户指南位于 [docs/public/](../public/)，随 [nsgo.dev](https://github.com/nsgo-dev/nsgo-website) 网站发布。

每项用户可见的改动都在 [changelog.d/](../../changelog.d/) 中添加一个片段。发布时修改 `nsgo.yaml` 的 `version`，用这些片段把 `CHANGELOG.md` 重写为该版本的章节并删除片段，再推送标签 `v<version>`。CI 在 Mac 上构建所有安装包，发布为该标签的 GitHub Release，并以该章节作为更新说明。

已安装的应用只接受由 `nsgo.yaml` 中 `updates.key` 对应私钥签名的更新。私钥保存在仓库的 `NSGO_UPDATES_KEY` 密钥中；也请在密码管理器里备份一份。

## 赞助

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## 许可证

Hando 使用 [MIT 许可证](../../LICENSE)。它实现了 [LocalSend 协议](https://github.com/localsend/protocol)，与 LocalSend 项目没有隶属关系。

除非你明确声明，否则任何有意提交以纳入本项目的贡献都应按 MIT 许可证授权，不附加任何额外条款或条件。
