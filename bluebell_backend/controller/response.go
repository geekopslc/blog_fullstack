package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ResponseData struct {
	Code    MyCode      `json:"code"`
	Message string      `json:"message"`
	Msg     string      `json:"msg,omitempty"`  // 兼容前端使用的msg字段
	Data    interface{} `json:"data,omitempty"` // omitempty当data为空时,不展示这个字段
}

func ResponseError(ctx *gin.Context, c MyCode) {
	msg := c.Msg()
	rd := &ResponseData{
		Code:    c,
		Message: msg,
		Msg:     msg, // 兼容前端
		Data:    nil,
	}
	ctx.JSON(http.StatusOK, rd)
}

func ResponseErrorWithMsg(ctx *gin.Context, code MyCode, msg interface{}) {
	message := code.Msg()
	// 如果传入的是字符串，使用传入的消息
	if msgStr, ok := msg.(string); ok && msgStr != "" {
		message = msgStr
	}
	rd := &ResponseData{
		Code:    code,
		Message: message,
		Msg:     message, // 兼容前端
		Data:    nil,
	}
	ctx.JSON(http.StatusOK, rd)
}

func ResponseSuccess(ctx *gin.Context, data interface{}) {
	msg := CodeSuccess.Msg()
	rd := &ResponseData{
		Code:    CodeSuccess,
		Message: msg,
		Msg:     msg, // 兼容前端
		Data:    data,
	}
	ctx.JSON(http.StatusOK, rd)
}
