# TerrainViz

纯 Go 标准库实现的高程可视化工具。它把灰阶 DEM 渲染为同时包含坡向色、多方向山体阴影和闭合等高线的地形图，并自动寻找最陡区域生成悬崖放大图。

![主视图](out/terrain.png)

![悬崖局部放大](out/cliff_zoom.png)

## 运行

```bash
go run .
```

默认生成：

- `out/terrain.png`：主地形图，含坡向色、多光源阴影、等高线、高程标注和悬崖取景框。
- `out/cliff_zoom.png`：自动定位的陡崖局部放大图。
- `out/height.png`：16 位灰阶真实高程图，不受光照方向影响。

使用灰阶 PNG 作为输入：

```bash
go run . -dem dem.png -outdir out -interval 50
```

常用参数：

```text
-dem string          输入灰度 PNG；留空使用内置示例地形
-azimuths string     光照方位角列表，如 315,45,180；留空使用默认三光源
-altitude float      -azimuths 各光源的高度角
-interval float      等高距；0 表示按高程范围自动取整
-major-every int     每隔几条绘制一条计曲线，默认 5
-width, -height      主图尺寸
-zoom-width, -zoom-height  悬崖放大图尺寸
-no-legend           隐藏右上角坡向色罗盘
```

例如只改变光照方向、验证真实高程不变：

```bash
go run . -azimuths 225 -outdir out-west
```

两次运行得到的 `height.png` 高程内容一致，只有渲染颜色发生变化。

## 实现要点

- **多方向光照**：每个像素由多个不同方位的漫反射光加权合成；光源只参与颜色计算，网格高程始终保持只读。
- **坡向色**：按最陡下降方向的罗盘方位映射色相（北蓝、东绿、南橙、西紫），平坦区域自动退化为中性灰。右上角罗盘给出色相参考。
- **等高线**：使用 Marching Squares，鞍点通过单元中心值决定连接关系；DEM 四周增加低值虚拟边界，再把线段拓扑拼接成闭合环。平坦台地处在等高线高程时也会沿台地边缘形成闭环。
- **悬崖放大**：对梯度做局部积分平滑，选择最陡的宽区域自动裁剪，并保留相同光照、坡向色和等高线编码。

## 测试

```bash
go test ./...
```

测试覆盖平坦台地闭合、所有等高线首尾闭合、光照不修改高程、坡向色方向、陡崖定位和渲染尺寸。
