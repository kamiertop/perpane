<p align="center">
  <img src="packaging/perpane.svg" width="88" alt="">
</p>

<h1 align="center">Perpane</h1>

<p align="center">为 GNOME 的每块显示器单独选壁纸，或让一张全景图跨越多块屏幕。</p>
<p align="center"><a href="#安装">安装</a> · <a href="#跨屏壁纸">跨屏壁纸</a> · <a href="#外观与方案">外观与方案</a> · <a href="#开发">开发</a> · <a href="LICENSE">MIT</a></p>

![Perpane 浅色方案「春日远山」，左侧为 1080 × 1920 竖屏，右侧为缩放 125% 的 4K 主屏](docs/perpane.png)
![跨屏幕](docs/panorama.png)

Perpane 按 GNOME 中的实际位置、方向和缩放比例排列显示器。横竖屏混排、上下错位、不同分辨率都可以直接预览。**应用后即可退出**，壁纸由 GNOME 管理，无需后台服务。

## 安装

在 [GitHub Releases](https://github.com/kamiertop/perpane/releases/latest) 下载最新版本。Fedora 45 x86_64 推荐使用 RPM，在下载目录中运行以下命令安装。若下载了多个版本，请将通配符换成具体文件名。

```sh
sudo dnf install ./perpane-*.fc45.x86_64.rpm
```

也可下载 Linux amd64 压缩包，解压后运行其中的 `perpane`。两个安装包都附有 SHA-256 校验值。将 `SHA256SUMS` 和下载的安装包放在同一目录，运行 `sha256sum --ignore-missing -c SHA256SUMS`。RPM 暂未签名。

面向 Fedora Workstation 的 GNOME 桌面。在普通用户的图形会话中运行 Perpane。

### 从源码运行

需要 Go 1.27.3 或更高版本。以下命令会安装构建工具、桌面依赖和用于读取 JPEG XL 壁纸的 ImageMagick。

```sh
sudo dnf install git golang just gtk4 glib2 dconf gsettings-desktop-schemas ImageMagick
git clone https://github.com/kamiertop/perpane.git
cd perpane
just run
```

### 构建并安装 RPM

在项目目录中运行以下命令，安装后可从 GNOME 应用列表打开 Perpane。本地构建的 RPM 未签名。

```sh
sudo dnf install rpm-build
just rpm
sudo dnf install ./dist/$(uname -m)/perpane-*.rpm
```

## 单屏壁纸

1. 在标题栏选择 **深浅共用**，再选择 **单屏幕**。
2. 从文件管理器拖一张图片到目标屏幕，或点选屏幕后点击 **选择图片**。支持 JPEG、PNG 和 WebP，安装 ImageMagick 后也支持 JPEG XL。手机照片按 EXIF 方向自动摆正。
3. 调整适配方式。为每块屏幕选好图片后，点击 **应用壁纸**。

| 适配方式 | 效果                             |
| -------- | -------------------------------- |
| 填满裁剪 | 保持比例，居中裁掉超出屏幕的部分 |
| 完整显示 | 保留整张图片，空白区域填黑       |
| 拉伸铺满 | 拉伸到屏幕大小，图片可能变形     |

## 跨屏壁纸

![跨屏幕模式下，两块并排的 2560 × 1440 显示器共同显示一张连续的金色山脉全景图](docs/panorama.png)

切到 **跨屏幕**，点选至少两块屏幕或直接 **全选**。点击 **选择跨屏壁纸**，也可以把图片拖到任意已选屏幕。检查构图后点击 **完成**，再点击窗口底部的应用按钮。

- 只选部分屏幕时，其余屏幕保留各自的壁纸。可以重复操作，建立多个跨屏组。
- 点击 **取消** 或直接切回 **单屏幕**，会放弃尚未完成的跨屏预览。
- 要让某块屏幕独立显示，在单屏幕模式下给它换图或调整适配方式。仅选中屏幕不会改变分组。

全景按整组选中屏幕的外接矩形排图。屏幕之间的空隙和错位部分会隐藏对应的图像内容。

## 外观与方案

![深色外观下展开深色方案列表，当前为夜航方案](docs/profiles.png)

**深浅共用** 适合全天使用同一套壁纸。想随系统外观切换时，分别在 **浅色** 和 **深色** 中设置图片与分组，再点击 **应用浅色壁纸** 或 **应用深色壁纸**（两套会一并应用）。关闭 Perpane 后，GNOME 切换外观时仍会切换壁纸。Perpane 本身不安排定时任务。

三个模式各有独立的方案列表，允许同名。切换方案只更新预览。

- **默认方案** 打开时显示上次应用的壁纸；从未应用过的模式显示首次启动时记录的 GNOME 壁纸（已有用户优先沿用之前的系统备份）。默认方案只读，未保存的修改在切换方案时保留，点击 **重置预览** 会丢弃修改并载入首次启动时的系统壁纸。
- **另存为** 将当前模式的图片、分组和适配方式保存为新方案。编辑自建方案后，点击 **保存** 更新它。
- **恢复原壁纸** 将桌面恢复到这一轮首次应用前的 GNOME 设置。动态 XML 壁纸在编辑器中仅预览静态帧，恢复时使用原始设置。

方案只保存路径，请保留原图。退出前记得保存需要保留的草稿。

## 布局与排查

Perpane 通过 Mutter 的 [GetCurrentState](https://gitlab.gnome.org/GNOME/mutter/-/blob/main/data/dbus-interfaces/org.gnome.Mutter.DisplayConfig.xml) 读取显示器布局，按逻辑坐标合成 PNG，并通过 dconf 设置 GNOME 的跨屏背景。应用前会再次检查布局。

| 遇到的情况                 | 处理方式                                                                        |
| -------------------------- | ------------------------------------------------------------------------------- |
| 插拔显示器、旋转或改变缩放 | 在 GNOME 显示设置中完成调整，回到 Perpane 点击 **刷新布局**，确认后重新应用     |
| 镜像屏幕只显示一份预览     | 镜像输出共用一张壁纸。在系统设置中切换到扩展桌面即可分别设置                    |
| 无法读取布局               | 在 GNOME 会话中运行 `perpane --list` 查看布局 JSON，避免用 sudo 启动            |
| 壁纸预览失效               | 检查原图是否被移动或删除。Fedora 的 JPEG XL 系统壁纸需要支持 JXL 的 ImageMagick |

配置和合成图保存在 `$XDG_CONFIG_HOME/perpane/`，默认是 `~/.config/perpane/`。GNOME 会直接读取其中的合成图，清理目录前请先恢复原壁纸或在系统设置中更换背景。

## 开发

项目使用 Go 和 [MyGo](https://github.com/egoist/mygo) 构建原生界面。测试使用模拟显示器布局和临时配置目录，无需修改当前桌面。

| 命令                  | 用途                   |
| --------------------- | ---------------------- |
| `just run`            | 启动应用               |
| `just test`           | 运行 Go 测试和静态检查 |
| `go test -race ./...` | 运行竞态检测           |
| `just build`          | 生成 `dist/perpane`    |
| `just rpm`            | 为当前架构构建 RPM     |
| `just media`          | 重新生成截图和介绍视频 |

欢迎通过 [Issues](https://github.com/kamiertop/perpane/issues) 报告问题。显示器布局相关问题请附上 GNOME 版本、预期效果和 `perpane --list` 输出，提交前可隐去设备信息。

### 自动构建与发布

[GitHub Actions](https://github.com/kamiertop/perpane/actions/workflows/ci.yml) 在拉取请求和推送到 `main` 时检查格式、校验 Go 模块、运行测试与竞态检测，并在 Fedora 45 上构建 RPM 和 Linux amd64 压缩包。手动运行工作流只构建和验证产物。

发布前更新 `packaging/perpane.spec` 中的版本号与打包修订号。推送与版本号一致的 `v主版本.次版本.补丁版本` 标签后，工作流会在检查通过后创建 GitHub Release，并附带两个安装包和 `SHA256SUMS`。

## 许可证

[MIT](LICENSE) © 2026 kamiertop
