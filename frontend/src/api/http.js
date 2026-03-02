import axios from 'axios'
import store from '../store'

const http = axios.create({
  baseURL: '/api'
})

http.interceptors.request.use(config => {
  const token = store.state.token || localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default http
