import { onBeforeUnmount, ref, watch } from 'vue'
import { useTheme } from './useTheme.js'
import { createFriendWater } from '../lib/friend-water.js'

const clamp = (value, min, max) => Math.max(min, Math.min(max, value))
const smooth = t => t * t * (3 - 2 * t)
const overlaps = (a, b) => Math.hypot(a.x - b.x, a.y - b.y) < 92

// 先分配互不重叠的区域，再在区域内错开位置。单站点保留预览中的偏左构图。
function distribute(nodes, width, height, columns) {
  const rows = Math.ceil(nodes.length / columns)
  const cellHeight = height / rows
  nodes.forEach((node, index) => {
    const row = Math.floor(index / columns)
    const count = Math.min(columns, nodes.length - row * columns)
    const cellWidth = width / count
    const x = (index % columns + .5) * cellWidth + node.offsetX * (cellWidth - 116)
    const y = (row + .5) * cellHeight + node.offsetY * (cellHeight - 116)
    node.x = nodes.length === 1 ? width * .445 : x
    node.y = nodes.length === 1 ? height * .505 : y
  })
  // 缩放窗口后尽量保留手动位置，但不能让别的头像被完全盖住。
  for (const node of nodes) {
    if (!node.placed) continue
    const target = {
      x: clamp(node.placed.x * width, 55, width - 55),
      y: clamp(node.placed.y * height, 57, height - 57),
    }
    if (!nodes.some(other => other !== node && overlaps(target, other))) Object.assign(node, target)
  }
}

function paint(node, x, y) {
  const snap = n => Math.round(n * devicePixelRatio) / devicePixelRatio
  // 漂浮保留小数，落在同一个物理像素时无需改写 DOM。
  const moved = snap(node.px) !== snap(x) || snap(node.py) !== snap(y)
  node.px = x
  node.py = y
  if (moved) node.item.style.transform = `translate(${snap(x)}px, ${snap(y)}px)`
}

