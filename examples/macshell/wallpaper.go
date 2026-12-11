package main

// 桌面壁纸：优先级为 命令行指定 > 系统壁纸 > 内置渐变。
// 解码用标准库 image，缩放用区域平均抑制摩尔纹。

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

// ---------------------------------------------------------------- 壁纸

// decodeWallpaper 解码图片并按 cover 方式缩放到 tw×th 的 RGBA。
func decodeWallpaper(path string, tw, th int) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	src := toRGBA(img)
	return coverScale(src, tw, th)
}

// toRGBA 把任意图像统一为 *image.RGBA。
func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

// coverScale 等比缩放铺满目标尺寸（不裁剪的 fill 模式，简单拉伸即可接受）。
func coverScale(src *image.RGBA, tw, th int) []byte {
	if src == nil || tw <= 0 || th <= 0 {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, tw, th))
	sx := float64(src.Bounds().Dx()) / float64(tw)
	sy := float64(src.Bounds().Dy()) / float64(th)
	for y := 0; y < th; y++ {
		sy0 := int(float64(y) * sy)
		sy1 := int(float64(y+1) * sy)
		if sy1 >= src.Bounds().Dy() {
			sy1 = src.Bounds().Dy() - 1
		}
		for x := 0; x < tw; x++ {
			sx0 := int(float64(x) * sx)
			sx1 := int(float64(x+1) * sx)
			if sx1 >= src.Bounds().Dx() {
				sx1 = src.Bounds().Dx() - 1
			}
			// 区域平均，避免缩小后摩尔纹
			var r, g, b, n int
			for yy := sy0; yy <= sy1; yy++ {
				for xx := sx0; xx <= sx1; xx++ {
					i := yy*src.Stride + xx*4
					r += int(src.Pix[i])
					g += int(src.Pix[i+1])
					b += int(src.Pix[i+2])
					n++
				}
			}
			o := y*out.Stride + x*4
			out.Pix[o] = uint8(r / n)
			out.Pix[o+1] = uint8(g / n)
			out.Pix[o+2] = uint8(b / n)
			out.Pix[o+3] = 255
		}
	}
	return out.Pix
}

// gradientWallpaper 生成 macOS Sonoma 风格的内置渐变壁纸。
func gradientWallpaper(w, h int) []byte {
	// 从左上深蓝，经中景紫，过渡到右下的暖橙
	stops := []struct {
		t              float64
		c              [3]int
	}{
		{0.00, [3]int{16, 34, 76}},
		{0.45, [3]int{94, 62, 168}},
		{0.75, [3]int{196, 96, 138}},
		{1.00, [3]int{240, 152, 96}},
	}
	sample := func(t float64) [3]int {
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		for i := 1; i < len(stops); i++ {
			if t <= stops[i].t {
				a, b := stops[i-1], stops[i]
				k := (t - a.t) / (b.t - a.t)
				return [3]int{
					a.c[0] + int(float64(b.c[0]-a.c[0])*k),
					a.c[1] + int(float64(b.c[1]-a.c[1])*k),
					a.c[2] + int(float64(b.c[2]-a.c[2])*k),
				}
			}
		}
		return stops[len(stops)-1].c
	}
	buf := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// 对角线渐变 + 轻微暗角
			t := (float64(x)/float64(w) + float64(y)/float64(h)) / 2
			c := sample(t)
			vx := (float64(x)/float64(w) - 0.5) * 2
			vy := (float64(y)/float64(h) - 0.5) * 2
			vignette := 1 - 0.22*(vx*vx+vy*vy)
			i := (y*w + x) * 4
			buf[i] = clamp255(int(float64(c[0]) * vignette))
			buf[i+1] = clamp255(int(float64(c[1]) * vignette))
			buf[i+2] = clamp255(int(float64(c[2]) * vignette))
			buf[i+3] = 255
		}
	}
	return buf
}

func clamp255(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
