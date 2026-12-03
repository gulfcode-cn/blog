export const initialLongitude = -34
export const globeDiameter = 246

const radians = Math.PI / 180
const radius = globeDiameter / 2
const center = [219, 138]
const cosLatitude = Math.cos(18 * radians)
const sinLatitude = Math.sin(18 * radians)
const cosRoll = Math.cos(-14 * radians)
const sinRoll = Math.sin(-14 * radians)

// Approximate coastlines for parts of the sphere that the initial SVG does not show.
const outlines = [
  [ // North America
    [-168, 70], [-145, 70], [-126, 72], [-109, 70], [-97, 68], [-86, 70], [-80, 62], [-76, 61],
    [-75, 67], [-62, 65], [-58, 56], [-53, 51], [-60, 47], [-67, 46], [-75, 39], [-80, 32],
    [-81, 25], [-84, 29], [-91, 29], [-97, 26], [-96, 19], [-91, 17], [-87, 21], [-85, 16],
    [-83, 12], [-78, 9], [-80, 8], [-85, 10], [-91, 14], [-99, 16], [-105, 20], [-111, 26],
    [-115, 31], [-122, 37], [-125, 48], [-138, 59], [-153, 60],
  ],
  [ // South America
    [-73, 11], [-62, 11], [-54, 5], [-50, 1], [-40, -3], [-35, -7], [-39, -18], [-43, -23],
    [-51, -31], [-56, -35], [-62, -40], [-67, -55], [-72, -50], [-75, -42], [-72, -30], [-71, -19],
    [-77, -11], [-81, -4], [-80, 2], [-77, 7],
  ],
  [ // Greenland
    [-54, 60], [-47, 61], [-34, 65], [-26, 71], [-19, 78], [-23, 82], [-45, 84], [-59, 81],
    [-68, 77], [-62, 71],
  ],
  [ // Africa
    [-17, 15], [-17, 21], [-12, 26], [-9, 31], [-7, 35], [1, 36], [10, 37], [14, 32],
    [22, 33], [29, 31], [33, 27], [36, 21], [41, 13], [51, 12], [48, 5], [43, -1],
    [40, -13], [35, -20], [34, -27], [28, -33], [20, -35], [17, -28], [12, -18], [13, -11],
    [9, -3], [9, 4], [4, 6], [-4, 5], [-10, 7],
  ],
  [ // Eurasia
    [-10, 36], [-9, 43], [-3, 44], [-4, 48], [2, 49], [6, 53], [12, 55], [17, 55],
    [20, 59], [12, 58], [6, 60], [6, 64], [16, 69], [26, 71], [31, 69], [40, 68],
    [52, 71], [75, 73], [98, 77], [118, 73], [150, 66], [166, 64], [178, 55], [155, 53],
    [142, 47], [135, 42], [124, 40], [121, 30], [113, 22], [107, 17], [105, 10], [99, 12],
    [96, 22], [90, 22], [84, 18], [78, 8], [73, 16], [66, 24], [59, 25], [55, 17],
    [48, 13], [43, 13], [37, 21], [34, 29], [31, 32], [29, 37], [25, 38], [22, 36],
    [20, 40], [17, 41], [16, 38], [13, 42], [9, 44], [6, 43], [1, 41], [-2, 36],
  ],
  [ // Ireland
    [-10, 51], [-8, 55], [-6, 54], [-6, 51],
  ],
  [ // Great Britain
    [-6, 50], [0, 51], [2, 53], [-2, 55], [-4, 59], [-6, 58], [-5, 54],
  ],
  [ // Iceland
    [-25, 65], [-16, 63], [-13, 66], [-21, 67],
  ],
  [ // Madagascar
    [43, -12], [50, -12], [47, -23], [44, -25], [43, -20],
  ],
  [ // Australia
    [113, -22], [115, -32], [124, -34], [130, -32], [137, -35], [146, -39], [151, -34], [153, -27],
    [147, -18], [142, -11], [139, -18], [134, -12], [130, -12], [124, -16], [118, -18],
  ],
  [ // South Island
    [166, -46], [169, -44], [173, -41], [174, -41], [172, -44], [169, -47],
  ],
  [ // North Island
    [173, -41], [175, -38], [173, -35], [176, -37], [178, -38], [176, -40],
  ],
]

