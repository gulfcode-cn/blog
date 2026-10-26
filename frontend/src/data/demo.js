// All study states, repository cards and contribution counts here are UI samples.
// They do not describe the owner's real progress or GitHub activity.
export const demoEditions = [
  { id: 1, course_name: 'CS168', edition_label: 'Spring 2025', source_url: 'https://sp25.cs168.io/' },
]

export const demoItems = {
  1: [
    { id: 1, edition_id: 1, kind: 'lecture', title: 'Lecture 1 · Introduction', status: 'completed', _draft_key: 'lecture-1' },
    { id: 2, edition_id: 1, kind: 'lecture', title: 'Lecture 2 · Layers & Encapsulation', status: 'in_progress', _draft_key: 'lecture-2' },
    { id: 3, edition_id: 1, kind: 'lecture', title: 'Lecture 3 · Routing', status: 'not_started', _draft_key: 'lecture-3' },
    { id: 4, edition_id: 1, kind: 'homework', title: 'HW 1', status: 'completed', _draft_key: 'hw-1' },
    { id: 5, edition_id: 1, kind: 'project', title: 'Project 1A', status: 'in_progress', _draft_key: 'project-1a', _group: 'Project 1' },
    { id: 6, edition_id: 1, kind: 'project', title: 'Project 1B', status: 'not_started', _draft_key: 'project-1b', _group: 'Project 1' },
  ],
}

export const demoRepositories = [
  { id: 1, name: 'personal-blog', description: { zh: '个人博客，包含公开课学习清单与项目展示。', en: 'A personal blog with course checklists and a project portfolio.' }, language: 'Vue', color: '#2a8063', tags: ['Go', 'SQLite', 'Vue'], url: null, selected: true },
  { id: 2, name: 'learning-notes', description: { zh: '公开课笔记与实验记录。', en: 'Course notes and experiment records.' }, language: 'Markdown', color: '#536b94', tags: ['Markdown'], url: null, selected: true },
  { id: 3, name: 'tiny-experiments', description: null, language: 'Python', color: '#9a762d', tags: ['Learning'], url: null, selected: false },
]

export function makeDemoCalendar(end = '2026-10-25') {
  const endDate = new Date(`${end}T00:00:00Z`)
  const startDate = new Date(endDate)
  startDate.setUTCFullYear(startDate.getUTCFullYear() - 1)
  startDate.setUTCDate(startDate.getUTCDate() + 1)
  const days = []
  for (let date = new Date(startDate), i = 0; date <= endDate; date.setUTCDate(date.getUTCDate() + 1), i++) {
    const seed = (i * 37 + Math.floor(i / 7) * 11) % 29
    const count = seed < 11 ? 0 : seed < 20 ? 1 + seed % 3 : seed < 26 ? 4 + seed % 4 : 9 + seed % 5
    days.push({ date: date.toISOString().slice(0, 10), count })
  }
  return days
}
