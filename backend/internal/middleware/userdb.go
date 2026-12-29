package middleware

import (
	"net/http"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/gin-gonic/gin"
)

func UserDB(pool *database.UserPool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDValue, ok := c.Get("userID")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "usuário não autenticado"})
			return
		}

		userID, ok := userIDValue.(string)
		if !ok || userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "usuário não autenticado"})
			return
		}

		db, ok := pool.Get(userID)
		if !ok || db == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "sessão expirada; faça login novamente"})
			return
		}

		ctx := database.ContextWithDB(c.Request.Context(), db)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
