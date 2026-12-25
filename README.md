# 彩彩助手

一个帮助您记录彩票购买、自动识别中奖情况、并提供全面统计分析的系统。

> **当前版本**: v1.7.1 | **开源协议**: MIT

**注意**: 本应用包含匿名使用统计功能，会收集设备标识码用于统计独立设备数量。详情请查看 [PRIVACY_POLICY.md](PRIVACY_POLICY.md)。

## 功能特性

### 彩票管理
- **支持 7 种彩票类型**：双色球、大乐透、福彩3D、排列3、排列5、七乐彩、七星彩
- **购买记录管理**：记录购买日期、彩票类型、期号、选号、购买金额、投注方式
- **批量复制**：选中多条记录，统一修改日期和期号后批量创建
- **幸运号生成**：一键随机生成号码并快速添加到购买记录

### 开奖与中奖
- **开奖结果管理**：支持手动录入和自动抓取开奖结果
- **中奖自动识别**：根据彩票规则自动匹配号码，识别中奖等级和奖金
- **双色球福运奖**：支持按期手动标记（中3红奖5元）
- **历史命中统计**：查看号码历史出现次数和分布

### 数据分析
- **号码分析页面**：频率图、遗漏图、走势图、和值跨度走势
- **盈亏总览**：总投入 vs 总中奖金额，净收益统计
- **奖级分布**：各奖级中奖次数和金额分布饼图
- **趋势分析**：月度投入/中奖趋势图，中奖率变化

### 竞彩足球
- **赛事管理**：从 sporttery 官方抓取赛程和赔率
- **投注记录**：支持单关和串关（2-8串1）
- **结果抓取**：从 api-football 获取比赛结果并自动计算中奖
- **盈亏概览**：足球投注的投入产出统计

### 用户系统
- **多用户支持**：用户注册、登录、权限管理
- **数据隔离**：每个用户只能访问自己的数据
- **管理员功能**：用户管理、全局配置、系统升级

## 界面预览

| 仪表盘 | 购买记录 |
| --- | --- |
| ![仪表盘](docs/screenshots/v1.3.1/dashboard.png) | ![购买记录](docs/screenshots/v1.3.1/purchases.png) |

| 统计分析 | 竞彩足球 |
| --- | --- |
| ![统计分析](docs/screenshots/v1.3.1/statistics.png) | ![竞彩足球](docs/screenshots/v1.3.1/football.png) |

### 足球投注记录

![足球投注记录](docs/screenshots/v1.3.1/football-bets.png)

## 安装与使用（零基础照着做）

### 0. 先搞懂一件事：它是网页服务

**它不是一个双击就弹窗的桌面软件，装了也不会在桌面出现图标。** 程序启动后，会在你的电脑上开一个「网站」，你用**浏览器**访问就能用。

- 启动时弹出的那个**黑色命令行窗口，就是服务本身**，用的时候**千万别关它**——一关窗口，网站就停了。
- 双击 `lottery.exe` 之所以看起来「没反应」，是因为它是**后台服务**、不带界面。请用下面 Windows 一节的 `启动.bat`，或手动在命令行里启动。
- 第一次打开要**注册**，第一个注册的账号自动成为**管理员**。
- 本应用的网页文件放在 `lottery-web` 文件夹里（还有 `index.html`、`img`），**必须和程序 `lottery` 放在一起、保持原样**，否则浏览器打开会出错。

### 1. 选一种安装方式

| 你的情况 | 用哪个方式 | 一句话理由 |
|---|---|---|
| 有一台飞牛 NAS | 飞牛 fnOS | 点几下装好，开机自启，手机随时访问 |
| 有 Docker（群晖/威联通/服务器/自己电脑） | Docker | 一条命令，升级方便，数据不丢 |
| Windows 电脑，不想装任何东西 | Windows | 解压即用 |
| Mac 电脑 | macOS | 解压即用 |
| Linux 服务器 | Linux | 解压即用，可配开机自启 |

下载渠道（五种方式都用这里的包）：

