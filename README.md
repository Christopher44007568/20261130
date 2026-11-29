# Sightfield — 传感器覆盖、视锥与盲区分析

纯 Go 标准库实现，无第三方依赖、无图形 SDK、无外部字体或前端框架。
程序把多台传感器的覆盖范围解算成**地面质量场**，而不是把半透明球体叠在
一起：每个网格取最强传感器的有效质量，墙后的射线被有限高度墙体截断，
因此遮挡阴影、朝向变化和重叠区都能直接读数。

## 运行

```sh
go run .
```

打开 `http://localhost:8080`。指定端口：

```sh
PORT=18080 go run .
# 或
go run . -addr :18080
```

导出静态报告：

```sh
go run . -export artifacts
```

会生成：

- `artifacts/single_sensor.png` — 单传感器视锥、墙体阴影与截面图
- `artifacts/multi_point.png` — 五点布置、最大质量热图、重叠轮廓
- `artifacts/blind_spots.png` — 需求阈值以下的红色斜纹盲区
- `artifacts/coverage_report.json` — 三张图的面积、覆盖率与传感器统计

## 功能对应

- **真实三维视锥**：传感器有安装高度、Yaw、Pitch、水平/垂直 FOV 和有效
  视距。`MakeSensorBasis` 建立相机基，`EvaluateSensor` 用矩形视锥判断点位
  是否可见，并计算距离、离轴和入射角衰减。
- **墙体遮挡不可穿透**：`FirstWallHit` 对每一条“传感器 → 地面点”射线与
  有限高度墙段求交。射线在墙顶以下穿过墙线即被截断；高于墙顶的视线可以
  越墙，墙角会产生真实的楔形阴影。
- **覆盖热度**：覆盖网格以约 0.05 m 单元求解，热图使用双线性采样。
  多传感器时每个单元取 `max(quality)`，不把重叠区域变成不可读的色块；
  白色细线标出两台及以上传感器的重叠边界。
- **朝向影响数值**：Yaw 改变水平视锥，Pitch 改变地面落点和垂直裁剪，
  Range 改变距离衰减。网页上的滑块会重新求解 PNG 和 JSON 指标。
- **盲区图**：低于需求阈值的可覆盖地面显示为红色斜纹，并单独统计
  `blindArea`、`blockedArea` 和重叠面积。

## 交互

- 顶部可在单传感器、多点布置、盲区图之间切换。
- `S1`–`S5` 选择活动传感器；Yaw / Pitch / 视距只改变当前传感器。
- 需求阈值会同步改变覆盖率、盲区图和侧栏读数。
- “完整报告 PNG”导出包含标题、指标和视锥截面的 1500×940 报告。

## 代码结构

- `geometry.go` — 向量、相机基、线段求交。
- `scene.go` — 14 × 9.5 m 房间、内外墙与五台传感器。
- `coverage.go` — 视锥测试、墙体遮挡、质量衰减、网格与统计。
- `canvas.go` / `font.go` / `palette.go` — 2× 超采样光栅器、内置 5×7
  位图字体和感知热力色带。
- `render.go` / `plan.go` / `plan_sensors.go` / `sidebar.go` — 三种报告
  视图、平面图、传感器标记、截面和指标栏。
- `server.go` — `net/http` + `embed`，输出 PNG/JSON 并托管原生网页。
- `web/` — 无依赖的 HTML/CSS/JavaScript 控制面板。

## 验证

```sh
go test ./...
go vet ./...
```

测试覆盖视锥随 Yaw/Pitch 变化、墙后遮挡、越墙可见、墙脚目标区排除、
覆盖率随朝向变化，以及 HTTP PNG/JSON 端点。
