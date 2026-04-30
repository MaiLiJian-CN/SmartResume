<template>
  <div class="page">
    <div class="topbar">
      <div>
        <el-button class="back-btn" icon="el-icon-arrow-left" @click="goBack">返回</el-button>
        <h2>简历编辑</h2>
        <p class="subtitle">模块化编辑：模块可增删、标题可改、顺序可调，右侧实时预览。</p>
      </div>
      <div class="actions-wrap">
        <div class="actions">
          <el-button @click="openPreview">预览</el-button>
          <el-button @click="exportPdf">导出 PDF</el-button>
          <el-button @click="save">保存</el-button>
          <el-badge :value="analysisCount" :hidden="!analysisCount && !aiAnalyzing" class="analysis-badge">
            <el-button @click="openAiDrawer">查看建议</el-button>
          </el-badge>
          <el-button type="primary" :loading="aiAnalyzing" @click="analyze">
            {{ aiAnalyzing ? 'AI 分析中...' : 'AI 分析' }}
          </el-button>
        </div>
        <div v-if="aiAnalyzing" class="ai-progress">
          <i class="el-icon-loading"></i>
          <span>AI 正在分析，建议会显示在右侧面板（已等待 {{ aiElapsedSec }}s）</span>
        </div>
      </div>
    </div>

    <div class="grid">
      <el-card class="panel">
        <el-form :model="form" label-width="90px">
          <el-form-item label="简历标题">
            <el-input v-model="form.title" placeholder="例如：安全测试实习生-麦立健" />
          </el-form-item>
        </el-form>

        <div class="section-title">基础信息</div>
        <el-form :model="content.basic" label-width="90px">
          <el-form-item label="头像">
            <div class="avatar-row">
              <el-upload
                class="avatar-uploader"
                :show-file-list="false"
                :auto-upload="true"
                action=""
                accept="image/*"
                :http-request="handleAvatarUpload"
              >
                <div class="avatar-box">
                  <img v-if="content.basic.avatar_url" :src="content.basic.avatar_url" class="avatar-img" />
                  <div v-else class="avatar-placeholder">上传照片</div>
                </div>
              </el-upload>
              <div class="avatar-tip">建议使用正面证件照，背景简洁。</div>
            </div>
          </el-form-item>
          <el-form-item label="姓名">
            <el-input v-model="content.basic.name" />
          </el-form-item>
          <el-form-item label="性别">
            <el-radio-group v-model="content.basic.gender">
              <el-radio label="男">男</el-radio>
              <el-radio label="女">女</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="年龄">
            <el-input-number v-model="content.basic.age" :min="15" :max="90" controls-position="right" />
          </el-form-item>
          <el-form-item label="经验">
            <el-select v-model="content.basic.experience" placeholder="请选择工作经验" style="width: 100%">
              <el-option label="在校生" value="在校生" />
              <el-option label="应届生" value="应届生" />
              <el-option label="无经验" value="无经验" />
              <el-option v-for="n in 9" :key="'exp-' + n" :label="`${n}年`" :value="`${n}年`" />
              <el-option label="10年以上" value="10年以上" />
            </el-select>
          </el-form-item>
          <el-form-item label="手机">
            <el-input v-model="content.basic.phone" />
          </el-form-item>
          <el-form-item label="邮箱">
            <el-input v-model="content.basic.email" />
          </el-form-item>
        </el-form>

        <div class="section-title row">
          <span>模块</span>
          <div class="row-actions">
            <el-button size="mini" type="primary" @click="addModule('list')">+ 添加列表模块</el-button>
            <el-button size="mini" @click="addModule('text')">+ 添加文本模块</el-button>
          </div>
        </div>

        <div class="modules">
          <el-card v-for="(m, idx) in sortedModules" :key="m.id" class="module">
            <div class="module-head">
              <el-input v-model="m.title" size="mini" placeholder="模块标题（可改）" class="module-title" />
              <div class="module-actions">
                <el-switch v-model="m.enabled" active-text="显示" inactive-text="隐藏" />
                <el-button size="mini" @click="moveUp(m.id)" :disabled="idx === 0">上移</el-button>
                <el-button size="mini" @click="moveDown(m.id)" :disabled="idx === sortedModules.length - 1">下移</el-button>
                <el-button size="mini" type="danger" @click="removeModule(m.id)">删除模块</el-button>
              </div>
            </div>

            <div v-if="m.type === 'list'" class="module-body">
              <div class="item" v-for="(it, itIdx) in m.items" :key="m.id + ':' + itIdx">
                <div class="item-row">
                  <el-input v-model="it.time" size="mini" placeholder="时间（如 2025/07-至今）" />
                  <el-input v-model="it.org" size="mini" placeholder="组织（公司/学校/项目）" />
                  <el-input v-model="it.role" size="mini" placeholder="岗位/角色/专业" />
                  <el-button size="mini" type="danger" @click="removeItem(m.id, itIdx)">删除本条</el-button>
                </div>
                <rich-text-editor
                  v-model="it.detail_html"
                  :font-size.sync="it.detail_style.font_size"
                  :line-height.sync="it.detail_style.line_height"
                  placeholder="补充具体内容（支持富文本）"
                />
              </div>
              <el-button plain size="mini" @click="addItem(m.id)">+ 新增一条</el-button>
            </div>

            <div v-else class="module-body">
              <rich-text-editor
                v-model="m.content_html"
                :font-size.sync="m.content_style.font_size"
                :line-height.sync="m.content_style.line_height"
                placeholder="补充内容（支持富文本）"
              />
            </div>
          </el-card>
        </div>
      </el-card>

      <el-card class="panel preview">
        <div class="live-toolbar">
          <div class="page-hint" :class="{ over: isOverOnePage }">{{ pageHint }}</div>
          <div class="live-actions">
            <el-button size="mini" type="primary" :disabled="!isOverOnePage" @click="fitToOnePage">
              适配1页
            </el-button>
            <el-button size="mini" :disabled="Number(pageFitScale) === 1" @click="resetPageFit">
              重置
            </el-button>
          </div>
        </div>

        <div class="preview-stage">
          <div v-if="analysisRequested || analysisAvailable || aiAnalyzing" class="analysis-pill" @click="openAiDrawer">
            <span class="analysis-pill-title">AI 建议</span>
            <span class="analysis-pill-count">{{ analysisBadgeText }}</span>
          </div>
          <div class="live-preview-frame" v-loading="livePreviewLoading">
            <iframe
              v-if="livePreviewHtml"
              ref="liveIframe"
              class="iframe"
              :srcdoc="livePreviewHtml"
              sandbox="allow-same-origin"
              @load="onLiveIframeLoad"
            ></iframe>
            <el-empty v-else description="暂无预览内容" />
          </div>
        </div>
      </el-card>
    </div>

    <el-drawer
      :visible.sync="aiDrawerVisible"
      :with-header="false"
      :append-to-body="true"
      size="460px"
      custom-class="ai-drawer"
    >
      <div class="ai-drawer-panel">
        <div class="ai-drawer-head">
          <div>
            <div class="ai-drawer-title">AI 简历协作</div>
            <div class="ai-drawer-subtitle">先做第一轮分析，再根据模块追问生成一版新的模块内容</div>
          </div>
          <el-button type="text" icon="el-icon-close" @click="aiDrawerVisible = false"></el-button>
        </div>

        <div class="ai-drawer-body">
          <div v-if="aiAnalyzing || aiGeneratingDraft" class="ai-status-card">
            <div class="ai-status-icon">
              <i class="el-icon-loading"></i>
            </div>
            <div class="ai-status-title">{{ aiAnalyzing ? 'AI 正在分析简历' : 'AI 正在生成新版简历内容' }}</div>
            <div class="ai-status-text">已等待 {{ aiElapsedSec }}s，请保持当前页面，结果会直接显示在这里。</div>
          </div>

          <div v-else-if="analysisError" class="ai-status-card error">
            <div class="ai-status-title">本次分析未完成</div>
            <div class="ai-status-text">{{ analysisError }}</div>
          </div>

          <el-empty
            v-else-if="!analysisRequested"
            description="点击“AI 分析”后，建议会显示在这里"
          />

          <template v-else-if="analysisAvailable">
            <div v-if="analysisData.overall_score !== null" class="ai-score-panel">
              <div class="ai-score-main">
                <div class="ai-score-label">综合评分</div>
                <div class="ai-score-value">{{ analysisData.overall_score }}</div>
                <div class="ai-score-total">/ 100</div>
              </div>
              <div v-if="analysisData.score_breakdown.length" class="ai-score-grid">
                <div v-for="(item, idx) in analysisData.score_breakdown" :key="'score-' + idx" class="ai-score-card">
                  <div class="ai-score-card-head">
                    <span class="ai-score-card-label">{{ item.label || item.key }}</span>
                    <span class="ai-score-card-value">{{ item.score }}</span>
                  </div>
                  <div v-if="item.comment" class="ai-score-card-text">{{ item.comment }}</div>
                </div>
              </div>
            </div>

            <div class="ai-summary-card">
              <div class="ai-summary-label">摘要</div>
              <div class="ai-summary-text">{{ analysisData.summary || '暂无摘要' }}</div>
            </div>

            <div v-if="analysisData.advice" class="ai-advice-card">
              <div class="ai-summary-label">总体建议</div>
              <div class="ai-summary-text">{{ analysisData.advice }}</div>
            </div>

            <div v-if="analysisData.module_questions.length" class="ai-question-panel">
              <div class="ai-section-head">
                <div class="ai-section-title">第二轮补充信息</div>
                <div class="ai-section-text">回答这些模块追问后，AI 会只改模块内容，不改基础信息。</div>
              </div>
              <div class="ai-question-list">
                <div v-for="(q, idx) in analysisData.module_questions" :key="'q-' + q.id" class="ai-question-item">
                  <div class="ai-question-meta">
                    <span class="ai-question-index">{{ idx + 1 }}</span>
                    <span class="ai-question-module">{{ q.module_title || q.module_id }}</span>
                  </div>
                  <div class="ai-question-text">{{ q.question }}</div>
                  <div v-if="q.reason" class="ai-question-reason">{{ q.reason }}</div>
                  <el-input
                    v-model="aiQuestionAnswers[q.id]"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    :placeholder="q.placeholder || '请输入补充信息'"
                  />
                </div>
              </div>
              <div class="ai-action-bar">
                <el-button type="primary" :loading="aiGeneratingDraft" @click="generateAiDraft">生成新版模块内容</el-button>
              </div>
            </div>

            <div class="ai-suggestion-list">
              <div v-for="(it, idx) in analysisData.suggestions" :key="'s-' + idx" class="ai-suggestion-item">
                <div class="ai-suggestion-head">
                  <el-tag size="mini" :type="severityTagType(it.severity)">{{ severityLabel(it.severity) }}</el-tag>
                  <span class="ai-issue">{{ idx + 1 }}. {{ it.issue || '可优化项' }}</span>
                </div>
                <div v-if="it.suggestion" class="ai-suggestion-text">{{ it.suggestion }}</div>
                <code v-if="it.path" class="ai-path">{{ it.path }}</code>
              </div>
            </div>

            <div v-if="aiRewriteError" class="ai-status-card error ai-inline-status">
              <div class="ai-status-title">新版内容未生成</div>
              <div class="ai-status-text">{{ aiRewriteError }}</div>
            </div>

            <div v-if="hasAiDraft" class="ai-draft-card">
              <div class="ai-section-head">
                <div class="ai-section-title">新版模块内容已生成</div>
                <div class="ai-section-text">{{ aiRewriteSummary || 'AI 已生成一版新的模块内容。' }}</div>
              </div>
              <div v-if="aiRewriteChangedModules.length" class="ai-chip-list">
                <span v-for="item in aiRewriteChangedModules" :key="'changed-' + item.module_id" class="ai-chip">
                  {{ item.module_title || item.module_id }}
                </span>
              </div>
              <div class="ai-action-bar">
                <el-button type="primary" @click="applyAiDraft">应用到当前简历</el-button>
              </div>
              <div class="ai-draft-tip">应用后只会更新模块内容，基础信息保持不变。应用后请再保存一次。</div>
            </div>

            <pre v-if="analysisData.raw && !analysisData.suggestions.length" class="result">{{ analysisData.raw }}</pre>
          </template>

          <div v-else class="ai-status-card">
            <div class="ai-status-title">分析已完成</div>
            <div class="ai-status-text">AI 已返回结果，但当前没有可展示的建议。你可以调整简历内容后再次分析。</div>
          </div>
        </div>
      </div>
    </el-drawer>

    <el-dialog title="预览" :visible.sync="previewVisible" width="860px">
      <div class="preview-frame">
        <iframe
          v-if="previewHtml"
          class="iframe"
          :srcdoc="previewHtml"
          sandbox="allow-same-origin"
        ></iframe>
        <el-empty v-else description="暂无预览内容" />
      </div>
      <span slot="footer" class="dialog-footer">
        <el-button @click="previewVisible = false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { createResume, updateResume, analyzeResume, rewriteResumeByAi, getResume, previewResume, previewResumeByContent, exportResumePdf } from '../api/resume'
