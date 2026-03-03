package main

import (
	"cookiecloud-server/internal/handler"
	"cookiecloud-server/internal/storage"
	"fmt"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 获取配置
	port := os.Getenv("PORT")
	if port == "" {
		port = "8888"
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}

	apiRoot := os.Getenv("API_ROOT")
	apiRoot = strings.TrimSuffix(apiRoot, "/")

	// 设置 Gin 模式
	ginMode := os.Getenv("GIN_MODE")
	if ginMode != "" {
		gin.SetMode(ginMode)
	}

	// 创建存储
	store, err := storage.New(dataDir)
	if err != nil {
		fmt.Printf("Failed to create storage: %v\n", err)
		os.Exit(1)
	}

	// 创建处理器
	h := handler.New(store)

	// 创建 Gin 路由
	r := gin.New()

	// 使用 Logger 和 Recovery 中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// CORS 配置
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// 设置最大上传大小
	r.MaxMultipartMemory = 100 << 20 // 100 MB

	// 注册路由
	h.RegisterRoutes(r, apiRoot)

	// 启动服务
	addr := ":" + port
	fmt.Printf("Server starting on http://localhost%s%s\n", addr, apiRoot)
	if err := r.Run(addr); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
