import chart from '../assets/home-contours-light.svg?raw'

export const chartWidth = 1360
export const chartHeight = 720

const coastLevels = [0, 0, 0, 5, 10, 20, 30, 40, 50, 60, 75, 90, 110]
const islandLevels = [0, 3, 6, 10, 15]
const islandBounds = [[96, 452, 110, 90], [145, 483, 65, 55], [1207, 117, 90, 80]]
const clamp = (value, min, max) => Math.min(max, Math.max(min, value))
let geometry

function vertices(path) {
  const coordinates = path.match(/-?\d+(?:\.\d+)?/g).map(Number)
  const points = []
  for (let i = 0; i < coordinates.length; i += 2) points.push([coordinates[i], coordinates[i + 1]])
  return points
}

function readGeometry() {
  const svg = new DOMParser().parseFromString(chart, 'image/svg+xml').documentElement
  const paths = [...svg.children].filter(layer => layer.localName === 'path').map(layer => layer.getAttribute('d'))
  const open = paths.filter(path => !path.endsWith('Z')).map(vertices)
  // Each coast starts with three filled land paths. Island rings follow both coasts.
  const rings = paths.slice(32).map(vertices)
  return {
    west: open.slice(0, 13),
    east: open.slice(13),
    islands: islandBounds.map((bounds, i) => ({ bounds, rings: rings.slice(i * 5, i * 5 + 5) })),
  }
}

function contourX(line, y) {
  const segment = clamp(Math.floor((y - line[0][1]) / 6), 0, line.length - 2)
  const [[x0, y0], [x1, y1]] = [line[segment], line[segment + 1]]
  return x0 + (x1 - x0) * (y - y0) / (y1 - y0)
}

function coastDepth(coast, x, y, direction) {
  const position = x * direction
  let previous = contourX(coast[0], y) * direction
  if (position <= previous) return 0
  for (let i = 1; i < coast.length; i++) {
    const next = contourX(coast[i], y) * direction
    if (position <= next) {
      const fraction = (position - previous) / Math.max(.01, next - previous)
      return coastLevels[i - 1] + (coastLevels[i] - coastLevels[i - 1]) * fraction
    }
    previous = next
  }
  return Math.min(160, 110 + (position - previous) * .16)
}

function ringDistance(ring, x, y) {
  let inside = false, minSquared = Infinity
  for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
    const [x0, y0] = ring[j], [x1, y1] = ring[i]
    const dx = x1 - x0, dy = y1 - y0
    if ((y0 > y) !== (y1 > y) && x < x0 + (y - y0) * dx / dy) inside = !inside
    const fraction = clamp(((x - x0) * dx + (y - y0) * dy) / (dx * dx + dy * dy || 1), 0, 1)
    minSquared = Math.min(minSquared, (x - x0 - fraction * dx) ** 2 + (y - y0 - fraction * dy) ** 2)
  }
  return { inside, distance: Math.sqrt(minSquared) }
}

function islandDepth(rings, x, y, seabed) {
  let previous = 0
  for (const [i, ring] of rings.entries()) {
    const { inside, distance } = ringDistance(ring, x, y)
    if (inside) {
      if (!i) return 0
      const fraction = previous / (previous + distance || 1)
      return Math.min(seabed, islandLevels[i - 1] + (islandLevels[i] - islandLevels[i - 1]) * fraction)
    }
    previous = distance
  }
  return previous >= 36 ? seabed : Math.min(seabed, 15 + (seabed - 15) * previous / 36)
}

export function sampleDepth(x, y) {
  const { west, east, islands } = geometry ||= readGeometry()
  let depth = Math.min(coastDepth(west, x, y, 1), coastDepth(east, x, y, -1))
  for (const { bounds: [cx, cy, rx, ry], rings } of islands) {
    if (Math.abs(x - cx) < rx && Math.abs(y - cy) < ry) depth = islandDepth(rings, x, y, depth)
  }
  return Math.max(0, Math.round(depth))
}
