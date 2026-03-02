<template>
  <div class="page">
    <header class="hero">
      <div class="hero-carousel">
        <div
          v-for="(slide, index) in heroSlides"
          :key="slide.id"
          class="hero-slide"
          :style="slideStyle(slide, index)"
        ></div>
      </div>

      <div class="topbar">
        <div class="brand">
          <div class="logo">
            <img v-if="logoUrl" :src="logoUrl" alt="logo" />
            <span v-else>S</span>
          </div>
          <span>SmartResume</span>
        </div>
        <nav class="nav">
          <span>首页</span>
          <span>简历模板</span>
          <span>求职辅导</span>
        </nav>
        <div class="top-actions">
          <el-dropdown trigger="click" @command="handleUserCommand">
            <div class="user-chip" aria-label="user menu">
              <div class="avatar-circle">
                <img v-if="avatarUrl" :src="avatarUrl" alt="avatar" />
                <span v-else class="avatar-text">{{ avatarText }}</span>
              </div>
            </div>
            <el-dropdown-menu slot="dropdown" class="user-menu">
              <el-dropdown-item disabled class="user-email">
                <span class="email-dot">@</span>
                <span class="email-text">{{ userEmail || "unknown" }}</span>
              </el-dropdown-item>
              <el-dropdown-item command="start">开始写简历</el-dropdown-item>
              <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </el-dropdown>
        </div>
      </div>

      <div class="hero-body">
        <div class="hero-left">
          <h1>简历本，专业在线简历制作平台</h1>
          <p>模板精选 · 智能编辑 · 免费导出 · 一键投递</p>
          <div class="hero-actions">
            <el-button type="primary" class="cta" @click="startWithDefault">开始写简历</el-button>
            <div class="search">
              <input placeholder="搜索简历模板、简历范文" />
              <button aria-label="search">🔍</button>
            </div>
          </div>
        </div>
      </div>
    </header>

    <section class="section">
      <div class="section-title">
        <div>
          <h2>精选简历模板</h2>
          <span>HR 推荐的专业简历模板，一份标准的简历就长这样</span>
        </div>
        <div class="section-actions">
          <el-button @click="openTemplateCenter">模板配置中心</el-button>
        </div>
      </div>
      <div class="template-grid">
        <div class="template-card" v-for="tpl in templates" :key="tpl.id">
          <div class="template-thumb">
            <img v-if="tpl.thumbnail" :src="tpl.thumbnail" :alt="tpl.name" />
            <div v-else class="template-placeholder">暂无缩略图</div>
          </div>
          <div class="template-meta">
            <div class="template-name">{{ tpl.name }}</div>
            <div class="template-desc">{{ tpl.description }}</div>
          </div>
          <div class="template-actions">
            <el-button type="primary" size="mini" @click="useTemplate(tpl)">使用该模板</el-button>
            <el-button size="mini" @click="setPreferred(tpl)">
              {{ preferredTemplateId === tpl.id ? "已设为默认" : "设为默认" }}
            </el-button>
          </div>
        </div>
      </div>
    </section>

    <section class="section">
      <div class="section-title align">
        <h2>我的简历</h2>
        <div class="actions">
          <el-button @click="fetchData">刷新列表</el-button>
          <el-button type="primary" @click="startWithDefault">新建简历</el-button>
        </div>
      </div>

      <el-table v-if="items.length" :data="items" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="标题" />
        <el-table-column label="更新时间">
          <template slot-scope="scope">
            {{ formatTime(scope.row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160">
          <template slot-scope="scope">
            <el-button type="text" @click="open(scope.row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-else description="暂无简历" />
    </section>

    <section class="section">
      <div class="section-title align">
        <div>
          <h2>用户点评</h2>
          <span>对产品体验的真实反馈，会展示昵称与时间</span>
        </div>
        <div class="actions">
          <el-button @click="fetchReviews">刷新</el-button>
          <el-button type="primary" @click="openReviewDialog">写点评</el-button>
        </div>
      </div>

      <div class="review-grid" v-if="reviews.length">
        <div class="review-card" v-for="r in reviews" :key="r.id">
          <div class="review-head">
            <div class="review-nick">{{ r.nickname }}</div>
            <div class="review-time">{{ r.created_at }}</div>
          </div>
          <div class="review-content">{{ r.content }}</div>
        </div>
      </div>
      <el-empty v-else description="暂无点评" />
    </section>

    <el-dialog
      title="模板配置中心"
      :visible.sync="templateCenterVisible"
      width="720px"
    >
      <div class="template-center">
        <div v-for="tpl in templates" :key="tpl.id" class="template-center-item">
          <div class="template-thumb small">
            <img v-if="tpl.thumbnail" :src="tpl.thumbnail" :alt="tpl.name" />
            <div v-else class="template-placeholder">暂无缩略图</div>
          </div>
          <div class="template-info">
            <div class="template-name">{{ tpl.name }}</div>
            <div class="template-desc">{{ tpl.description }}</div>
            <div class="template-center-actions">
              <el-button type="primary" size="mini" @click="useTemplate(tpl)">使用模板</el-button>
              <el-button size="mini" @click="setPreferred(tpl)">
                {{ preferredTemplateId === tpl.id ? "默认模板" : "设为默认" }}
              </el-button>
            </div>
          </div>
        </div>
      </div>
      <span slot="footer" class="dialog-footer">
        <el-button @click="templateCenterVisible = false">关闭</el-button>
      </span>
    </el-dialog>

    <el-dialog title="写点评" :visible.sync="reviewDialogVisible" width="560px">
      <el-form :model="reviewForm" label-width="80px">
        <el-form-item label="评价内容" required>
          <el-input
            type="textarea"
            :rows="5"
            maxlength="2000"
            show-word-limit
            v-model="reviewForm.content"
            placeholder="请写下你对产品、体验、功能的评价（最多 2000 字）"
          />
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="reviewDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="reviewSubmitting" @click="submitReview">提交</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { listResumes } from "../api/resume"
import { listTemplates } from "../api/templates"
import { listReviews, createReview } from "../api/reviews"
import store from "../store"

export default {
  data() {
    return {
      items: [],
      templates: [],
      reviews: [],
      preferredTemplateId: localStorage.getItem("preferredTemplateId") || "",
      templateCenterVisible: false,
      logoUrl: "",
      userEmail: "",
      userId: 0,
      avatarUrl: "",
      reviewDialogVisible: false,
      reviewSubmitting: false,
      reviewForm: { content: "" },
      heroSlides: [
        { id: "slide-1", image: "" },
        { id: "slide-2", image: "" },
        { id: "slide-3", image: "" }
      ]
    }
  },
  computed: {
    avatarText() {
      if (this.userEmail) return this.userEmail.slice(0, 1).toUpperCase()
      return "U"
    }
  },
  async created() {
    this.initUserFromToken()
    await Promise.all([this.fetchData(), this.fetchTemplates(), this.fetchReviews()])
  },
  methods: {
    initUserFromToken() {
      const token = store.state.token || localStorage.getItem("token") || ""
      if (!token) return
      const parts = token.split(".")
      if (parts.length < 2) return
      try {
        const payload = JSON.parse(atob(parts[1].replace(/-/g, "+").replace(/_/g, "/")))
        this.userEmail = payload.email || ""
        this.userId = Number(payload.user_id || 0)
      } catch (e) {
        // ignore
      }

      // Optional: allow other pages to persist a profile avatar url.
      const cached = localStorage.getItem("profileAvatarUrl") || ""
      if (cached) {
        this.avatarUrl = cached
      }
    },
    slideStyle(slide, index) {
      if (slide.image) {
        return {
          backgroundImage: `url(${slide.image})`,
          animationDelay: `${index * 6}s`
        }
      }
      return {
        animationDelay: `${index * 6}s`
      }
    },
    async fetchTemplates() {
      try {
        const res = await listTemplates()
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || "模板加载失败")
          return
        }
        this.templates = res.data.data.items || []
      } catch (err) {
        this.$message.error("模板加载失败")
      }
    },
    async fetchData() {
      try {
        const res = await listResumes()
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || "获取失败")
          return
        }
        this.items = res.data.data.items || []
      } catch (err) {
        this.$message.error("获取失败")
      }
    },
    async fetchReviews() {
      try {
        const res = await listReviews()
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || "点评加载失败")
          return
        }
        this.reviews = res.data.data.items || []
      } catch (err) {
        this.$message.error("点评加载失败")
      }
    },
    openReviewDialog() {
      this.reviewForm.content = ""
      this.reviewDialogVisible = true
    },
    async submitReview() {
      const content = (this.reviewForm.content || "").trim()
      if (!content) {
        this.$message.warning("请填写评价内容")
        return
      }
      this.reviewSubmitting = true
      try {
        const res = await createReview({ content })
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || "提交失败")
          return
        }
        const item = res.data.data.item
        this.reviews = [item].concat(this.reviews || [])
        this.reviewDialogVisible = false
        this.$message.success("已提交")
      } catch (err) {
        this.$message.error("提交失败")
      } finally {
        this.reviewSubmitting = false
      }
    },
    open(item) {
      this.$router.push(`/resume/${item.id}`)
    },
    startWithDefault() {
      const templateId = this.preferredTemplateId
      if (templateId) {
        this.$router.push({ path: "/resume", query: { template: templateId } })
        return
      }
      this.$router.push("/resume")
    },
    useTemplate(tpl) {
      this.$router.push({ path: "/resume", query: { template: tpl.id } })
      this.templateCenterVisible = false
    },
    setPreferred(tpl) {
      this.preferredTemplateId = tpl.id
      localStorage.setItem("preferredTemplateId", tpl.id)
      this.$message.success(`已设为默认：${tpl.name}`)
    },
    openTemplateCenter() {
      this.templateCenterVisible = true
    },
    handleUserCommand(cmd) {
      if (cmd === "logout") {
        this.logout()
        return
      }
      if (cmd === "start") {
        this.startWithDefault()
      }
    },
    logout() {
      store.commit("clearToken")
      this.$router.push("/login")
    },
    formatTime(v) {
      if (!v) return "-"
      return new Date(v).toLocaleString()
    }
  }
}
</script>

