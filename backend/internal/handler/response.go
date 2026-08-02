// Package handler 提供 HTTP 处理函数。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// OK 输出统一成功响应 { data: ... }。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Created 输出 201 创建成功响应。
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// Err 输出统一错误响应 { error: message }。
func Err(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

// Fail 输出带业务错误码的错误响应。
func Fail(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": msg, "code": code})
}
