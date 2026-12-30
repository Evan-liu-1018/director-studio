<p align="center">
  <img src="./build/appicon.png" width="112" alt="Director Studio" />
</p>

<h1 align="center">Director Studio</h1>

<p align="center"><strong>从一章小说到一组分镜，把剧本、参考图和每个镜头的提示词整理在一起。</strong></p>

<p align="center">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows-2f2f2f" alt="macOS / Windows" />
  <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25" />
  <img src="https://img.shields.io/badge/Wails-2.11-DF0000" alt="Wails 2" />
  <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=000000" alt="React 19" />
  <img src="https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white" alt="TypeScript 5.9" />
  <a href="https://github.com/Evan-liu-1018/director-studio/releases/latest"><img src="https://img.shields.io/github/v/release/Evan-liu-1018/director-studio?label=release" alt="GitHub release" /></a>
</p>

<p align="center">
  <a href="#下载与安装">下载安装</a> ·
  <a href="#界面预览">界面预览</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#创作流程">创作流程</a> ·
  <a href="#搭配-ai-软件">搭配 AI 软件</a> ·
  <a href="#分镜导出">分镜导出</a> ·
  <a href="#本地数据与备份">本地数据与备份</a> ·
  <a href="#开发与打包">开发与打包</a> ·
  <a href="#项目结构">项目结构</a>
</p>

<p align="center">
  <img src="./docs/demo/cover.png" alt="Director Studio" width="880" />
</p>

Director Studio 是为小说改编、漫剧和短视频创作者设计的本地桌面工作台。你可以用熟悉的 AI 软件改写原文、拆解剧本、生成参考图，再回到工作台逐步审稿，决定哪些内容进入下一阶段。

同一个人物在十个镜头里出现，只需在本章准备一套参考图。写分镜时点选人物，导出时每个镜头都会带上它实际用到的图片，连同编号对应的提示词一起保存。

- **本地优先。** 工作区、章节、图片和导出结果都保存在你选定的本机目录，偏好另存于系统用户配置目录。
- **审稿式流程。** 每个阶段确认后才进入下一步；上游改动后，下游文件保留，相关阶段需要重新审核。
- **资源复用。** 人物、场景、道具以资源卡片管理，跨章可导入副本，分镜里按 ID 引用。
- **按需导出。** 只检查镜头真正引用的图片，按首次引用顺序编号，一个镜头一个文件夹。

## 界面预览

<p align="center">
  <img src="./docs/demo/home.png" alt="首页" width="880" />
</p>
<p align="center"><sub>首页 · 工作区、最近打开与新建章节</sub></p>

<p align="center">
  <img src="./docs/demo/studio-rewrite.png" alt="01 小说改文" width="880" />
</p>
<p align="center"><sub>01 小说改文 · 左侧阶段进度 / 中间审稿编辑 / 右侧 AI 创作</sub></p>

<p align="center">
  <img src="./docs/demo/studio-characters.png" alt="03 人物提取" width="880" />
</p>
<p align="center"><sub>03 人物提取 · 资源卡片与提示词</sub></p>

<p align="center">
  <img src="./docs/demo/shots.png" alt="09 剧本分镜" width="880" />
</p>
<p align="center"><sub>09 剧本分镜 · 逐镜编辑与资源引用</sub></p>

## 下载与安装

