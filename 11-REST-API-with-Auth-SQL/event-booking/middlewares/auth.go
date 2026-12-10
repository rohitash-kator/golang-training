package middlewares

import (
	"fmt"
	"net/http"
	"strings"

	"example.com/event-booking/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(ctx *gin.Context) {
	tokenString := ctx.Request.Header.Get("Authorization")
	if tokenString == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}

	token := strings.Split(tokenString, "Bearer ")[1]
	if token == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}

	userId, err := utils.VerifyToken(token)

	if err != nil {
		fmt.Println(err)
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}

	ctx.Set("userId", userId)

	ctx.Next()
}