import { listTemplates } from '../api/templates'
import { uploadAvatar } from '../api/upload'
import RichTextEditor from '../components/RichTextEditor.vue'

const newId = () => `m_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 7)}`

const defaultV2 = () => ({
  schema_version: 2,
  basic: {
    name: '',
    gender: '男',
    age: 20,
    experience: '在校生',
    phone: '',
    email: '',
    avatar_url: ''
  },
  modules: [
    {
      id: 'education',
      type: 'list',
      title: '教育背景',
      enabled: true,
      order: 10,
      items: [{ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } }]
    },
    {
      id: 'internships',
      type: 'list',
      title: '实习经历',
      enabled: true,
      order: 20,
      items: [{ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } }]
    },
    {
      id: 'projects',
      type: 'list',
      title: '项目经历',
      enabled: true,
      order: 30,
      items: [{ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } }]
    },
    {
      id: 'skills',
      type: 'text',
      title: '专业技能',
      enabled: true,
      order: 40,
      content_html: '',
      content_style: { font_size: 13, line_height: 1.7 }
    },
    {
      id: 'self_evaluation',
      type: 'text',
      title: '自我评价',
      enabled: true,
      order: 50,
      content_html: '',
      content_style: { font_size: 13, line_height: 1.7 }
    }
  ],
  settings: { template_id: 'classic', page_fit_scale: 1 }
})

