export function getGenreTags(tags, isAwardTag, limit) {
  const list = (tags || '')
    .split(',')
    .map((t) => t.trim())
    .filter((t) => t && !isAwardTag(t))
  return limit ? list.slice(0, limit) : list
}

export function formatAwardLabel(aw) {
  const year = aw.year ? ` (${aw.year})` : ''
  const category = aw.category && aw.category !== 'Award' ? ` · ${aw.category}` : ''
  return `${aw.award_name}${year}${category}`
}
