# 博物馆场景多层复原（Go 标准库）

把博物馆场景拆成三个独立深度平面，分别程序化绘制后按相机视差与景深重新合成：

- 远景壁画 `z=10`：描金画框 + 山水壁画（天空、水面、群山、亭台、松树、太阳）
- 中景建筑 `z=5.5`：柱廊 + 檐部 + 弧形山花 + 透视地面，中央留大开口
- 前景器物 `z=2`：瓷瓶 + 石质展座 + 软阴影 + 隔离绳栏

仅依赖 Go 标准库（`image/png`、`image/gif` 等），不安装任何第三方组件。

## 运行

```bash
go run ./cmd/museum artifacts
```

参数为输出目录，缺省为 `artifacts`。运行测试：

```bash
go test ./...
```

## 产物

- `layer_background.png` / `layer_middle.png` / `layer_foreground.png`：带 alpha 的独立层
- `composition_focus_background|middle|foreground.png`：三个焦平面的完整构图
- `layer_breakdown.png`：2×2 分层拆解（棋盘格表示透明）
- `parallax_preview.gif`：相机往返平移的 24 帧视差动画（480×300）
- `parallax_strip.png`：视差关键帧静态联系表
- `selfcheck.txt`：五项结构不变量自检报告
- `index.html`：纯静态交互预览，鼠标横向移动产生视差，按钮切换景深焦点

## 关键设计

- 深度与视差：每层离屏画布横向预留 `ParallaxPadX=360px` 余量，位移
  `offset = 64/z * cameraX`，与 `1/z` 成正比；相机只沿 x 轴移动，近层位移最大、
  远层最小，相对前后顺序在任意帧恒定，且最大位移不超过余量（不露空边）。
- 遮挡：层按 远→近 固定 source-over 合成，柱廊中央开口保证壁画不被贴片遮死。
- 景深：焦平面模糊半径为 0，其余层按 `|z-focus|` 做可分离盒模糊；模糊在预乘
  alpha 空间进行，避免半透明边缘出现脏色。
- GIF 量化：自带中位切分量化器生成最多 256 色调色板，适配标准库 `image/gif`。
- 锐度自检在“每层自身不透明区域内”统计 Sobel 边缘能量，避免稀疏前景被大面积
  背景稀释（这是参考实现自检误判的根因）。

## 代码结构

- `museum/`：渲染库（图元、三层绘制、模糊、合成、量化、视差、自检、字体）
- `cmd/museum/`：命令行入口，负责编码输出全部产物
- `museum/scene_test.go`：锁定视差、景深、覆盖率、遮挡顺序与视差余量的单元测试
