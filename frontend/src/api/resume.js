import http from './http'

export const listResumes = () => http.get('/resumes')
export const getResume = id => http.get(`/resumes/${id}`)
export const createResume = payload => http.post('/resumes', payload)
export const updateResume = (id, payload) => http.put(`/resumes/${id}`, payload)
export const analyzeResume = (payload, config = {}) => http.post('/ai/analyze', payload, config)
export const rewriteResumeByAi = (payload, config = {}) => http.post('/ai/rewrite', payload, config)

export const previewResume = id => http.get(`/resumes/${id}/preview`)
export const previewResumeByContent = payload => http.post('/resumes/preview', payload)
export const exportResumePdf = id =>
  http.get(`/resumes/${id}/export`, { responseType: 'blob' })
