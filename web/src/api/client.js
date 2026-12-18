async function request(path, options) {
  const res = await fetch(path, options)
  const json = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(json.error || `Request failed (${res.status})`)
  }
  return json.data
}

export const api = {
  listMoviesPaged: async ({ mediaType = '', year = '', award = '', tags = [], q = '', sort = '', page = 1, pageSize = 25 }) => {
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) })
    if (mediaType) params.set('media_type', mediaType)
    if (year) params.set('year', year)
    if (award) params.set('award', award)
    if (tags.length > 0) params.set('tags', tags.join(','))
    if (q) params.set('q', q)
    if (sort) params.set('sort', sort)
    return (await request(`/api/v1/movies?${params.toString()}`)) || { items: [], total: 0, page: 1, page_size: pageSize }
  },
  listAwards: async () => (await request('/api/v1/awards')) || [],
  createAward: (payload) =>
    request('/api/v1/awards', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    }),
  deleteAward: (id) => request(`/api/v1/awards/${id}`, { method: 'DELETE' }),
  listEditions: async (awardId) => (await request(`/api/v1/awards/${awardId}/editions`)) || [],
  listNominations: async (awardId) => (await request(`/api/v1/awards/${awardId}/nominations`)) || [],
  listTasks: async ({ awardName = '', state = '', parentId = null, topLevel = false } = {}) => {
    const params = new URLSearchParams()
    if (awardName) params.set('award_name', awardName)
    if (state) params.set('state', state)
    if (parentId != null) params.set('parent_id', String(parentId))
    if (topLevel) params.set('top_level', 'true')
    const qs = params.toString()
    return (await request(`/api/v1/tasks${qs ? `?${qs}` : ''}`)) || []
  },
  triggerCrawl: (payload) =>
    request('/api/v1/tasks/crawl', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    }),
  triggerEnrich: () => request('/api/v1/tasks/enrich', { method: 'POST' }),
  triggerSync: async () => (await request('/api/v1/tasks/sync', { method: 'POST' })) || [],
  retryTask: (taskId) => request(`/api/v1/tasks/${taskId}/retry`, { method: 'POST' }),
  enrichMovie: (movieId) => request(`/api/v1/tasks/enrich/${movieId}`, { method: 'POST' }),
  getDoubanCookieStatus: () => request('/api/v1/settings/douban-cookie'),
  setDoubanCookie: (cookie) =>
    request('/api/v1/settings/douban-cookie', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ cookie }),
    }),
  posterProxyUrl: (url) => `/api/v1/proxy/image?url=${encodeURIComponent(url)}`,
}
