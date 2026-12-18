import { useEffect, useMemo, useRef, useState } from 'react'
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RefreshCw, Search } from 'lucide-react'
import { api } from '../../api/client'
import Badge from '../../components/Badge'
import MovieCard from './MovieCard'
import MovieDetailModal from './MovieDetailModal'

const DEFAULT_TAGS = [
  '剧情', '喜剧', '动作', '爱情', '科幻', '动画', '悬疑', '惊悚',
  '恐怖', '犯罪', '同性', '音乐', '歌舞', '传记', '历史', '战争',
  '西部', '奇幻', '冒险', '灾难', '家庭', '儿童', '古装', '运动',
  '纪录片', '短片', '真人秀', '脱口秀',
]

export default function MoviesPage() {
  const queryClient = useQueryClient()
  const [mediaType, setMediaType] = useState('')
  const [yearFilter, setYearFilter] = useState('')
  const [awardFilter, setAwardFilter] = useState('')
  const [sortBy, setSortBy] = useState('rating_desc')
  const [selectedTags, setSelectedTags] = useState([])
  const [search, setSearch] = useState('')
  const [debouncedSearch, setDebouncedSearch] = useState('')
  const [selected, setSelected] = useState(null)
  const loadMoreRef = useRef(null)

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(search.trim()), 300)
    return () => clearTimeout(timer)
  }, [search])

  const {
    data,
    isLoading,
    refetch,
    isFetching,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery({
    queryKey: ['movies', mediaType, yearFilter, awardFilter, selectedTags, debouncedSearch, sortBy],
    queryFn: ({ pageParam = 1 }) =>
      api.listMoviesPaged({
        mediaType,
        year: yearFilter,
        award: awardFilter,
        tags: selectedTags,
        q: debouncedSearch,
        sort: sortBy,
        page: pageParam,
        pageSize: 25,
      }),
    initialPageParam: 1,
    getNextPageParam: (lastPage) => {
      const loaded = lastPage.page * lastPage.page_size
      return loaded < lastPage.total ? lastPage.page + 1 : undefined
    },
  })

  const movies = useMemo(() => data?.pages.flatMap((p) => p.items || []) || [], [data])
  const total = data?.pages[0]?.total || 0

  const { data: awards = [] } = useQuery({
    queryKey: ['awards'],
    queryFn: api.listAwards,
  })

  const refreshOneMutation = useMutation({
    mutationFn: api.enrichMovie,
    onSuccess: (updated) => {
      if (updated) setSelected(updated)
      queryClient.invalidateQueries({ queryKey: ['movies'] })
    },
  })

  const awardNames = useMemo(() => new Set(awards.map((a) => a.name)), [awards])
  const isAwardTag = (t) =>
    awardNames.has(t) || /最佳|成就|提名|主角|配角|导演|编剧|配乐|电视电影|表演奖/.test(t)

  const yearOptions = useMemo(() => {
    const set = new Set(movies.map((m) => m.year).filter((y) => y > 0))
    return Array.from(set).sort((a, b) => b - a)
  }, [movies])

  const tagOptions = useMemo(() => {
    const set = new Set(DEFAULT_TAGS)
    movies.forEach((m) => {
      if (!m.tags) return
      m.tags.split(',').forEach((t) => {
        const trimmed = t.trim()
        if (trimmed && !isAwardTag(trimmed)) set.add(trimmed)
      })
    })
    return Array.from(set)
  }, [movies, awardNames])

  const toggleTag = (tag) => {
    setSelectedTags((prev) =>
      prev.includes(tag) ? prev.filter((t) => t !== tag) : [...prev, tag],
    )
  }

  useEffect(() => {
    const el = loadMoreRef.current
    if (!el || !hasNextPage) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0].isIntersecting && !isFetchingNextPage) {
          fetchNextPage()
        }
      },
      { rootMargin: '200px' },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasNextPage, isFetchingNextPage, fetchNextPage])

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center gap-3">
        <div className="flex rounded-lg border border-slate-200 bg-white p-1">
          {[
            { value: '', label: 'All' },
            { value: 'movie', label: 'Movies' },
            { value: 'series', label: 'Series' },
          ].map((opt) => (
            <button
              key={opt.value}
              onClick={() => setMediaType(opt.value)}
              className={`rounded-md px-3 py-1 text-sm font-medium transition ${
                mediaType === opt.value ? 'bg-slate-900 text-white' : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>

        <div className="relative flex-1 min-w-[180px] max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search title or tag..."
            className="w-full rounded-lg border border-slate-200 bg-white py-1.5 pl-9 pr-3 text-sm outline-none focus:border-slate-400"
          />
        </div>

        <select
          value={yearFilter}
          onChange={(e) => setYearFilter(e.target.value)}
          className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-700 outline-none focus:border-slate-400"
        >
          <option value="">All Years</option>
          {yearOptions.map((y) => (
            <option key={y} value={String(y)}>{y}</option>
          ))}
        </select>

        <select
          value={awardFilter}
          onChange={(e) => setAwardFilter(e.target.value)}
          className="max-w-[180px] rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-700 outline-none focus:border-slate-400"
        >
          <option value="">All Awards</option>
          {awards.map((a) => (
            <option key={a.id} value={a.name}>{a.name}</option>
          ))}
        </select>

        <select
          value={sortBy}
          onChange={(e) => setSortBy(e.target.value)}
          className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-700 outline-none focus:border-slate-400"
        >
          <option value="rating_desc">Rating: High to Low</option>
          <option value="rating_asc">Rating: Low to High</option>
          <option value="year_desc">Year: Newest</option>
          <option value="year_asc">Year: Oldest</option>
        </select>

        <button
          type="button"
          onClick={() => refetch()}
          disabled={isFetching}
          className="ml-auto flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
        >
          <RefreshCw className={`h-4 w-4 ${isFetching ? 'animate-spin' : ''}`} />
          Refresh
        </button>
      </div>

      {tagOptions.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="mr-1 text-xs font-medium text-slate-500">Tags:</span>
          {tagOptions.map((tag) => (
            <button key={tag} onClick={() => toggleTag(tag)}>
              <Badge variant={selectedTags.includes(tag) ? 'dark' : 'outline'} pill>
                {tag}
              </Badge>
            </button>
          ))}
          {selectedTags.length > 0 && (
            <button onClick={() => setSelectedTags([])} className="ml-1 text-xs text-slate-400 hover:text-slate-700">
              Clear
            </button>
          )}
        </div>
      )}

      {isLoading ? (
        <div className="py-12 text-center text-sm text-slate-500">Loading...</div>
      ) : movies.length === 0 ? (
        <div className="rounded-xl border border-dashed border-slate-300 bg-white py-16 text-center text-sm text-slate-500">
          No matching items. Go to Crawl Tasks to import award data.
        </div>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {movies.map((m) => (
              <MovieCard key={m.id} movie={m} isAwardTag={isAwardTag} onSelect={setSelected} />
            ))}
          </div>
          {hasNextPage && (
            <div ref={loadMoreRef} className="py-6 text-center text-xs text-slate-400">
              {isFetchingNextPage ? 'Loading more...' : `Loaded ${movies.length} / ${total}`}
            </div>
          )}
        </>
      )}

      <MovieDetailModal
        movie={selected}
        isAwardTag={isAwardTag}
        isRefreshing={refreshOneMutation.isPending}
        onRefresh={(id) => refreshOneMutation.mutate(id)}
        onClose={() => setSelected(null)}
      />
    </div>
  )
}
