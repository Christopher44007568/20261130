# 保温管道剖切渲染（纯 Go，无图形 SDK）

仅用 Go 标准库生成 SVG 工程图，实现保温层剖开后的多层表达：

- 多层同心几何：内部介质 / 管壁 / 保温层三层严格嵌套（`pipe.go`）
- 剖切填充：切面底色 + 45° 剖面线，剖面线由 Go 计算裁剪，不依赖 SVG pattern（`hatch.go`）
- 材质编号：①②③④ 引线标注 + 图例，切面颜色与图例共用同一数据源 `cutFill`（`material.go`）
- 三张视图：完整管段纵剖（阶梯剖切）、剖面 A-A、局部接头（阀门）（`view_*.go`）
- 保温层不穿入阀门：`InsulationSegments` 在阀体两侧各留 `ValveGap` 间隙，并有测试保证

## 运行

```sh
go run .        # 生成 out/section.svg out/longitudinal.svg out/joint.svg
go test ./...   # 几何与颜色一致性测试
```
