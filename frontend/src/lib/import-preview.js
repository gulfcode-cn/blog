import { safeExternalUrl } from './urls.js'
import { LEARNING_KINDS } from './learning-kinds.js'

export class DraftError extends Error {
  constructor(code, row = null) {
    super(code)
    this.code = code
    this.row = row
  }
}

const text = (value) => typeof value === 'string' && value.trim().length > 0
export const MAX_DRAFT_BYTES = 1024 * 1024

// Prototype-only format. This is not a server import contract or a database writer.
export function validateDraft(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)
    || !['course_name', 'edition_label', 'source_url'].every((key) => text(raw[key]))) {
    throw new DraftError('draft_metadata')
  }
  if (!safeExternalUrl(raw.source_url)) throw new DraftError('draft_url')
  if (!Array.isArray(raw.items) || raw.items.length === 0 || raw.items.length > 1000) throw new DraftError('draft_items')
  const groups = raw.groups ?? []
  if (!Array.isArray(groups) || !groups.every((group) => group && text(group.key) && text(group.title))
    || new Set(groups.map((group) => group.key)).size !== groups.length) throw new DraftError('draft_groups')
  const groupKeys = new Set(groups.map((group) => group.key))
  const keys = new Set()
  const items = raw.items.map((item, index) => {
    if (!item || !text(item.key) || !text(item.title)
      || !LEARNING_KINDS.includes(item.kind)
      || keys.has(item.key)
      || (item.group_key != null && item.group_key !== '' && !groupKeys.has(item.group_key))
      || (item.source_url != null && item.source_url !== '' && !safeExternalUrl(item.source_url))) {
      throw new DraftError('draft_row', index + 1)
    }
    keys.add(item.key)
    return {
      key: item.key,
      kind: item.kind,
      title: item.title.trim(),
      group_key: item.group_key || '',
      source_url: item.source_url || '',
    }
  })
  return {
    course_name: raw.course_name.trim(), edition_label: raw.edition_label.trim(), source_url: raw.source_url.trim(),
    groups: groups.map((group) => ({ key: group.key, title: group.title.trim() })), items,
  }
}

export function parseDraft(contents) {
  let raw
  try { raw = JSON.parse(contents) } catch { throw new DraftError('draft_json') }
  return validateDraft(raw)
}

export function previewDifference(draft, existingItems = []) {
  const old = new Map(existingItems.map((item) => [item._draft_key, item]))
  const incoming = new Set(draft.items.map((item) => item.key))
  const groups = new Map(draft.groups.map((group) => [group.key, group.title]))
  return {
    added: draft.items.filter((item) => !old.has(item.key)).length,
    changed: draft.items.filter((item) => {
      const previous = old.get(item.key)
      return previous && (previous.is_outdated || previous.title !== item.title || previous.kind !== item.kind
        || (previous._group || '') !== (groups.get(item.group_key) || '')
        || (previous._source_url || '') !== item.source_url)
    }).length,
    preserved: draft.items.filter((item) => old.has(item.key)).length,
    retained: existingItems.filter((item) => !incoming.has(item._draft_key)).length,
  }
}

export function mergeDemoDraft(draft, editionId, existingItems = [], nextItemId = 1) {
  const old = new Map(existingItems.map((item) => [item._draft_key, item]))
  const incoming = new Set(draft.items.map((item) => item.key))
  const groups = new Map(draft.groups.map((group) => [group.key, group.title]))
  let id = nextItemId
  const merged = draft.items.map((item) => {
    const previous = old.get(item.key)
    return {
      id: previous?.id ?? id++, edition_id: editionId, kind: item.kind, title: item.title,
      status: previous?.status ?? 'not_started', is_outdated: false, _draft_key: item.key,
      _group: groups.get(item.group_key) || '', _source_url: item.source_url,
    }
  })
  // Missing items are retained in this preview; deletion needs its own future workflow.
  return [...merged, ...existingItems.filter((item) => !incoming.has(item._draft_key)).map(item => ({ ...item, is_outdated: true }))]
}
