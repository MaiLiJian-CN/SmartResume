<template>
  <div class="page">
    <el-card class="card">
      <h2>注册</h2>
      <el-form :model="form">
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input type="password" v-model="form.password" />
        </el-form-item>
        <el-button type="primary" @click="submit">注册</el-button>
        <el-button type="text" @click="$router.push('/login')">去登录</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { register } from '../api/auth'

export default {
  data() {
    return {
      form: { email: '', nickname: '', password: '' }
    }
  },
  methods: {
    async submit() {
      try {
        const res = await register(this.form)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '注册失败')
          return
        }
        const token = res.data.data.token || ''
        localStorage.setItem('token', token)
        this.$router.push('/dashboard')
      } catch (err) {
        this.$message.error('注册失败')
      }
    }
  }
}
</script>

<style scoped>
.page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
}
.card {
  width: 360px;
}
</style>
