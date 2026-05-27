package httperr

import (
	stdhttp "net/http"

	"github.com/gin-gonic/gin"
)

func BadRequest(ctx *gin.Context, message string) {
	ctx.JSON(stdhttp.StatusBadRequest, gin.H{"error": message})
}

func Unauthorized(ctx *gin.Context, message string) {
	ctx.JSON(stdhttp.StatusUnauthorized, gin.H{"error": message})
}

func Forbidden(ctx *gin.Context, message string) {
	ctx.JSON(stdhttp.StatusForbidden, gin.H{"error": message})
}

func Conflict(ctx *gin.Context, message string) {
	ctx.JSON(stdhttp.StatusConflict, gin.H{"error": message})
}

func Internal(ctx *gin.Context, message string) {
	ctx.JSON(stdhttp.StatusInternalServerError, gin.H{"error": message})
}
