import { request } from './client.js'

export function fetchCategories() {
  return request('/api/categories')
}

export function fetchCategoryPosts(slug) {
  return request(`/api/categories/${encodeURIComponent(slug)}/posts`)
}

export function fetchPost(id) {
  return request(`/api/posts/${encodeURIComponent(id)}`)
}

export function createPost(payload) {
  return request('/api/posts', {
    method: 'POST',
    body: payload,
  })
}