| 渠道 | 地址 |
|---|---|
| GitHub Releases（推荐） | <https://github.com/TechFunWay/lottery/releases> —— 各平台压缩包、飞牛 `.fpk`、`docker-compose.yml` |
| Gitee 发行版 | <https://gitee.com/TechFunWay/lottery/releases> —— 国内镜像，产物与 GitHub 一致 |
| Docker 镜像 | `docker pull techfunways/lottery:latest`（amd64 / arm64 多平台） |
| 官网介绍页 | <https://techfunway.wycto.cn/fnapp/lottery> |

**文件名怎么读**：`lottery-assistant-v1.6.0-linux-amd64.zip`

- 注意压缩包前缀是 `lottery-assistant`（**不是** `techfunway-lottery`，那是飞牛包的名字）。
- `windows` / `macos` / `linux` = 系统（`macos` 就是 macOS）
- `amd64` = Intel/AMD 的 64 位（绝大多数电脑）；`arm64` = ARM 64 位（Apple 芯片、部分 NAS）
- 本应用各平台压缩包都是 `.zip`，Windows 双击即可解压，macOS / Linux 也能直接解压。
- `.fpk` 是飞牛安装包；`.oci.tar` 是给「离线导入 Docker 镜像」用的，普通用户请忽略。

### 2. 方式一：Windows

1. **下载** `lottery-assistant-v<版本>-windows-amd64.zip`。
2. **解压**：右键压缩包 → 解压到当前文件夹。**不要在压缩包里直接双击运行。**
   解压后目录里应该有下面这几样，**一个都不能少、不能分开**：

   ```
   lottery-assistant-v1.6.0-windows-amd64\
   ├── lottery.exe        ← 服务主程序
   ├── lottery-web\        ← 网页文件（缺了浏览器会打不开）
   ├── index.html         ← 首页
   ├── img\               ← 图片资源
   └── VERSION.txt        ← 版本说明
   ```

3. **推荐做法：做一个启动脚本**。在解压目录里：右键 → 新建 → 文本文档 → 粘贴下面内容 → 保存 → 把文件名连同扩展名改成 `启动.bat`（从 `.txt` 改成 `.bat`）：

   ```bat
   @echo off
   cd /d "%~dp0"
   start "" http://localhost:8902
   lottery.exe
   pause
   ```

   四行的意思：`cd /d "%~dp0"` 切到脚本所在目录（**很关键**，程序要在这个目录里找 `lottery-web`）；`start` 打开浏览器；第三行启动服务；`pause` 让窗口在出错时不闪退。以后**双击 `启动.bat` 就能用**。
4. **或者手动启动**：在解压目录的地址栏输入 `cmd` 回车，输入 `lottery.exe` 回车。
5. **成功的样子**：窗口里出现 `Lottery Assistant v1.6.0`、`Server starting on port 8902` 这类字样，就说明启动成功了。
6. **打开使用**：浏览器地址栏输入 <http://localhost:8902>，先点「注册」建管理员账号。
7. **关闭服务**：在那个黑窗口按 `Ctrl + C`，或直接关掉窗口。

### 3. 方式二：macOS

1. **先看芯片**：苹果菜单 → 关于本机 →「芯片」一栏。`Apple M1 / M2 / M3 / M4` 下载 `macos-arm64`；`Intel` 下载 `macos-amd64`。
2. **解压**：双击 `.zip` 即自动解压出同名文件夹。
3. **第一次运行会被系统拦住**（程序未签名，属正常现象）：右键点 `lottery` 文件 → 打开 → 再点「打开」；或在终端执行一次 `xattr -d com.apple.quarantine ./lottery`。
4. **启动**：打开「终端」，`cd` 到解压出来的目录，执行：

   ```bash
   ./lottery
   ```

   > 一定要 `cd` 进解压目录再运行，程序才能找到同级的 `lottery-web` 前端。偷懒写法：在访达里把文件夹拖进终端窗口，会自动填好路径。
5. **打开使用**：浏览器访问 <http://localhost:8902>。

### 4. 方式三：Linux

