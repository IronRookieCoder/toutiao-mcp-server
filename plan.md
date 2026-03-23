# 今日头条 MCP 服务技术方案

## Context

在当前仓库中从零构建今日头条 MCP 服务，目标覆盖：

- 登录态管理
- 图文文章发布
- 微头条发布
- 草稿保存与草稿查询
- 内容列表与删除
- 数据读取与分析

当前仓库几乎为空，需要完整搭建 Go 项目骨架、MCP 工具、HTTP API 和头条业务层。

参考来源：

- 架构参考：`C:\Users\demo\Desktop\xiaohongshu-mcp`
- API / 抓包参考：`D:\example\toutiao_mcp_server`、`D:\example\toutiao-mcp`
- 草稿接口抓包：`D:\example\toutiao-mcp\api\draft.txt`

---

## 一、技术选型

| 维度         | 选型                                            | 理由                                 |
| ------------ | ----------------------------------------------- | ------------------------------------ |
| 语言         | Go 1.24+                                        | 与参考 Go 项目一致，便于复用架构模式 |
| MCP SDK      | `github.com/modelcontextprotocol/go-sdk` v0.7.0 | 官方 SDK                             |
| 浏览器自动化 | `github.com/go-rod/rod` v0.116.2                | 免 ChromeDriver，适合登录与发布场景  |
| HTTP 框架    | `github.com/gin-gonic/gin` v1.10.1              | 同时暴露 MCP 与 HTTP API             |
| 日志         | `github.com/sirupsen/logrus` v1.9.3             | 结构化日志                           |
| 浏览器封装   | `github.com/xpzouying/headless_browser`         | 参考项目已验证                       |

### 关键技术决策

1. **采用账密登录主线，不使用二维码方案**
   登录工具名保留为 `login_with_credentials`，主路径为浏览器自动化进入登录页、填写账号密码并提交；若平台触发短信验证码、二次校验或风控挑战，登录流程允许在同一浏览器会话内人工补充完成，随后持久化 Cookie。

2. **发布类能力优先使用浏览器自动化**
   图文文章、微头条、草稿保存都优先走 Rod 自动化页面操作，避免过早依赖未完全稳定的签名接口。

3. **查询 / 删除 / 统计优先使用 HTTP API**
   已有参考项目证明文章列表、删除、分析和草稿保存存在 HTTP 端点，优先复用；如遇鉴权或签名变化，再降级为浏览器兜底。

4. **整体架构复用小红书 Go 项目**
   根包负责服务装配与工具注册，`./toutiao/` 子包承载头条业务动作，保持清晰分层。

---

## 二、目录结构

```
toutiao-mcp-server/
├── main.go                    # 入口，解析参数并启动服务
├── app_server.go              # AppServer（mcpServer + router + httpServer）
├── mcp_server.go              # MCP 工具参数结构体、工具注册、withPanicRecovery
├── mcp_handlers.go            # handleXxx 方法，负责参数校验与结果转换
├── handlers_api.go            # HTTP API handler（Gin）
├── routes.go                  # 路由配置（/mcp、/health、/api/v1/*）
├── service.go                 # ToutiaoService 业务编排层
├── types.go                   # 公共类型
├── middleware.go              # CORS、错误恢复
├── go.mod
├── go.sum
├── README.md
├── .gitignore
│
├── configs/
│   ├── browser.go             # headless、浏览器路径、超时配置
│   ├── urls.go                # URL 常量与 API 端点
│   └── content.go             # 标题、正文、图片、草稿限制
│
├── cookies/
│   └── cookies.go             # Cookier 接口与本地持久化实现
│
├── browser/
│   └── browser.go             # NewBrowser 工厂函数
│
├── toutiao/
│   ├── login.go               # 账密登录、登录检测、Cookie 同步
│   ├── navigate.go            # 页面导航辅助
│   ├── publish_article.go     # 文章发布
│   ├── publish_micro.go       # 微头条发布
│   ├── draft_micro.go         # 微头条草稿保存
│   ├── article_list.go        # 内容列表查询（含草稿）
│   ├── article_manage.go      # 文章 / 草稿删除与后续管理扩展
│   ├── analytics.go           # 数据分析
│   ├── selectors.go           # 页面选择器常量
│   └── types.go               # 业务层类型
│
└── pkg/
    └── downloader/
        └── image.go           # 图片下载、路径校验、格式处理
```

---

## 三、一期 MCP 工具清单（11 个）

### 3.1 认证管理（3 个）

