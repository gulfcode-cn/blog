import test from 'node:test'
import assert from 'node:assert/strict'
import {
  contributionYear, contributionYears, demoContributions, getContributionSnapshot,
  projectContributionSnapshot, validateContributionSnapshot,
} from '../src/lib/contributions.js'

test('the current calendar year starts in January and stops on the current UTC day', () => {
  const range = contributionYear(2024, '2024-02-29')
  assert.equal(range.start, '2024-01-01')
  assert.equal(range.end, '2024-02-29')
  assert.equal(range.offset, 1)
  assert.equal(range.dates.length, 60)
  assert.equal(range.dates.at(-1), range.end)
  assert.deepEqual(contributionYear(2025, '2025-01-01').dates, ['2025-01-01'])
})
test('historical years cover through December, include leap days, and reject invalid ranges', () => {
  const range = contributionYear(2024, '2026-10-27')
  assert.equal(range.start, '2024-01-01')
  assert.equal(range.end, '2024-12-31')
  assert.equal(range.dates.length, 366)
  assert.ok(range.dates.includes('2024-02-29'))
  assert.equal(new Set(range.dates).size, range.dates.length)
  assert.equal(contributionYear(2025, '2026-10-27').dates.length, 365)
  for (const value of ['2025-02-29', '2026-13-01', '2026-04-31', '', '2026-1-1']) assert.throws(() => contributionYear(2024, value))
  for (const value of [2027, '2024', 2024.5, -1]) assert.throws(() => contributionYear(value, '2026-10-27'))
})
test('sample values are stable by date when the displayed range changes', () => {
  const oldDays = demoContributions(contributionYear(2026, '2026-10-26').dates)
  const newDays = demoContributions(contributionYear(2026, '2026-10-27').dates)
  assert.deepEqual(oldDays, newDays.slice(0, -1))
  assert.ok(newDays.every(day => Number.isInteger(day.count) && day.count >= 0))
  assert.deepEqual([...new Set(newDays.map(day => day.level))].sort(), [0, 1, 2, 3, 4])
})

const calendar = { coveredFrom: '2024-02-28', coveredThrough: '2024-03-02', syncedAt: '2024-03-03T01:30:00+08:00' }
const leapDay = { date: '2024-02-29', contributionCount: 9, contributionLevel: 'THIRD_QUARTILE' }
const visible = ['2024-02-29', '2024-03-01', '2024-03-02', '2024-03-03']

test('available years include the current year and each year covered by the snapshot', () => {
  const zeroSnapshot = validateContributionSnapshot({ calendar: { ...calendar, coveredThrough: '2026-03-02' }, days: [] })
  assert.deepEqual(contributionYears(zeroSnapshot.calendar, '2026-10-27'), [2026, 2025, 2024])
  assert.deepEqual(contributionYears(zeroSnapshot.calendar, '2028-01-01'), [2028, 2026, 2025, 2024])
  assert.deepEqual(contributionYears(null, '2026-01-01'), [2026])
})

test('only displayed dates contribute to the grid, with inclusive zero days and unknown dates beyond coverage', () => {
  const earlier = { ...leapDay, date: '2024-02-28', contributionCount: 17 }
  const snapshot = validateContributionSnapshot({ calendar, days: [leapDay, earlier] })
  assert.deepEqual(projectContributionSnapshot(snapshot, visible), [
    { date: '2024-02-29', count: 9, level: 3 },
    { date: '2024-03-01', count: 0, level: 0 },
    { date: '2024-03-02', count: 0, level: 0 },
    { date: '2024-03-03', count: null, level: 'unknown' },
  ])
  assert.deepEqual(projectContributionSnapshot(snapshot, ['2024-02-27', '2024-02-28']), [
    { date: '2024-02-27', count: null, level: 'unknown' },
    { date: '2024-02-28', count: 17, level: 3 },
  ])
  assert.deepEqual(projectContributionSnapshot(validateContributionSnapshot({ calendar: null, days: [] }), visible), [])
})

test('an invalid response never becomes an empty calendar or an invented zero', () => {
  for (const value of [
    {}, { calendar: null, days: [leapDay] }, { calendar, days: null },
    { calendar: { ...calendar, coveredFrom: '2024-02-30' }, days: [] },
    { calendar: { ...calendar, coveredThrough: '2023-03-02' }, days: [] },
    { calendar: { ...calendar, syncedAt: '2024-03-03' }, days: [] },
    ...[[leapDay, leapDay], [null], [{ ...leapDay, date: '2024-02-24' }], [{ ...leapDay, contributionCount: -1 }],
      [{ ...leapDay, contributionLevel: 'unknown' }]].map(days => ({ calendar, days })),
  ]) assert.throws(() => validateContributionSnapshot(value), { code: 'invalid_response' })
})

test('another configured account cannot inherit the current author’s snapshot', async () => {
  assert.deepEqual(await getContributionSnapshot('another-account'), { calendar: null, byDate: new Map() })
})
