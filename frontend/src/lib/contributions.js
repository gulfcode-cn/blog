import { ApiError, requestJson } from './api.js'

const DAY = 86400000
const iso = date => date.toISOString().slice(0, 10)
const levels = ['NONE', 'FIRST_QUARTILE', 'SECOND_QUARTILE', 'THIRD_QUARTILE', 'FOURTH_QUARTILE']

function isCalendarDate(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const day = new Date(`${value}T00:00:00Z`)
  return Number.isFinite(day.valueOf()) && iso(day) === value
}

const yearOf = date => Number(date.slice(0, 4))

export function contributionYear(year, today) {
  if (!isCalendarDate(today)) throw new Error('Invalid calendar date')
  const currentYear = yearOf(today)
  if (!Number.isInteger(year) || year < 0 || year > currentYear) throw new Error('Invalid calendar year')
  const yearLabel = String(year).padStart(4, '0')
  const start = `${yearLabel}-01-01`
  const end = year === currentYear ? today : `${yearLabel}-12-31`
  const startDate = new Date(`${start}T00:00:00Z`)
  const endTime = Date.parse(`${end}T00:00:00Z`)
  const dates = []
  for (let time = startDate.valueOf(); time <= endTime; time += DAY) dates.push(iso(new Date(time)))
  return { start, end, offset: startDate.getUTCDay(), dates }
}

export function contributionYears(calendar, today) {
  const currentYear = yearOf(today)
  const years = [currentYear]
  if (!calendar) return years
  const firstYear = yearOf(calendar.coveredFrom)
  const lastYear = Math.min(currentYear - 1, yearOf(calendar.coveredThrough))
  for (let year = lastYear; year >= firstYear; year--) years.push(year)
  return years
}

export function validateContributionSnapshot(snapshot) {
  if (!Array.isArray(snapshot?.days)) throw new ApiError('invalid_response')
  const { calendar, days } = snapshot
  const byDate = new Map()
  if (calendar === null && days.length === 0) return { calendar, byDate }
  if (!isCalendarDate(calendar?.coveredFrom) || !isCalendarDate(calendar.coveredThrough)
    || calendar.coveredFrom > calendar.coveredThrough || typeof calendar.syncedAt !== 'string'
    || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/.test(calendar.syncedAt)
    || !isCalendarDate(calendar.syncedAt.slice(0, 10)) || !Number.isFinite(Date.parse(calendar.syncedAt))) {
    throw new ApiError('invalid_response')
  }

  for (const day of days) {
    if (!isCalendarDate(day?.date) || day.date < calendar.coveredFrom || day.date > calendar.coveredThrough
      || byDate.has(day.date) || !Number.isSafeInteger(day.contributionCount) || day.contributionCount < 0
      || !levels.includes(day.contributionLevel)) throw new ApiError('invalid_response')
    byDate.set(day.date, { date: day.date, count: day.contributionCount, level: levels.indexOf(day.contributionLevel) })
  }
  return { calendar, byDate }
}

// A missing row counts as zero only inside the coverage range.
export function projectContributionSnapshot(snapshot, visibleDates) {
  if (!snapshot?.calendar) return []
  const { calendar, byDate } = snapshot
  return visibleDates.map(date => {
    if (date < calendar.coveredFrom || date > calendar.coveredThrough) return { date, count: null, level: 'unknown' }
    return byDate.get(date) ?? { date, count: 0, level: 0 }
  })
}

export async function getContributionSnapshot(login) {
  // The current Go endpoint serves this account only and has no login field.
  if (login.toLowerCase() !== 'gulfcode-cn') return { calendar: null, byDate: new Map() }
  return validateContributionSnapshot(await requestJson('/api/github/contributions'))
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
