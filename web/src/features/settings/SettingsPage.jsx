import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Save, Trash2 } from 'lucide-react'
import { api } from '../../api/client'

export default function SettingsPage() {
  const queryClient = useQueryClient()
  const [cookie, setCookie] = useState('')
  const [message, setMessage] = useState('')

  const { data: status } = useQuery({
    queryKey: ['settings', 'douban-cookie'],
    queryFn: api.getDoubanCookieStatus,
  })

  const saveMutation = useMutation({
    mutationFn: api.setDoubanCookie,
    onSuccess: (next, value) => {
      queryClient.setQueryData(['settings', 'douban-cookie'], next)
      setCookie('')
      setMessage(value ? 'Cookie saved and active immediately.' : 'Cookie cleared.')
    },
    onError: (err) => {
      setMessage(err.message || 'Failed to save cookie.')
    },
  })

  const handleSubmit = (e) => {
    e.preventDefault()
    setMessage('')
    saveMutation.mutate(cookie)
  }

  const handleClear = () => {
    setMessage('')
    saveMutation.mutate('')
  }

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <div className="card bg-base-100 p-6 shadow-sm border border-base-300 space-y-4">
        <div className="flex items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-base font-semibold">
            <KeyRound className="h-5 w-5 text-warning" />
            Douban Cookie
          </div>
          <span className={`badge badge-sm ${status?.configured ? 'badge-success' : 'badge-ghost'}`}>
            {status?.configured ? `Configured (${status.masked})` : 'Not set'}
          </span>
        </div>

        <p className="text-xs opacity-70">
          Paste the Cookie header from your browser session on movie.douban.com to reduce HTTP 429 rate limits.
          Changes take effect immediately without restarting the server.
        </p>

        <form onSubmit={handleSubmit} className="space-y-3">
          <textarea
            value={cookie}
            onChange={(e) => setCookie(e.target.value)}
            placeholder="Paste Douban Cookie header here..."
            rows={5}
            className="textarea textarea-bordered w-full font-mono text-xs"
          />

          <div className="flex items-center gap-2">
            <button
              type="submit"
              disabled={!cookie.trim() || saveMutation.isPending}
              className="btn btn-neutral btn-sm"
            >
              <Save className="h-4 w-4" />
              {saveMutation.isPending ? 'Saving...' : 'Save Cookie'}
            </button>
            <button
              type="button"
              onClick={handleClear}
              disabled={!status?.configured || saveMutation.isPending}
              className="btn btn-outline btn-sm text-error"
            >
              <Trash2 className="h-4 w-4" />
              Clear
            </button>
          </div>
        </form>

        {message && (
          <div className="text-xs opacity-80">{message}</div>
        )}
      </div>
    </div>
  )
}
