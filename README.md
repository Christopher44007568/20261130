# Curved Curtain Wall Renderer

纯 Go、零外部依赖的曲面幕墙布点与软件渲染示例。

```bash
go run .
go test ./...
```

默认输出：

- `artifacts/01_front.png`：正面立面
- `artifacts/02_oblique.png`：斜视曲面
- `artifacts/03_node_detail.png`：十字节点局部
- `artifacts/grid.json`：节点、网格线、每块玻璃的曲面采样点与接缝尺寸

可用 `go run . -out <dir> -ss 2` 指定输出目录和超采样倍率。

## 实现要点

- 立面由单一解析曲面 `P(u,v)` 定义，竖向为直母线、平面内为连续波浪曲线。
- 横向网格按曲面弧长等分；竖挺中心线、横梁中心线和节点均直接取自 `P(u,v)`。
- 每块玻璃在自身四条接缝内缩 `gap/2`，不会通过缩放整个立面来掩盖缝宽变化。
- 每块玻璃继续细分为曲面片，不只连接四个角点，因此板中也不会离开设计曲面。
- 竖挺与横梁沿各自参数线生成连续金属截面，交点安装圆形连接盘与十字连接件。
- 软件光栅器包含近平面裁剪、透视校正插值、深度缓冲、程序化环境反射和 2x 超采样。

## 文件

- `surface.go`：解析曲面与弧长映射
- `layout.go`：网格线、单板接缝与节点
- `mesh.go`：玻璃、幕墙构件和节点网格
- `render.go`、`camera.go`、`shade.go`：相机、光栅化与材质
- `export.go`：`grid.json` 数据导出