export default {
  components: { RichTextEditor },
  data() {
    return {
      form: { title: '默认简历' },
      content: defaultV2(),
      analysisData: { summary: '', suggestions: [], module_questions: [], ai_report_id: 0, raw: '', advice: '', overall_score: null, score_breakdown: [] },
      analysisRequested: false,
      analysisError: '',
      aiDrawerVisible: false,
      aiAnalyzing: false,
      aiGeneratingDraft: false,
      aiElapsedSec: 0,
      aiElapsedTimer: null,
      aiQuestionAnswers: {},
      aiRewriteSummary: '',
      aiRewriteChangedModules: [],
      aiDraftContent: null,
      aiRewriteError: '',
      previewVisible: false,
      previewHtml: '',

      livePreviewLoading: false,
      livePreviewHtml: '',
      liveA4HeightPx: 0,
      liveContentHeightPx: 0,
      livePageCount: 1,
      liveViewportZoom: 1,
      previewScaleOverride: null,
      livePreviewTimer: null
    }
  },
  computed: {
    sortedModules() {
      return (this.content.modules || []).slice().sort((a, b) => {
        const oa = Number(a.order || 0)
        const ob = Number(b.order || 0)
        if (oa === ob) return String(a.id).localeCompare(String(b.id))
        return oa - ob
      })
    },
    previewModules() {
      return this.sortedModules.filter(m => m.enabled !== false)
    },
    pageFitScale() {
      const settings = (this.content && this.content.settings) || {}
      const s = Number(settings.page_fit_scale || 1)
      if (!Number.isFinite(s) || Number.isNaN(s)) return 1
      return Math.min(1, Math.max(0.6, s))
    },
    effectivePreviewScale() {
      const ov = this.previewScaleOverride
      if (ov === null || ov === undefined) return this.pageFitScale
      const s = Number(ov)
      if (!Number.isFinite(s) || Number.isNaN(s)) return this.pageFitScale
      return Math.min(1, Math.max(0.6, s))
    },
    isOverOnePage() {
      return this.livePageCount > 1
    },
    pageHint() {
      const scale = Math.round(this.effectivePreviewScale * 100)
      if (!this.liveA4HeightPx) return `缩放 ${scale}%`
      return this.isOverOnePage ? `预计 ${this.livePageCount} 页（缩放 ${scale}%）` : `预计 1 页（缩放 ${scale}%）`
    },
    analysisAvailable() {
      const suggestions = Array.isArray(this.analysisData.suggestions) ? this.analysisData.suggestions : []
      const questions = Array.isArray(this.analysisData.module_questions) ? this.analysisData.module_questions : []
      return Boolean(this.analysisData.summary || this.analysisData.raw || this.analysisData.advice || suggestions.length || questions.length)
    },
    analysisCount() {
      return Array.isArray(this.analysisData.suggestions) ? this.analysisData.suggestions.length : 0
    },
    analysisBadgeText() {
      if (this.aiAnalyzing) return '分析中...'
      if (this.aiGeneratingDraft) return '生成中...'
      if (this.analysisCount > 0) return `${this.analysisCount} 条`
      if (this.analysisRequested) return '查看结果'
      return '待生成'
    },
    hasAiDraft() {
      return Boolean(this.aiDraftContent)
    }
  },
  async created() {
    if (this.$route.params.id) {
      await this.load()
      this.scheduleLivePreview()
      return
    }
    await this.loadTemplateIfNeeded()
    this.scheduleLivePreview()
  },
  mounted() {
    window.addEventListener('resize', this.handleViewportResize)
  },
  beforeDestroy() {
    if (this.livePreviewTimer) clearTimeout(this.livePreviewTimer)
    if (this.aiElapsedTimer) clearInterval(this.aiElapsedTimer)
    window.removeEventListener('resize', this.handleViewportResize)
  },
  watch: {
    content: {
      deep: true,
      handler() {
        this.ensureSettings()
        this.scheduleLivePreview()
      }
    },
    'form.title'() {
      this.scheduleLivePreview()
    }
  },
  methods: {
    goBack() {
      // Prefer browser history when available; fallback to dashboard.
      if (window.history && window.history.length > 1) {
        this.$router.back()
        return
      }
      this.$router.push('/dashboard')
    },
    openAiDrawer() {
      this.aiDrawerVisible = true
    },
    handleViewportResize() {
      if (!this.livePreviewHtml) return
      this.$nextTick(() => {
        this.fitLivePreviewViewport()
      })
    },
    startAnalyzeTimer() {
      this.aiElapsedSec = 0
      if (this.aiElapsedTimer) clearInterval(this.aiElapsedTimer)
      this.aiElapsedTimer = setInterval(() => {
        this.aiElapsedSec += 1
      }, 1000)
    },
    stopAnalyzeTimer() {
      if (this.aiElapsedTimer) {
        clearInterval(this.aiElapsedTimer)
        this.aiElapsedTimer = null
      }
    },
    severityTagType(severity) {
      const v = String(severity || '').toLowerCase()
      if (v === 'high') return 'danger'
      if (v === 'medium') return 'warning'
      if (v === 'low') return 'info'
      return ''
    },
    severityLabel(severity) {
      const v = String(severity || '').toLowerCase()
      if (v === 'high') return '高'
      if (v === 'medium') return '中'
      if (v === 'low') return '低'
      return '建议'
    },
    normalizeAnalyzeData(data) {
      const payload = data || {}
      return {
        summary: String(payload.summary || ''),
        suggestions: Array.isArray(payload.suggestions) ? payload.suggestions : [],
        module_questions: Array.isArray(payload.module_questions) ? payload.module_questions : [],
        ai_report_id: Number(payload.ai_report_id || 0),
        raw: String(payload.analysis || ''),
        advice: String(payload.advice || ''),
        overall_score: payload.overall_score === undefined || payload.overall_score === null ? null : Number(payload.overall_score),
        score_breakdown: Array.isArray(payload.score_breakdown) ? payload.score_breakdown : []
      }
    },
    resetAiDraftState() {
      this.aiQuestionAnswers = {}
      this.aiRewriteSummary = ''
      this.aiRewriteChangedModules = []
      this.aiDraftContent = null
      this.aiRewriteError = ''
    },
    seedQuestionAnswers(questions) {
      const next = {}
      ;(Array.isArray(questions) ? questions : []).forEach(q => {
        const key = String(q.id || '')
        if (!key) return
        next[key] = ''
      })
      this.aiQuestionAnswers = next
    },
    collectAiAnswers() {
      const questions = Array.isArray(this.analysisData.module_questions) ? this.analysisData.module_questions : []
      return questions
        .map(q => ({
          question_id: q.id,
          module_id: q.module_id,
          answer: String((this.aiQuestionAnswers && this.aiQuestionAnswers[q.id]) || '').trim()
        }))
        .filter(item => item.module_id && item.answer)
    },
    resolveAssetUrl(value) {
      const raw = String(value || '').trim()
      if (!raw) return ''
      if (raw.startsWith('data:')) return raw
      if (/^https?:\/\//i.test(raw)) return raw
      if (raw.startsWith('/uploads/')) return raw
      if (raw.startsWith('uploads/')) return `/${raw}`
      return raw
    },
    normalizeContent(v) {
      // Defensive defaults so the editor doesn't crash on partial payloads.
      const base = defaultV2()
      const next = Object.assign(base, v || {})
      next.schema_version = 2
      next.basic = Object.assign(base.basic, (v && v.basic) || {})
      next.basic.avatar_url = this.resolveAssetUrl(next.basic.avatar_url)
      next.settings = Object.assign({}, base.settings, (v && v.settings) || {})
      if (next.settings.page_fit_scale === undefined || next.settings.page_fit_scale === null) {
        next.settings.page_fit_scale = 1
      }
      const pfs = Number(next.settings.page_fit_scale)
      next.settings.page_fit_scale = Number.isFinite(pfs) && !Number.isNaN(pfs) ? pfs : 1
      if (typeof next.basic.age === 'string') {
        const n = Number(next.basic.age)
        if (!Number.isNaN(n)) next.basic.age = n
      }
      next.modules = Array.isArray(v && v.modules) ? v.modules : base.modules
      // Ensure style defaults exist.
      next.modules = (next.modules || []).map(m => {
        const mm = Object.assign({}, m)
        if (mm.type === 'text') {
          if (!mm.content_style) mm.content_style = { font_size: 13, line_height: 1.7 }
          if (!mm.content_style.font_size) mm.content_style.font_size = 13
          if (!mm.content_style.line_height) mm.content_style.line_height = 1.7
        } else if (mm.type === 'list') {
          mm.items = Array.isArray(mm.items) ? mm.items : []
          mm.items = mm.items.map(it => {
            const ii = Object.assign({ time: '', org: '', role: '', detail_html: '' }, it)
            if (!ii.detail_style) ii.detail_style = { font_size: 13, line_height: 1.7 }
            if (!ii.detail_style.font_size) ii.detail_style.font_size = 13
            if (!ii.detail_style.line_height) ii.detail_style.line_height = 1.7
            return ii
          })
          if (mm.items.length === 0) {
            mm.items = [{ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } }]
          }
        }
        return mm
      })
      return next
    },
    ensureSettings() {
      if (!this.content) return
      if (!this.content.settings) this.$set(this.content, 'settings', {})
      if (this.content.settings.page_fit_scale === undefined || this.content.settings.page_fit_scale === null) {
        this.$set(this.content.settings, 'page_fit_scale', 1)
      }
    },
    scheduleLivePreview() {
      if (this.livePreviewTimer) clearTimeout(this.livePreviewTimer)
      this.livePreviewTimer = setTimeout(() => {
        this.refreshLivePreview()
      }, 450)
    },
    async refreshLivePreview() {
      this.livePreviewLoading = true
      try {
        const payload = { title: this.form.title, content: this.content }
        const res = await previewResumeByContent(payload)
        if (res.data.code !== 0) return
        this.livePreviewHtml = (res.data.data && res.data.data.html) || ''
      } catch (err) {
        // silent for live preview
      } finally {
        this.livePreviewLoading = false
      }
    },
    async onLiveIframeLoad() {
      const iframe = this.$refs.liveIframe
      if (!iframe || !iframe.contentDocument) return

      try {
        iframe.contentDocument.documentElement.style.setProperty('--sr-scale', String(this.effectivePreviewScale))
      } catch (err) {
        // ignore
      }

      await this.recomputeLivePageStatus()
      this.fitLivePreviewViewport()
    },
    async recomputeLivePageStatus() {
      const iframe = this.$refs.liveIframe
      if (!iframe || !iframe.contentDocument) return
      const doc = iframe.contentDocument
      const win = doc.defaultView
      if (!win) return

      await new Promise(resolve => win.requestAnimationFrame(() => win.requestAnimationFrame(resolve)))

      let ruler = doc.getElementById('sr-a4-ruler')
      if (!ruler) {
        ruler = doc.createElement('div')
        ruler.id = 'sr-a4-ruler'
        ruler.setAttribute(
          'style',
          'position:absolute;left:-9999px;top:0;width:1px;height:297mm;overflow:hidden;pointer-events:none;'
        )
        doc.body.appendChild(ruler)
      }
      const a4 = Math.round(ruler.getBoundingClientRect().height)
      this.liveA4HeightPx = a4

      const page = doc.querySelector('.page') || doc.body
      const sheet = doc.querySelector('.sheet') || page
      const cs = win.getComputedStyle(page)
      const paddingTop = parseFloat(cs.paddingTop || '0') || 0
      const paddingBottom = parseFloat(cs.paddingBottom || '0') || 0
      const contentHeight = Math.ceil((sheet.scrollHeight || 0) + paddingTop + paddingBottom)
      this.liveContentHeightPx = contentHeight

      const pages = a4 > 0 ? Math.max(1, Math.ceil(contentHeight / a4)) : 1
      this.livePageCount = pages

      this.injectA4GuideLine(doc, a4, pages)
    },
    fitLivePreviewViewport() {
      const iframe = this.$refs.liveIframe
      if (!iframe || !iframe.contentDocument) return

      const doc = iframe.contentDocument
      const page = doc.querySelector('.page')
      if (!page) return

      doc.body.style.margin = '0'
      doc.body.style.padding = '16px'
      doc.body.style.boxSizing = 'border-box'
      doc.body.style.display = 'flex'
      doc.body.style.justifyContent = 'center'
      doc.body.style.alignItems = 'flex-start'

      page.style.zoom = '1'
      page.style.margin = '0 auto'

      const pageRect = page.getBoundingClientRect()
      if (!pageRect.width || !pageRect.height) return

      const viewportWidth = Math.max(iframe.clientWidth - 32, 320)
      const viewportHeight = Math.max(iframe.clientHeight - 32, 320)
      const widthFit = viewportWidth / pageRect.width
      const heightFit = viewportHeight / pageRect.height
      const fit = this.livePageCount <= 1 ? Math.min(widthFit, heightFit, 1) : Math.min(widthFit, 1)
      const zoom = Math.max(0.55, Math.min(1, Number(fit.toFixed(4))))

      page.style.zoom = String(zoom)
      doc.body.style.overflowY = this.livePageCount <= 1 ? 'hidden' : 'auto'
      doc.body.style.overflowX = 'hidden'
      this.liveViewportZoom = zoom
    },
    injectA4GuideLine(doc, a4HeightPx, pageCount) {
      const page = doc.querySelector('.page')
      if (!page) return

      let guide = doc.getElementById('sr-a4-guide')
      if (!guide) {
        guide = doc.createElement('div')
        guide.id = 'sr-a4-guide'
        guide.setAttribute(
          'style',
          'position:absolute;left:0;right:0;border-top:1px dashed #ef4444;pointer-events:none;z-index:9999;'
        )
        page.appendChild(guide)
      }

      if (pageCount <= 1 || !a4HeightPx) {
        guide.style.display = 'none'
        return
      }

      guide.style.display = 'block'
      guide.style.top = `${a4HeightPx}px`
    },
    async fitToOnePage() {
      if (!this.livePreviewHtml) {
        await this.refreshLivePreview()
        // wait next tick for iframe load
        await this.$nextTick()
      }
      await this.recomputeLivePageStatus()

      const iframe = this.$refs.liveIframe
      if (!iframe || !iframe.contentDocument) return

      if (this.livePageCount <= 1) {
        this.previewScaleOverride = null
        this.fitLivePreviewViewport()
        this.$message.success('已在1页内')
        return
      }

      const minScale = 0.6
      let low = minScale
      let high = 1

      // Check minScale.
      this.previewScaleOverride = minScale
      iframe.contentDocument.documentElement.style.setProperty('--sr-scale', String(this.effectivePreviewScale))
      await this.recomputeLivePageStatus()
      if (this.livePageCount > 1) {
        this.$message.warning('内容过多，最小压缩仍超过1页')
        this.previewScaleOverride = null
        iframe.contentDocument.documentElement.style.setProperty('--sr-scale', String(this.pageFitScale))
        await this.recomputeLivePageStatus()
        this.fitLivePreviewViewport()
        return
      }

      for (let i = 0; i < 10; i++) {
        const mid = (low + high) / 2
        this.previewScaleOverride = mid
        iframe.contentDocument.documentElement.style.setProperty('--sr-scale', String(this.effectivePreviewScale))
        await this.recomputeLivePageStatus()
        if (this.livePageCount <= 1) {
          low = mid
        } else {
          high = mid
        }
      }

      const finalScale = Math.min(1, Math.max(minScale, Number(low.toFixed(3))))
      this.previewScaleOverride = null
      this.$set(this.content.settings, 'page_fit_scale', finalScale)
      iframe.contentDocument.documentElement.style.setProperty('--sr-scale', String(finalScale))
      await this.recomputeLivePageStatus()
      this.fitLivePreviewViewport()
      this.$message.success(`已设置缩放 ${Math.round(finalScale * 100)}%（记得保存）`)
    },
    async resetPageFit() {
      this.ensureSettings()
      this.previewScaleOverride = null
      this.$set(this.content.settings, 'page_fit_scale', 1)
      const iframe = this.$refs.liveIframe
      if (iframe && iframe.contentDocument) {
        iframe.contentDocument.documentElement.style.setProperty('--sr-scale', '1')
        await this.recomputeLivePageStatus()
        this.fitLivePreviewViewport()
      }
    },
    async loadTemplateIfNeeded() {
      const templateId = this.$route.query.template || localStorage.getItem('preferredTemplateId') || ''
      if (!templateId) return
      try {
        const res = await listTemplates()
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '模板加载失败')
          return
        }
        const items = res.data.data.items || []
        const tpl = items.find(item => item.id === templateId)
        if (tpl && tpl.content) {
          this.content = this.normalizeContent(tpl.content)
          this.content.settings = Object.assign({}, this.content.settings || {}, { template_id: templateId })
        }
      } catch (err) {
        this.$message.error('模板加载失败')
      }
    },
    async load() {
      try {
        const res = await getResume(this.$route.params.id)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '加载失败')
          return
        }
        const item = res.data.data.item
        this.form.title = item.title || '默认简历'
        this.content = this.normalizeContent(item.content || {})
      } catch (err) {
        this.$message.error('加载失败')
      }
    },
    addModule(type) {
      const maxOrder = Math.max(0, ...(this.content.modules || []).map(m => Number(m.order || 0)))
      if (!Array.isArray(this.content.modules)) this.content.modules = []
      if (type === 'text') {
        this.content.modules.push({
          id: newId(),
          type: 'text',
          title: '新模块',
          enabled: true,
          order: maxOrder + 10,
          content_html: '',
          content_style: { font_size: 13, line_height: 1.7 }
        })
      } else {
        this.content.modules.push({
          id: newId(),
          type: 'list',
          title: '新模块',
          enabled: true,
          order: maxOrder + 10,
          items: [{ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } }]
        })
      }
    },
    removeModule(id) {
      this.content.modules = (this.content.modules || []).filter(m => m.id !== id)
    },
    moveUp(id) {
      const mods = this.sortedModules
      const idx = mods.findIndex(m => m.id === id)
      if (idx <= 0) return
      const cur = mods[idx]
      const prev = mods[idx - 1]
      const tmp = cur.order
      cur.order = prev.order
      prev.order = tmp
    },
    moveDown(id) {
      const mods = this.sortedModules
      const idx = mods.findIndex(m => m.id === id)
      if (idx < 0 || idx >= mods.length - 1) return
      const cur = mods[idx]
      const next = mods[idx + 1]
      const tmp = cur.order
      cur.order = next.order
      next.order = tmp
    },
    addItem(moduleId) {
      const m = (this.content.modules || []).find(x => x.id === moduleId)
      if (!m || m.type !== 'list') return
      if (!Array.isArray(m.items)) m.items = []
      m.items.push({ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } })
    },
    removeItem(moduleId, idx) {
      const m = (this.content.modules || []).find(x => x.id === moduleId)
      if (!m || m.type !== 'list') return
      m.items.splice(idx, 1)
      if (m.items.length === 0) {
        m.items.push({ time: '', org: '', role: '', detail_html: '', detail_style: { font_size: 13, line_height: 1.7 } })
      }
    },
    htmlStyle(style) {
      const s = style || {}
      const fs = Number(s.font_size || 13)
      const lh = Number(s.line_height || 1.7)
      return { fontSize: `${fs}px`, lineHeight: String(lh) }
    },
    async handleAvatarUpload(payload) {
      if (!payload || !payload.file) return
      const resumeId = this.$route.params.id ? String(this.$route.params.id) : ''
      const scope = resumeId ? 'resume' : 'profile'
      try {
        const res = await uploadAvatar(payload.file, { scope, resumeId })
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '上传失败')
          return
        }
        this.$set(this.content.basic, 'avatar_url', this.resolveAssetUrl(res.data.data.url))
      } catch (err) {
        this.$message.error('上传失败')
      }
    },
    async save(options = {}) {
      const silent = Boolean(options.silent)
      const payload = { title: this.form.title, content: this.content }
      try {
        let resumeId = this.$route.params.id ? Number(this.$route.params.id) : 0
        if (resumeId) {
          await updateResume(resumeId, payload)
        } else {
          const res = await createResume(payload)
          if (res.data.code === 0 && res.data.data && res.data.data.item) {
            resumeId = Number(res.data.data.item.id || 0)
            await this.$router.replace(`/resume/${resumeId}`)
          }
        }
        if (!silent) this.$message.success('已保存')
        return resumeId
      } catch (err) {
        if (!silent) this.$message.error('保存失败')
        return 0
      }
    },
    async openPreview() {
      if (!this.$route.params.id) {
        this.$message.warning('请先保存简历后再预览')
        return
      }
      try {
        const res = await previewResume(this.$route.params.id)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '预览失败')
          return
        }
        this.previewHtml = res.data.data.html || ''
        this.previewVisible = true
      } catch (err) {
        this.$message.error('预览失败')
      }
    },
    async exportPdf() {
      if (!this.$route.params.id) {
        this.$message.warning('请先保存简历后再导出')
        return
      }
      try {
        const res = await exportResumePdf(this.$route.params.id)
        const blob = new Blob([res.data], { type: 'application/pdf' })
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = `resume-${this.$route.params.id}.pdf`
        document.body.appendChild(a)
        a.click()
        a.remove()
        URL.revokeObjectURL(url)
      } catch (err) {
        this.$message.error('导出失败')
      }
    },
    async analyze() {
      const resumeId = await this.save({ silent: true })
      if (!resumeId) {
        this.$message.warning('请先保存简历')
        return
      }

      this.analysisRequested = true
      this.analysisError = ''
      this.analysisData = { summary: '', suggestions: [], module_questions: [], ai_report_id: 0, raw: '', advice: '', overall_score: null, score_breakdown: [] }
      this.resetAiDraftState()
      this.aiDrawerVisible = true
      this.aiAnalyzing = true
      this.startAnalyzeTimer()

      try {
        const res = await analyzeResume({ resume_id: resumeId, max_suggestions: 6, max_questions: 5 }, { timeout: 70000 })
        if (res.data.code !== 0) {
          this.analysisError = res.data.message || '分析失败'
          this.$message.error(this.analysisError)
          return
        }
        this.analysisData = this.normalizeAnalyzeData((res.data && res.data.data) || {})
        this.seedQuestionAnswers(this.analysisData.module_questions)
        if (!this.analysisAvailable) {
          this.analysisError = 'AI 已返回结果，但当前没有可展示的建议。'
        }
        this.$message.success('AI 分析完成')
      } catch (err) {
        this.analysisError = 'AI 分析超时或失败，请稍后重试'
        this.$message.error(this.analysisError)
      } finally {
        this.aiAnalyzing = false
        this.stopAnalyzeTimer()
      }
    },
    async generateAiDraft() {
      const resumeId = this.$route.params.id ? Number(this.$route.params.id) : 0
      if (!resumeId) {
        this.$message.warning('请先保存简历后再生成')
        return
      }
      const answers = this.collectAiAnswers()
      if (!answers.length) {
        this.aiRewriteError = '请至少回答一条模块追问后再生成新版内容。'
        this.$message.warning(this.aiRewriteError)
        return
      }

      this.aiRewriteError = ''
      this.aiGeneratingDraft = true
      this.startAnalyzeTimer()
      try {
        const res = await rewriteResumeByAi({ resume_id: resumeId, answers }, { timeout: 90000 })
        if (res.data.code !== 0) {
          this.aiRewriteError = res.data.message || '新版内容生成失败'
          this.$message.error(this.aiRewriteError)
          return
        }
        const payload = (res.data && res.data.data) || {}
        this.aiRewriteSummary = String(payload.summary || '')
        this.aiRewriteChangedModules = Array.isArray(payload.changed_modules) ? payload.changed_modules : []
        this.aiDraftContent = payload.revised_content || null
        if (!this.aiDraftContent) {
          this.aiRewriteError = 'AI 已返回结果，但没有生成可应用的新版内容。'
          return
        }
        this.$message.success('已生成一版新的模块内容')
      } catch (err) {
        this.aiRewriteError = '新版内容生成超时或失败，请稍后重试'
        this.$message.error(this.aiRewriteError)
      } finally {
        this.aiGeneratingDraft = false
        this.stopAnalyzeTimer()
      }
    },
    applyAiDraft() {
      if (!this.aiDraftContent) {
        this.$message.warning('当前没有可应用的新版内容')
        return
      }
      this.content = this.normalizeContent(this.aiDraftContent)
      this.scheduleLivePreview()
      this.$message.success('新版模块内容已应用到编辑器，请确认后保存')
    }
  }
}
</script>