<style scoped>
.page {
  font-family: "Noto Sans SC", "Source Han Sans SC", "Fira Sans", "Helvetica Neue", sans-serif;
  background: #f5f7fb;
  color: #0f172a;
}
.hero {
  position: relative;
  color: #fff;
  padding: 28px 24px 48px;
  overflow: hidden;
}
.hero-carousel {
  position: absolute;
  inset: 0;
  z-index: 0;
}
.hero-slide {
  position: absolute;
  inset: 0;
  background-size: cover;
  background-position: center;
  opacity: 0;
  animation: heroFade 18s infinite;
}
.hero-slide:nth-child(1) {
  background-image: linear-gradient(100deg, #5ad1ff 0%, #5a7bff 55%, #7b5cff 100%);
}
.hero-slide:nth-child(2) {
  background-image: linear-gradient(120deg, #62e3ff 0%, #6a8cff 50%, #a66bff 100%);
}
.hero-slide:nth-child(3) {
  background-image: linear-gradient(130deg, #4fd1c5 0%, #5f7bff 55%, #8b5cf6 100%);
}
@keyframes heroFade {
  0% { opacity: 0; }
  8% { opacity: 1; }
  30% { opacity: 1; }
  38% { opacity: 0; }
  100% { opacity: 0; }
}
.topbar {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 40px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  font-weight: 700;
  letter-spacing: 0.5px;
}
.logo {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.25);
  font-weight: 800;
  overflow: hidden;
}
.logo img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.nav {
  display: flex;
  gap: 24px;
  font-size: 14px;
  opacity: 0.9;
}
.top-actions {
  display: flex;
  gap: 12px;
}
.user-chip {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}
.avatar-circle {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.45);
  display: grid;
  place-items: center;
  overflow: hidden;
}
.avatar-circle img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.avatar-text {
  color: #fff;
  font-weight: 800;
}
.user-menu .user-email {
  cursor: default;
}
.email-dot {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #111827;
  color: #fff;
  display: inline-grid;
  place-items: center;
  font-size: 12px;
  margin-right: 8px;
}
.email-text {
  color: #111827;
}
.ghost {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.6);
  color: #fff;
}
.hero-body {
  position: relative;
  z-index: 1;
  display: grid;
  grid-template-columns: 1fr;
  gap: 24px;
  align-items: center;
  justify-items: center;
}
.hero-left {
  max-width: 880px;
  text-align: center;
}
.hero-left h1 {
  font-size: 34px;
  letter-spacing: 1px;
  margin-bottom: 12px;
}
.hero-left p {
  font-size: 16px;
  opacity: 0.9;
  margin-bottom: 22px;
}
.hero-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  flex-wrap: wrap;
}
.cta {
  background: #ffb15c;
  border-color: #ffb15c;
  color: #1f2937;
  font-weight: 600;
}
.search {
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.35);
  border-radius: 10px;
  padding: 6px 10px;
  gap: 8px;
  min-width: 280px;
}
.search input {
  border: none;
  outline: none;
  background: transparent;
  color: #fff;
  flex: 1;
}
.search button {
  border: none;
  background: rgba(255, 255, 255, 0.3);
  color: #fff;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  cursor: pointer;
}
.section {
  padding: 40px 24px;
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  text-align: left;
  margin-bottom: 24px;
}
.section-title h2 {
  font-size: 24px;
  margin-bottom: 8px;
}
.section-title span {
  color: #6b7280;
}
.section-title.align {
  text-align: left;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.section-actions {
  display: flex;
  align-items: center;
}
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 18px;
}
.template-card {
  background: #fff;
  border-radius: 14px;
  padding: 16px;
  box-shadow: 0 14px 30px rgba(15, 23, 42, 0.06);
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.template-thumb {
  height: 140px;
  border-radius: 10px;
  background: #eef2ff;
  overflow: hidden;
  display: grid;
  place-items: center;
}
.template-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.template-thumb.small {
  width: 120px;
  height: 90px;
}
.template-placeholder {
  color: #94a3b8;
  font-size: 12px;
}
.template-name {
  font-weight: 600;
  margin-bottom: 6px;
}
.template-desc {
  color: #6b7280;
  font-size: 12px;
}
.template-actions {
  display: flex;
  gap: 8px;
}
.template-center {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.template-center-item {
  display: flex;
  gap: 16px;
  align-items: center;
  padding: 12px;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
}
.template-info {
  flex: 1;
}
.template-center-actions {
  margin-top: 8px;
  display: flex;
  gap: 8px;
}
.review-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 14px;
}
.review-card {
  background: #fff;
  border-radius: 14px;
  padding: 14px 14px 12px;
  box-shadow: 0 14px 30px rgba(15, 23, 42, 0.06);
  border: 1px solid rgba(15, 23, 42, 0.06);
}
.review-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 8px;
}
.review-nick {
  font-weight: 700;
  color: #111827;
}
.review-time {
  font-size: 12px;
  color: #6b7280;
  white-space: nowrap;
}
.review-content {
  font-size: 13px;
  color: #374151;
  line-height: 1.7;
  white-space: pre-wrap;
}
.actions {
  display: flex;
  gap: 8px;
}
@media (max-width: 960px) {
  .hero-body {
    grid-template-columns: 1fr;
  }
  .nav {
    display: none;
  }
  .hero-left h1 {
    font-size: 28px;
  }
  .section-title.align {
    flex-direction: column;
    align-items: flex-start;
  }
  .section-title {
    flex-direction: column;
    align-items: flex-start;
  }
}
@media (max-width: 640px) {
  .topbar {
    flex-direction: column;
    align-items: flex-start;
  }
  .search {
    width: 100%;
  }
}
</style>
