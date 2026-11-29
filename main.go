package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mri-scroll/internal/mri"
	"mri-scroll/internal/server"
)

func main() {
	var (
		input    = flag.String("input", "", "包含 PNG/JPEG 切片（可选 series.json）的目录；留空使用合成序列")
		outDir   = flag.String("out", "generated", "渲染结果输出目录")
		addr     = flag.String("addr", "127.0.0.1:8080", "HTTP 监听地址")
		spacing  = flag.Float64("spacing", 5, "无元数据时的层间距 (mm)")
		startZ   = flag.Float64("z0", 0, "无元数据时首层 z 坐标 (mm)")
		size     = flag.Int("size", 288, "合成序列图像边长")
		slices   = flag.Int("slices", 29, "合成序列切片数")
		noServer = flag.Bool("no-server", false, "仅渲染文件，不启动 HTTP 服务")
	)
	flag.Parse()

	var series mri.Series
	var err error
	if *input == "" {
		series = mri.GeneratePhantom(*size, *slices)
		log.Printf("已生成合成序列: %d 层, %dx%d", len(series.Slices), series.Width, series.Height)
	} else {
		series, err = mri.LoadSeries(*input, mri.LoadOptions{
			StartZMM:  *startZ,
			SpacingMM: *spacing,
		})
		if err != nil {
			log.Fatalf("加载序列失败: %v", err)
		}
		log.Printf("已加载 %s: %d 层, %dx%d", series.Title, len(series.Slices), series.Width, series.Height)
	}

	processed, err := mri.Process(series)
	if err != nil {
		log.Fatalf("处理序列失败: %v", err)
	}
	manifest, err := mri.WriteOutput(processed, *outDir)
	if err != nil {
		log.Fatalf("写出结果失败: %v", err)
	}
	log.Printf("已写出 %d 组原始/校正/误差图到 %s (平均校正误差 %.4f)",
		len(manifest.Slices), *outDir, manifest.MeanError)
	if *noServer {
		fmt.Printf("manifest: %s/manifest.json\n", *outDir)
		return
	}

	srv := server.New(processed, manifest, *outDir)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		fmt.Println("\n正在退出…")
		os.Exit(0)
	}()
	log.Printf("MRI 卷帘浏览器: http://%s", *addr)
	if err := server.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}
