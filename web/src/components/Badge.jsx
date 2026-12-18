const VARIANTS = {
  amber: 'bg-amber-50 border border-amber-200 text-amber-700',
  slate: 'bg-slate-100 text-slate-600',
  dark: 'bg-slate-900 text-white',
  outline: 'bg-white border border-slate-200 text-slate-600 hover:border-slate-300',
}

export default function Badge({ variant = 'slate', pill = false, className = '', children }) {
  const shape = pill ? 'rounded-full px-2.5 py-0.5 text-xs' : 'rounded px-1.5 py-0.5 text-[11px]'
  return (
    <span className={`inline-flex items-center font-medium ${shape} ${VARIANTS[variant] || VARIANTS.slate} ${className}`}>
      {children}
    </span>
  )
}
