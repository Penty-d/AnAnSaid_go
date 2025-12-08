package main

import (
	"bytes"
	"encoding/base64"
	"image/color"
	"log"
	"strings"

	"github.com/fogleman/gg"
	"github.com/gin-gonic/gin"
)

// 响应结构
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"` // 注意：首字母大写
	Error   string      `json:"error,omitempty"`
}

func wrapTextByChar(dc *gg.Context, text string, maxWidth float64) string {
	if maxWidth <= 0 {
		return text
	}

	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}

	var lines []string
	var currentLine []rune

	for _, r := range runes {

		// 试探性添加当前字符
		testLine := append(currentLine, r)
		w, _ := dc.MeasureString(string(testLine))

		if w <= maxWidth {
			// 未超宽，保留
			currentLine = testLine
		} else {
			// 超宽了：先把当前行存入，新起一行
			if len(currentLine) == 0 {
				// 单个字符就超宽？强制放入（避免死循环）
				currentLine = []rune{r}
			} else {
				lines = append(lines, string(currentLine))
				currentLine = []rune{r}
			}
		}
	}

	// 添加最后一行
	if len(currentLine) > 0 {
		lines = append(lines, string(currentLine))
	}
	return strings.Join(lines, "\n")
}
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
			log.Fatal("load font failed:", err)
		}

		// 参数说明：
		// x=320, y=515 → 中心点

		text = wrapTextByChar(dc, text, 300) // 每行最多300像素宽

		words := strings.Split(text, "\n")
		if len(words) > 5 {
			c.JSON(200, Response{
				Success: false,
				Error:   "文字太长，请缩短后重试～",
			})
			log.Println("Text too long:", text)
		} else {
			// 绘制文字，居中对齐
			var buf bytes.Buffer
			dc.DrawStringWrapped(text, 320, 515, 0.5, 0.5, 300, 1.5, gg.AlignCenter)
			if err := dc.EncodePNG(&buf); err != nil {
				c.JSON(500, Response{
					Success: false,
					Error:   "图片生成失败",
				})
				log.Println("Failed to encode PNG:", err)
				imgBase64 := base64.StdEncoding.EncodeToString(buf.Bytes())
				c.JSON(200, Response{
					Success: true,
					Data: gin.H{
						"image": imgBase64,
					},
				})
			}

			log.Println("Generated image with text:", text)
		}

	})

	r.Run(":11451")
}
