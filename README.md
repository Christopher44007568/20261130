# 20261130

Repository initialized for 20261130.

## FEA 三联渲染（纯 Go 标准库）

悬臂梁平面应力 CST 有限元求解 + 三联可视化，无第三方依赖。

```sh
go run . -o artifacts/fea_triptych.png          # 自动变形放大倍数
go run . -nx 120 -ny 24 -scale 20 -o out.png    # 自定义网格与放大倍数
```

- `fem.go`：网格生成、刚度组装、雅可比预条件共轭梯度求解、von Mises 应力恢复与节点面积加权插值；受约束自由度位移强制为零，放大变形不改变支座位置。
- `render.go`：光栅化（三角形重心坐标平滑着色）、jet 色标、marching-triangles 等值线。
- `panels.go`：未变形 / 变形（含未变形残影）/ 应力热图三联布局，色标使用真实数值范围。
- `font.go`：内置 5x7 位图字体（标准库无字体渲染）。
