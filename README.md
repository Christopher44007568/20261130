# Slateboard

用 Go 标准库生成带场记信息的三张 1600×900 PNG：

- `artifacts/01_slate_start.png`：开始板
- `artifacts/02_shooting.png`：拍摄中
- `artifacts/03_playback.png`：回放

## 使用

```bash
go run . -metadata metadata/A014_C003.json -out artifacts
go test ./...
```

`metadata/A014_C003.json` 是唯一元数据源。渲染器从同一份剪辑数据读取
场景、镜头、条次、起始时码、帧率和总帧数；PNG 内的 `tEXt` 字段与
`artifacts/render_manifest.json` 均由该数据生成。

## 约束

- 帧号是相对源剪辑起点的偏移，起始时码为 `01:00:00;00` 时，绝对帧为
  `107892`；开始板、拍摄中、回放分别为第 `0`、`360`、`540` 帧。
- 29.97 DF 时码使用分号，并同时显示 `DF` 标记和 `DROP-FRAME` 说明。
- 三张图共用 `SHOT 2B` 和 `SCENE 14`，回放叠加直接读取当前剪辑的
  `shot`，不复用其他镜头状态。
- 仅导入 Go 标准库，无第三方依赖。
