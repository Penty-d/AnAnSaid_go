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

	// 加载安安背景图
	originalImg, err := gg.LoadImage("background.jpg")
	if err != nil {
		log.Fatal("无法加载背景图片:", err)
	}

	log.Println("Starting server on :11451")

	r.GET("/anansaid", func(c *gin.Context) {
		text := c.Query("content")
		if text == "" {
			c.JSON(400, Response{Success: false, Error: "缺少 content 参数"})
			return
		}

		// 每次请求都创建新 Context，并复制背景图
		dc := gg.NewContext(originalImg.Bounds().Dx(), originalImg.Bounds().Dy())
		// 将背景图绘制到 dc 上
		dc.DrawImage(originalImg, 0, 0)

		// 设置颜色和字体
		dc.SetColor(color.Black)
		if err := dc.LoadFontFace("font.ttf", 36); err != nil {
			c.JSON(500, Response{Success: false, Error: "字体加载失败"})
			log.Printf("字体加载失败: %v", err)
			return
		}

		// 自动换行
		wrapped := wrapTextByChar(dc, text, 300)
		lines := strings.Split(wrapped, "\n")

		if len(lines) > 5 {
			c.JSON(200, Response{
				Success: false,
				Error:   "文字太长",
			})
			log.Println("Text too long:", text)
			return
		}
		// 居中绘制文本
		dc.DrawStringWrapped(wrapped, 320, 515, 0.5, 0.5, 300, 1.5, gg.AlignCenter)

		var buf bytes.Buffer
		if err := dc.EncodePNG(&buf); err != nil {
			c.JSON(500, Response{
				Success: false,
				Error:   "图片编码失败",
			})
			log.Printf("EncodePNG 失败: %v", err)
			return
		}

		if buf.Len() == 0 {
			c.JSON(500, Response{
				Success: false,
				Error:   "生成的图片为空",
			})
			log.Println("PNG buffer is empty")
			return
		}

		imgBase64 := base64.StdEncoding.EncodeToString(buf.Bytes())
		c.JSON(200, Response{
			Success: true,
			Data:    gin.H{"image": imgBase64},
		})
		log.Println("Generated image with text:", text)
	})

	r.Run(":11451")
}