安装包发布在 [GitHub Releases](https://github.com/Evan-liu-1018/director-studio/releases/latest)，按平台下载对应文件即可，无需安装 Go 或 Node.js 环境。

| 平台 | 安装包 | 说明 |
| --- | --- | --- |
| macOS | 通用 DMG（Apple 芯片 / Intel） | 临时签名、未经 Apple 公证；首次打开如被系统拦截，到「系统设置 → 隐私与安全性」中允许 |
| Windows | x64 便携 EXE | 双击即可运行，需要系统已安装 WebView2 |

> [!TIP]
> 想从源码运行或自行打包，见[开发与打包](#开发与打包)。

## 快速开始

1. **选择创作目录。** 首次打开时选一个本机文件夹，之后所有工作区、章节和导出文件都放在这里。
2. **为小说新建工作区。** 例如《雨夜来信》。粘贴第一章原文，点击「创建章节」。名称留空会自动使用「第1章」「第2章」等名称，接着工作区使用过的最大数字章号递增，自定义标题不占号。
3. **写下改编要求。** 在右侧「AI 创作」填写本章提示词，或到「偏好设置」保存各阶段的默认值。可以只配置「小说改文」，用到下一阶段时再补充。
4. **预览并发送。** 点击「预览任务」检查原文、要求和输出格式。打开选定的 AI 软件，确认内容后手动发送。
5. **审核章节准备内容。** 原文、改文和剧本可点击「确认并继续」。人物、场景和道具提取后，点击「确认清单」并自行选择下一项。

第一次尝试「小说改文」时，可以先用这段提示词。

> 保留原文的叙述视角、人物关系和事件顺序。用动作和对话表现紧张感，删去重复解释。结尾停在主角作出决定的那一刻，不新增情节。

工作台会自动附上输入资料。需要控制资料在提示词中的位置时，插入 `{{输入文案}}` 即可。

> [!TIP]
> 常用的改编要求建议写进「偏好设置 → 阶段默认设置」。本章提示词为空时会沿用默认值，不用每章重写。

## 创作流程

左侧「章节准备」的进度只统计 01–05。「创作工作台」显示图片数量、镜头数和时长，可随时返回编辑，无需确认。

```mermaid
flowchart LR
  S["00 章节原文"] --> A["01 小说改文"] --> B["02 改编剧本"]
  B --> C["03 人物提取"]
  B --> D["04 场景提取"]
  B --> E["05 道具提取"]
  C --> F["06 人物形象"]
  D --> G["07 场景生图"]
  E --> H["08 道具生图"]
  C --> I["09 剧本分镜"]
  D --> I
  E --> I
  I --> X["导出分镜包"]
```

主线：`00 → 01 → 02 → {03, 04, 05} → {06, 07, 08} → 09 → 导出`。

| 阶段 | 创作内容 | 核对重点 |
| --- | --- | --- |
| 00 · 章节原文 | 创建章节时粘贴原文（阶段内只读） | 分章与文本完整 |
| 01 · 小说改文 | 将原文改写为适合讲述的文案 | 主线、节奏和叙述视角 |
| 02 · 改编剧本 | 将文案拆成场次、动作与对白 | 场次衔接和人物动机 |
| 03 · 人物提取 | 把剧本里的人物整理成资源卡片 | 同一人物是否重复 |
| 04 · 场景提取 | 把剧本里的地点整理成资源卡片 | 关键场景是否遗漏 |
| 05 · 道具提取 | 把剧本里的关键物件整理成资源卡片 | 关键物件是否遗漏 |
| 06 · 人物形象 | 为人物准备形象照和三视图 | 外观与画风是否连贯 |
| 07 · 场景生图 | 为场景各准备一张参考图 | 构图与光影是否连贯 |
| 08 · 道具生图 | 为道具各准备一张参考图 | 材质与结构是否连贯 |
| 09 · 剧本分镜 | 逐镜填写时长、画面与提示词，引用所需资源 | 每个镜头的描述与参考图是否匹配 |

确认改编剧本后，人物、场景、道具可按任意顺序提取。确认一份清单就能开始对应的生图，三份清单都确认后即可制作分镜，无需等图片完成。修改一份清单后，重新确认该清单即可继续使用对应的生图工具和分镜，其他清单的进度保留。

**确认记录的是内容哈希。** 内容变了就要重新确认，因此上游一改，下游就要重审；但下游已经写好的文件不会被清空，你可以回头逐个决定保留哪些。

**回头修改也可以。** 修改已确认的上游内容后，后续文件会保留，相关阶段需要重新审核。例如，剧本删去了一场雨戏，你可以回头检查场景、雨伞和分镜，再决定哪些素材继续使用。

## 阶段详解

生图与跨章复用是这条流程里规则最细的部分，其余阶段都是编辑内容、确认、继续。

### 人物形象与三视图

在「偏好设置 → 阶段默认设置 → 06 人物形象」分别填写「人物形象图提示词」和「三视图提示词」，也可在章节右侧单独修改。人物清单来自第 03 阶段，第一项用于生成单人形象图。

单独生成三视图前，先生成或导入该人物的形象图。批量任务会要求先生成形象图，再按文件路径逐人参考，生成正、侧、背三视图。外部应用无法读取本地文件时，请手动附上对应形象图。

人物的代称记录在 `aliases`，形象图使用从“3D动漫风格”开始的 `description`。同一人物不同时期各用一条记录，名称注明时期，ID 独立。生成三视图和引用分镜时选择对应时期。

### 场景与道具生图

第 07 阶段使用场景的完整描述。第 05 阶段用 `description` 记录道具别名、出处和设定，用 `prompt3D` 保存纯白背景的 3D 动漫绘图提示词，`prompt3D` 为必填项。第 08 阶段只使用道具名称和 `prompt3D` 生图。

这两个阶段都会在素材后附上可编辑的生图指令。单图任务只包含所选条目，批量任务逐项列出提示词与输出路径。

### 跨章复用资源

第二章再次出现第一章的咖啡馆时，在「场景提取」点击「导入」，选择第一章的文件夹，再点选咖啡馆。工作台会复制描述、自定义字段和已有参考图，分配新 ID，并记录来源。修改第二章的副本不会改动第一章。

资源已有图片或被分镜引用时，工作台会保护它的 ID。需要改名时，可以直接修改卡片上的显示名称。

## 搭配 AI 软件

Director Studio 负责整理任务、读取结果和导出文件。模型运行在你选择的软件或其服务中。macOS 和 Windows 都可以在「偏好设置」重新检测本机软件，或手动选择应用（macOS 选 `.app`，Windows 选 `.exe`）。

| 软件 | 点击打开后 |
| --- | --- |
| **Codex** | 请求在章节目录新建对话，预填一条读取任务文件的短指令。首次使用可能需要授权访问该目录。协议不可用时，手动打开章节目录并粘贴已复制的短指令。 |
| **豆包** | 复制完整任务并打开豆包，在对话框中粘贴后手动发送。 |
| **WorkBuddy** | macOS 上仅当应用为 WorkBuddy.app 且声明了 `workbuddy://` 协议、Windows 上仅当系统注册的 `workbuddy://` 处理程序指向该应用时，尝试在章节目录新建对话并预填一条读取任务文件的短指令，需确认后手动发送。无法预填时，点击「复制并打开 WorkBuddy」，再到新对话中粘贴完整任务。 |
| **其他应用** | 复制完整任务并打开应用，手动新建会话、粘贴并发送。 |

- **执行软件**默认跟随阶段偏好。保存偏好后，当前页面立即更新。为本章单独选择软件并保存后，可随时点击「跟随默认」恢复同步。
- **提示词**在本章为空时沿用默认值。保存阶段配置或执行任务后，本章会保留当时的提示词，后续修改默认值不会覆盖它。

> [!NOTE]
> 作品文件保存在本机。交给外部应用的任务可能包含小说正文、本地路径和创作要求。发送前请检查接收应用和任务内容。

## 分镜导出

假设一个镜头需要主角和咖啡馆两张参考图。在分镜编辑器点选资源后，提示词可以写成这样。

```text
中景，@{lin} 站在 @{cafe} 的玻璃门前。镜头缓慢推进，@{lin} 收起雨伞。
```

在「09 剧本分镜」中点击「保存分镜」可保存未完成的内容。点击「导出分镜包」时会检查镜头和引用的 PNG 图片，未引用的图片无需生成。工作台按每个镜头内的首次引用顺序编号，重复出现的主角仍然对应第一张图。导出的 `prompt.txt` 内容如下。

```text
中景，@图片1 站在 @图片2 的玻璃门前。镜头缓慢推进，@图片1 收起雨伞。
```

提示词中带「资源引用」字样的那一行会附上资源名称，与「导出顺序」显示的名称一致，复制编号提示词与导出的 `prompt.txt` 都形如：

```text
资源引用（按出场顺序）：@图片1：林岚 · 28岁、@图片2：雨夜咖啡馆
```

其余行仍只保留编号。

每次导出会新建一个时间戳目录。把单个镜头文件夹中的图片按顺序上传到视频生成工具，再粘贴提示词即可。

```text
雨夜来信/
└── 第1章/
    └── exports/
        └── <时间戳>/
            ├── shots.json       全章分镜
            ├── 001/
            │   ├── 01.png       主角
            │   ├── 02.png       咖啡馆
            │   ├── prompt.txt   已编号的提示词
            │   └── shot.json    镜头信息和引用路径
            └── 002/
                └── …
```

> [!TIP]
> 一个镜头里可以混用人物形象图和三视图：`@{lin}` 引用形象照，`@{lin:views}` 引用三视图，编号按首次出现的顺序生成。

## 本地数据与备份

- **恢复草稿**。进入章节后，停止输入约 2 秒会将当前阶段的修改临时存入 `.director/recovery.json`。重新打开章节时可选择恢复。若磁盘内容已变，请先复制草稿再刷新。
- **前序变更**。可以保存正在编辑的文字草稿，重新确认前序阶段后才能继续执行。
- **资源保护**。已确认的清单保存在 `.director/approved-阶段号.json`。外部修改丢失已关联的 ID 时，点击「载入上次清单」，核对后保存。
- **清理历史文件**。在章节左侧查看本章备份占用，确认后永久清理。任务文件默认保留，勾选清理前请先结束外部任务。
- **偏好损坏**。启动时可备份并重置损坏的配置，再选择原创作目录。应用再次启动会唤起已有窗口。
- **重命名**会同步修改工作区或章节的文件夹名。已发出的任务仍引用旧路径，请等外部任务结束后再改名。
- **删除工作区**时，点击小说名称旁的垃圾桶，核对路径和章节数后确认。工作区顶层有额外文件或章节结构异常时，软件会停止删除。整个工作区及其中所有文件会移入系统回收站，相关最近记录也会移除。
- **移除最近记录**会保留章节。选择删除文件时，整个章节文件夹会移入回收站，包括导出结果和你自行放入的文件。
- **切换创作目录**可从首页左下角操作。原文件保留在原位置，最近记录会清空。
- **备份**时请复制整个创作目录，包括隐藏的 `.director-workspace` 和 `.director/`。本机偏好另存于系统用户配置目录下的 `DirectorStudio/settings.json`。历史目录只保存部分覆盖前的副本，建议单独备份重要作品。

<details>
<summary>查看章节文件结构与 JSON 示例</summary>

| 内容 | 位置 |
|---|---|
| 章节与进度 | `.director/project.json` |
| 每次执行的独立任务文件与部分覆盖前备份 | `.director/tasks/`、`.director/history/` |
| 原文、改文、剧本 | `00-original/original.md`、`01-rewrite/rewrite.md`、`02-script/script.md` |
| 资源清单 | `03-characters/characters.json`、`04-scenes/scenes.json`、`05-props/props.json` |
| 人物图 | `06-portraits/{id}.png`、`06-portraits/{id}-views.png` |
| 场景图、道具图 | `07-locations/{id}.png`、`08-objects/{id}.png` |
| 分镜 | `09-shots/shots.json` |
| 导出 | `exports/{timestamp}/001/` 等 |

资源清单使用 JSON 数组。没有条目时填写 `[]`。

```json
[
  {"id": "lin", "name": "林岚 · 28岁", "aliases":"小岚", "description": "3D动漫风格，短发，穿深灰色风衣"}
]
```

分镜同样使用数组。用 `@{lin}` 引用形象照，`@{lin:views}` 引用三视图。

```json
[
  {"id": "shot-001", "seconds": 5, "frame": "中景，缓慢推进", "prompt": "@{lin} 收起雨伞。"}
]
```

生图工具直接读取对应目录下的 PNG 文件。点击移除按钮并确认后，图片移入本章历史目录，清单和分镜引用保留。

</details>

## 开发与打包

桌面端使用 Go、Wails 2、React 和 TypeScript。准备 Go 1.25+ 和 Node.js 22.12+，将 Go 的 bin 目录加入 `PATH`，在仓库根目录运行以下命令。

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.11.0
npm --prefix frontend ci --ignore-scripts
wails dev
```

### 一键打包

在 Mac 上安装上述工具和 Xcode 命令行工具后，打开 `scripts` 文件夹，双击对应脚本。成功后 Finder 会选中 `build/bin` 中带时间戳的新文件，旧包会保留。

| 双击运行 | 生成文件 |
| --- | --- |
| [package-mac.command](scripts/package-mac.command) | macOS 通用 DMG，支持 Apple 芯片和 Intel |
| [package-windows.command](scripts/package-windows.command) | Windows x64 便携 EXE，双击即可运行，需要 WebView2 |

终端也可执行 `./scripts/package-mac.command` 或 `./scripts/package-windows.command`。构建使用独立临时目录，首次运行需要联网下载依赖。

需要 Windows 安装向导时，在装有 NSIS 的 Windows 上运行 `powershell -File scripts/package-windows.ps1`。Mac 版仅使用临时签名，未经 Apple 公证。Windows 版没有代码签名。

### 质量检查

| 命令 | 作用 |
| --- | --- |
| `npm --prefix frontend run typecheck` | 前端类型检查 |
| `npm --prefix frontend run lint` | ESLint 检查 |
| `npm --prefix frontend run format` | Prettier 格式化 |
| `npm --prefix frontend run format:check` | Prettier 只校验不修改 |
| `go test .` | Go 阶段流程与校验逻辑测试 |
| `gofmt -l .` | Go 格式检查，无输出即通过 |
| `golangci-lint run` | Go 静态检查，配置见 `.golangci.yml` |
| `go vet ./...` | Go 官方静态检查 |

`golangci-lint` 未安装时先执行 `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`。

## 项目结构

根目录的 Go 文件按职责拆分，`frontend/src` 按界面区域组织，`scripts/` 是打包脚本，`build/` 存放应用图标与打包输出。

| 文件 | 职责 |
| --- | --- |
| `main.go` | 应用入口、偏好读写、启动自检与关闭前未保存检查 |
| `project.go` | 阶段状态机、章节创建与打开、保存和下游失效 |
| `assets.go` | 资源清单校验、图片读取与上传、分镜导出 |
| `library.go` | 工作区与章节目录、章号递增、重命名与删除 |
| `launch.go` | 唤起外部 AI 软件、复制任务、WorkBuddy 预填链接 |
| `storage.go` | 草稿恢复与章节历史清理 |
| `recent.go` | 最近记录与移入回收站 |
| `discover.go`、`apps_unix.go`、`apps_windows.go` | 本机应用探测与各平台协议唤起 |
| `workflow_test.go` | 阶段流程与校验的 Go 测试 |

```text
frontend/src/
├── main.tsx          入口
├── Home.tsx          首页与工作区列表
├── Config.tsx        偏好设置弹窗
├── Studio.tsx        创作工作台
├── Editor.tsx        原文与资源清单编辑区
├── ShotList.tsx      分镜卡片
├── Inspector.tsx     右侧「AI 创作」栏
├── StageNav.tsx      左侧阶段栏
├── StudioModals.tsx  恢复草稿、导入等弹窗
├── model.ts          类型定义与通用工具
├── task.ts           任务文本生成
├── jsonList.ts       清单数组编辑
├── style.css         全局样式
└── Dropdown.tsx / Modal.tsx / Picture.tsx   基础组件
```
