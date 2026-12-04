// Views never read tickets directly. Everything is normalized into abstract
// "events": a titled thing in a category made of owner-colored segments.
// Cards and timeline both render events, so a new view needs no model changes.

const PALETTE = ['#4f8cff', '#ff7a59', '#2fbf71', '#b06cff', '#f2b705', '#ef5da8', '#14b8c4']

export function ownerColor(owner, owners) {
  const i = owners.indexOf(owner)
  return PALETTE[(i < 0 ? 0 : i) % PALETTE.length]
}

export function allOwners(tickets) {
  return [...new Set(tickets.flatMap((t) => t.parts.map((p) => p.owner)))].sort()
}

export function toEvents(tickets, owners) {
  return tickets.map((t) => ({
    id: t.id,
    title: t.title,
    description: t.description,
    category: t.category || 'Uncategorized',
    complete: t.complete,
    status: t.status || (t.complete ? 'Done' : 'Not Started'),
    segments: t.parts.map((p) => ({
      id: p.id,
      owner: p.owner,
      title: p.title,
      color: ownerColor(p.owner, owners),
      start: p.dueDate || p.startDate || null, // dates are a single due date now; old start dates still render
      end: p.dueDate || null,
      done: p.done,
    })),
  }))
}

// Split mode: one event per segment, so each person's work stands alone.
export function splitEvents(events) {
  return events.flatMap((e) =>
    e.segments.length
      ? e.segments.map((s) => ({ ...e, key: `${e.id}:${s.id}`, segments: [s], complete: s.done, ticketComplete: e.complete }))
      : [{ ...e, key: e.id }],
  )
}

export function combinedEvents(events) {
  return events.map((e) => ({ ...e, key: e.id }))
}
