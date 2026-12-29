# Director Studio

本地单人桌面工作台，使用 Go 1.25+、Wails 2.11、React 和 TypeScript。一个章节占一个独立目录。应用负责任务组装、文件监听、人工审核及分镜导出。模型调用在用户选择的软件中进行。

## 首次创作

1. 在偏好设置中按阶段填写创作提示词，或者在章节内单独填写。空提示词会阻止执行和确认。全局模板只在创建时复制。
2. 粘贴一章原文，选择空目录。名称默认取文件夹名。打开旧章节时直接选择包含 `.director/project.json` 的目录。
3. 在右栏检查任务。Codex 使用 `codex://new` 传入本地路径和读取任务文件的短指令，需安装并注册此协议、授权目录并手动发送。同步复制短指令供协议不可用时粘贴。其他应用需先选本机 .app 或 .exe，启动后手动粘贴完整任务。文案可能包含小说正文和本地路径，请检查接收方。
4. AI 写回指定文件后，等待视图更新。也可粘贴文本或 JSON、上传 JPG 或 PNG。保存草稿后可离开，关闭应用前请手动保存。外部内容与草稿冲突时先复制草稿，再刷新比对。
5. 在人物、场景、道具提取页选择导入，指定另一章节目录，点选条目。应用分配新 ID，复制信息及已有标准图，保留来源标记。重名项需手动取舍。空列表使用 `[]`。
6. 依次确认。生图页可逐张生成或导入。人物需要形象照与三视图各一张，场景和道具各一张。点击已有图片可放大。变更上游会要求重新审核下游，保留原文件。
7. 分镜页点选资源插入标签。确认后导出，每个镜头独立保存编号图片、提示词和镜头信息。

## 文件约定

| 内容 | 位置 |
|---|---|
| 章节与进度 | `.director/project.json` |
| 最近提交给软件的任务与部分覆盖前备份 | `.director/tasks/`、`.director/history/` |
| 原文、改文、剧本 | `00-original/original.md`、`01-rewrite/rewrite.md`、`02-script/script.md` |
| 资源清单 | `03-characters/characters.json`、`04-scenes/scenes.json`、`05-props/props.json` |
| 人物图 | `06-portraits/{id}.png`、`06-portraits/{id}-views.png` |
| 场景图、道具图 | `07-locations/{id}.png`、`08-objects/{id}.png` |
| 分镜 | `09-shots/shots.json` |
| 导出 | `exports/{timestamp}/001/` 等 |

资源数组条目为 `{"id":"hero","name":"Lin","description":"Black coat"}`。分镜数组条目为 `{"id":"shot-001","seconds":5,"frame":"Close-up","prompt":"@{hero} turns around"}`。引用三视图用 `@{hero:views}`。同一标签复用首次出现的编号。图片阶段的同名 JSON 文件为确认标记。

本机设置保存在系统用户配置目录的 DirectorStudio 文件夹。迁移章节时连同隐藏目录一起复制，并在目标电脑重新配置本机软件。图片变更检测依赖大小与修改时间，迁移可能要求重新确认。外部软件直接覆盖或删除的文件无法保证可恢复。

## 开发与打包

使用 Node 22.12+ 和 Go 1.25+。安装 Wails CLI 的命令为 `go install github.com/wailsapp/wails/v2/cmd/wails@v2.11.0`，将 Go bin 目录加入 PATH。前端依赖可用 `npm --prefix frontend ci --ignore-scripts` 安装。

- 前端类型检查用 `npm --prefix frontend run typecheck`。
- 本地逻辑测试用 `go test .`。
- 桌面开发模式用 `wails dev`，会启动本地服务。
- macOS 需要 Xcode 命令行工具。用 `bash scripts/package-mac.sh` 生成通用 DMG。
- Windows x64 需要 WebView2 和 NSIS。用 `powershell -File scripts/package-windows.ps1` 生成安装包。

各打包脚本在对应系统执行，会清理之前的 build/bin 产物。脚本不包括证书签名、公证和应用商店发布。当前未完成双端运行验证。