<style scoped>
.page {
  padding: 24px;
}
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.back-btn {
  padding: 8px 10px;
  margin-bottom: 8px;
}
.subtitle {
  color: #6b7280;
  margin-top: 4px;
}
.actions-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}
.actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
.analysis-badge {
  line-height: 1;
}
.ai-progress {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #2563eb;
}
.preview-frame {
  height: 70vh;
  background: #f3f4f6;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  overflow: hidden;
}
.iframe {
  width: 100%;
  height: 100%;
  border: 0;
  background: #fff;
}
.grid {
  display: grid;
  grid-template-columns: minmax(0, 1.02fr) minmax(760px, 0.98fr);
  gap: 16px;
  align-items: start;
}
.panel {
  min-height: 640px;
}
.live-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}
.page-hint {
  font-size: 12px;
  color: #6b7280;
}
.page-hint.over {
  color: #b91c1c;
  font-weight: 600;
}
.live-actions {
  display: flex;
  gap: 8px;
}
.preview-stage {
  position: relative;
}
.analysis-pill {
  position: absolute;
  top: 14px;
  right: 14px;
  z-index: 3;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 999px;
  background: rgba(17, 24, 39, 0.88);
  color: #fff;
  cursor: pointer;
  box-shadow: 0 12px 24px rgba(15, 23, 42, 0.16);
}
.analysis-pill-title {
  font-weight: 700;
}
.analysis-pill-count {
  font-size: 12px;
  color: #bfdbfe;
}
.live-preview-frame {
  height: calc(100vh - 170px);
  min-height: 820px;
  background: #f3f4f6;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  overflow: hidden;
}
.section-title {
  font-weight: 600;
  margin: 16px 0 8px;
  color: #374151;
}
.section-title.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.row-actions {
  display: flex;
  gap: 8px;
}
.modules {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.module {
  background: #fff;
}
.module-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}
.module-title {
  max-width: 260px;
}
.module-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.module-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.item {
  padding: 10px;
  border: 1px solid #eef2f7;
  border-radius: 8px;
  background: #fafbff;
}
.item-row {
  display: grid;
  grid-template-columns: 1.1fr 1.2fr 1.1fr auto;
  gap: 8px;
  align-items: center;
  margin-bottom: 10px;
}
.preview {
  background: #f4f6f8;
  position: sticky;
  top: 16px;
  align-self: start;
  max-height: calc(100vh - 32px);
}
.resume {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  padding: 24px;
  min-height: 640px;
  font-family: "Noto Serif SC", "Times New Roman", serif;
  color: #1f2937;
}
.resume-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding-bottom: 16px;
  border-bottom: 2px solid #111827;
  margin-bottom: 20px;
}
.resume-name {
  font-size: 28px;
  font-weight: 700;
  margin-bottom: 8px;
}
.resume-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 13px;
  color: #4b5563;
}
.resume-avatar {
  width: 90px;
  height: 120px;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
  background: #f9fafb;
  display: flex;
  align-items: center;
  justify-content: center;
}
.resume-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.resume-avatar-placeholder {
  color: #9ca3af;
  font-size: 12px;
}
.resume-section {
  margin-bottom: 18px;
}
.resume-title {
  font-weight: 700;
  margin-bottom: 10px;
  font-size: 16px;
  color: #111827;
  border-bottom: 1px solid #e5e7eb;
  padding-bottom: 6px;
}
.resume-block {
  margin-bottom: 12px;
}
.resume-row {
  display: grid;
  grid-template-columns: 160px 1fr auto;
  gap: 12px;
  font-size: 13px;
  color: #111827;
  margin-bottom: 6px;
}
.resume-time {
  color: #374151;
}
.resume-org {
  font-weight: 600;
}
.resume-role {
  color: #374151;
  white-space: nowrap;
}
.resume-html {
  font-size: 13px;
  color: #4b5563;
  line-height: 1.6;
}
.avatar-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.avatar-box {
  width: 90px;
  height: 120px;
  border: 1px dashed #d1d5db;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #ffffff;
  cursor: pointer;
}
.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 6px;
}
.avatar-placeholder {
  color: #9ca3af;
  font-size: 12px;
}
.avatar-tip {
  color: #6b7280;
  font-size: 12px;
}
.ai-drawer-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: linear-gradient(180deg, #fbfdff 0%, #f8fafc 100%);
}
.ai-drawer-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 24px 24px 16px;
  border-bottom: 1px solid #e5e7eb;
}
.ai-drawer-title {
  font-size: 20px;
  font-weight: 700;
  color: #111827;
}
.ai-drawer-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: #6b7280;
}
.ai-drawer-body {
  flex: 1;
  overflow: auto;
  padding: 20px 24px 24px;
}
.ai-status-card {
  padding: 18px 16px;
  border-radius: 14px;
  background: #fff;
  border: 1px solid #dbeafe;
  box-shadow: 0 8px 18px rgba(148, 163, 184, 0.08);
}
.ai-status-card.error {
  border-color: #fecaca;
  background: #fff7f7;
}
.ai-status-icon {
  margin-bottom: 10px;
  font-size: 20px;
  color: #2563eb;
}
.ai-status-title {
  margin-bottom: 6px;
  font-size: 16px;
  font-weight: 700;
  color: #111827;
}
.ai-status-text {
  color: #4b5563;
  line-height: 1.7;
}
.ai-summary-card {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 14px;
  background: linear-gradient(135deg, #eff6ff 0%, #eef2ff 100%);
  border: 1px solid #dbeafe;
}
.ai-score-panel {
  margin-bottom: 16px;
  padding: 16px;
  border-radius: 16px;
  background: linear-gradient(135deg, #111827 0%, #1e3a8a 100%);
  color: #fff;
}
.ai-score-main {
  display: flex;
  align-items: baseline;
  gap: 8px;
}
.ai-score-label {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.78);
}
.ai-score-value {
  font-size: 38px;
  line-height: 1;
  font-weight: 700;
}
.ai-score-total {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.72);
}
.ai-score-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}
.ai-score-card {
  padding: 12px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.12);
}
.ai-score-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.ai-score-card-label {
  font-size: 13px;
  font-weight: 600;
}
.ai-score-card-value {
  font-size: 18px;
  font-weight: 700;
}
.ai-score-card-text {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.6;
  color: rgba(255, 255, 255, 0.8);
}
.ai-advice-card {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 14px;
  background: #fff;
  border: 1px solid #e5e7eb;
}
.ai-summary-label {
  margin-bottom: 6px;
  font-size: 12px;
  font-weight: 700;
  color: #2563eb;
  letter-spacing: 0.08em;
}
.ai-summary-text {
  color: #1f2937;
  line-height: 1.7;
}
.ai-section-head {
  margin-bottom: 10px;
}
.ai-section-title {
  font-size: 15px;
  font-weight: 700;
  color: #111827;
}
.ai-section-text {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.6;
  color: #6b7280;
}
.ai-question-panel {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 14px;
  background: #fff;
  border: 1px solid #dbeafe;
  box-shadow: 0 8px 18px rgba(148, 163, 184, 0.08);
}
.ai-question-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.ai-question-item {
  padding: 12px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e5e7eb;
}
.ai-question-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.ai-question-index {
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: #dbeafe;
  color: #1d4ed8;
  font-size: 12px;
  font-weight: 700;
}
.ai-question-module {
  font-size: 12px;
  font-weight: 700;
  color: #1d4ed8;
}
.ai-question-text {
  color: #111827;
  font-weight: 600;
  line-height: 1.7;
  margin-bottom: 6px;
}
.ai-question-reason {
  margin-bottom: 10px;
  font-size: 12px;
  color: #6b7280;
  line-height: 1.6;
}
.ai-action-bar {
  margin-top: 14px;
  display: flex;
  justify-content: flex-end;
}
.ai-suggestion-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.ai-suggestion-item {
  padding: 14px 16px;
  border: 1px solid #e5e7eb;
  border-radius: 14px;
  background: #fff;
  box-shadow: 0 8px 18px rgba(148, 163, 184, 0.08);
}
.ai-suggestion-head {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ai-issue {
  color: #111827;
  font-weight: 600;
}
.ai-suggestion-text {
  margin-top: 8px;
  color: #374151;
  line-height: 1.7;
}
.ai-path {
  display: inline-block;
  margin-top: 8px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  background: #f3f4f6;
  color: #4b5563;
}
.ai-inline-status {
  margin-top: 16px;
}
.ai-draft-card {
  margin-top: 16px;
  padding: 16px;
  border-radius: 14px;
  background: linear-gradient(135deg, #ecfeff 0%, #eff6ff 100%);
  border: 1px solid #bae6fd;
}
.ai-chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}
.ai-chip {
  display: inline-flex;
  align-items: center;
  padding: 6px 10px;
  border-radius: 999px;
  background: rgba(37, 99, 235, 0.08);
  color: #1d4ed8;
  font-size: 12px;
  font-weight: 600;
}
.ai-draft-tip {
  margin-top: 10px;
  font-size: 12px;
  line-height: 1.6;
  color: #475569;
}
.result {
  margin-top: 16px;
  background: #f6f8fa;
  padding: 12px;
  border-radius: 6px;
  white-space: pre-wrap;
  word-break: break-word;
}
@media (max-width: 1280px) {
  .grid {
    grid-template-columns: 1fr;
  }
  .preview {
    position: static;
    max-height: none;
  }
  .live-preview-frame {
    height: 78vh;
    min-height: 720px;
  }
}
@media (max-width: 1100px) {
  .topbar {
    flex-direction: column;
    align-items: flex-start;
  }
  .actions-wrap {
    width: 100%;
    align-items: flex-start;
  }
  .actions {
    flex-wrap: wrap;
  }
  .grid {
    grid-template-columns: 1fr;
  }
  .preview {
    position: static;
    max-height: none;
  }
  .item-row {
    grid-template-columns: 1fr;
  }
  .resume-row {
    grid-template-columns: 1fr;
  }
  .module-head {
    flex-direction: column;
    align-items: flex-start;
  }
  .module-title {
    max-width: 100%;
  }
}
@media (max-width: 768px) {
  .page {
    padding: 16px;
  }
  .live-preview-frame {
    height: 70vh;
    min-height: 520px;
  }
  .avatar-row {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
