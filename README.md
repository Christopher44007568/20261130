# assemblyview

纯 Go（仅标准库）的装配爆炸图生成器。输入一份装配体 JSON，输出组装前、爆炸后和局部放大三张 SVG，以及可供检查的标签布局 JSON。项目不依赖图形 SDK，也不使用 CGO。

## 运行

```bash
go run ./cmd/assembly-render \
  -in examples/gearbox.json \
  -out out
```

输出：

- [组装前](out/assembled.svg)
- [爆炸后](out/exploded.svg)
- [局部放大](out/detail.svg)
- [布局与归属报告](out/layout.json)

测试：

```bash
go test ./...
```

## 实现要点

- **沿局部轴分离**：每个零件有独立 `axis`、`explode` 和 `rotation`。爆炸位移按零件局部轴计算，再经过零件旋转变换；负距离表示反向分离。
- **引线锚点**：锚点属于稳定的零件 `id`。默认从零件中心朝标签方向与轮廓求交，得到轮廓上的锚点；也可用 `anchor` 指定局部锚点。锚点会随零件旋转和爆炸移动。
- **遮挡退让**：标签在目标零件周围生成多圈、多方向候选框，综合惩罚与零件轮廓、装配轴线、其他标签以及引线穿越的冲突。轴线文字也单独做沿线滑动和法向退让。
- **重复编号**：`number` 只用于显示，允许重复。所有标签、锚点和布局报告都以 `part_id` 绑定，不做编号反查，因此多个相同编号不会串到其他实例。
- **局部放大**：`detail` 在爆炸后的坐标系中定义裁剪窗口，可指定需要标注的零件；窗口中重新执行标签和锚点布局。

SVG 标签同时带有 `data-part-id` 和 `data-part-number`，可直接核对重复编号的真实归属。`layout.json` 还会记录每个标签的锚点、框位置和候选序号。

## 输入格式

```json
{
  "title": "二级齿轮减速器",
  "title_en": "TWO-STAGE GEARBOX",
  "width": 1440,
  "height": 920,
  "detail": {
    "center": { "x": 350, "y": 420 },
    "width": 520,
    "height": 390,
    "parts": ["bearing-left", "gear-out"]
  },
  "parts": [
    {
      "id": "gear-out",
      "number": "4",
      "name": "输出齿轮",
      "center": { "x": 628, "y": 430 },
      "rotation": 0,
      "axis": { "x": -1, "y": 0 },
      "explode": 226,
      "z": 3,
      "shape": {
        "kind": "gear",
        "radius": 74,
        "teeth": 18,
        "tooth_depth": 12,
        "fill": "#b8c9a9",
        "stroke": "#4d6541"
      }
    }
  ],
  "axes": [
    {
      "id": "axis-main",
      "label": "A-A",
      "from_part": "shaft-out",
      "to_part": "gear-out",
      "color": "#c06a43"
    }
  ]
}
```

`shape.kind` 支持 `polygon`、`rect`、`circle` 和 `gear`。装配轴线的端点默认取两个零件的中心，也可以用 `from_local`/`to_local` 指定零件局部坐标。完整示例见 [examples/gearbox.json](examples/gearbox.json)，其中包含三个编号为 `5` 的轴承和四个编号为 `9` 的螺栓。

## 目录

- `cmd/assembly-render`：命令行入口。
- `internal/assembly`：模型校验、几何求交、爆炸变换、标签布局、轴线标注和 SVG 输出。
- `examples/gearbox.json`：复杂装配体示例。
- `out`：示例渲染结果。
