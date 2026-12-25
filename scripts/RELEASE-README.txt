彩彩助手 v1.7.1 发行目录说明
================================

一句话：装飞牛用 .fpk；装 Docker 用 compose + 镜像归档；Windows / macOS / Linux 电脑用对应压缩包。

一、飞牛 NAS 安装包（飞牛桌面 → 应用中心 → 手动安装）
--------------------------------
techfunway-lottery_v1.7.1_x86.fpk     Intel / AMD 机器的飞牛 NAS
techfunway-lottery_v1.7.1_arm64.fpk   ARM 机器的飞牛 NAS（如 MacMini、ARM 版飞牛）
安装向导里「应用端口」默认 8902；「监听地址」留空 = 只监听本机与局域网 IPv4（推荐），
只有确实需要公网 IPv6 直连时才填 0.0.0.0（有暴露风险）。

二、Docker 部署
--------------------------------
techfunway-lottery-v1.7.1-docker-multiarch.oci.tar   Docker 镜像归档（amd64 + arm64 两架构）
docker-compose.v1.7.1.yml                            固定 v1.7.1 版本的部署配置
docker-compose-latest.yml                            跟随 latest 的部署配置（含 Watchtower 自动更新）
用法：docker load -i techfunway-lottery-v1.7.1-docker-multiarch.oci.tar
      docker compose -f docker-compose.v1.7.1.yml up -d
      浏览器打开 http://localhost:8902
注意：.oci.tar 不是安装包，不能导入飞牛应用中心；它要先 docker load 再用 compose 启动。
数据默认在当前目录同级的 data 文件夹（./data），升级不要删。

三、Windows / macOS / Linux 桌面与服务器
--------------------------------
lottery-assistant-v1.7.1-windows-amd64.zip   Windows 64 位（解压后运行 lottery.exe，再浏览器打开）
lottery-assistant-v1.7.1-windows-arm64.zip   Windows ARM64
lottery-assistant-v1.7.1-macos-amd64.zip     macOS Intel 芯片
lottery-assistant-v1.7.1-macos-arm64.zip     macOS Apple M 系列芯片
lottery-assistant-v1.7.1-linux-amd64.zip     Linux x86_64 服务器
lottery-assistant-v1.7.1-linux-arm64.zip     Linux ARM64 服务器
注意：程序是网页服务，不是双击就出现窗口；启动后在浏览器访问 http://localhost:8902 。

四、其它文件
--------------------------------
CHANGELOG.md        本版本更新日志
RELEASE_NOTES.md    构建信息与启动说明
SHA256SUMS          以上所有发行文件的 SHA-256 校验和
screenshots/        本机界面截图（只保留本机，不上传发行版）
store-screenshots/  飞牛应用中心商店海报（桌面 / 手机 / 平板三种尺寸各 3 张，只保留本机）
