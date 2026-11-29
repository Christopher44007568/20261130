# polarviz

零外部依赖的 Go 地图投影渲染演示：从等距柱状（equirectangular）切换到
极地方位立体投影（azimuthal stereographic）时，海岸线与经纬网不再撕裂。

## 运行

```sh
go run .            # 输出到 ./out
go run . /tmp/maps  # 指定输出目录
go test ./...
```

生成三张 PNG（仅使用标准库 image/png 编码）：

- global_equirectangular.png — 全球等距柱状对照视图
- arctic_stereographic.png — 北极方位立体投影
- antarctic_stereographic.png — 南极方位立体投影

## 关键技术点

- 投影变换（project.go）：Equirectangular 与 PolarStereo 实现统一的
  Projection 接口；极点在立体投影下精确映射到图心（半径为 0）。
- 边界回退：ClipPolyline 对越出投影有效域的折线沿地理线段二分回退到
  边界纬圈；ClipPolygonLat 对填充多边形做纬度半平面裁剪。
- 经纬网（graticule.go）：经线一直采样到正负 90 度，所有经线在极点
  收敛于一点。
- 日期变更线（geo.go）：大圆航线用球面 slerp 采样，
  SplitAntimeridian 在正负 180 度处切段，全球视图中以 360 度平移副本
  渲染，航线绝不横穿整张图。
- 海岸线数据（data.go）：手工简化的世界海岸线直接内置于源码，
  南极洲环采用 0 到 360 连续经度，跨变更线无跳变。
