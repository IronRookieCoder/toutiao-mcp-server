package toutiao

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/example/toutiao-mcp-server/configs"
	"github.com/example/toutiao-mcp-server/cookies"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	log "github.com/sirupsen/logrus"
)

// ArticleOptions 文章发布可选参数
type ArticleOptions struct {
	Images     []string `json:"images,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Category   string   `json:"category,omitempty"`
	CoverImage string   `json:"cover_image,omitempty"`
	Original   bool     `json:"original,omitempty"`
}

// ValidateArticle 校验文章参数
func ValidateArticle(title, content string, opts *ArticleOptions) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("title is required")
	}
	if utf8.RuneCountInString(title) > configs.MaxTitleLength {
		return fmt.Errorf("title exceeds %d characters limit", configs.MaxTitleLength)
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("content is required")
	}
	if utf8.RuneCountInString(content) > configs.MaxContentLength {
		return fmt.Errorf("content exceeds %d characters limit", configs.MaxContentLength)
	}
	return nil
}

// ArticlePublishAction 文章发布操作
type ArticlePublishAction struct {
	page        *rod.Page
	cookieStore cookies.Cookier
}

// NewArticlePublishAction 创建文章发布操作
func NewArticlePublishAction(page *rod.Page, cookieStore cookies.Cookier) *ArticlePublishAction {
	return &ArticlePublishAction{page: page, cookieStore: cookieStore}
}

// Publish 发布文章
func (a *ArticlePublishAction) Publish(ctx context.Context, title, content string, opts *ArticleOptions) error {
	if err := ValidateArticle(title, content, opts); err != nil {
		return err
	}

	// 导航到文章发布页
	log.Info("Navigating to article publish page...")
	if err := a.page.Navigate(configs.PublishArticle); err != nil {
		return fmt.Errorf("failed to navigate: %w", err)
	}
	if err := a.page.WaitLoad(); err != nil {
		return fmt.Errorf("failed to wait load: %w", err)
	}
	time.Sleep(2 * time.Second)

	// 检查登录状态
	info, _ := a.page.Info()
	if info != nil && (strings.Contains(info.URL, "login") || strings.Contains(info.URL, "auth")) {
		return fmt.Errorf("not logged in, redirected to: %s", info.URL)
	}

	// 输入标题
	if err := a.inputTitle(title); err != nil {
		return fmt.Errorf("failed to input title: %w", err)
	}

	// 输入正文
	if err := a.inputContent(content); err != nil {
		return fmt.Errorf("failed to input content: %w", err)
	}

	// 上传封面图片
	if opts != nil && opts.CoverImage != "" {
		if err := a.uploadCover(opts.CoverImage); err != nil {
			log.Warnf("Cover upload failed: %v", err)
		}
	}

	// 设置原创标记
	if opts != nil && opts.Original {
		a.setOriginal()
	}

	// 点击发布
	if err := a.clickPublish(); err != nil {
		return fmt.Errorf("failed to publish: %w", err)
	}

	log.Info("Article published successfully")
	return nil
}

func (a *ArticlePublishAction) inputTitle(title string) error {
	el, err := a.page.Timeout(10 * time.Second).Element(ArticleTitleInput)
	if err != nil {
		return fmt.Errorf("title input not found: %w", err)
	}
	return el.Input(title)
}

func (a *ArticlePublishAction) inputContent(content string) error {
	el, err := a.page.Timeout(10 * time.Second).Element(ArticleContentEditor)
	if err != nil {
		return fmt.Errorf("content editor not found: %w", err)
	}

	_ = el.Click(proto.InputMouseButtonLeft, 1)
	time.Sleep(500 * time.Millisecond)

	escaped := strings.ReplaceAll(content, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "`", "\\`")
	escaped = strings.ReplaceAll(escaped, "\n", "<br>")

	_, err = el.Eval(fmt.Sprintf(`() => {
		this.innerHTML = '<p>%s</p>';
		this.dispatchEvent(new Event('input', {bubbles: true}));
	}`, escaped))
	return err
}

func (a *ArticlePublishAction) uploadCover(coverPath string) error {
	// 三步封面上传：点击封面区域 -> 点击上传按钮 -> file input
	coverEl, err := a.page.Timeout(5 * time.Second).Element(ArticleCoverAdd)
	if err != nil {
		return fmt.Errorf("cover area not found: %w", err)
	}
	_ = coverEl.Click(proto.InputMouseButtonLeft, 1)
	time.Sleep(1 * time.Second)

	uploadEl, err := a.page.Timeout(3 * time.Second).Element(ArticleCoverUpload)
	if err != nil {
		return fmt.Errorf("upload button not found: %w", err)
	}
	_ = uploadEl.Click(proto.InputMouseButtonLeft, 1)
	time.Sleep(1 * time.Second)

	fileInput, err := a.page.Timeout(3 * time.Second).Element(`input[type='file']`)
	if err != nil {
		return fmt.Errorf("file input not found: %w", err)
	}
	return fileInput.SetFiles([]string{coverPath})
}

func (a *ArticlePublishAction) setOriginal() {
	selectors := []string{
		`//label[contains(., '原创')]`,
		`//span[contains(., '原创')]/parent::*`,
		`input[name='original']`,
	}
	for _, sel := range selectors {
		el, err := a.page.Timeout(3 * time.Second).Element(sel)
		if err == nil && el != nil {
			_ = el.Click(proto.InputMouseButtonLeft, 1)
			log.Info("Original checkbox clicked")
			return
		}
	}
	log.Warn("Original checkbox not found")
}

func (a *ArticlePublishAction) clickPublish() error {
	el, err := a.page.Timeout(10 * time.Second).Element(ArticlePublishButton)
	if err != nil {
		return fmt.Errorf("publish button not found: %w", err)
	}
	_ = el.Click(proto.InputMouseButtonLeft, 1)
	time.Sleep(3 * time.Second)
	return nil
}
