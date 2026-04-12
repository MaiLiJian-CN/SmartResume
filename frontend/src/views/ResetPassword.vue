<template>
  <div class="page">
    <el-card class="card">
      <h2>Forgot Password</h2>
      <el-form ref="formRef" :model="form" :rules="rules">
        <el-form-item label="Nickname" prop="nickname">
          <el-input v-model.trim="form.nickname" />
        </el-form-item>
        <el-form-item label="Email" prop="email">
          <el-input v-model.trim="form.email" />
        </el-form-item>
        <el-form-item label="New Password" prop="password">
          <el-input type="password" v-model="form.password" />
        </el-form-item>
        <el-form-item label="Confirm Password" prop="confirm_password">
          <el-input type="password" v-model="form.confirm_password" />
        </el-form-item>

        <el-button type="primary" :loading="submitting" @click="submit">
          Reset Password
        </el-button>
        <el-button type="text" @click="$router.push('/login')">
          Back to Login
        </el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { resetPassword } from '../api/auth'

export default {
  data() {
    const confirmValidator = (rule, value, callback) => {
      if (!value) {
        callback(new Error('Please confirm your password'))
        return
      }
      if (value !== this.form.password) {
        callback(new Error('Passwords do not match'))
        return
      }
      callback()
    }

    return {
      submitting: false,
      form: {
        nickname: '',
        email: '',
        password: '',
        confirm_password: ''
      },
      rules: {
        nickname: [{ required: true, message: 'Please input nickname', trigger: 'blur' }],
        email: [
          { required: true, message: 'Please input email', trigger: 'blur' },
          {
            pattern: /^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$/,
            message: 'Invalid email format',
            trigger: 'blur'
          }
        ],
        password: [{ required: true, message: 'Please input new password', trigger: 'blur' }],
        confirm_password: [{ validator: confirmValidator, trigger: 'blur' }]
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
        const res = await resetPassword(this.form)
        if (res.data.code !== 0) {
          this.$message.error(res.data.message || 'Reset password failed')
          return
        }
        this.$message.success('Password reset successful, please login again')
        this.$router.push('/login')
      } catch (err) {
        this.$message.error('Reset password failed')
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
  width: 420px;
}
</style>

