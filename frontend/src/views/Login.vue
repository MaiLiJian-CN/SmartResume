<template>
  <div class="page">
    <el-card class="card">
      <h2>登录</h2>
      <el-form :model="form">
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input type="password" v-model="form.password" />
        </el-form-item>
      <el-button type="primary" @click="submit">登录</el-button>
      <el-button type="text" @click="$router.push('/register')">去注册</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { login } from '../api/auth'

export default {
  data() {
    return {
      form: { email: '', password: '' }
    }
  },
  methods: {
    async submit() {
      try {
        const res = await login(this.form)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '登录失败')
          return
        }
        const token = res.data.data.token || ''
        localStorage.setItem('token', token)
        this.$router.push('/dashboard')
      } catch (err) {
        this.$message.error('登录失败')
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
