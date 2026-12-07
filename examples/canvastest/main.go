package main

import (
    "fmt"
    "image/color"
    "os"
    "github.com/jjwinmgx/cui-go"
)

func main() {
    app, err := cuigo.New(cuigo.Config{Title: "Canvas Test", Width: 700, Height: 500})
    if err != nil { fmt.Fprintln(os.Stderr, err); return }
    w, h := 200, 120
    rgba := make([]byte, w*h*4)
    for y := 0; y < h; y++ { for x := 0; x < w; x++ {
        i := (y*w+x)*4
        c := color.RGBA{uint8(x*255/w), uint8(y*255/h), 128, 255}
        rgba[i], rgba[i+1], rgba[i+2], rgba[i+3] = c.R, c.G, c.B, c.A
    }}
    tex := app.NewTexture(w, h, rgba)
    defer tex.Destroy()
    app.Run(func(ui *cuigo.UI) {
        ui.Column(func() {
            ui.Heading("画布与纹理测试", 1)
            ui.Canvas("test-canvas", tex, cuigo.Width(cuigo.Px(400)), cuigo.Height(cuigo.Px(240)))
        }, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(16))
    })
}
