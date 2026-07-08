package handlers

import "github.com/gin-gonic/gin"

// Health godoc
// @Summary Health check
// @Description Basic liveness endpoint. Responds to GET and HEAD (HEAD is used by
// container healthchecks such as wget --spider / curl --head).
// @Tags system
// @Produce plain
// @Success 200 {string} string "OK"
// @Router /health [get]
// @Router /health [head]
func Health() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.String(200, "OK")
	}
}
