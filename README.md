# 雕塑摄影测量修复（Go）

针对带缺洞和错位片的摄影测量雕塑网格，提供可审计的保守修补流程。实现只使用 Go 标准库，不依赖 CGO、OpenGL 或第三方包。

## 运行

```bash
go run . -input testdata/drapery.obj -out artifacts/demo
```

不带 `-input` 时优先读取 `testdata/drapery.obj`；文件不存在时会在内存中生成一个带缺洞和错位片的演示网格。

```bash
# 单独撤销一个来源块；多个块用逗号分隔
go run . -input testdata/drapery.obj -out artifacts/demo_undo -undo P02
go run . -input testdata/drapery.obj -out artifacts/demo_undo2 -undo P02,P03

# 撤销全部修复
go run . -input testdata/drapery.obj -out artifacts/demo_raw -undo all

go test ./...
```

## 流程

1. 读取 Wavefront OBJ，保留原始顶点、三角面和 `g` 组来源。
2. 按共享边找连通组件；主体之外、面数很小且间距超过阈值的组件标为错位片并隔离。
3. 在主体面集上找仅被一个面使用的边，串成边界闭环。贴包围盒平面的开边标为 `open_boundary`，不自动填。
4. 对每个孔洞在局部切平面内耳切三角化，只引用该孔洞已有边界顶点。补片不新增、不移动、不平滑任何原始顶点，因此不会改变扫描轮廓，也不会把已有衣褶几何抹平。
5. 每个错位片隔离和每个孔洞补片都拥有独立 `Pxx` 编号、来源组和活动状态，可单独撤销。

## 输出

- `original_scan.obj`：原始扫描，含错位片。
- `repaired.obj`：修复后网格；活动补片使用 `repair_Pxx` 组，隔离片不输出面。
- `original_scan.png`、`repaired.png`：原始与修复后视图。
- `repair_heatmap.png`：仅显示活动补片，蓝色为边界接缝，绿/黄/红表示补片内部跨度。
- `overview.png`：三图总览。
- `boundaries.json`、`components.json`：边界与连通组件诊断。
- `provenance.json`：来源账本、每个补片的顶点/面索引、轮廓与衣褶守卫验证。
- `index.html`：中文可视化审计报告。

`provenance.json` 的 `verification` 会检查原始顶点哈希、原始面列表、补片是否只使用边界顶点、轮廓位移和越界顶点数。默认输出位于 `artifacts/demo`，撤销示例位于 `artifacts/demo_undo`。
