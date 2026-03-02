import http from './http'

export const listTemplates = () => http.get('/templates')
