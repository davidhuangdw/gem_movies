import { useEffect } from 'react'
import { ExternalLink, RefreshCw, Star, X } from 'lucide-react'
import { api } from '../../api/client'
import Badge from '../../components/Badge'
import { formatAwardLabel, getGenreTags } from './utils'

export default function MovieDetailModal({ movie, isAwardTag, isRefreshing, onRefresh, onClose }) {
  useEffect(() => {
    if (!movie) return
    const onKeyDown = (e) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [movie, onClose])

  if (!movie) return null

  const genreTags = getGenreTags(movie.tags, isAwardTag)

  return (
    <div
      className="fixed inset-0 z-30 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="relative w-full max-w-lg overflow-hidden rounded-2xl bg-white p-6 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <button
          onClick={onClose}
          className="absolute right-4 top-4 rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X className="h-5 w-5" />
        </button>
        <div className="flex gap-5">
          {movie.poster_url && (
            <img
              src={api.posterProxyUrl(movie.poster_url)}
              alt={movie.title}
              className="h-44 w-32 shrink-0 rounded-lg object-cover shadow"
            />
          )}
          <div className="space-y-2">
            <h2 className="text-xl font-bold text-slate-900">{movie.title}</h2>
            <div className="flex items-center gap-2 text-sm text-slate-600">
              <span>{movie.year || '-'}</span>
              <span>·</span>
              <span>{movie.media_type === 'series' ? 'Series' : 'Movie'}</span>
              {movie.rating > 0 && (
                <>
                  <span>·</span>
                  <span className="flex items-center gap-1 font-semibold text-amber-600">
                    <Star className="h-4 w-4 fill-amber-500 text-amber-500" />
                    {movie.rating}
                  </span>
                </>
              )}
            </div>
            {movie.awards?.length > 0 && (
              <div className="flex flex-wrap gap-1.5 pt-1">
                {movie.awards.map((aw, idx) => (
                  <Badge key={idx} variant="amber" pill>
                    {formatAwardLabel(aw)}
                  </Badge>
                ))}
              </div>
            )}
            {genreTags.length > 0 && (
              <div className="flex flex-wrap gap-1.5 pt-1">
                {genreTags.map((t) => (
                  <Badge key={t} variant="slate" pill>{t}</Badge>
                ))}
              </div>
            )}
            {movie.external_id && (
              <div className="flex flex-wrap gap-2 pt-3">
                <a
                  href={`https://movie.douban.com/subject/${movie.external_id}/`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-emerald-700"
                >
                  <ExternalLink className="h-3.5 w-3.5" />
                  View on Douban
                </a>
                <button
                  onClick={() => onRefresh(movie.id)}
                  disabled={isRefreshing}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${isRefreshing ? 'animate-spin' : ''}`} />
                  {isRefreshing ? 'Refreshing...' : 'Refresh'}
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
