# VF Monitor — 虚拟制作跟焦监视器

纯 Go 标准库实现的虚拟制作监视器。页面同时显示无叠加的原始画面与监看画面，
监看画面包含画幅边框、画幅遮罩、动作/字幕安全框、三分线、中心点、镜头焦距和
跟焦距离标尺，并可导出当前监看画面或原始画面为 PNG。

```sh
go run .
# 打开 http://127.0.0.1:8080
```

## 功能

- **原始画面**：干净的主画面，不含任何 UI 或监看标记。
- **安全框**：动作安全区 90%，字幕安全区 80%，按画幅框居中缩放。
- **画幅遮罩**：支持 16:9、2.39:1、4:3、1:1、9:16 和自定义比例。
  边框始终严格保持所选比例，画面素材本身不拉伸、不重采样。
- **焦点标尺**：倒数距离刻度，包含近距、中景、远景与无限远；实时显示跟焦距离、
  当前镜头焦距和景深范围。
- **镜头切换**：焦距由镜头档案唯一决定。切换 `PRIME 32 / 50 / 85` 时，前端、
  PNG 标注和导出参数都会载入新镜头焦距，绝不会沿用上一颗镜头的值。
- **素材替换**：可载入本地 PNG/JPEG 作为源画面，也可恢复内置测试场景。
- **PNG 导出**：服务端直接栅格化，截图与预览使用完全相同的参数和绘制代码。

## 示例帧

```sh
go run . -demo -out artifacts/demo
```

输出四张 1280×720 示例图：原始画面、2.39:1 监看画面、16:9 监看画面和最终截图。

## HTTP 接口

```text
GET /api/config
GET /api/frame?mode=monitor&lens=prime50&aspect=2.39:1&focus=3
GET /api/export?mode=monitor&lens=prime85&aspect=16:9&focus=0.35
GET /api/export?mode=original
POST /api/source          multipart 字段 file（PNG/JPEG）
DELETE /api/source        恢复内置画面
```

常用参数：`lens`、`aspect`、`focus`（米或 `inf`）、`safe`、`thirds`、`center`、
`mask`、`w`、`h`。`mode=monitor` 返回带监看叠加的画面，`mode=original`
返回原始画面。

## 实现要点

- `internal/monitor/geometry.go`：`FitAspect` / `FrameRect` 保持边框比例并居中；
  `SafeRect` 生成 90% / 80% 安全区；`FocusScale` 使用倒数距离映射。
- `internal/monitor/guide.go`：画幅角标、安全框、三分线、中心点、镜头信息和
  焦点标尺；景深由焦距、光圈与全画幅弥散圆计算。
- `internal/monitor/render.go`：同一底层画面分别渲染原始输出与监看叠加输出。
- `internal/monitor/scene.go`：内置测试画面的软件渲染器。
- `internal/monitor/font.go`：内置 5×7 位图字体，导出 PNG 不依赖系统字体。
- `server.go`：HTTP API、预览/导出、上传与内存素材状态。
- `web/`：无外部前端依赖的控制台页面。

## 验证

```sh
go test ./...
go vet ./...
```

测试覆盖画幅比例与安全区几何、焦点刻度、景深、遮罩、原始/监看输出差异、
HTTP 导出响应、素材上传，以及切换镜头后焦距来自新镜头而非旧值。
