// Keep API validation, editors and public course navigation in the same order.
export const LEARNING_KINDS = ['lecture', 'lab', 'homework', 'project']

export function listedKinds(items) {
  return LEARNING_KINDS.filter(kind => items.some(item => item.kind === kind))
}
