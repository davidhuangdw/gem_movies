import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ChevronDown, ChevronRight, Play, RefreshCw } from 'lucide-react'
import { api } from '../../api/client'

const STATE_BADGE = {
  pending: 'badge-ghost',
  running: 'badge-info',
  done: 'badge-success',
  failed: 'badge-error',
}

function formatTaskLabel(t) {
  const p = t.payload || {}
  if (t.task_type === 'award') {
    return `${p.award_name || ''} ${p.edition || ''} ${p.year ? `(${p.year})` : ''}`.trim()
  }
  if (t.task_type === 'movie') {
    return p.title || `Movie #${p.movie_id || ''}`
  }
  return 'Enrich movie details'
}

function TaskChildren({ parentId, onRetry, isRetrying }) {
  const { data: children = [], isLoading } = useQuery({
    queryKey: ['tasks', 'children', parentId],
    queryFn: () => api.listTasks({ parentId }),
  })

  if (isLoading) {
    return <div className="px-10 py-2 text-xs opacity-50">Loading subtasks...</div>
  }
  if (children.length === 0) {
    return <div className="px-10 py-2 text-xs opacity-50">No subtasks.</div>
  }

  return (
    <div className="divide-y divide-base-200 bg-base-200/40 border-t border-base-200">
      {children.map((c) => (
        <div key={c.id} className="flex flex-wrap items-center justify-between gap-2 pl-10 pr-5 py-2 text-xs">
          <div>
            <span className="font-semibold">#{c.id}</span>{' '}
            <span className="badge badge-ghost badge-xs">{c.task_type}</span>{' '}
            <span>{formatTaskLabel(c)}</span>
            {c.error && <p className="mt-0.5 text-error">{c.error}</p>}
          </div>
          <div className="flex items-center gap-2">
            <span className={`badge badge-xs ${STATE_BADGE[c.state] || 'badge-ghost'}`}>{c.state}</span>
            {(c.state === 'failed' || c.state === 'done') && (
              <button
                onClick={() => onRetry(c)}
                disabled={isRetrying}
                className="btn btn-outline btn-xs"
              >
                {c.state === 'failed' ? 'Retry' : 'Redo'}
              </button>
            )}
          </div>
        </div>
      ))}
    </div>
  )
}

