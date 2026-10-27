const DAY = 86400000
const iso = date => date.toISOString().slice(0, 10)

// Preview calendar only. Production date boundaries belong to the eventual
// server snapshot contract; no browser request to GitHub is made here.
export function contributionYear(endDate) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(endDate)) throw new Error('Invalid calendar date')
  const end = new Date(`${endDate}T00:00:00Z`)
  if (!Number.isFinite(end.valueOf()) || iso(end) !== endDate) throw new Error('Invalid calendar date')
  const previous = new Date(end)
  previous.setUTCFullYear(end.getUTCFullYear() - 1)
  // Feb 29 rolls to March 1 in a non-leap year; clamp to Feb 28 first.
  if (previous.getUTCMonth() !== end.getUTCMonth()) previous.setUTCDate(0)
  const start = new Date(previous.valueOf() + DAY)
  const dates = []
  for (let time = start.valueOf(); time <= end.valueOf(); time += DAY) dates.push(iso(new Date(time)))
  return { start: iso(start), end: endDate, offset: start.getUTCDay(), dates }
}

export function demoContributions(dates) {
  // Deliberately synthetic, stable per date, and never presented as user data.
  return dates.map(date => {
    const day = Math.floor(new Date(`${date}T00:00:00Z`).valueOf() / DAY)
    const seed = (Math.imul(day, 2654435761) >>> 0) % 101
    const count = seed < 43 ? 0 : seed < 65 ? 1 : seed < 83 ? 3 : seed < 94 ? 6 : 10
    return { date, count, level: count === 0 ? 0 : count === 1 ? 1 : count === 3 ? 2 : count === 6 ? 3 : 4 }
  })
}