| 工具                     | 描述                                  | 参数                           | Hint        |
| ------------------------ | ------------------------------------- | ------------------------------ | ----------- |
| `login_with_credentials` | 使用账号密码启动登录流程并保存 Cookie | username(必填), password(必填) | Destructive |
| `check_login_status`     | 检查当前登录状态                      | 无                             | ReadOnly    |
| `delete_cookies`         | 删除本地 Cookie，重置登录状态         | 无                             | Destructive |

### 3.2 内容发布与草稿（3 个）

| 工具                    | 描述           | 参数                                                                      | Hint        |
| ----------------------- | -------------- | ------------------------------------------------------------------------- | ----------- |
| `publish_article`       | 发布图文文章   | title(必填), content(必填), images, tags, category, cover_image, original | Destructive |
| `publish_micro_post`    | 发布微头条     | content(必填), images(最多9张), topic                                     | Destructive |
| `save_micro_post_draft` | 保存微头条草稿 | content(必填), images(最多9张), topic                                     | Destructive |

### 3.3 内容管理（2 个）

| 工具               | 描述                                | 参数                                                               | Hint        |
| ------------------ | ----------------------------------- | ------------------------------------------------------------------ | ----------- |
| `get_article_list` | 获取内容列表，支持按草稿/已发布筛选 | page(默认1), page_size(默认20), status(all/published/draft/review) | ReadOnly    |
| `delete_article`   | 删除文章或草稿                      | article_id(必填)                                                   | Destructive |

### 3.4 数据分析（3 个）

| 工具                   | 描述             | 参数                                          | Hint     |
| ---------------------- | ---------------- | --------------------------------------------- | -------- |
| `get_account_overview` | 获取账户数据概览 | 无                                            | ReadOnly |
| `get_article_stats`    | 获取文章统计数据 | article_id(必填)                              | ReadOnly |
| `generate_report`      | 生成分析报告     | report_type(daily/weekly/monthly, 默认weekly) | ReadOnly |

### 二期扩展工具（不计入一期交付）

- `save_article_draft`
- `publish_draft`
- `get_draft_detail`

说明：当前本地证据最明确的是微头条草稿保存接口与草稿列表筛选，一期先交付“微头条草稿 + 草稿查询”，文章草稿保存与草稿二次发布留作二期扩展。

---

## 四、关键 URL、接口与选择器

### 4.1 关键页面 URL

```text
LoginPage:       https://mp.toutiao.com/auth/page/login/
Homepage:        https://mp.toutiao.com/profile_v4/index
PublishArticle:  https://mp.toutiao.com/profile_v4/graphic/publish
PublishMicro:    https://mp.toutiao.com/profile_v4/weitoutiao/publish?from=toutiao_pc
PublishMicroAlt: https://mp.toutiao.com/profile_v4/ugc/weitt-new
```

### 4.2 优先使用的 API 端点

```text
ArticleList:       https://mp.toutiao.com/mp/agw/article/list/
DeleteArticle:     https://mp.toutiao.com/mp/agw/article/delete/
UploadImage:       https://mp.toutiao.com/mp/agw/media/upload_image/
ArticleStats:      https://mp.toutiao.com/mp/agw/article/article_read_detail/
SaveMicroDraft:    https://mp.toutiao.com/mp/agw/draft/save_ugc_draft
```

说明：

- `SaveMicroDraft` 已有本地抓包证据，见 `D:\example\toutiao-mcp\api\draft.txt`
- `ArticleList` 的 `status=draft` 已在两个参考实现中使用
- 若 `DeleteArticle` 对草稿 ID 不兼容，则增加浏览器删除兜底流程

### 4.3 页面选择器

```text
# 文章发布页
标题输入:    textarea[placeholder*='请输入文章标题']
正文编辑器:   .ProseMirror
封面上传:    div.article-cover-add
发布按钮:    button.publish-btn.publish-btn-last

# 微头条发布页
编辑器:      .ProseMirror / [contenteditable='true'] / textarea
发布按钮:    button.publish-content / //button[contains(., '发布')]
草稿按钮:    需以实际页面按钮文案和 class 为准，首轮开发时抓取确认
```

---

## 五、核心实现模式

### 5.1 Service 层模式

```go
func (s *ToutiaoService) SaveMicroPostDraft(ctx context.Context, req *SaveMicroDraftRequest) (*SaveMicroDraftResponse, error) {
    b := newBrowser()
    defer b.Close()

    page := b.NewPage()
    defer page.Close()

    action := toutiao.NewMicroDraftAction(page)
    return action.Save(ctx, req)
}
```

### 5.2 MCP Handler 模式

```go
func (s *AppServer) handleSaveMicroPostDraft(ctx context.Context, args map[string]interface{}) *MCPToolResult {
    req := 从 args 构造 SaveMicroDraftRequest
    result, err := s.toutiaoService.SaveMicroPostDraft(ctx, req)
    return 转换为 MCPToolResult
}
```

