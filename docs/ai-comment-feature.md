# Memos AI 评论功能

## 功能概述

AI 评论功能允许用户在备忘录中 @AI 助手，系统会自动调用 DIFY API 生成评论内容，并作为评论添加到备忘录中。

## 配置说明

AI 评论功能需要通过配置文件进行配置。配置文件位于 `config/dify.yaml`，格式如下：

```yaml
baseUrl: "https://your-dify-api-base.com/v1" # DIFY API 基础 URL (需根据实际情况修改)
enableAiComment: true                         # AI 评论开关 (true/false)
appConfigs:
  - name: "夸夸小助手"                           # AI 应用1 名称
    apiKey: "app-1s0HUASnlNcSxpzY6chi6Duj"     # AI 应用1 秘钥 (请填写真实的秘钥)
    CreatorUsername: "kuakua"                  # 夸夸小助手在 Memos 系统中的用户 ID (请修改为真实存在的用户名)
  # 你可以添加更多应用配置
  # - name: "能量小助手"
  #   apiKey: "your-other-api-key-2"
  #   CreatorUsername: "energy"                # 能量小助手在 Memos 系统中的用户名
```

### 配置项说明

- `baseUrl`: DIFY API 的基础 URL，例如 `https://api.dify.ai/v1` 或自己部署的 DIFY 服务地址
- `enableAiComment`: AI 评论功能开关，设置为 `true` 启用，`false` 禁用
- `appConfigs`: AI 应用配置列表，可以配置多个 AI 应用
  - `name`: AI 应用名称，用户在备忘录中 @此名称 可以触发该 AI 应用
  - `apiKey`: DIFY API 密钥，从 DIFY 平台获取
  - `CreatorUsername`: AI 应用在 Memos 系统中对应的用户名，必须是系统中已存在的用户

## 使用方法

1. 确保已在 Memos 系统中创建了对应的 AI 助手用户账号（例如 "kuakua"）
2. 在备忘录中使用 @AI助手名称 格式提及 AI 助手，例如：`@夸夸小助手 请帮我评价一下这个想法`
3. 系统会自动调用 DIFY API 生成评论，并以 AI 助手的身份添加为评论

## 工作原理

1. 用户创建包含 @AI助手 的备忘录
2. 系统检测到 @AI助手 提及
3. 系统调用对应 AI 助手的 DIFY API 生成评论内容
4. 系统以 AI 助手的身份创建评论并关联到原备忘录
5. 评论会像普通用户评论一样显示在备忘录下方

## 注意事项

- AI 评论功能需要 DIFY API 支持，请确保配置了正确的 API 密钥和基础 URL
- AI 助手用户必须是系统中已存在的用户，请先创建对应的用户账号
- 如果 DIFY API 返回空内容，系统不会创建评论
- 可以通过设置 `enableAiComment: false` 随时禁用 AI 评论功能
