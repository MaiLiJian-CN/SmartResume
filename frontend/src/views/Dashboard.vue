<template>
  <div class="page">
    <el-card>
      <div class="header">
        <h2>我的简历</h2>
        <div class="actions">
          <el-button @click="logout">退出登录</el-button>
          <el-button type="primary" @click="$router.push('/resume')">新建简历</el-button>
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
    </el-card>
  </div>
</template>

<script>
import { listResumes } from '../api/resume'

export default {
  data() {
    return {
      items: []
    }
  },
  async created() {
    await this.fetchData()
  },
  methods: {
    async fetchData() {
      try {
        const res = await listResumes()
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '获取失败')
          return
        }
        this.items = res.data.data.items || []
      } catch (err) {
        this.$message.error('获取失败')
      }
    },
    open(item) {
      this.$router.push(`/resume/${item.id}`)
    },
    logout() {
      localStorage.removeItem('token')
      this.$router.push('/login')
    },
    formatTime(v) {
      if (!v) return '-'
      return new Date(v).toLocaleString()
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
.actions {
  display: flex;
  gap: 8px;
}
</style>
