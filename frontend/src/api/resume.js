import http from './http'

export const listResumes = () => http.get('/resumes')
export const getResume = id => http.get(`/resumes/${id}`)
export const createResume = payload => http.post('/resumes', payload)
export const updateResume = (id, payload) => http.put(`/resumes/${id}`, payload)
export const analyzeResume = payload => http.post('/ai/analyze', payload)