1. **看架构**：`uname -m` —— `x86_64` 用 `linux-amd64`，`aarch64` 用 `linux-arm64`。
2. **解压并赋权**：

   ```bash
   unzip lottery-assistant-v1.6.0-linux-amd64.zip
   cd lottery-assistant-v1.6.0-linux-amd64
   chmod +x lottery      # 不写这步会报 Permission denied
   ```

3. **前台试跑**：`./lottery`，浏览器能打开就说明没问题，`Ctrl + C` 停掉。
4. **后台常驻（systemd）**：新建 `/etc/systemd/system/lottery.service`（`WorkingDirectory` 必须指向解压目录，程序靠它找 `lottery-web`）：

   ```ini
   [Unit]
   Description=Lottery 彩彩助手
   After=network.target
   
   [Service]
   Type=simple
   WorkingDirectory=/opt/lottery
   ExecStart=/opt/lottery/lottery -data-dir /opt/lottery/data
   Restart=always
   RestartSec=3
   User=lottery
   
   [Install]
   WantedBy=multi-user.target
   ```

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now lottery
   sudo systemctl status lottery      # 看是否 active (running)
   ```
5. **放行端口**：`sudo ufw allow 8902/tcp`（Debian/Ubuntu）或 `sudo firewall-cmd --add-port=8902/tcp --permanent && sudo firewall-cmd --reload`（CentOS/RHEL）。

### 5. 方式四：Docker（推荐 NAS / 服务器）

1. **先装 Docker**：Windows / macOS 装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)，Linux 用 `curl -fsSL https://get.docker.com | sh`。装完等托盘图标变绿，或 `docker info` 能正常输出再继续。
2. **推荐用 compose**：新建一个目录，放入 `docker-compose.yml`：

   ```yaml
   services:
     lottery:
       image: techfunways/lottery:latest
       container_name: lottery-assistant
       restart: unless-stopped
       ports:
         - "8902:8902"            # 左边是电脑上的端口，右边是容器内端口，别改右边
       volumes:
         - ./data:/app/data       # 数据目录，映射到当前目录下的 data/
       environment:
         - ENV=production
         - PORT=8902
   ```

   ```bash
   docker compose up -d        # 启动
   docker compose logs -f      # 看日志，Ctrl+C 退出查看（不会停服务）
   docker compose down         # 停止（数据在 ./data 里，不会丢）
   docker compose pull && docker compose up -d   # 升级
   ```

3. **或者一条命令**：

   ```bash
   docker run -d --name lottery-assistant \
     -p 8902:8902 \
     -v /你的路径/lottery-data:/app/data \
     -e ENV=production -e PORT=8902 \
     --restart unless-stopped \
     techfunways/lottery:latest
   ```

4. **端口被占用**：改冒号**左边**的数字，例如 `-p 18902:8902`，然后访问 `http://localhost:18902`。改右边（容器内端口）会导致打不开，这是最常见的错误。
5. **数据在哪**：compose 用相对路径 `./data` 就是当前目录下的 `data/`；用命名卷的话，`docker volume inspect <卷名>` 能看到宿主机实际路径。**删容器不丢数据，删卷才丢。**

### 6. 方式五：飞牛 fnOS（应用中心安装包）

1. **看 CPU 架构**：飞牛「系统设置 → 关于」里看处理器。Intel / AMD 选 `x86`，ARM 选 `arm64`。
2. **下载** `techfunway-lottery_v<版本>_x86.fpk` 或 `techfunway-lottery_v<版本>_arm64.fpk`。
   注意飞牛包的名字是 `techfunway-lottery`（横杠），和上面的 `lottery-assistant` 压缩包**不是同一个名字**，别下错。
3. **安装**：飞牛桌面 → 应用中心 → 右上角「手动安装」→ 选择下载的 `.fpk` → 等待完成。
4. **打开**：装好后桌面出现「抽奖助手」图标，点开即用。走飞牛统一网关，**不用记端口、不用自己输地址**。
5. **登录**：可以点「使用飞牛 NAS 登录」，也可以普通账号密码注册登录。
6. **数据位置**：存在飞牛的应用数据目录里，**卸载应用不会删数据**，重装 / 升级都不丢。

### 7. 启动参数逐项说明

直接运行 `./lottery`（不带参数）或加 `-h` 会打印帮助。

