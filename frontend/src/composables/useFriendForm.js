import { computed, ref } from 'vue'
import { isFriendUrl } from '../lib/friends.js'

const encoder = new TextEncoder()
const blank = () => ({ name: '', url: '', icon_url: '', friend_url: '' })

// 两端共用同一套长度和地址检查，只有访客申请必须填写回链页。
export function useFriendForm({ requireFriendPage = false } = {}) {
  const name = { key: 'name', label: 'friendName', required: true }
  const home = { key: 'url', label: 'friendHome', required: true }
  const icon = { key: 'icon_url', label: 'friendIcon' }
  const page = { key: 'friend_url', label: 'friendPage', required: requireFriendPage }
  const fields = requireFriendPage ? [name, home, page, icon] : [name, home, icon, page]
  const draft = ref(blank())
  const dirty = computed(() => Object.values(draft.value).some(Boolean))
  const input = computed(() => Object.fromEntries(fields.map(({ key }) => [key, draft.value[key].trim()])))
  const checks = computed(() => fields.map(field => {
    const value = input.value[field.key]
    const isName = field.key === 'name'
    const length = isName ? [...value].length : encoder.encode(value).length
    const limit = isName ? 30 : 2048
    let hint = ''
    if (!isName && value && !isFriendUrl(value)) hint = 'friendHttps'
    else if (field.key === 'url' && /[?#]/.test(value)) hint = 'friendHomeQuery'
    return { ...field, length, limit, hint, invalid: length > limit || !!hint }
  }))
  const valid = computed(() => checks.value.every(field => !field.invalid && (!field.required || field.length)))
  function reset() { draft.value = blank() }
  return { fields, draft, input, dirty, checks, valid, reset }
}
