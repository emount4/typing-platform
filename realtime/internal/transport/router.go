package transport

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// RegisterMockRoutes exposes the same fixture used by WebSocket sessions.
// Only register this route when USE_MOCK_API is enabled.
func RegisterMockRoutes(router *gin.Engine, client APIClient) {
	router.GET("/api/mock/text", func(c *gin.Context) {
		text, err := client.GetText(c.Request.Context(), "8f14e45f-ceea-467a-9f0a-1c3bd0a3f7d2")
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "mock text unavailable"})
			return
		}
		c.JSON(http.StatusOK, text)
	})
}

func SetupRouter(verifier Verifier, client APIClient) *gin.Engine {
	router := gin.Default()

	healthHandler := NewHealthHandler()
	wsHandler := NewWebSocketHandler(verifier, client)

	api := router.Group("/api")
	{
		api.GET("/realtime_health", healthHandler.Health)
	}

	router.GET("/ws", wsHandler.HandleWS)

	ws := router.Group("/ws")
	{
		ws.GET("/echo", wsHandler.Echo)
	}
	return router
}