| 参数 | 默认值 | 是干什么的 | 什么时候需要改 |
|---|---|---|---|
| `-port` | `8902` | 服务监听哪个端口，就是浏览器地址里 `:` 后面那个数字 | 端口被别的软件占用时改，例如 `-port 18902`，然后访问 `http://localhost:18902` |
| `-host` | 空 | 直连端口监听哪些地址。**留空默认只监听本机 127.0.0.1 和本机局域网 IPv4，不监听 IPv6 全地址**（更安全，适合 NAS）；填 `0.0.0.0` = 所有地址（含 IPv6，公网可直连，有暴露风险）；填 `127.0.0.1` = 仅本机 | 一般**不用改**；只有明确要让公网 IPv6 也能直连时才填 `0.0.0.0` |
| `-data-dir` | `./data` | **所有数据都放这个文件夹**：数据库、日志、设备标识 | 想把数据放到别的盘（如 NAS 存储空间、D 盘）时改 |
| `-web-dir` | `./`（当前目录） | 前端根目录，程序会在它下面找 `lottery-web` 文件夹。不填就用当前目录 | 一般**不用改**；只有你在别的目录启动、或把前端挪了位置才需要指过去，例如 `-web-dir /opt/lottery` |
| `-device-type` | 空 | 只用于匿名统计里的「部署形态」标签 | 一般不用管 |
| `-reset-admin-password` | — | 把管理员密码重置成你指定的新密码后退出（不启动服务） | 忘记管理员密码时用，**用完请尽快改掉** |
| `-fnos-app` | 关 | 以飞牛统一网关模式运行（走 Unix Socket） | **只在飞牛上由安装包自动加**，手动部署不要用 |
| `-gateway-socket` | 空 | 飞牛网关 Socket 路径（配合 `-fnos-app`） | 同上，飞牛安装包自动填 |
| `-gateway-prefix` | `/app/techfunway-lottery` | 飞牛网关路径前缀（配合 `-fnos-app`） | 一般不改 |
| `-version` | — | 打印版本号后退出 | 想知道装的是哪个版本 |
| `-h` | — | 打印全部参数说明后退出 | 忘了参数怎么写 |

**环境变量对照表**：同名环境变量优先级**高于**命令行参数（Docker 里就是靠它传参）。

| 环境变量 | 对应参数 | 说明 |
|---|---|---|
| `PORT` | `-port` | 监听端口，设了会覆盖 `-port` |
| `HOST` | `-host` | 直连监听地址，设了会覆盖 `-host`（留空默认仅本机+局域网 IPv4） |
| `DB_PATH` | 无 | 直接指定数据库文件路径（默认 `<数据目录>/db/database.db`） |
| `ENV` | 无 | 运行环境，`production` / `development` |
| `DISABLE_STATS` | 无 | 设 `true` 关闭匿名使用统计上报 |
| `STATS_ENDPOINT` | 无 | 统计上报地址，仅测试时改 |
| `API_FOOTBALL_KEY` | 无 | 足球数据 API 密钥（竞彩足球抓取用，可选） |
| `AI_VISION_BASE_URL` / `AI_VISION_API_KEY` / `AI_VISION_MODEL` | 无 | 图片识别相关（可选，不填不影响主功能） |
| `AI_VISION_ALLOW_PRIVATE` | 无 | 设 `1` 允许 AI 接口访问内网或本机（仅自建本地模型需要）；默认禁止 |

**常用组合示例**（每条都写明做了什么）：

```bat
:: Windows：换成 18902 端口，数据放 D 盘（避开系统盘）
lottery.exe -port 18902 -data-dir D:\lottery-data
```

```bash
# macOS / Linux：换端口 + 数据放指定目录
./lottery -port 18902 -data-dir /mnt/disk/lottery

# 忘记管理员密码：重置为 abc12345 后退出
./lottery -reset-admin-password abc12345 -data-dir ./data
```

### 8. 数据存在哪、怎么备份、怎么升级

数据全部在 `-data-dir` 指定的目录里（默认 `./data`）：

