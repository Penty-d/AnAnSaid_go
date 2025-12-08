package main

import (
	"image/color"
	"log"

	"github.com/fogleman/gg"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	img, err := gg.LoadImage("background.jpg") // 加载安安背景图片

	log.Println("Starting server on :11451")

	if err != nil {
		log.Fatal("无法加载背景图片:", err)
	}
	r.GET("/anansaid", func(c *gin.Context) {
		text := c.Query("content")
		// 把图片载入dc
		dc := gg.NewContextForImage(img)
		// 设置文字颜色
		dc.SetColor(color.Black)

		err := dc.LoadFontFace("font.ttf", 36) // 导入字体
		if err != nil {
			log.Fatal("无法加载字体文件，请确保路径正确或使用英文测试")
		}

		// 参数说明：
		// x=320, y=515 → 中心点
		// width=300 → 文字区域宽度（用于自动换行）

		dc.DrawStringWrapped(text, 320, 515, 0.5, 0.5, 300, 1.5, gg.AlignCenter)

		c.Writer.Header().Set("Content-Type", "image/png")
		dc.EncodePNG(c.Writer)

		log.Println("Generated image with text:", text)
	})

	r.Run(":11451")
}
