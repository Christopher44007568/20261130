# 屋顶花园积水可视化

纯 Go 程序化渲染的屋顶花园水文研究图。输入为植被、铺装、砾石、排水沟与女儿墙组成的 34 × 24.5 m 屋顶平面，输出晴天、小雨、暴雨三张 PNG。

## 输出

- `artifacts/sunny.png`：晴天基准，积水深度 0 mm。
- `artifacts/light.png`：18 mm/h 小雨，35 分钟事件。
- `artifacts/heavy.png`：144 mm/h 暴雨，35 分钟事件。
- `artifacts/report.json`、`artifacts/summary.txt`：最大水深、湿面积、外排量和水体边界校核结果。

三张图统一包含 12 mm 等高线、下坡流向箭头、表面粗糙度、植被阴影、排水沟和积水色阶。剖面图显示女儿墙、屋顶坡面和最大积水包络。

## 运行

```bash
go run ./cmd/roofgarden -out artifacts
go test ./...
```

或：

```bash
make render
make test
```

## 模型

- 世界坐标 34 × 24.5 m，0.1 m 规则网格，共 83,300 个单元。
- 高程由排水沟位置、屋面横坡、微地形和局部下沉洼地叠加生成；图中以 12 mm 等高线与晕渲显示。
- 地表分为铺装、种植、砾石、排水沟四类，Manning 粗糙度分别为 0.56、0.88、0.80、0.22，并参与下坡流量分配。
- 水文层使用二维逐格汇流：降雨按材质径流系数进入地表，按水力坡度和粗糙度向低处输移，排水沟及出口汇出，35 分钟事件结束后渲染水深。
- 积水颜色从浅青到深蓝表示 0–40+ mm；显示前进行两次 3×3 平滑，避免网格噪声。剖面使用各列最大水深包络。

## 约束校核

- 水体只在女儿墙内缘以内生成；`TestOverlayWaterIsClippedToInnerParapet` 与运行报告中的 `waterContainedByParapet` 均做边界检查。
- 植被阴影对排水沟及两侧 0.28 m 范围做排除，流向箭头在水层之上绘制；`TestVegetationShadowAvoidsDrainageDirections` 覆盖该约束。
- 渲染色板、图例、矢量箭头和文字均由 Go 绘制，不接图形 SDK、GPU 或外部绘图程序。

## 代码

- `internal/garden/layout.go`：屋顶、植被、铺装、排水沟、女儿墙与阴影避让几何。
- `internal/garden/hydro.go`：高程场、粗糙度、降雨汇流和边界条件。
- `internal/render/plan.go`：材质纹理、等高线、积水覆盖层。
- `internal/render/sheet.go`、`sidebar.go`、`section.go`：三图版式、图例、读数和剖面。
- `internal/render/fonts/`：随二进制嵌入的字体子集。
