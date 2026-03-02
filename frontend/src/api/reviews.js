import http from './http'

export const listReviews = () => http.get('/reviews')
export const createReview = payload => http.post('/reviews', payload)

