import http from './http'

export const login = payload => http.post('/auth/login', payload)
export const register = payload => http.post('/auth/register', payload)
export const resetPassword = payload => http.post('/auth/reset_password', payload)
