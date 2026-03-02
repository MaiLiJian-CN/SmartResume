import http from './http'

export const uploadAvatar = (file, options = {}) => {
  const formData = new FormData()
  formData.append('file', file)
  if (options.scope) {
    formData.append('scope', options.scope)
  }
  if (options.resumeId) {
    formData.append('resume_id', options.resumeId)
  }
  return http.post('/upload/avatar', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}
