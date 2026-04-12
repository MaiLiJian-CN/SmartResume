import Vue from 'vue'
import Router from 'vue-router'

import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import ResetPassword from '../views/ResetPassword.vue'
import Dashboard from '../views/Dashboard.vue'
import ResumeEditor from '../views/ResumeEditor.vue'
import store from '../store'

Vue.use(Router)

const router = new Router({
  mode: 'history',
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/login', component: Login },
    { path: '/register', component: Register },
    { path: '/reset-password', component: ResetPassword },
    { path: '/dashboard', component: Dashboard, meta: { requiresAuth: true } },
    { path: '/resume/:id?', component: ResumeEditor, meta: { requiresAuth: true } }
  ]
})

router.beforeEach((to, from, next) => {
  const token = store.state.token || localStorage.getItem('token')
  if (to.matched.some(r => r.meta.requiresAuth) && !token) {
    next('/login')
    return
  }
  if ((to.path === '/login' || to.path === '/register' || to.path === '/reset-password') && token) {
    next('/dashboard')
    return
  }
  next()
})

export default router