// The third coordinate is depth in the camera direction. A negative value is
// behind the limb and should be clipped before building an SVG path.
export function globeProjection(longitude) {
  const cos = Math.cos(longitude * radians)
  const sin = Math.sin(longitude * radians)
  return ([x, y, z]) => {
    const horizontal = y * cos - x * sin
    const forward = x * cos + y * sin
    const vertical = cosLatitude * z - sinLatitude * forward
    return [
      center[0] + radius * (horizontal * cosRoll - vertical * sinRoll),
      center[1] - radius * (horizontal * sinRoll + vertical * cosRoll),
      sinLatitude * z + cosLatitude * forward,
    ]
  }
}

const originalCos = Math.cos(initialLongitude * radians)
const originalSin = Math.sin(initialLongitude * radians)

export function originalSurface(x, y) {
  const u = (x - center[0]) / radius
  const v = (center[1] - y) / radius
  const horizontal = u * cosRoll + v * sinRoll
  const vertical = -u * sinRoll + v * cosRoll
  const depth = Math.sqrt(Math.max(0, 1 - u * u - v * v))
  const forward = depth * cosLatitude - vertical * sinLatitude
  return [
    forward * originalCos - horizontal * originalSin,
    forward * originalSin + horizontal * originalCos,
    vertical * cosLatitude + depth * sinLatitude,
  ]
}

function sphere(longitude, latitude) {
  const lon = longitude * radians
  const lat = latitude * radians
  return [Math.cos(lat) * Math.cos(lon), Math.cos(lat) * Math.sin(lon), Math.sin(lat)]
}

function contains(outline, longitude, latitude) {
  let inside = false
  for (let i = 0, j = outline.length - 1; i < outline.length; j = i++) {
    const [ax, ay] = outline[i], [bx, by] = outline[j]
    if ((ay > latitude) !== (by > latitude) && longitude < (bx - ax) * (latitude - ay) / (by - ay) + ax) inside = !inside
  }
  return inside
}

let globe
export function prepareCourseGlobe(landPath, cablePath) {
  if (globe) return globe

  // Lift the visible dots and each original cable from the drawing onto the
  // sphere so a tiny first drag does not replace or move the artwork.
  const dots = [...landPath.matchAll(/M(-?[\d.]+),(-?[\d.]+)h/g)]
    .map(([, x, y]) => originalSurface(Number(x), Number(y)))
  const initialView = globeProjection(initialLongitude)
  for (let lat = -62; lat < 85; lat += 1.9) {
    const step = 1.9 / Math.max(.22, Math.cos(lat * radians))
    for (let lon = -180; lon < 180; lon += step) {
      const point = sphere(lon, lat)
      if (initialView(point)[2] < 0 && outlines.some(outline => contains(outline, lon, lat))) dots.push(point)
    }
  }

  const grid = []
  for (let lat = -75; lat <= 75; lat += 15) {
    const points = []
    for (let lon = -180; lon <= 180; lon += 2) points.push(sphere(lon, lat))
    grid.push(points)
  }
  for (let lon = -180; lon < 180; lon += 15) {
    const points = []
    for (let lat = -90; lat <= 90; lat += 2) points.push(sphere(lon, lat))
    grid.push(points)
  }

  const cables = cablePath.split('M').filter(Boolean).map(curve => {
    const [ax, ay, cx, cy, bx, by] = curve.match(/-?[\d.]+/g).map(Number)
    return Array.from({ length: 41 }, (_, i) => {
      const t = i / 40, s = 1 - t
      return originalSurface(s * s * ax + 2 * s * t * cx + t * t * bx, s * s * ay + 2 * s * t * cy + t * t * by)
    })
  })
  globe = { dots, grid, cables }
  return globe
}

export function svgPoint([x, y]) {
  return `${x.toFixed(1)},${y.toFixed(1)}`
}

export function visibleGlobeLine(points, project) {
  let previous, path = ''
  for (const coordinate of points) {
    const point = project(coordinate)
    const visible = point[2] >= 0
    if (previous && visible !== (previous[2] >= 0)) {
      const fraction = previous[2] / (previous[2] - point[2])
      const edge = [
        previous[0] + fraction * (point[0] - previous[0]),
        previous[1] + fraction * (point[1] - previous[1]),
      ]
      path += (visible ? 'M' : 'L') + svgPoint(edge)
      if (visible) path += 'L' + svgPoint(point)
    } else if (visible) {
      path += (previous ? 'L' : 'M') + svgPoint(point)
    }
    previous = point
  }
  return path
}

export function wrapLongitude(longitude) {
  return ((longitude + 180) % 360 + 360) % 360 - 180
}
