# 绿幕抠像（纯 Go 标准库）

开发阶段的色度键抠像器：色度键 + 边缘收缩 + 回溅抑制，
仅用 Go 语言自带能力（`image/png`、`math` 等标准库）。

## 运行

```sh
go build -o greenkey .
./greenkey            # 输出到 artifacts/，也可 ./greenkey <输出目录>
```

## 输出

- `01_original_greenscreen.png` — 程序化生成的绿幕测试图
  （不均匀灯光、噪点、发丝、边缘绿色回溅）
- `02_matte.png` — 最终 alpha 遮罩
- `03_foreground_despilled.png` — 去溢色后的前景
- `04_background.png` — 光线追踪的三维背景（球体 + 棋盘地面 + 天空）
- `05_composite.png` — 合成结果

## 管线（keyer.go）

1. **局部幕色估计** `localScreen`：对"确定背景"像素做盒式模糊，
   得到逐像素幕色 S(x,y)，适应不均匀灯光。
2. **色度键** `keyField`：归一化绿差值 key = (g - max(r,b)) / (Sg - max(Sr,Sb))。
3. **前景键偏移** `fgKeyOffset`：从不透明核心像素估计前景自身的
   key 偏移并内 inpaint 到边缘，消除饱和前景（如蓝色衣服）的 alpha 偏差。
4. **回溅建模** `alphaFromKey`：把边缘回溅视为幕色的一部分，
   等效背底 S' = (1+SpillK)·S，解析求解 alpha。
5. **薄纱切除** `cutVeil`：纯背景在该模型下会映射到小的非零 alpha
   （薄纱），通过与核心连通的空间一致性检验将其切除，发丝尖端因与
   主体连通而保留。
6. **边缘收缩** `shrinkAlpha`：alpha 电平重映射 + 智能腐蚀
   （对侧邻居检测保护发丝等细结构，只侵蚀贴背景的轮廓边缘）。
7. **回溅抑制** `Despill`：按 S' 反合成恢复前景色
   F = (C - (1-a)S') / a，再以 max/mean 混合限制器抑制残余绿色，
   保持肤色/发色色相，避免灰边。

## 参数（main.go 中 `KeyParams`）

- `Lo/Hi`：alpha 收缩电平；`ErodePx`：腐蚀遍数
- `SpillK`：边缘回溅相对幕色的比例（建模进等效背底）
- `SpillMix`：残余溢色限制器强度
