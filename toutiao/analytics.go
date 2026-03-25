package toutiao

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/toutiao-mcp-server/configs"
	"github.com/example/toutiao-mcp-server/cookies"
)

var validReportTypes = map[string]bool{
	"daily": true, "weekly": true, "monthly": true,
}

// ValidateArticleStats 校验文章统计参数
func ValidateArticleStats(articleID string) error {
	if strings.TrimSpace(articleID) == "" {
		return fmt.Errorf("article_id is required")
	}
	return nil
}

// NormalizeReportType 规范化报告类型（空值默认为 weekly）
func NormalizeReportType(rt string) string {
	if rt == "" {
		return "weekly"
	}
	return rt
}

// ValidateReportType 校验报告类型
func ValidateReportType(rt string) error {
	if !validReportTypes[rt] {
		return fmt.Errorf("invalid report_type '%s', valid values: daily, weekly, monthly", rt)
	}
	return nil
}

// AccountOverview 账户概览数据
type AccountOverview struct {
	Followers   int `json:"followers"`
	TotalReads  int `json:"total_reads"`
	TotalLikes  int `json:"total_likes"`
	TotalShares int `json:"total_shares"`
}

// ArticleStats 文章统计数据
type ArticleStats struct {
	ArticleID    string `json:"article_id"`
	ReadCount    int    `json:"read_count"`
	LikeCount    int    `json:"like_count"`
	CommentCount int    `json:"comment_count"`
	ShareCount   int    `json:"share_count"`
}

// Report 分析报告
type Report struct {
	Type            string          `json:"type"`
	Period          string          `json:"period"`
	Summary         string          `json:"summary"`
	AccountOverview *AccountOverview `json:"account_overview,omitempty"`
}

// GetAccountOverview 获取账户概览
func GetAccountOverview(ctx context.Context, cookieStore cookies.Cookier) (*AccountOverview, error) {
	body, err := doAuthenticatedGet(ctx, configs.UserInfoAPI, cookieStore)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data struct {
			Followers   int `json:"followers_count"`
			TotalReads  int `json:"total_reads"`
			TotalLikes  int `json:"total_likes"`
			TotalShares int `json:"total_shares"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &AccountOverview{
		Followers:   resp.Data.Followers,
		TotalReads:  resp.Data.TotalReads,
		TotalLikes:  resp.Data.TotalLikes,
		TotalShares: resp.Data.TotalShares,
	}, nil
}

// GetArticleStats 获取文章统计
func GetArticleStats(ctx context.Context, articleID string, cookieStore cookies.Cookier) (*ArticleStats, error) {
	if err := ValidateArticleStats(articleID); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s?article_id=%s", configs.ArticleStatsAPI, articleID)
	body, err := doAuthenticatedGet(ctx, url, cookieStore)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data struct {
			ReadCount    int `json:"read_count"`
			LikeCount    int `json:"like_count"`
			CommentCount int `json:"comment_count"`
			ShareCount   int `json:"share_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &ArticleStats{
		ArticleID:    articleID,
		ReadCount:    resp.Data.ReadCount,
		LikeCount:    resp.Data.LikeCount,
		CommentCount: resp.Data.CommentCount,
		ShareCount:   resp.Data.ShareCount,
	}, nil
}

// GenerateReport 生成分析报告
func GenerateReport(ctx context.Context, reportType string, cookieStore cookies.Cookier) (*Report, error) {
	rt := NormalizeReportType(reportType)
	if err := ValidateReportType(rt); err != nil {
		return nil, err
	}

	overview, err := GetAccountOverview(ctx, cookieStore)
	if err != nil {
		return nil, fmt.Errorf("failed to get account overview: %w", err)
	}

	now := time.Now()
	var period string
	switch rt {
	case "daily":
		period = now.Format("2006-01-02")
	case "weekly":
		period = fmt.Sprintf("%s ~ %s", now.AddDate(0, 0, -7).Format("2006-01-02"), now.Format("2006-01-02"))
	case "monthly":
		period = now.Format("2006-01")
	}

	return &Report{
		Type:            rt,
		Period:          period,
		Summary:         fmt.Sprintf("%s report: %d followers, %d reads, %d likes", rt, overview.Followers, overview.TotalReads, overview.TotalLikes),
		AccountOverview: overview,
	}, nil
}