```
data/
├── db/database.db      ← 数据库（账号、购买记录、中奖记录全在这）
├── .ai_vision_key      ← AI 接口 Key 的本地加密密钥（不要删除或公开）
├── logs/               ← 运行日志
└── device_id.txt       ← 设备标识码（只用做匿名统计）
```

- **备份**：停服务后把整个 `data` 目录复制走即可；也可以在应用内「系统管理 → 备份」生成并下载 `.db` 文件。
- **AI 配置迁移**：应用内下载的 `.db` 备份不包含 `.ai_vision_key`。换机恢复后，购买记录等数据不受影响，但需要在「设置 → AI 拍照识别」重新填写 AI 接口 Key；整目录备份则会同时保留加密密钥。
- **恢复**：应用内「备份 → 恢复」支持从**本地上传**一个 `.db` 备份文件恢复，恢复前会自动做一次安全快照，失败不会改动现有数据。换电脑迁移就用这个。
- **升级**：替换掉 `lottery` 程序与 `lottery-web` 前端目录（或 `docker compose pull && docker compose up -d`），**`data` 目录一个字都不要动**，重启后自动迁移数据库结构，数据不会丢。

### 9. 常见问题

**① 双击 `lottery.exe` 没反应 / 窗口一闪就没了**
→ 它是后台服务，不是桌面软件。用 `启动.bat` 启动；想看报错就在该目录开命令行运行 `lottery.exe`，窗口会停住并打印错误。

**② 浏览器打开空白 / 提示找不到页面**
→ 多半是 `lottery-web` 文件夹没和 `lottery` 程序放在一起，或没在解压目录里启动。把 `lottery-web`、`index.html`、`img` 都放回程序同目录再启动；也可以显式指定：`lottery.exe -web-dir .\`。

**③ 提示端口被占用（`address already in use`）**
→ 8902 被别的程序占了。换一个端口：`lottery.exe -port 18902`，然后访问 `http://localhost:18902`。

**④ 忘记管理员密码**
→ 执行 `lottery.exe -reset-admin-password abc12345 -data-dir .\data`，会提示重置成功并退出，然后用新密码 `abc12345` 登录（登录后请尽快改成你自己的密码）。

**⑤ 手机怎么访问**
→ 手机和电脑连**同一个 WiFi**，在手机浏览器打开 `http://<电脑的局域网IP>:8902`，例如 `http://192.168.1.10:8902`。查本机 IP：Windows 命令行输入 `ipconfig` 找「IPv4 地址」；macOS / Linux 用 `ifconfig` 或 `ip addr`。

**⑥ Windows 防火墙拦住 / 手机打不开**
→ 第一次启动如果弹出「是否允许访问网络」，一定要点**允许**。已拒绝的话，去「Windows 安全中心 → 防火墙和网络保护 → 允许应用通过防火墙」把 `lottery.exe` 勾上（专用网络即可）。

**⑦ 升级会不会丢数据**
→ 不会，只要不动 `data` 目录。升级只替换程序与 `lottery-web` 前端文件。


## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3 + TypeScript + Vite + TailwindCSS + ECharts |
| 后端 | Go 1.25 + Gin + GORM |
| 数据库 | SQLite (pure Go, 无 CGo 依赖) |
| 日志 | Zap + Lumberjack (日志轮转) |
| 认证 | JWT + MD5 双重密码加密 |

## 项目结构

