<template>
  <div class="page">
    <el-card>
      <div class="header">
        <h2>简历编辑</h2>
        <div>
          <el-button @click="save">保存</el-button>
          <el-button type="primary" @click="analyze">AI 分析</el-button>
        </div>
      </div>

      <el-form :model="form" label-width="100px">
        <el-form-item label="标题">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="内容 JSON">
          <el-input type="textarea" v-model="form.contentText" :rows="12" />
        </el-form-item>
      </el-form>

      <el-divider />
      <pre class="result">{{ analysis }}</pre>
    </el-card>
  </div>
</template>

<script>
import { createResume, updateResume, analyzeResume, getResume } from '../api/resume'

export default {
  data() {
    return {
      form: { title: '', contentText: '' },
      analysis: ''
    }
  },
  async created() {
    if (this.$route.params.id) {
      await this.load()
    }
  },
  methods: {
    async load() {
      try {
        const res = await getResume(this.$route.params.id)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '加载失败')
          return
        }
        const item = res.data.data.item
        this.form.title = item.title
        this.form.contentText = JSON.stringify(item.content || {}, null, 2)
      } catch (err) {
        this.$message.error('加载失败')
      }
    },
    parseContent() {
      try {
        return JSON.parse(this.form.contentText)
      } catch (err) {
        this.$message.error('内容不是合法 JSON')
        return null
      }
    },
    async save() {
      const content = this.parseContent()
      if (!content) return

      const payload = { title: this.form.title, content }
      if (this.$route.params.id) {
        await updateResume(this.$route.params.id, payload)
      } else {
        await createResume(payload)
      }
      this.$message.success('已保存')
    },
    async analyze() {
      const content = this.parseContent()
      if (!content) return

      const payload = {
        resume_id: this.$route.params.id ? Number(this.$route.params.id) : 0,
        content
      }
      const res = await analyzeResume(payload)
      if (res.data.code !== 0) {
        this.$message.error(res.data.message || '分析失败')
        return
      }
      this.analysis = res.data.data.analysis || ''
    }
  }
}
</script>

<style scoped>
.page {
  padding: 24px;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.result {
  background: #f6f8fa;
  padding: 12px;
  border-radius: 6px;
}
</style>
