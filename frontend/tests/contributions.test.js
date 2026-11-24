import test from 'node:test'
import assert from 'node:assert/strict'
import { contributionYear, demoContributions, getContributionSnapshot, projectContributionSnapshot } from '../src/lib/contributions.js'

test('rolling preview year includes leap day and never includes a future date', () => {
  const range = contributionYear('2024-10-27')
  assert.equal(range.start, '2023-10-28')
  assert.equal(range.dates.length, 366)
  assert.equal(range.dates.at(-1), '2024-10-27')
  assert.ok(range.dates.includes('2024-02-29'))
  assert.equal(new Set(range.dates).size, range.dates.length)
  assert.equal(contributionYear('2025-10-27').dates.length, 365)
})
test('leap-year end is clamped and invalid dates are rejected', () => {
  const range = contributionYear('2024-02-29')
  assert.equal(range.start, '2023-03-01')
  assert.equal(range.dates.length, 366)
  for (const value of ['2025-02-29', '2026-13-01', '2026-04-31', '', '2026-1-1']) assert.throws(() => contributionYear(value))
})
test('sample values are stable by date when the displayed range changes', () => {
  const oldDays = demoContributions(contributionYear('2026-10-26').dates)
  const newDays = demoContributions(contributionYear('2026-10-27').dates)
  assert.deepEqual(oldDays.slice(1), newDays.slice(0, -1))
  assert.ok(newDays.every(day => Number.isInteger(day.count) && day.count >= 0))
  assert.deepEqual([...new Set(newDays.map(day => day.level))].sort(), [0, 1, 2, 3, 4])
})

const calendar = { coveredFrom: '2024-02-28', coveredThrough: '2024-03-02', syncedAt: '2024-03-03T01:30:00+08:00' }
const leapDay = { date: '2024-02-29', contributionCount: 9, contributionLevel: 'THIRD_QUARTILE' }
const visible = ['2024-02-29', '2024-03-01', '2024-03-02', '2024-03-03']

test('only displayed dates contribute to the grid, with inclusive zero days and unknown dates beyond coverage', () => {
  const earlier = { ...leapDay, date: '2024-02-28', contributionCount: 17 }
  const result = projectContributionSnapshot({ calendar, days: [leapDay, earlier] }, visible)
  assert.deepEqual(result.days, [
    { date: '2024-02-29', count: 9, level: 3 },
    { date: '2024-03-01', count: 0, level: 0 },
    { date: '2024-03-02', count: 0, level: 0 },
    { date: '2024-03-03', count: null, level: 'unknown' },
  ])
  assert.equal(projectContributionSnapshot({ calendar, days: [] }, ['2024-02-27', calendar.coveredFrom]).days[0].count, null)
  assert.deepEqual(projectContributionSnapshot({ calendar: null, days: [] }, visible), { calendar: null, days: [] })
})

test('an invalid response never becomes an empty calendar or an invented zero', () => {
  for (const value of [
    {}, { calendar: null, days: [leapDay] }, { calendar, days: null },
    { calendar: { ...calendar, coveredFrom: '2024-02-30' }, days: [] },
    { calendar: { ...calendar, coveredThrough: '2023-03-02' }, days: [] },
    { calendar: { ...calendar, syncedAt: '2024-03-03' }, days: [] },
    ...[[leapDay, leapDay], [null], [{ ...leapDay, date: '2024-02-24' }], [{ ...leapDay, contributionCount: -1 }],
      [{ ...leapDay, contributionLevel: 'unknown' }]].map(days => ({ calendar, days })),
  ]) assert.throws(() => projectContributionSnapshot(value, visible), { code: 'invalid_response' })
})

test('another configured account cannot inherit the current author’s snapshot', async () => {
  assert.deepEqual(await getContributionSnapshot('another-account', visible), { calendar: null, days: [] })
})
