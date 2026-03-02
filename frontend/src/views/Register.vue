<template>
  <div class="page">
    <el-card class="card">
      <h2>注册</h2>
      <el-form ref="formRef" :model="form" :rules="rules">
        <el-form-item label="邮箱" prop="email">
          <el-input v-model.trim="form.email" />
        </el-form-item>
        <el-form-item label="昵称" prop="nickname">
          <el-input v-model.trim="form.nickname" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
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
import store from '../store'

export default {
  data() {
    return {
      form: { email: '', nickname: '', password: '' },
      rules: {
        email: [
          { required: true, message: '请输入邮箱', trigger: 'blur' },
          {
            pattern: /^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$/,
            message: '邮箱格式不正确',
            trigger: 'blur'
          }
        ],
        nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
        password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
      }
    }
  },
  methods: {
    async submit() {
      const ok = await new Promise(resolve => {
        this.$refs.formRef.validate(v => resolve(v))
      })
      if (!ok) return

      try {
        const res = await register(this.form)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || '注册失败')
          return
        }
        const token = res.data.data.token || ''
        store.commit('setToken', token)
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
