// compare-go 合同比对服务（Go + Gin）。
//
// 启动：go run ./cmd/server
// 页面：http://localhost:8000/（上传）→ http://localhost:8000/robot/contract?task_id=...（结果页）
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/hellobchain/compare-go/internal/handler"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	handler.Register(r)
	log.Println("合同比对服务启动于 :8000")
	if err := r.Run(":8000"); err != nil {
		log.Fatal(err)
	}
}