### 5.3 工具注册模式

```go
mcp.AddTool(server, &mcp.Tool{Name: "save_micro_post_draft", ...},
    withPanicRecovery("save_micro_post_draft", func(ctx context.Context, req *mcp.CallToolRequest, args SaveMicroDraftArgs) {
        argsMap := 转换参数
        result := appServer.handleSaveMicroPostDraft(ctx, argsMap)
        return convertToMCPResult(result), nil, nil
    }),
)
```

---

## 六、里程碑划分

### M1：项目骨架 + 账密登录（P0）

- 初始化 `go.mod` 与基础目录结构
- 完成 `./configs`、`./cookies`、`./browser` 基础设施
- 实现 `./toutiao/login.go`
- 提供 `login_with_credentials`、`check_login_status`、`delete_cookies`
- 建立 Cookie 持久化与登录态复用

**验证**

- MCP 调用 `login_with_credentials`
- 浏览器进入头条登录页，自动填写账号密码并提交
- 若触发验证码 / 风控，则在同一会话内补充完成
- `check_login_status` 返回已登录

### M2：微头条发布 + 微头条草稿（P0）

- 实现 `./toutiao/publish_micro.go`
- 实现 `./toutiao/draft_micro.go`
- 实现图片处理 `./pkg/downloader/image.go`
- 提供 `publish_micro_post`
- 提供 `save_micro_post_draft`

**验证**

- 微头条文本发布成功
- 微头条图文发布成功
- 微头条草稿保存成功
- `get_article_list(status=draft)` 能查询到草稿记录

### M3：文章发布（P1）

- 实现 `./toutiao/publish_article.go`
- 提供 `publish_article`
- 完成文章封面、正文、原创标记等参数处理

**验证**

- 文章发布成功
- 发布后 `get_article_list(status=published)` 可见新内容

### M4：内容管理（P1）

- 实现 `./toutiao/article_list.go`
- 实现 `./toutiao/article_manage.go`
- 提供 `get_article_list`
- 提供 `delete_article`
- 明确草稿与已发布内容的统一返回结构

**验证**

- `status=all/published/draft/review` 均可查询
- 草稿列表与已发布列表字段兼容
- 文章 / 草稿删除流程可用

### M5：数据分析（P2）

- 实现 `./toutiao/analytics.go`
- 提供 `get_account_overview`
- 提供 `get_article_stats`
- 提供 `generate_report`

**验证**

- 返回账户概览
- 返回单篇文章统计
- 周报 / 日报 / 月报生成成功

### M6：完善与扩展（P2）

- README、使用示例、部署说明
- 错误处理、日志、超时与重试优化
- 二期扩展预研：`save_article_draft`、`publish_draft`、`get_draft_detail`
- 端到端测试与回归测试

---

## 七、关键参考文件

| 用途               | 文件路径                                                   |
| ------------------ | ---------------------------------------------------------- |
| MCP 工具注册模式   | `C:\Users\demo\Desktop\xiaohongshu-mcp\mcp_server.go`      |
| 业务编排层模式     | `C:\Users\demo\Desktop\xiaohongshu-mcp\service.go`         |
| AppServer 生命周期 | `C:\Users\demo\Desktop\xiaohongshu-mcp\app_server.go`      |
| 登录流程参考       | `D:\example\toutiao-mcp\src\lib\auth.ts`                   |
| 微头条发布参考     | `D:\example\toutiao-mcp\src\lib\publisher.ts`              |
| Python 参考实现    | `D:\example\toutiao_mcp_server\toutiao_mcp_server`         |
| 草稿保存抓包       | `D:\example\toutiao-mcp\api\draft.txt`                     |
| 浏览器初始化模式   | `C:\Users\demo\Desktop\xiaohongshu-mcp\browser\browser.go` |

---

## 八、验证方案

1. **登录验证**
   启动服务 → 调用 `login_with_credentials` → 浏览器自动进入登录页并填写账号密码 → 如有验证码则在同会话完成 → `check_login_status` 返回已登录

2. **微头条验证**
   登录后 → 调用 `publish_micro_post` → 验证平台出现新微头条

3. **草稿验证**
   调用 `save_micro_post_draft` → 返回保存成功 → 调用 `get_article_list(status=draft)` 能看到草稿

4. **文章验证**
   调用 `publish_article` → 验证发布成功 → `get_article_list(status=published)` 能看到新文章

5. **分析验证**
   调用 `get_account_overview`、`get_article_stats`、`generate_report` → 返回有效统计数据

6. **HTTP API 验证**
   使用 `curl` 或 Postman 请求 `/api/v1/*` 对应端点，确认返回结构与 MCP 保持一致
