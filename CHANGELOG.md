# 更新记录

本项目的版本号遵循语义化版本：新功能增加次版本号，兼容性修复增加修订号。每次更新前同步修改 `VERSION`、`main.go` 的 `appVersion`、`app.manifest`（含重新生成 `rsrc_windows_amd64.syso`）、本文件、README 中的版本号，并重新生成 `dist/` 下的 Windows 发布包。

## v1.1.0 - 2026-12-18

### 新增
- AI 修改收藏：支持 OpenAI 兼容接口（DeepSeek / OpenAI / OpenRouter / 硅基流动 / Moonshot / 本地 Ollama / 自定义），先预览每条游戏的字段变化，确认后批量写入，写入前自动备份。
- AI 联网搜索：支持 Bing RSS（免 Key）/ Tavily / Brave Search / SearXNG；模型先判断是否需要联网并生成搜索词，预览中显示搜索词、结果数量和参考来源。
- AI 与搜索设置自动保存：搜索服务切换立即保存，API Key 填入后防抖自动保存，同时保留「保存设置」手动按钮；设置写入 `pxpal-config.json`，API Key 不回显。
- PxPal 双向同步支持修改已有记录：优先通过远端记录 ID 匹配，支持字段级修改；预览显示新增 / 修改数量、逐条游戏和字段变更（修改前 → 修改后），同步窗口使用固定高度滚动列表。
- 封面按 PxPal 前端 cover 组件规则渲染：平台卡盒（塑料盒 / 透明盒）、平台横幅、平台标识、卡盒比例和封面裁切与 PxPal 对齐；仍不内置游戏封面图。

### 修复
- 修复 CNY 记录因 PxPal 返回等值 `localizedPrice` 而在同步预览中误报「本币价格 未填写 → 230」的问题；本币记录忽略并清空该字段，外币记录仍正常比较。
- PIN 输入框改为明文显示，不做密码掩码。

### 发布
- 版本号升级到 `1.1.0`。
- 新增 `VERSION`、`CHANGELOG.md` 和按版本生成 Release 的通用工作流。

## v1.0.0 - 2026-12-17

### 新增
- 首个正式版本：单文件 Windows 程序、WebView2 窗口、PxPal 双向同步、IGDB 直连搜索、导入 / 导出、窗口大小记忆、PSN 头像同步。
- 移除内置封面图片，改为按记录的 `gameIconUrl` 在线显示封面。

### 修复
- 移除了单独 exe 的 Release 附件，只保留 Windows 压缩包。
