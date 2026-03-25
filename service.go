package main

import (
	"context"

	"github.com/example/toutiao-mcp-server/browser"
	"github.com/example/toutiao-mcp-server/cookies"
	"github.com/example/toutiao-mcp-server/toutiao"
)

// ToutiaoService 今日头条业务服务层
type ToutiaoService struct {
	cookieStore cookies.Cookier
}

// NewToutiaoService 创建服务实例
func NewToutiaoService(cookieStore cookies.Cookier) *ToutiaoService {
	return &ToutiaoService{
		cookieStore: cookieStore,
	}
}

// LoginWithCredentials 账密登录
func (s *ToutiaoService) LoginWithCredentials(ctx context.Context, username, password string) (*toutiao.LoginResponse, error) {
	b := browser.NewBrowser(false)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := toutiao.NewLoginAction(page, s.cookieStore)
	return action.Login(ctx, username, password)
}

// CheckLoginStatus 检查登录状态
func (s *ToutiaoService) CheckLoginStatus(ctx context.Context) (*toutiao.LoginStatusResponse, error) {
	return toutiao.CheckLoginStatus(s.cookieStore)
}

// DeleteCookies 删除 Cookie
func (s *ToutiaoService) DeleteCookies(ctx context.Context) error {
	return s.cookieStore.DeleteCookies()
}

// PublishMicroPost 发布微头条
func (s *ToutiaoService) PublishMicroPost(ctx context.Context, content string, images []string, topic string) error {
	if err := toutiao.ValidateMicroPost(content, images, topic); err != nil {
		return err
	}

	b := browser.NewBrowser(false)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := toutiao.NewMicroPostAction(page, s.cookieStore)
	return action.Publish(ctx, content, images, topic)
}

// SaveMicroPostDraft 保存微头条草稿
func (s *ToutiaoService) SaveMicroPostDraft(ctx context.Context, content string, images []string, topic string) error {
	if err := toutiao.ValidateMicroPost(content, images, topic); err != nil {
		return err
	}
	return toutiao.SaveMicroDraft(ctx, content, nil, s.cookieStore)
}

// PublishArticle 发布文章
func (s *ToutiaoService) PublishArticle(ctx context.Context, title, content string, opts *toutiao.ArticleOptions) error {
	if err := toutiao.ValidateArticle(title, content, opts); err != nil {
		return err
	}

	b := browser.NewBrowser(false)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := toutiao.NewArticlePublishAction(page, s.cookieStore)
	return action.Publish(ctx, title, content, opts)
}

// GetArticleList 获取文章列表
func (s *ToutiaoService) GetArticleList(ctx context.Context, params *toutiao.ArticleListParams) (*toutiao.ArticleListResponse, error) {
	return toutiao.GetArticleList(ctx, params, s.cookieStore)
}

// DeleteArticle 删除文章
func (s *ToutiaoService) DeleteArticle(ctx context.Context, articleID string) error {
	return toutiao.DeleteArticle(ctx, articleID, s.cookieStore)
}

// GetAccountOverview 获取账户概览
func (s *ToutiaoService) GetAccountOverview(ctx context.Context) (*toutiao.AccountOverview, error) {
	return toutiao.GetAccountOverview(ctx, s.cookieStore)
}

// GetArticleStats 获取文章统计
func (s *ToutiaoService) GetArticleStats(ctx context.Context, articleID string) (*toutiao.ArticleStats, error) {
	return toutiao.GetArticleStats(ctx, articleID, s.cookieStore)
}

// GenerateReport 生成分析报告
func (s *ToutiaoService) GenerateReport(ctx context.Context, reportType string) (*toutiao.Report, error) {
	return toutiao.GenerateReport(ctx, reportType, s.cookieStore)
}
