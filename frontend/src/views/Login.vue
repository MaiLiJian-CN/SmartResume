<template>
  <div class="page">
    <el-card class="card">
      <h2>Login</h2>
      <el-form ref="formRef" :model="form" :rules="rules">
        <el-form-item label="Email" prop="email">
          <el-input v-model.trim="form.email" />
        </el-form-item>
        <el-form-item label="Password" prop="password">
          <el-input type="password" v-model="form.password" />
        </el-form-item>

        <div class="actions">
          <el-button type="primary" :loading="submitting" @click="submit">
            Login
          </el-button>
          <el-button type="text" @click="$router.push('/register')">
            Register
          </el-button>
          <el-button type="text" @click="$router.push('/reset-password')">
            Forgot Password?
          </el-button>
        </div>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { login } from '../api/auth'
import store from '../store'

export default {
  data() {
    return {
      submitting: false,
      form: { email: '', password: '' },
      rules: {
        email: [
          { required: true, message: 'Please input email', trigger: 'blur' },
          {
            pattern: /^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$/,
            message: 'Invalid email format',
            trigger: 'blur'
          }
        ],
        password: [{ required: true, message: 'Please input password', trigger: 'blur' }]
      }
    }
  },
  methods: {
    async submit() {
      const ok = await new Promise(resolve => {
        this.$refs.formRef.validate(v => resolve(v))
      })
      if (!ok) return

      this.submitting = true
      try {
        const res = await login(this.form)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || 'Login failed')
          return
        }
        const token = res.data.data.token || ''
        store.commit('setToken', token)
        this.$router.push('/dashboard')
      } catch (err) {
        this.$message.error('Login failed')
      } finally {
        this.submitting = false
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
  width: 380px;
}
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
</style>

