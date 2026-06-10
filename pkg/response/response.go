package response

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data interface{}) { c.JSON(http.StatusOK, gin.H{"code": 0, "data": data}) }
func Created(c *gin.Context, data interface{}) { c.JSON(http.StatusCreated, gin.H{"code": 0, "data": data}) }
func Error(c *gin.Context, status int, msg string) { c.JSON(status, gin.H{"code": -1, "error": msg}) }
func BadRequest(c *gin.Context, msg string) { Error(c, 400, msg) }
func NotFound(c *gin.Context, msg string) { Error(c, 404, msg) }
func ServerError(c *gin.Context, msg string) { Error(c, 500, msg) }
