package api

import (
	"bluebell_backend/models"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"

	"go.uber.org/zap"
)

// GetGithubTrendingAll 获取Github全语言热榜项目
func GetGithubTrendingAll(p *models.ParamGithubTrending) (data *models.GithubTrending, err error) {
	// 构建查询字符串：stars:>1
	query := "stars:>1"
	baseURL := "https://api.github.com/search/repositories"

	// 使用 url.Values 正确构建查询参数
	params := url.Values{}
	params.Set("q", query)
	params.Set("sort", "stars")
	params.Set("order", "desc")
	params.Set("page", fmt.Sprintf("%d", p.Page))
	params.Set("per_page", fmt.Sprintf("%d", p.Size))

	fullURL := baseURL + "?" + params.Encode()
	method := "GET"

	zap.L().Info("GetGithubTrendingAll request URL", zap.String("url", fullURL))

	client := &http.Client{}
	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		zap.L().Error("http.NewRequest failed", zap.Error(err))
		return
	}
	res, err := client.Do(req)
	if err != nil {
		zap.L().Error("client.Do failed", zap.Error(err))
		return
	}
	defer res.Body.Close()

	// 检查 HTTP 状态码
	if res.StatusCode != http.StatusOK {
		zap.L().Error("GitHub API returned non-200 status", zap.Int("status", res.StatusCode))
		body, _ := ioutil.ReadAll(res.Body)
		zap.L().Error("Response body", zap.String("body", string(body)))
		return nil, fmt.Errorf("GitHub API returned status %d", res.StatusCode)
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		zap.L().Error("ioutil.ReadAll failed", zap.Error(err))
		return
	}

	zap.L().Info("GetGithubTrendingAll response", zap.String("body", string(body)))

	var githubTrendingAll models.GithubTrending
	err = json.Unmarshal(body, &githubTrendingAll)
	if err != nil {
		zap.L().Error("json.Unmarshal failed", zap.Error(err), zap.String("body", string(body)))
		return
	}

	zap.L().Info("GetGithubTrendingAll success", zap.Int("total_count", githubTrendingAll.TotalCount), zap.Int("items_count", len(githubTrendingAll.Items)))

	return &githubTrendingAll, nil
}

// GetGithubTrendingGo 获取Github Go语言热榜项目
func GetGithubTrendingGo(p *models.ParamGithubTrending) (data *models.GithubTrending, err error) {
	// 构建查询字符串：stars:>1 language:go
	query := "stars:>1 language:go"
	baseURL := "https://api.github.com/search/repositories"

	// 使用 url.Values 正确构建查询参数
	params := url.Values{}
	params.Set("q", query)
	params.Set("sort", "stars")
	params.Set("order", "desc")
	params.Set("page", fmt.Sprintf("%d", p.Page))
	params.Set("per_page", fmt.Sprintf("%d", p.Size))

	fullURL := baseURL + "?" + params.Encode()
	method := "GET"

	zap.L().Info("GetGithubTrendingGo request URL", zap.String("url", fullURL))

	client := &http.Client{}
	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		zap.L().Error("http.NewRequest failed", zap.Error(err))
		return
	}
	res, err := client.Do(req)
	if err != nil {
		zap.L().Error("client.Do failed", zap.Error(err))
		return
	}
	defer res.Body.Close()

	// 检查 HTTP 状态码
	if res.StatusCode != http.StatusOK {
		zap.L().Error("GitHub API returned non-200 status", zap.Int("status", res.StatusCode))
		body, _ := ioutil.ReadAll(res.Body)
		zap.L().Error("Response body", zap.String("body", string(body)))
		return nil, fmt.Errorf("GitHub API returned status %d", res.StatusCode)
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		zap.L().Error("ioutil.ReadAll failed", zap.Error(err))
		return
	}

	zap.L().Info("GetGithubTrendingGo response", zap.String("body", string(body)))

	var githubTrendingGo models.GithubTrending
	err = json.Unmarshal(body, &githubTrendingGo)
	if err != nil {
		zap.L().Error("json.Unmarshal failed", zap.Error(err), zap.String("body", string(body)))
		return
	}

	zap.L().Info("GetGithubTrendingGo success", zap.Int("total_count", githubTrendingGo.TotalCount), zap.Int("items_count", len(githubTrendingGo.Items)))

	return &githubTrendingGo, nil
}
