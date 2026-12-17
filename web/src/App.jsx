import { useEffect, useState } from 'react'

export default function App() {
  const [movies, setMovies] = useState([])
  const [mediaType, setMediaType] = useState('')
  const [taskMsg, setTaskMsg] = useState('')

  const loadMovies = async (type) => {
    const query = type ? `?media_type=${type}` : ''
    const res = await fetch(`/api/v1/movies${query}`)
    const json = await res.json()
    setMovies(json.data || [])
  }

  useEffect(() => {
    loadMovies(mediaType)
  }, [mediaType])

  const triggerCrawl = async () => {
    setTaskMsg('正在触发金球奖抓取...')
    const res = await fetch('/api/v1/tasks/golden-globe', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({}),
    })
    const json = await res.json()
    setTaskMsg(`任务已提交: ${json.data?.id} (${json.data?.state})`)
  }

  return (
    <div style={{ maxWidth: 900, margin: '40px auto', fontFamily: 'system-ui, sans-serif', padding: '0 16px' }}>
      <h1>Gem Movies 奖项聚合</h1>

      <div style={{ display: 'flex', gap: 12, marginBottom: 20, alignItems: 'center' }}>
        <button onClick={() => setMediaType('')}>全部</button>
        <button onClick={() => setMediaType('movie')}>电影</button>
        <button onClick={() => setMediaType('series')}>剧集</button>
        <button onClick={triggerCrawl} style={{ marginLeft: 'auto' }}>抓取金球奖</button>
      </div>

      {taskMsg && <p style={{ color: '#555' }}>{taskMsg}</p>}

      {movies.length === 0 ? (
        <p style={{ color: '#888' }}>暂无数据，可通过 API 或点击“抓取金球奖”导入。</p>
      ) : (
        <ul style={{ listStyle: 'none', padding: 0 }}>
          {movies.map((m) => (
            <li key={m.id} style={{ padding: '12px 0', borderBottom: '1px solid #eee' }}>
              <strong>{m.title}</strong> ({m.year || '-'}) ·{' '}
              <span>{m.media_type === 'series' ? '剧集' : '电影'}</span> ·{' '}
              <span>评分: {m.rating || '-'}</span>
              {m.tags && <div style={{ fontSize: 13, color: '#666', marginTop: 4 }}>Tags: {m.tags}</div>}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
