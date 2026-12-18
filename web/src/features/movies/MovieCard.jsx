import { Film, Star, Tv } from 'lucide-react'
import { api } from '../../api/client'
import Badge from '../../components/Badge'
import { formatAwardLabel, getGenreTags } from './utils'

export default function MovieCard({ movie, isAwardTag, onSelect }) {
  const genreTags = getGenreTags(movie.tags, isAwardTag, 3)

  return (
    <div
      onClick={() => onSelect(movie)}
      className="group cursor-pointer overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-md"
    >
      <div className="relative aspect-[2/3] bg-slate-100">
        {movie.poster_url ? (
          <img
            src={api.posterProxyUrl(movie.poster_url)}
            alt={movie.title}
            loading="lazy"
            className="h-full w-full object-cover"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-slate-400">
            <Film className="h-8 w-8" />
          </div>
        )}
        {movie.rating > 0 && (
          <span className="absolute right-2 top-2 flex items-center gap-1 rounded-md bg-slate-900/80 px-2 py-0.5 text-xs font-semibold text-amber-400 backdrop-blur">
            <Star className="h-3 w-3 fill-amber-400" />
            {movie.rating}
          </span>
        )}
        <span className="absolute left-2 top-2 flex items-center gap-1 rounded-md bg-white/90 px-1.5 py-0.5 text-[11px] font-medium text-slate-700">
          {movie.media_type === 'series' ? <Tv className="h-3 w-3" /> : <Film className="h-3 w-3" />}
          {movie.media_type === 'series' ? 'Series' : 'Movie'}
        </span>
      </div>
      <div className="p-3">
        <h3 className="truncate text-sm font-semibold text-slate-900 group-hover:text-amber-600">
          {movie.title}
        </h3>
        <p className="mt-0.5 text-xs text-slate-500">{movie.year || 'Year N/A'}</p>
        {(movie.awards?.length > 0 || genreTags.length > 0) && (
          <div className="mt-2 space-y-1">
            {movie.awards?.length > 0 && (
              <div className="flex flex-wrap gap-1">
                {movie.awards.map((aw, idx) => (
                  <Badge key={idx} variant="amber">
                    {formatAwardLabel(aw)}
                  </Badge>
                ))}
              </div>
            )}
            {genreTags.length > 0 && (
              <div className="flex flex-wrap gap-1">
                {genreTags.map((tag) => (
                  <Badge key={tag} variant="slate">{tag}</Badge>
                ))}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
