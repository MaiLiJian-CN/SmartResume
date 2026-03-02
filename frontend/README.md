# SmartResume Frontend (Vue2)

## 开发启动

```bash
npm install
npm run serve
```

默认通过 `vue.config.js` 的 devServer 代理把 `/api` 转发到后端（避免 CORS）。

## 主要页面

- 登录：`src/views/Login.vue`
- 注册：`src/views/Register.vue`
- 首页/控制台：`src/views/Dashboard.vue`
- 简历编辑：`src/views/ResumeEditor.vue`

## 简历预览/导出

简历编辑页提供：

- `预览`：调用 `GET /api/resumes/:id/preview`，返回 HTML，并用 `iframe srcdoc` 展示
- `导出 PDF`：调用 `GET /api/resumes/:id/export`（后端导出），前端以 `blob` 下载

头像显示注意：

- 预览/导出渲染出来的 `<img src>` 由后端生成
- 生产环境务必设置后端 `PUBLIC_BASE_URL`，否则容易出现 `localhost` 导致头像在用户侧加载失败