export function useFriendWater(links, cards) {
  const desktop = matchMedia('(min-width: 761px) and (hover: hover) and (pointer: fine)')
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const floating = ref(desktop.matches)
  const stage = ref(null), canvas = ref(null), active = ref(null)
  const { theme } = useTheme()
  const nodes = new Map()
  let water, frame, lastFloat = 0, width = 0, height = 0
  let grab, suppressClick, hit

  function open(card) {
    const node = nodes.get(card)
    if (!node || grab || node === hit?.node) return
    const left = node.px > width / 2 && width - node.px < 283
    const space = left ? node.px : width - node.px
    node.item.toggleAttribute('data-left', left)
    node.item.style.setProperty('--card-width', Math.min(305, space + 26) + 'px')
    active.value = node.url
  }

  function close(card) {
    if (nodes.get(card)?.url === active.value) active.value = null
  }

  function layout() {
    const surface = stage.value
    width = surface.clientWidth
    if (!width || !nodes.size) return
    finishDrag(true)
    const maxColumns = Math.max(1, Math.floor(width / 150))
    const columns = Math.min(maxColumns, Math.ceil(Math.sqrt(nodes.size * width / 500)))
    surface.style.minHeight = Math.ceil(nodes.size / columns) * 146 + 'px'
    height = surface.clientHeight
    distribute([...nodes.values()], width, height, columns)
    for (const node of nodes.values()) {
      paint(node, node.x, node.y)
      if (node.url === active.value) open(node.card)
    }
    water.resize(width, height)
  }

  function syncLinks() {
    if (!water) return
    const list = links()
    if (nodes.size === list.length && list.every(link => nodes.has(cards.get(link.url)))) return
    finishDrag(true)
    endHit()
    const previous = new Map(nodes)
    nodes.clear()
    for (const { url } of list) {
      const card = cards.get(url)
      nodes.set(card, previous.get(card) || {
        url, card, item: card.parentElement, icon: card.querySelector('.wk-friend-icon'),
        offsetX: (Math.random() - .5) * .72, offsetY: (Math.random() - .5) * .72,
        phase: Math.random() * 2 * Math.PI,
      })
    }
    if (!cards.has(active.value)) active.value = null
    layout()
    if (nodes.has(document.activeElement)) open(document.activeElement)
  }

  function start(event) {
    if (event.button !== 0 || !event.isPrimary || grab) return
    suppressClick = null
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    const node = nodes.get(event.currentTarget)
    if (!node) return
    event.preventDefault()
    endHit()
    grab = {
      node, id: event.pointerId, x: event.clientX, y: event.clientY,
      startX: node.px, startY: node.py, trailX: node.px, trailY: node.py, moved: false,
    }
    node.card.setPointerCapture(event.pointerId)
  }

  function drag(event) {
    if (event.pointerId !== grab.id) return
    const dx = event.clientX - grab.x, dy = event.clientY - grab.y
    const { node } = grab
    if (!grab.moved) {
      if (Math.hypot(dx, dy) < 5) return
      grab.moved = true
      active.value = null
      water.clearPointer()
      node.item.dataset.dragging = ''
    }
    const x = clamp(grab.startX + dx, 55, width - 55)
    const y = clamp(grab.startY + dy, 57, height - 57)
    paint(node, x, y)
    // 按实际移动距离采样，停住时尾波自行消散。
    const length = Math.hypot(x - grab.trailX, y - grab.trailY)
    if (length < 27 || reduced.matches) return
    const count = Math.min(6, Math.floor(length / 27))
    for (let i = 0; i < count; i++) {
      water.ripple(grab.trailX + (x - grab.trailX) * i / count, grab.trailY + (y - grab.trailY) * i / count, 'trail')
    }
    grab.trailX = x
    grab.trailY = y
  }

  function finishDrag(cancelled) {
    if (!grab) return
    const { node, id, moved, startX, startY } = grab
    grab = null
    if (node.card.hasPointerCapture(id)) node.card.releasePointerCapture(id)
    if (!moved && !cancelled) return
    // 浏览器在 pointerup 后还会向捕获指针的链接发送 click。
    suppressClick = node.card
    delete node.item.dataset.dragging
    const target = { x: node.px, y: node.py }
    if (cancelled || [...nodes.values()].some(other => other !== node && overlaps(other, target))) {
      paint(node, startX, startY)
      return
    }
    node.x = target.x
    node.y = target.y
    node.placed = { x: node.x / width, y: node.y / height }
    if (!reduced.matches) water.ripple(node.x, node.y, 'drop')
  }

  function move(event) {
    if (grab) return drag(event)
    if (!event.isPrimary || event.pointerType === 'touch' || reduced.matches) return
    const rect = stage.value.getBoundingClientRect()
    water.point(event.clientX - rect.left, event.clientY - rect.top)
  }

  function endHit() {
    if (!hit) return
    hit.node.icon.style.removeProperty('transform')
    delete hit.node.item.dataset.striking
    hit = null
  }

  function visit(event) {
    const card = event.currentTarget
    if (suppressClick === card && event.detail) {
      event.preventDefault()
      suppressClick = null
      return
    }
    // 真实点击保留原生链接和新标签页，动画只在本站运行。
    if (reduced.matches || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    endHit()
    const node = nodes.get(card)
    const fold = active.value === node.url ? 220 : 0
    close(card)
    node.item.dataset.striking = ''
    hit = { node, start: performance.now() + fold, pressed: false }
  }

  function dip(stamp) {
    if (stamp < hit.start) return
    const { node } = hit
    let ms = stamp - hit.start
    // 保留最低点这一帧，低帧率或从新标签页返回时仍能看到入水动作。
    if (!hit.pressed && ms >= 135) {
      ms = 135
      hit.start = stamp - ms
      hit.pressed = true
      water.ripple(node.px, node.py + 13, 'hit', stamp)
    }
    if (ms > 820) return endHit()
    const t = ms - 135
    const depth = t < 0 ? smooth(ms / 135) : Math.cos(t / 57) * Math.exp(-((t / 221) ** 1.16))
    const turn = t < 0 ? depth : Math.cos(t / 51) * Math.exp(-t / 236)
    node.icon.style.transform = `translateY(${13 * depth}px) scale(${1 - .1 * depth}) rotate(${-4 * turn}deg)`
  }

  function tick(stamp) {
    if (hit) dip(stamp)
    if (stamp - lastFloat > 31) {
      // 松手或收卡后从当前位置缓缓恢复漂浮，避免突然跳回原轨迹。
      const ease = 1 - Math.exp(-Math.min(50, stamp - lastFloat) / 180)
      for (const node of nodes.values()) {
        if (node.url === active.value || grab?.node === node || hit?.node === node) continue
        const t = stamp * .001 + node.phase
        const x = node.x + Math.sin(t * .49) * 6 + Math.cos(t * .19) * 2
        const y = node.y + Math.cos(t * .68) * 3.6 + Math.sin(t * .29) * 1.8
        paint(node, node.px + (clamp(x, 55, width - 55) - node.px) * ease,
          node.py + (clamp(y, 57, height - 57) - node.py) * ease)
      }
      lastFloat = stamp
    }
    water.draw(stamp)
    frame = requestAnimationFrame(tick)
  }

  function cancel() {
    finishDrag(true)
    water.leave()
  }

  function escape(event) {
    if (event.key !== 'Escape' || !grab) return
    event.preventDefault()
    event.stopPropagation()
    finishDrag(true)
  }

  function motionChanged() {
    cancelAnimationFrame(frame)
    endHit()
    water.reset()
    if (!reduced.matches) frame = requestAnimationFrame(tick)
  }

  const switchLayout = () => { floating.value = desktop.matches }
  desktop.addEventListener('change', switchLayout)
  onBeforeUnmount(() => desktop.removeEventListener('change', switchLayout))

  watch(links, syncLinks, { flush: 'post' })
  watch(theme, () => water?.reset(), { flush: 'post' })
  watch(canvas, (element, _, cleanup) => {
    if (!element) return
    const surface = stage.value
    water = createFriendWater(element)
    syncLinks()
    const observer = new ResizeObserver(layout)
    observer.observe(surface)
    reduced.addEventListener('change', motionChanged)
    window.addEventListener('blur', cancel)
    window.addEventListener('keydown', escape, true)
    if (!reduced.matches) frame = requestAnimationFrame(tick)

    cleanup(() => {
      observer.disconnect()
      cancelAnimationFrame(frame)
      reduced.removeEventListener('change', motionChanged)
      window.removeEventListener('blur', cancel)
      window.removeEventListener('keydown', escape, true)
      finishDrag(true)
      endHit()
      for (const { item } of nodes.values()) {
        item.style.removeProperty('transform')
        item.style.removeProperty('--card-width')
        item.removeAttribute('data-left')
      }
      surface.style.removeProperty('min-height')
      nodes.clear()
      active.value = null
      water = null
    })
  }, { flush: 'post' })

  return {
    floating, stage, canvas, active,
    surfaceEvents: { pointermove: move, pointerleave: () => water.leave() },
    cardEvents: {
      pointerenter: event => { if (!event.buttons && event.pointerType !== 'touch') open(event.currentTarget) },
      pointerleave: event => { if (!event.currentTarget.matches(':focus-visible')) close(event.currentTarget) },
      focus: event => open(event.currentTarget),
      blur: event => close(event.currentTarget),
      pointerdown: start,
      pointerup: event => {
        if (event.pointerId !== grab?.id) return
        drag(event)
        finishDrag(false)
      },
      pointercancel: cancel,
      lostpointercapture: event => { if (event.pointerId === grab?.id) finishDrag(true) },
      dragstart: event => event.preventDefault(),
      click: visit,
    },
  }
}