export default function TasksPage() {
  const queryClient = useQueryClient()
  const [awardName, setAwardName] = useState('')
  const [edition, setEdition] = useState('')
  const [customMode, setCustomMode] = useState(false)
  const [skipExisting, setSkipExisting] = useState(true)
  const [stateFilter, setStateFilter] = useState('pending')
  const [dedup, setDedup] = useState(false)
  const [expanded, setExpanded] = useState({})

  const toggleExpand = (id) => {
    setExpanded((prev) => ({ ...prev, [id]: !prev[id] }))
  }

  const { data: awards = [] } = useQuery({
    queryKey: ['awards'],
    queryFn: api.listAwards,
  })

  const selectedAwardObj = awards.find((a) => a.name === awardName)
  const { data: editions = [] } = useQuery({
    queryKey: ['editions', selectedAwardObj?.id],
    queryFn: () => api.listEditions(selectedAwardObj.id),
    enabled: Boolean(selectedAwardObj?.id),
  })

  const { data: tasks = [], refetch } = useQuery({
    queryKey: ['tasks', awardName, stateFilter],
    queryFn: () => api.listTasks({ awardName, state: stateFilter, topLevel: true }),
  })

  const crawlMutation = useMutation({
    mutationFn: api.triggerCrawl,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['tasks'] }),
  })

  const syncMutation = useMutation({
    mutationFn: api.triggerSync,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['tasks'] }),
  })

  const retryMutation = useMutation({
    mutationFn: (t) => api.retryTask(t.id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['tasks'] }),
  })

  const handleSubmit = (e) => {
    e.preventDefault()
    const resolvedEdition = customMode ? edition : (edition || editions[0]?.edition || '')
    crawlMutation.mutate({
      award_name: awardName,
      edition: resolvedEdition,
      skip_existing: skipExisting,
    })
  }

  const seen = new Set()
  const visibleTasks = tasks.filter((t) => {
    if (!dedup) return true
    const p = t.payload || {}
    const key = t.task_type === 'movie'
      ? `movie:${p.movie_id || ''}`
      : `${t.task_type}:${p.award_name || ''}:${p.edition || ''}`
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })

  return (
    <div className="space-y-6">
      <form onSubmit={handleSubmit} className="card bg-base-100 p-5 shadow-sm border border-base-300">
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <select
            value={awardName}
            onChange={(e) => {
              setAwardName(e.target.value)
              setEdition('')
              setCustomMode(false)
            }}
            className="select select-bordered select-sm w-full"
          >
            <option value="">All Awards</option>
            {awards.map((a) => (
              <option key={a.id} value={a.name}>
                {a.name} {a.country ? `(${a.country})` : ''}
              </option>
            ))}
          </select>

          <div className="flex gap-2">
            <select
              value={customMode ? '__custom__' : (edition || editions[0]?.edition || '')}
              onChange={(e) => {
                if (e.target.value === '__custom__') {
                  setCustomMode(true)
                  setEdition('')
                } else {
                  setCustomMode(false)
                  setEdition(e.target.value)
                }
              }}
              className="select select-bordered select-sm w-full"
            >
              {editions.map((ed) => (
                <option key={ed.id} value={ed.edition}>
                  {ed.year} (#{ed.edition})
                </option>
              ))}
              <option value="__custom__">+ Custom edition...</option>
            </select>
            {customMode && (
              <input
                value={edition}
                onChange={(e) => setEdition(e.target.value)}
                placeholder="Edition (e.g. 81)"
                required
                className="input input-bordered input-sm w-32 shrink-0"
              />
            )}
          </div>

          <label className="label cursor-pointer justify-start gap-2 sm:col-span-2">
            <input
              type="checkbox"
              checked={skipExisting}
              onChange={(e) => setSkipExisting(e.target.checked)}
              className="checkbox checkbox-sm"
            />
            <span className="label-text">Skip existing movies</span>
          </label>

          <div className="flex flex-wrap items-center gap-2 sm:col-span-2">
            <button type="submit" disabled={!awardName || crawlMutation.isPending} className="btn btn-neutral btn-sm">
              <Play className="h-4 w-4" />
              Submit Task
            </button>
            <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
              <RefreshCw className="h-4 w-4" />
              Refresh
            </button>
            <select
              value={stateFilter}
              onChange={(e) => setStateFilter(e.target.value)}
              className="select select-bordered select-sm"
            >
              <option value="">All States</option>
              <option value="pending">pending</option>
              <option value="running">running</option>
              <option value="done">done</option>
              <option value="failed">failed</option>
            </select>
            <button
              type="button"
              onClick={() => setDedup((v) => !v)}
              className={`btn btn-sm ${dedup ? 'btn-neutral' : 'btn-outline'}`}
            >
              Dedup
            </button>
            <button
              type="button"
              onClick={() => syncMutation.mutate()}
              disabled={syncMutation.isPending}
              className="btn btn-warning btn-sm ml-auto"
            >
              <RefreshCw className={`h-4 w-4 ${syncMutation.isPending ? 'animate-spin' : ''}`} />
              Sync Missing
            </button>
          </div>
        </div>
      </form>

      <div className="card bg-base-100 shadow-sm border border-base-300 overflow-hidden">
        <div className="divide-y divide-base-200">
          {visibleTasks.map((t) => {
            const isExpanded = Boolean(expanded[t.id])
            const canExpand = t.task_type === 'award'
            return (
              <div key={t.id}>
                <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-3 text-sm">
                  <div className="flex items-center gap-1.5">
                    {canExpand && (
                      <button
                        type="button"
                        onClick={() => toggleExpand(t.id)}
                        className="btn btn-ghost btn-xs px-1"
                        title={isExpanded ? 'Collapse subtasks' : 'Expand subtasks'}
                      >
                        {isExpanded ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
                      </button>
                    )}
                    <div>
                      <span className="font-semibold">#{t.id}</span>{' '}
                      <span className="badge badge-ghost badge-xs">{t.task_type}</span>{' '}
                      <span className="font-medium">{formatTaskLabel(t)}</span>
                      {t.error && <p className="mt-1 text-xs text-error">{t.error}</p>}
                    </div>
                  </div>
                  <div className="flex items-center gap-3 text-xs">
                    <span className="opacity-60">
                      Imported {t.result?.imported ?? 0} · Skipped {t.result?.skipped ?? 0}
                    </span>
                    <span className={`badge badge-sm ${STATE_BADGE[t.state] || 'badge-ghost'}`}>
                      {t.state}
                    </span>
                    {(t.state === 'failed' || t.state === 'done') && (
                      <button
                        onClick={() => retryMutation.mutate(t)}
                        disabled={retryMutation.isPending}
                        className="btn btn-outline btn-xs"
                      >
                        {t.state === 'failed' ? 'Retry' : 'Redo'}
                      </button>
                    )}
                  </div>
                </div>
                {canExpand && isExpanded && (
                  <TaskChildren
                    parentId={t.id}
                    onRetry={(child) => retryMutation.mutate(child)}
                    isRetrying={retryMutation.isPending}
                  />
                )}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