```
lottery/
├── backend/                    # Go 后端
│   ├── main.go                # 程序入口
│   ├── models/                # 数据模型
│   │   ├── models.go          # 购买/开奖/中奖记录
│   │   ├── user.go            # 用户模型
│   │   ├── football.go        # 足球模型
│   │   └── config.go          # 系统配置
│   ├── handlers/              # API 处理器
│   │   ├── auth_handler.go    # 认证接口
│   │   ├── purchase_handler.go # 购买记录
│   │   ├── draw_handler.go    # 开奖管理
│   │   ├── stats_handler.go   # 统计分析
│   │   ├── football_handler.go # 竞彩足球
│   │   └── config_handler.go  # 系统配置
│   ├── services/              # 业务逻辑
│   │   ├── auth_service.go    # 认证服务
│   │   ├── football_service.go # 足球数据抓取
│   │   ├── analysis_service.go # 号码分析
│   │   └── upgrade_service.go # 系统升级
│   ├── rules/                 # 彩票规则引擎
│   │   ├── calculator.go      # 彩票中奖计算
│   │   └── football_calculator.go # 足球中奖计算
│   ├── migrations/            # 数据库迁移
│   ├── database/              # 数据库连接
│   ├── middleware/             # 中间件 (JWT)
│   └── logger/                # 日志配置
├── frontend/                   # Vue 前端
│   └── src/
│       ├── views/             # 页面视图 (12个)
│       │   ├── HomeView.vue           # 仪表盘
│       │   ├── PurchaseView.vue       # 购买记录
│       │   ├── DrawView.vue           # 开奖管理
│       │   ├── WinningsView.vue       # 中奖记录
│       │   ├── HistoryHitView.vue     # 历史命中
│       │   ├── StatisticsView.vue     # 统计分析
│       │   ├── AnalysisView.vue       # 号码分析
│       │   ├── FootballView.vue       # 竞彩足球
│       │   ├── FootballMatchView.vue  # 比赛管理
│       │   ├── FootballBetView.vue    # 投注记录
│       │   ├── SettingsView.vue       # 数据源设置
│       │   └── UserManageView.vue     # 用户管理
│       ├── components/        # 组件
│       │   ├── NumberInput.vue        # 彩票号码输入
│       │   ├── DigitNumberInput.vue   # 数字型彩票输入
│       │   ├── FootballBetForm.vue    # 足球投注表单
│       │   └── analysis/             # 分析图表组件
│       │       ├── FrequencyChart.vue # 频率图
│       │       ├── OmissionChart.vue  # 遗漏图
│       │       ├── TrendChart.vue     # 走势图
│       │       └── MetricsChart.vue   # 指标图
│       ├── api/index.ts       # API 封装
│       ├── types/index.ts     # TypeScript 类型定义
│       ├── router/index.ts    # 路由配置
│       └── utils/crypto.ts    # 密码加密工具
├── techfunway-lottery/         # 飞牛 NAS 应用
│   ├── manifest               # 应用清单 (版本/描述/更新日志)
│   ├── app/                   # 应用资源
│   └── wizard/                # 安装向导
├── Dockerfile                  # Docker 开发镜像 (多阶段构建)
├── Dockerfile.release          # Docker 发布镜像 (基于 scratch)
├── Makefile                    # 构建脚本
└── .skill/                     # 自动化脚本
    ├── cross-platform-compile/ # 跨平台编译
    ├── fnnas-packager/         # 飞牛打包
    ├── frontend-build/         # 前端构建
    └── docker-builder/         # Docker 构建
```

## 数据存储

```
data/
├── db/                     # 数据库文件
│   └── lottery-assistant.db
├── logs/                   # 日志文件
│   ├── app.log
│   └── app-*.log
└── device_id.txt           # 设备标识码
```

### 数据库表

| 表名 | 说明 |
|------|------|
| `users` | 用户信息 |
| `purchase_records` | 购买记录 |
| `draw_results` | 开奖结果 |
| `winning_records` | 中奖记录 |
| `football_matches` | 足球比赛 |
| `football_bets` | 足球投注 |
| `system_configs` | 系统配置 |

## 构建发布

```bash
# 完整发布流程
make release
```

这会自动：
1. 构建前端
2. 跨平台编译 (macOS/Linux/Windows × amd64/arm64)
3. 打包飞牛 NAS 应用 (.fpk)
4. 生成 Docker 镜像

### 输出目录

```
release/v1.3.1/
├── lottery-assistant-v1.3.1-macos-amd64/
├── lottery-assistant-v1.3.1-macos-arm64/
├── lottery-assistant-v1.3.1-linux-amd64/
├── lottery-assistant-v1.3.1-linux-arm64/
├── lottery-assistant-v1.3.1-windows-amd64/
├── lottery-assistant-v1.3.1-windows-arm64/
├── techfunway-lottery-v1.3.1-arm.fpk
└── techfunway-lottery-v1.3.1-x86.fpk
```

