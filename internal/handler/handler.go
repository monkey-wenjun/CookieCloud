package handler

import (
	"bytes"
	"compress/gzip"
	"cookiecloud-server/internal/crypto"
	"cookiecloud-server/internal/storage"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler HTTP 请求处理器
type Handler struct {
	storage *storage.Storage
}

// New 创建新的处理器
func New(store *storage.Storage) *Handler {
	return &Handler{
		storage: store,
	}
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string  `json:"status"`
	Timestamp string  `json:"timestamp"`
	Uptime    float64 `json:"uptime"`
}

// UpdateRequest 更新请求
type UpdateRequest struct {
	Uuid       string `json:"uuid" form:"uuid" binding:"required"`
	Encrypted  string `json:"encrypted" form:"encrypted" binding:"required"`
	CryptoType string `json:"crypto_type" form:"crypto_type"`
}

// UpdateResponse 更新响应
type UpdateResponse struct {
	Action string `json:"action"`
}

// GetRequest 获取请求 (POST)
type GetRequest struct {
	Password string `json:"password" form:"password"`
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, apiRoot string) {
	// 健康检查
	r.GET(apiRoot+"/health", h.Health)

	// 根路径
	r.GET(apiRoot+"/", h.Index)

	// 调试端点
	r.POST(apiRoot+"/debug", h.Debug)

	// 更新接口
	r.POST(apiRoot+"/update", h.Update)

	// 获取接口
	r.GET(apiRoot+"/get/:uuid", h.Get)
	r.POST(apiRoot+"/get/:uuid", h.Get)

	// 404 处理
	r.NoRoute(h.NotFound)
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "OK",
		Timestamp: time.Now().Format(time.RFC3339),
		Uptime:    time.Since(startTime).Seconds(),
	})
}

var startTime = time.Now()

// Index 首页
func (h *Handler) Index(c *gin.Context) {
	c.String(http.StatusOK, "Hello World! API ROOT = "+c.GetString("api_root"))
}

// Debug 调试端点 - 返回请求的详细信息
func (h *Handler) Debug(c *gin.Context) {
	// 读取并解压请求体
	body := h.readBody(c)

	c.JSON(http.StatusOK, gin.H{
		"method":          c.Request.Method,
		"url":             c.Request.URL.String(),
		"content_type":    c.ContentType(),
		"content_encoding": c.GetHeader("Content-Encoding"),
		"headers":         c.Request.Header,
		"body":            string(body),
		"query":           c.Request.URL.Query(),
	})
}

// readBody 读取请求体，自动处理 gzip 压缩
func (h *Handler) readBody(c *gin.Context) []byte {
	body, _ := c.GetRawData()
	
	// 检查是否是 gzip 压缩
	encoding := strings.ToLower(c.GetHeader("Content-Encoding"))
	if strings.Contains(encoding, "gzip") {
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err == nil {
			defer reader.Close()
			decompressed, _ := io.ReadAll(reader)
			return decompressed
		}
	}
	
	return body
}

// Update 更新/上传数据
func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	
	// 读取并解压请求体
	body := h.readBody(c)
	
	// 根据 Content-Type 解析数据
	contentType := c.ContentType()
	
	if strings.Contains(contentType, "application/json") {
		// JSON 格式
		if err := c.ShouldBindJSON(&req); err != nil {
			// 尝试从解压后的 body 解析
			if err := json.Unmarshal(body, &req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request", "message": err.Error()})
				return
			}
		}
	} else {
		// 表单格式或压缩数据
		bodyStr := string(body)
		
		// 尝试解析 URL 编码格式 (uuid=xxx&encrypted=yyy)
		values, err := url.ParseQuery(bodyStr)
		if err == nil {
			req.Uuid = values.Get("uuid")
			req.Encrypted = values.Get("encrypted")
			req.CryptoType = values.Get("crypto_type")
		}
		
		// 如果解析失败或字段为空，尝试从 PostForm 获取
		if req.Uuid == "" {
			req.Uuid = c.PostForm("uuid")
		}
		if req.Encrypted == "" {
			req.Encrypted = c.PostForm("encrypted")
		}
		if req.CryptoType == "" {
			req.CryptoType = c.PostForm("crypto_type")
		}
	}

	// 验证必需字段
	if req.Uuid == "" || req.Encrypted == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Bad Request",
			"message": "uuid and encrypted are required",
		})
		return
	}

	// 默认使用 legacy 加密类型
	cryptoType := req.CryptoType
	if cryptoType == "" {
		cryptoType = "legacy"
	}

	item := &storage.DataItem{
		Encrypted:  req.Encrypted,
		CryptoType: cryptoType,
	}

	if err := h.storage.Save(req.Uuid, item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, UpdateResponse{Action: "done"})
}

// Get 获取数据
func (h *Handler) Get(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request", "message": "uuid is required"})
		return
	}

	// 从查询参数获取 crypto_type
	cryptoType := c.Query("crypto_type")

	item, err := h.storage.Get(uuid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not Found", "message": err.Error()})
		return
	}

	// 获取密码（POST body 或 query param）
	var password string
	if c.Request.Method == http.MethodPost {
		var req GetRequest
		if err := c.ShouldBind(&req); err == nil {
			password = req.Password
		}
	}
	if password == "" {
		password = c.Query("password")
	}

	// 如果没有提供密码，返回加密数据
	if password == "" {
		c.JSON(http.StatusOK, item)
		return
	}

	// 使用查询参数指定的算法，其次使用存储的算法，最后使用 legacy
	useCryptoType := cryptoType
	if useCryptoType == "" {
		useCryptoType = item.CryptoType
	}
	if useCryptoType == "" {
		useCryptoType = "legacy"
	}

	// 解密数据
	decrypted, err := crypto.Decrypt(uuid, item.Encrypted, password, useCryptoType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Decrypt Error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, decrypted)
}

// NotFound 404 处理
func (h *Handler) NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{
		"error":     "Not Found",
		"message":   "The requested URL " + c.Request.URL.Path + " was not found on this server.",
		"path":      c.Request.URL.Path,
		"method":    c.Request.Method,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
