import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Award, Play, Plus, RefreshCw, Trash2 } from 'lucide-react'
import { api } from '../../api/client'

function parseAwardFromURL(rawUrl) {
  const trimmed = rawUrl.trim()
  const match = trimmed.match(/\/awards\/([^/]+)(?:\/(\d+))?\/?$/)
  const slug = match ? match[1] : 'custom-award'
  const edition = match?.[2] || ''
  const name = slug
    .split('-')
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ')
  const source_url = trimmed.replace(/\/(\d+)\/?$/, '/%s/')
  return { name, edition, source_url, rawUrl: trimmed }
}

const EDITION_BADGE = {
  never: 'badge-ghost',
  running: 'badge-info',
  done: 'badge-success',
  failed: 'badge-error',
}

export default function AwardsPage() {
  const queryClient = useQueryClient()
  const [url, setUrl] = useState('')
  const [selectedAwardId, setSelectedAwardId] = useState(null)

  const { data: awards = [], refetch: refetchAwards } = useQuery({
    queryKey: ['awards'],
    queryFn: api.listAwards,
  })

  const activeAward = awards.find((a) => a.id === selectedAwardId) || awards[0] || null

  const { data: editions = [], refetch: refetchEditions, isFetching: isFetchingEditions } = useQuery({
    queryKey: ['editions', activeAward?.id],
    queryFn: () => api.listEditions(activeAward.id),
    enabled: Boolean(activeAward?.id),
  })

  const createMutation = useMutation({
    mutationFn: async (rawUrl) => {
      const parsed = parseAwardFromURL(rawUrl)
      await api.createAward({ name: parsed.name, source_url: parsed.source_url })
      return api.triggerCrawl({
        award_name: parsed.name,
        edition: parsed.edition,
        url: parsed.rawUrl,
        skip_existing: true,
      })
    },
    onSuccess: () => {
      setUrl('')
      queryClient.invalidateQueries({ queryKey: ['awards'] })
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
  })

  const deleteMutation = useMutation({
    mutationFn: api.deleteAward,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['awards'] })
    },
  })

  const rerunMutation = useMutation({
    mutationFn: ({ award, ed }) =>
      api.triggerCrawl({
        award_name: award.name,
        edition: ed.edition,
        year: ed.year,
        url: ed.url,
        skip_existing: true,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['editions', activeAward?.id] })
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
  })

  const handleSubmit = (e) => {
    e.preventDefault()
    createMutation.mutate(url)
  }

  return (
    <div className="space-y-6">
      <form onSubmit={handleSubmit} className="card bg-base-100 p-5 shadow-sm border border-base-300">
        <div className="flex flex-wrap gap-3">
          <input
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            placeholder="Douban Award URL (e.g. https://movie.douban.com/awards/emmys/77/)"
            required
            className="input input-bordered input-sm flex-1 min-w-[260px]"
          />
          <button type="submit" disabled={createMutation.isPending} className="btn btn-neutral btn-sm">
            <Plus className="h-4 w-4" />
            {createMutation.isPending ? 'Adding...' : 'Add Award'}
          </button>
          <button
            type="button"
            onClick={() => {
              refetchAwards()
              if (activeAward?.id) refetchEditions()
            }}
            disabled={isFetchingEditions}
            className="btn btn-outline btn-sm"
          >
            <RefreshCw className={`h-4 w-4 ${isFetchingEditions ? 'animate-spin' : ''}`} />
            Refresh
          </button>
        </div>
      </form>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <div className="card bg-base-100 shadow-sm border border-base-300 overflow-hidden">
          <div className="border-b border-base-200 px-5 py-3 text-sm font-semibold">Awards ({awards.length})</div>
          <div className="divide-y divide-base-200">
            {awards.map((aw) => {
              const isSelected = activeAward?.id === aw.id
              return (
                <div
                  key={aw.id}
                  onClick={() => setSelectedAwardId(aw.id)}
                  className={`flex cursor-pointer items-center justify-between gap-2 px-5 py-3 text-sm transition ${
                    isSelected ? 'bg-base-200/80' : 'hover:bg-base-200/40'
                  }`}
                >
                  <div className="flex items-center gap-2">
                    <Award className="h-4 w-4 text-warning" />
                    <span className="font-semibold">{aw.name}</span>
                    {aw.country && <span className="badge badge-ghost badge-sm">{aw.country}</span>}
                  </div>
                  <button
                    onClick={(e) => {
                      e.stopPropagation()
                      deleteMutation.mutate(aw.id)
                    }}
                    disabled={deleteMutation.isPending}
                    className="btn btn-ghost btn-xs text-error"
                    title="Delete award"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              )
            })}
          </div>
        </div>

        <div className="card bg-base-100 shadow-sm border border-base-300 overflow-hidden">
          <div className="border-b border-base-200 px-5 py-3 text-sm font-semibold">
            {activeAward ? `${activeAward.name} Editions (${editions.length})` : 'Editions'}
          </div>
          <div className="divide-y divide-base-200">
            {editions.length === 0 ? (
              <div className="px-5 py-10 text-center text-xs opacity-50">No editions discovered yet.</div>
            ) : (
              editions.map((ed) => {
                const status = ed.status || 'never'
                return (
                  <div key={ed.id} className="flex items-center justify-between gap-2 px-5 py-3 text-sm">
                    <div>
                      <span className="font-semibold">{ed.year || '-'}</span>{' '}
                      <span className="text-xs opacity-60">#{ed.edition}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <span className={`badge badge-sm ${EDITION_BADGE[status] || 'badge-ghost'}`}>
                        {status}
                      </span>
                      <button
                        onClick={() => rerunMutation.mutate({ award: activeAward, ed })}
                        disabled={rerunMutation.isPending}
                        className="btn btn-outline btn-xs"
                      >
                        <Play className="h-3 w-3" />
                        {status === 'never' ? 'Crawl' : 'Re-crawl'}
                      </button>
                    </div>
                  </div>
                )
              })
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
