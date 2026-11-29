# 20261130

Repository initialized for 20261130.

## 石雕浮雕三联渲染 (relief triptych)

纯 Go 标准库实现，无需额外组件。程序化生成浮雕高度图（莲花、月、云、水波、边框），
用法线增强、高度图阴影行进、轮廓遮罩与防高光反转着色，输出正面 / 左斜射 / 右斜射三联图。

```sh
go build -o relief-gen .
./relief-gen                 # 写出 artifacts/relief_triptych.png
```

可移动掠射灯参数：

- `-el` 侧面板掠射灯仰角（度，默认 22，越低越掠射、影子越长）
- `-az` 两侧灯方位角摆动（度，默认 0 = 正左 / 正右）
- `-fel` / `-faz` 正面板灯光仰角 / 方位角
- `-enh` 法线增强系数（默认 1.6）
- `-depth` 浮雕深度（像素，默认 60）
- `-out` 输出路径