### Docker 镜像

```bash
# 构建多架构镜像
bash .skill/docker-builder/scripts/docker_builder.sh

# 输出
techfunways/lottery:v1.3.1
techfunways/lottery:latest
```

## 开发指南

### 添加新彩票类型

1. `backend/models/models.go` - 添加类型枚举
2. `backend/rules/calculator.go` - 实现中奖计算
3. `frontend/src/types/index.ts` - 添加类型配置
4. `frontend/src/components/NumberInput.vue` - 适配输入

### 查看日志

```bash
tail -f data/logs/app.log
grep ERROR data/logs/app.log
```

## 版本更新日志

### v1.4.0 (2026-09-06)

**新功能**
- 飞牛 NAS：接入飞牛统一网关登录，在 NAS 桌面打开应用可使用飞牛账号一键登录，首次登录可绑定或注册应用账号

**改进**
- 全新 3D 玻璃质感应用图标（品牌蓝主题）

**Bug 修复**
- 修复账号下拉菜单交互问题
- 修复修改密码后旧登录态仍可访问的安全问题，密码变更后其他会话需重新登录

### v1.3.1 (2026-08-07)

**改进**
- 补充移动端网页快捷方式图标
- API-Football 配置状态按当前用户实际生效的 Key 显示

**Bug 修复**
- 修复 API-Football 返回业务错误时被误判为“暂无结果”的问题
- 修复隔天补抓时，已标记为“已完赛”但没有比分的比赛无法回填赛果
- 修复竞彩足球同场多选被错误按全部命中计算，导致复式二串一误判未中奖
- 修复“重新检查”仅处理待开奖记录，历史误判记录无法自动纠正

### v1.3.0 (2026-07-07)

**新功能**
- 号码分析：完整的开奖号码分析页面，包含频率图、遗漏图、走势图、和值跨度走势
- 双色球：福运奖按期手动标记（中3红奖5元）
- 应用图标改为 emerald 绿主题

**改进**
- 号码输入框：单位数自动补零显示（如 5 显示为 05）
- 号码输入框：支持方向键在输入框间导航
- 购买记录：支持批量复制，统一修改日期和期号
- 顶部导航栏：优化排版，解决菜单项过多导致文字换行问题

**Bug 修复**
- 修复：号码分析走势图 tooltip 显示真实号码
- 修复：批量复制购买记录部分失败时无回滚提示
- 修复：号码分析服务按开奖日期排序可能不精确

### v1.2.0 (2026-04-13)

**新功能**
- 竞彩足球：数据源切换为 sporttery 官方 + api-football
- 竞彩足球：内置 130+ 条中英队名映射
- API-Football Key 自服务/全局/内置三级配置

**Bug 修复**
- 修复：第三方接口失效导致抓取失败
- 修复：Docker 镜像抓取赛程失败 (TLS 问题)

### v1.1.2 (2026-03-20)

**改进**
- 定时抓取：启动后立即执行，新增多时段自动抓取

### v1.1.1 (2026-03-15)

**Bug 修复**
- 修复：双色球输入两位数时重复校验误触

### v1.1.0 (2026-03-10)

**新功能**
- 竞彩足球：完整的赛事管理、投注、开奖、盈亏概览
- 定时抓取：每日凌晨自动抓取开奖号码

**Bug 修复**
- 修正大乐透、七乐彩、排列3 奖金表
- 修复复式投注中奖计算逻辑

## 开源协议

MIT License

## 项目地址

- GitHub: https://github.com/TechFunWay/lottery
- Gitee: https://gitee.com/TechFunWay/lottery
- 飞牛应用: http://techfunway.wycto.cn/fnapp/lottery/

## 支持作者

如果彩彩助手帮到了你，欢迎微信扫码请作者喝杯咖啡——金额随意，1 元也是心意：

<p align="center">
  <img src="frontend/public/img/wechat-qr.png" alt="微信收款码" width="240" />
</p>

应用内的赞赏入口（启动弹窗、顶部横幅、支持按钮）随时可用；支持记录按版本号记忆，升级到新版本后会再次提醒。支持完全自愿，不支付不影响任何功能。
