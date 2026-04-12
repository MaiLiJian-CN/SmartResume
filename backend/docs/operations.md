# 项目操作指南（V2）

本文档用于你后续执行初始化与部署时的操作对齐。

## 一、初始化（/init 对应的操作）

首次启动建议用仓库根目录脚本：

```bash
DB_USER=many DB_PASS=Welcome12 ./init.sh
```

脚本会做：

- 创建数据库 `smart_resume`
- 顺序执行 `backend/storage/migrations/*.sql`
- 导入模板种子（`backend/storage/templates/*.json`）

手工执行也可以：

```bash
mysql -h 127.0.0.1 -u many -pWelcome12 < backend/storage/migrations/001_init.sql
mysql -h 127.0.0.1 -u many -pWelcome12 < backend/storage/migrations/002_templates.sql
...
```

## 二、启动/停止

推荐使用脚本管理进程与日志：

```bash
./smartset.sh start
./smartset.sh status
./smartset.sh logs
./smartset.sh stop
```

日志与 PID：

- 日志：`logs/`
- PID：`run/`

## 三、后端配置要点

`backend/.env`（由 `backend/.env.example` 复制）：

- `MYSQL_DSN`
- `JWT_SECRET`
- `PUBLIC_BASE_URL`

`PUBLIC_BASE_URL` 很关键：

- 用于预览/导出 HTML 拼接 `uploads` 资源的绝对 URL
- 生产环境建议设置为你的公网访问地址（如 `http://115.190.126.145:8088`）

## 四、PDF 中文字体

后端导出 PDF 使用 headless Chrome。

服务器必须安装中文字体，否则中文会变方框。Ubuntu：

```bash
sudo apt update
sudo apt install -y fonts-noto-cjk fonts-noto-cjk-extra
sudo fc-cache -fv
```

## 五、简历内容（V2 模块化）

核心结构：`basic + modules`。

- list 模块：大标题 + 一行（time/org/role）+ 一段富文本（detail_html）
- text 模块：大标题 + 富文本（content_html）
- 标题不写死，用户可编辑

前端编辑器文件：

- `frontend/src/views/ResumeEditor.vue`
- 富文本组件：`frontend/src/components/RichTextEditor.vue`

## 六、接口与表结构

- API：`docs/api.md`
- DB：`docs/schema.md`

