import test from 'node:test'
import assert from 'node:assert/strict'
import { contributionYear, demoContributions } from '../src/lib/contributions.js'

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
