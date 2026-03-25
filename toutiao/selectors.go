package toutiao

// 页面选择器常量

// 登录页选择器
const (
	LoginUsernameInput = `input[placeholder*='手机号'], input[placeholder*='账号'], input[name='mobile'], input[type='tel']`
	LoginPasswordInput = `input[placeholder*='密码'], input[type='password'], input[name='password']`
	LoginSubmitButton  = `button[type='submit'], button.btn-login, //button[contains(., '登录')]`
)

// 文章发布页选择器
const (
	ArticleTitleInput    = `textarea[placeholder*='请输入文章标题']`
	ArticleContentEditor = `.ProseMirror`
	ArticleCoverAdd      = `div.article-cover-add`
	ArticleCoverUpload   = `div.btn-upload-handle.upload-handler`
	ArticlePublishButton = `button.publish-btn.publish-btn-last`
)

// 微头条发布页选择器 - 多选择器回退
var MicroEditorSelectors = []string{
	`.ProseMirror`,
	`[contenteditable='true']`,
	`textarea`,
	`div[role='textbox']`,
}

var MicroPublishButtonSelectors = []string{
	`button.publish-content`,
	`//button[contains(., '发布')]`,
	`button[class*='publish']`,
}
