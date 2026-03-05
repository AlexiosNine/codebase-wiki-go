// Package middleware 提供 HTTP 中间件功能。
//
// 该包实现常用的 HTTP 中间件，包括 CORS 跨域支持、请求日志记录等。
// 所有中间件遵循 Gin 框架的中间件接口。
package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CORSConfig 定义 CORS 中间件配置。
type CORSConfig struct {
	AllowOrigins     []string // 允许的源列表
	AllowMethods     []string // 允许的 HTTP 方法
	AllowHeaders     []string // 允许的请求头
	ExposeHeaders    []string // 暴露给客户端的响应头
	AllowCredentials bool     // 是否允许携带凭证
	MaxAge           int      // 预检请求缓存时间 (秒)
}

// DefaultCORSConfig 返回默认的 CORS 配置。
//
// 默认配置允许所有来源访问，适用于开发环境。
// 生产环境应该配置具体的 AllowOrigins。
func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * 3600, // 12 小时
	}
}

// CORS 返回 CORS 跨域中间件。
//
// 用途: 处理跨域请求，允许前端从不同域名访问 API。
//
// 参数:
//   - config: CORS 配置，为空时使用默认配置
//
// 返回: Gin 中间件函数
//
// 调用链:
//   Request → CORS 中间件 → 设置响应头 → Next()
//
// 使用示例:
//
//	router.Use(middleware.CORS(middleware.DefaultCORSConfig()))
func CORS(config CORSConfig) gin.HandlerFunc {
	// 使用默认配置
	if len(config.AllowOrigins) == 0 {
		config = DefaultCORSConfig()
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		// 设置 CORS 响应头
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", joinStrings(config.AllowMethods, ", "))
		c.Header("Access-Control-Allow-Headers", joinStrings(config.AllowHeaders, ", "))
		c.Header("Access-Control-Expose-Headers", joinStrings(config.ExposeHeaders, ", "))
		c.Header("Access-Control-Allow-Credentials", boolToString(config.AllowCredentials))
		c.Header("Access-Control-Max-Age", intToString(config.MaxAge))

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Logger 返回请求日志中间件。
//
// 用途: 记录每个 HTTP 请求的详细信息，用于调试和监控。
//
// 参数:
//   - logger: Zap 日志实例，为空时使用默认配置
//
// 返回: Gin 中间件函数
//
// 记录内容:
//   - 请求方法和路径
//   - 响应状态码
//   - 请求处理时长
//   - 客户端 IP
//
// 使用示例:
//
//	logger, _ := zap.NewProduction()
//	router.Use(middleware.Logger(logger))
func Logger(logger *zap.Logger) gin.HandlerFunc {
	// 使用默认日志
	if logger == nil {
		logger, _ = zap.NewProduction()
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		// 计算请求处理时长
		latency := time.Since(start)

		// 获取客户端 IP
		clientIP := c.ClientIP()

		// 记录请求日志
		logger.Info("HTTP Request",
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", clientIP),
			zap.Duration("latency", latency),
			zap.String("user-agent", c.Request.UserAgent()),
		)
	}
}

// Recovery 返回 panic 恢复中间件。
//
// 用途: 捕获处理过程中的 panic，返回 500 错误而不是崩溃。
//
// 参数:
//   - logger: Zap 日志实例
//
// 返回: Gin 中间件函数
//
// 使用示例:
//
//	router.Use(middleware.Recovery(logger))
func Recovery(logger *zap.Logger) gin.HandlerFunc {
	if logger == nil {
		logger, _ = zap.NewProduction()
	}

	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录 panic 错误
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
				)

				// 返回 500 错误
				c.AbortWithStatusJSON(500, gin.H{
					"error":   "internal_server_error",
					"message": "An unexpected error occurred",
				})
			}
		}()
		c.Next()
	}
}

// 辅助函数

// joinStrings 连接字符串切片。
func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

// boolToString 将布尔值转换为字符串。
func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// intToString 将整数转换为字符串。
func intToString(n int) string {
	return string(rune('0' + n%10))
}