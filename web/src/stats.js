// Date + history helpers for ticket stats (projected vs actual).

export const STATUSES = ['Not Started', 'In Progress', 'In Review', 'Done']

const localDay = (iso) => new Date(iso).toLocaleDateString('en-CA') // YYYY-MM-DD in the viewer's zone
const dayNum = (ymd) => Date.parse(ymd + 'T00:00:00Z') / 864e5
const plural = (n, w) => `${n} ${w}${n === 1 ? '' : 's'}`

export const fmtDay = (ymd) => (ymd ? new Date(ymd + 'T00:00:00').toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' }) : '—')
export const fmtTime = (iso) => new Date(iso).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
export const fmtIso = (iso) => (iso ? fmtDay(localDay(iso)) : '—')

// Projected = due date, actual = when it was finished. Not finished yet: compare to today.
export function variance(due, doneAtIso) {
  if (!due) return { text: 'no due date', cls: 'muted' }
  const actual = doneAtIso ? localDay(doneAtIso) : new Date().toLocaleDateString('en-CA')
  const d = dayNum(actual) - dayNum(due)
  if (doneAtIso) return d > 0 ? { text: plural(d, 'day') + ' late', cls: 'late' } : d < 0 ? { text: plural(-d, 'day') + ' early', cls: 'early' } : { text: 'on time', cls: 'early' }
  return d > 0 ? { text: 'overdue by ' + plural(d, 'day'), cls: 'late' } : { text: d === 0 ? 'due today' : 'due in ' + plural(-d, 'day'), cls: 'muted' }
}

export const projectedDue = (ticket) => ticket.parts.map((p) => p.dueDate).filter(Boolean).sort().at(-1) || ''

export function describe(e) {
  const nd = (v) => (v ? fmtDay(v) : 'none')
  switch (e.type) {
    case 'created': return 'created the ticket'
    case 'status': return `moved ${e.from} → ${e.to}` + (e.detail ? ` (${e.detail})` : '')
    case 'part_added': return `tagged ${e.detail}` + (e.to ? `, due ${fmtDay(e.to)}` : '')
    case 'part_removed': return `removed ${e.detail}`
    case 'part_done': return `marked ${e.detail}'s part done`
    case 'part_undone': return `reopened ${e.detail}'s part`
    case 'due_changed': return `changed ${e.detail}'s due date ${nd(e.from)} → ${nd(e.to)}`
    default: return e.type
  }
}
