const { abs, cos, exp, hypot, max, min, sin } = Math
const tau = 2 * Math.PI
const avatarRadius = 35
const pointerRadius = 136
const font = size => `500 ${size}px "Cascadia Mono", Consolas, monospace`
const clamp = value => max(0, min(1, value))

function edgeFade(position, extent) {
  const t = clamp(min(position, extent - position) / min(75, extent * .18))
  return t * t * (3 - 2 * t)
}

function noise(seed) {
  const value = sin(seed * 41.33 + 53.2) * 15265.36
  return value - Math.floor(value)
}

// 每个字符有固定的原位。改变窗口大小后，相同位置仍生成相同的纹理。
function makeField(width, height) {
  const glyphs = []
  for (let row = 0; row * 13 < height; row++) {
    const baseline = row * 13
    const offset = noise(row + 15) * 6 + 2.3 * sin(.18 + baseline * .02)
    for (let column = 0; column * 8 < width; column++) {
      const x = column * 8 + offset
      const y = baseline + 5 * sin(x / 83 + .52 + baseline / 103)
        + 3 * sin(x / 49 - .39 + baseline / 51) + 9 * sin(x / 163 + .24 - baseline / 64)
      const patch = .3 * sin(x / 48 + 1.6 * row + .16) + .3 * cos(x / 29 + baseline * .043 - .28)
        + .18 * sin(column * .69 + baseline - .31) + .16 * noise(row + 17)
      const strength = clamp(patch * 1.5) * edgeFade(x, width) * edgeFade(y, height)
      const spark = noise(119 * row + column)
      const opacity = strength * (.22 + spark * .30)
      if (opacity < .04) continue
      const group = noise(row * 231 + Math.floor(column / 4))
      const char = spark > .86 ? '.' : group > .76 ? '~' : group > .47 ? '-' : group > .32 ? '_' : '.'
      glyphs.push({ x, y, char, strength, opacity, reach: 44 + spark * 6, dx: 0, dy: 0 })
    }
  }
  return glyphs
}

function repel(glyph, pointer, attack, release) {
  let dx = 0, dy = 0
  if (pointer) {
    const x = glyph.x - pointer.x, y = glyph.y - pointer.y
    const distance = hypot(x, y)
    if (distance < pointerRadius) {
      const shift = glyph.reach * (1 - distance / pointerRadius) ** 1.75
      dx = distance ? shift * x / distance : shift
      dy = distance ? shift * y / distance : 0
    }
  }
  const ease = dx || dy ? attack : release
  glyph.dx += (dx - glyph.dx) * ease
  glyph.dy += (dy - glyph.dy) * ease
  if (abs(dx - glyph.dx) + abs(dy - glyph.dy) >= .04) return true
  glyph.dx = dx
  glyph.dy = dy
  return false
}

// 点击产生三道依次扩散的亮波，拖动和松手只产生单道短波。
function wavefronts(impacts, stamp) {
  const waves = []
  for (const { x, y, kind, time } of impacts) {
    const age = max(0, stamp - time) / 1000
    if (kind === 'hit') {
      for (let i = 0; i < 3; i++) {
        const elapsed = age - i * .155
        if (elapsed < 0) break
        const radius = avatarRadius * .89 + elapsed * 249
        const amplitude = (1 - i * .16) * exp(-elapsed * 1.21)
        waves.push({ x, y, radius, amplitude, index: i + 1, bright: true })
      }
    } else {
      const drop = kind === 'drop'
      const radius = drop ? avatarRadius + age * 100 : 9 + age * 63
      const amplitude = (drop ? .77 : .48) * exp(-age * 2.85)
      waves.push({ x, y, radius, amplitude, index: 3, bright: false })
    }
  }
  return waves
}

// 波峰经过时只临时推动、提亮字符，和鼠标避让的偏移分开计算。
function drawGlyph(ctx, glyph, waves) {
  const { x, y, char } = glyph
  let dx = glyph.dx, dy = glyph.dy, light = 0
  for (const wave of waves) {
    const vx = x - wave.x, vy = y - wave.y
    if (abs(vx) > wave.radius + 66 || abs(vy) > wave.radius + 66) continue
    const distance = hypot(vx, vy) || .01
    const gap = distance - wave.radius
    if (abs(gap) > 66) continue
    const weight = wave.amplitude * exp(-gap * gap / 1300)
    const shift = weight * sin(gap / 12) * 11
    dx += vx / distance * shift
    dy += vy / distance * shift
    light += weight * .37
  }
  ctx.globalAlpha = min(1, glyph.opacity + glyph.strength * light)
  ctx.fillText(char, x + dx, y + dy - (char === '.' || char === '_' ? 13 * .29 : 0))
}

