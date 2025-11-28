package censor

import (
	"encoding/json"

	"go.uber.org/zap"

	"github.com/Baidu-AIP/golang-sdk/aip/censor"
)

var client *censor.ContentCensorClient

// Init 初始化内容审核客户端
func Init(apiKey, secretKey string) {
	client = censor.NewCloudClient(apiKey, secretKey)
}

// CheckText 审核文本内容
// 返回: (是否通过, 错误信息)
func CheckText(text string) (bool, string) {
	if client == nil {
		zap.L().Error("censor client not initialized")
		return true, "" // 未初始化时默认通过，避免影响现有功能
	}

	if text == "" {
		return true, ""
	}

	res := client.TextCensor(text)

	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(res), &result); err != nil {
		zap.L().Error("parse censor response failed", zap.Error(err))
		return true, "" // 解析失败时默认通过
	}

	// 检查是否有错误
	if errorCode, ok := result["error_code"].(float64); ok && errorCode != 0 {
		errorMsg := ""
		if msg, ok := result["error_msg"].(string); ok {
			errorMsg = msg
		}
		zap.L().Warn("censor api error", zap.Float64("error_code", errorCode), zap.String("error_msg", errorMsg))
		return true, "" // API错误时默认通过，避免影响用户体验
	}

	// 检查审核结论
	conclusion, ok := result["conclusion"].(string)
	if !ok {
		return true, ""
	}

	// conclusionType: 1-合规, 2-不合规, 3-疑似, 4-审核失败
	conclusionType, _ := result["conclusionType"].(float64)

	if conclusion == "合规" || conclusionType == 1 {
		return true, ""
	}

	// 不合规或疑似，提取违规信息
	msg := "内容包含违规信息"
	if data, ok := result["data"].([]interface{}); ok && len(data) > 0 {
		if item, ok := data[0].(map[string]interface{}); ok {
			if m, ok := item["msg"].(string); ok && m != "" {
				msg = m
			}
		}
	}

	return false, msg
}
