package router

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"railwaychatplat/backend/internal/dto"
	"railwaychatplat/backend/internal/handler"
	appmiddleware "railwaychatplat/backend/internal/middleware"
)

func New(chatHandler *handler.ChatHandler, frontend fs.FS, development bool) *gin.Engine {
	if !development {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// 该项目仅在本机直接访问，不接收代理转发头，避免伪造客户端地址。
	_ = router.SetTrustedProxies(nil)
	router.Use(gin.Logger(), gin.Recovery(), appmiddleware.RequestID(), appmiddleware.DevelopmentCORS(development))

	api := router.Group("/api/v1")
	{
		api.POST("/chat/messages", chatHandler.SendMessage)
		api.GET("/chat/sessions/:session_id", chatHandler.History)
	}

	registerFrontend(router, frontend)
	return router
}

func registerFrontend(router *gin.Engine, frontend fs.FS) {
	assets, err := fs.Sub(frontend, "web")
	if err != nil {
		return
	}

	fileServer := http.FileServer(http.FS(assets))
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, dto.Failure(4040, "API endpoint not found", requestID(c)))
			return
		}

		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path != "" {
			if _, err := fs.Stat(assets, path); err == nil {
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}

		// Vue Router 使用 history 模式，未知页面路径统一回退到 index.html。
		c.Request.URL.Path = "/"
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}

func requestID(c *gin.Context) string {
	value, _ := c.Get("request_id")
	id, _ := value.(string)
	return id
}
