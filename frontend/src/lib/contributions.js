import { ApiError, requestJson } from './api.js'

const DAY = 86400000
const iso = date => date.toISOString().slice(0, 10)
const levels = ['NONE', 'FIRST_QUARTILE', 'SECOND_QUARTILE', 'THIRD_QUARTILE', 'FOURTH_QUARTILE']

function isCalendarDate(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const day = new Date(`${value}T00:00:00Z`)
  return Number.isFinite(day.valueOf()) && iso(day) === value
}

export function contributionYear(endDate) {
  if (!isCalendarDate(endDate)) throw new Error('Invalid calendar date')
  const end = new Date(`${endDate}T00:00:00Z`)
  const previous = new Date(end)
  previous.setUTCFullYear(end.getUTCFullYear() - 1)
  // Feb 29 rolls to March 1 in a non-leap year; clamp to Feb 28 first.
  if (previous.getUTCMonth() !== end.getUTCMonth()) previous.setUTCDate(0)
  const start = new Date(previous.valueOf() + DAY)
  const dates = []
  for (let time = start.valueOf(); time <= end.valueOf(); time += DAY) dates.push(iso(new Date(time)))
  return { start: iso(start), end: endDate, offset: start.getUTCDay(), dates }
}

// SQLite stores positive days sparsely. Only dates inside both inclusive
// coverage bounds can acquire a zero when their row is absent.
export function projectContributionSnapshot(snapshot, visibleDates) {
  if (!Array.isArray(snapshot?.days)) throw new ApiError('invalid_response')
  const { calendar, days } = snapshot
  if (calendar === null && days.length === 0) return { calendar: null, days: [] }
  if (!isCalendarDate(calendar?.coveredFrom) || !isCalendarDate(calendar.coveredThrough)
    || calendar.coveredFrom > calendar.coveredThrough || typeof calendar.syncedAt !== 'string'
    || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/.test(calendar.syncedAt)
    || !isCalendarDate(calendar.syncedAt.slice(0, 10)) || !Number.isFinite(Date.parse(calendar.syncedAt))) {
    throw new ApiError('invalid_response')
  }

  const byDate = new Map()
  for (const day of days) {
    if (!isCalendarDate(day?.date) || day.date < calendar.coveredFrom || day.date > calendar.coveredThrough
      || byDate.has(day.date) || !Number.isSafeInteger(day.contributionCount) || day.contributionCount < 0
      || !levels.includes(day.contributionLevel)) throw new ApiError('invalid_response')
    byDate.set(day.date, { date: day.date, count: day.contributionCount, level: levels.indexOf(day.contributionLevel) })
  }
  return {
    calendar,
    days: visibleDates.map(date => {
      if (date < calendar.coveredFrom || date > calendar.coveredThrough) return { date, count: null, level: 'unknown' }
      return byDate.get(date) ?? { date, count: 0, level: 0 }
    }),
  }
}

export async function getContributionSnapshot(login, visibleDates) {
  // The current Go endpoint serves this account only and has no login field.
  if (login.toLowerCase() !== 'gulfcode-cn') return { calendar: null, days: [] }
  return projectContributionSnapshot(await requestJson('/api/github/contributions'), visibleDates)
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