export function createFriendWater(canvas) {
  const ctx = canvas.getContext('2d')
  let width = 0, height = 0, lastDraw = 0
  let ink, foam, pointer = null, dirty = false
  let glyphs = [], impacts = []

  function drawRing({ x, y, radius, amplitude, index, bright }, time) {
    if (amplitude < .027) return
    const size = bright ? 15 : 13
    ctx.font = font(size)
    ctx.fillStyle = bright ? foam : ink
    const count = max(10, Math.round(tau * radius / 7.5))
    const phase = index * 9.41 + time * .54
    for (let i = 0; i < count; i++) {
      const angle = i * tau / count + sin(index * .8 + time * .23) * .057
      const texture = cos(angle * 3 - phase) * .57 + sin(8 * angle + phase) * .32
        + cos(angle * 17 - phase * .8) * .22 + sin(angle * 27 + index * .52 + time * .3) * .13
      const offset = sin(angle * 4 + time * .61 + index) * 1.8 + cos(angle * 8 - time * .56 - index) * 1.05
        + sin(angle * 11 + time * .37) * .84
      const distance = radius + offset * .46
      const px = x + cos(angle) * distance, py = y + sin(angle) * distance
      const alpha = clamp(.91 + texture * .29) * amplitude * edgeFade(px, width) * edgeFade(py, height)
      if (alpha < .05) continue
      ctx.globalAlpha = alpha
      if (texture < -.06 || sin(angle * 19 + time * .4 + index * 5) > .77) {
        ctx.fillText('.', px, py - size * .29)
      } else {
        ctx.save()
        ctx.translate(px, py)
        ctx.rotate(angle + Math.PI / 2)
        ctx.fillText(texture > .54 && abs(sin(angle)) > .51 ? '~' : '-', 0, 0)
        ctx.restore()
      }
    }
  }

  function draw(stamp) {
    if (!ctx || !width || !height || (!dirty && !impacts.length)) return
    const dt = max(1, min(34, stamp - lastDraw))
    lastDraw = stamp
    const attack = 1 - exp(-dt / 41), release = 1 - exp(-dt / 126)
    impacts = impacts.filter(wave => stamp - wave.time < (wave.kind === 'hit' ? 2600 : 1200))
    const waves = wavefronts(impacts, stamp)
    ctx.clearRect(0, 0, width, height)
    ctx.font = font(13)
    ctx.fillStyle = ink
    dirty = false
    for (const glyph of glyphs) {
      if (repel(glyph, pointer, attack, release)) dirty = true
      drawGlyph(ctx, glyph, waves)
    }
    for (const wave of waves) drawRing(wave, stamp / 1000)
  }

  function point(x, y) {
    pointer = { x, y }
    dirty = true
  }

  function leave() {
    if (pointer) dirty = true
    pointer = null
  }

  // 进入拖动时立即撤销避让，拖动轨迹只保留尾波。
  function clearPointer() {
    pointer = null
    for (const glyph of glyphs) glyph.dx = glyph.dy = 0
    dirty = true
  }

  function ripple(x, y, kind, time = performance.now()) {
    impacts.push({ x, y, kind, time })
    if (impacts.length > 14) impacts.shift()
  }

  function reset() {
    if (!ctx) return
    const style = getComputedStyle(canvas)
    ink = style.getPropertyValue('--friend-water-ink').trim() || '#39c5bb'
    foam = style.getPropertyValue('--friend-water-foam').trim() || '#83e7ce'
    impacts = []
    clearPointer()
    draw(performance.now())
  }

  function resize(w, h) {
    if (!ctx) return
    width = w
    height = h
    const scale = min(window.devicePixelRatio || 1, 2)
    canvas.width = Math.round(width * scale)
    canvas.height = Math.round(height * scale)
    ctx.setTransform(scale, 0, 0, scale, 0, 0)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    glyphs = makeField(width, height)
    reset()
  }

  return { resize, point, leave, clearPointer, ripple, draw, reset }
}
