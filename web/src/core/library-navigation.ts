export type MemoryView = 'memory' | 'candidates'
export type CandidateStatus = 'pending' | 'accepted' | 'ignored'
export type ResolutionFilter = 'automatic' | 'manual' | 'duplicate'
export type MemoryScope = { sourceId?: string; projectId?: string; invalidScope?: true }
export type LibraryTarget = MemoryScope & {
  spaceId: string; documentId: string; bookmarkId?: string; view?: 'board' | MemoryView
  candidateId?: string; status?: CandidateStatus; resolution?: ResolutionFilter
  entryId?: string; reviewOnly?: boolean
}

// 来源和项目是精确范围。错误链接不能回退成跨源查询，也不能猜测应当选择哪个项目。
export function validMemoryScope({ sourceId, projectId, invalidScope }: MemoryScope) {
  return !invalidScope && (sourceId === undefined || /^[0-9a-f]{32}$/.test(sourceId)) &&
    (projectId === undefined || (!!sourceId && /^[a-z0-9][a-z0-9_-]{0,95}$/.test(projectId)))
}

function readMemoryScope(query: URLSearchParams): MemoryScope {
  const source = query.getAll('sourceId'), project = query.getAll('projectId')
  const scope = { ...(source.length ? { sourceId: source[0] } : {}), ...(project.length ? { projectId: project[0] } : {}) }
  return source.length > 1 || project.length > 1 || !validMemoryScope(scope) ? { invalidScope: true } : scope
}

export function appendMemoryScope(query: URLSearchParams, scope: MemoryScope) {
  if (!validMemoryScope(scope)) throw new Error('Invalid memory scope')
  if (scope.sourceId) query.set('sourceId', scope.sourceId)
  if (scope.projectId) query.set('projectId', scope.projectId)
}

export function matchesMemoryScope(scope: MemoryScope, item: { sourceId: string; projectId?: string }) {
  return validMemoryScope(scope) && (!scope.sourceId || item.sourceId === scope.sourceId) &&
    (!scope.projectId || item.projectId === scope.projectId)
}

// 不让另一状态的筛选留在地址或请求里，避免空列表被误当作没有处理记录。
export function resolutionFilter(status: CandidateStatus, value?: string | null): ResolutionFilter | undefined {
  if (status === 'pending') return
  if (value === 'manual' || (status === 'accepted' && value === 'automatic') || (status === 'ignored' && value === 'duplicate')) return value
}

/** A route may select a document only after its space is confirmed accessible. */
export function readLibraryTarget(route: string): LibraryTarget | null {
  const normalized = route.replace(/^#/, '')
  const queryAt = normalized.indexOf('?')
  if ((queryAt < 0 ? normalized : normalized.slice(0, queryAt)) !== '/library') return null
  const query = new URLSearchParams(queryAt < 0 ? '' : normalized.slice(queryAt + 1))
  const spaceId = query.get('space') || '', view = query.get('view')
  if (view === 'memory') {
    const documentId = query.get('document') || '', entryId = query.get('entry') || ''
    return { spaceId, view, documentId, ...readMemoryScope(query), ...(documentId && entryId ? { entryId } : {}),
      ...(query.get('reviewOnly') === 'true' ? { reviewOnly: true } : {}) }
  }
  if (view === 'candidates') {
    const candidateId = query.get('candidate') || '', requested = query.get('status')
    const status = requested === 'accepted' || requested === 'ignored' ? requested : 'pending'
    const resolution = resolutionFilter(status, query.get('resolution'))
    return { spaceId, view, documentId: '', status, ...readMemoryScope(query), ...(resolution ? { resolution } : {}),
      ...(/^[0-9a-f]{32}$/.test(candidateId) ? { candidateId } : {}) }
  }
  return { spaceId, documentId: query.get('document') || '', ...(query.get('bookmark') ? { bookmarkId: query.get('bookmark')! } : {}), ...(query.get('view') === 'board' ? { view: 'board' as const } : {}) }
}

export function memoryHref(spaceId: string, target: MemoryScope & (
  { view: 'memory'; documentId?: string; entryId?: string; reviewOnly?: boolean } |
  { view: 'candidates'; status?: CandidateStatus; candidateId?: string; resolution?: ResolutionFilter }), scope: MemoryScope = target) {
  const query = new URLSearchParams({ view: target.view, space: spaceId })
  if (target.view === 'memory' && target.reviewOnly) query.set('reviewOnly', 'true')
  if (target.view === 'memory' && target.documentId) {
    query.set('document', target.documentId)
    if (target.entryId) query.set('entry', target.entryId)
  } else if (target.view === 'candidates') {
    if (target.status && target.status !== 'pending') query.set('status', target.status)
    const resolution = resolutionFilter(target.status || 'pending', target.resolution)
    if (resolution) query.set('resolution', resolution)
    if (target.candidateId) query.set('candidate', target.candidateId)
  }
  appendMemoryScope(query, scope)
  return '#/library?' + query
}

// 切换文档源后即使项目键恰好相同也需重新选择。旧文档、候选和条目随范围一起关闭。
export function changeMemoryScope(spaceId: string, view: MemoryView, target: LibraryTarget,
  selection: { sourceId: string } | { projectId: string }) {
  const scope = 'sourceId' in selection ? { sourceId: selection.sourceId || undefined }
    : { sourceId: target.sourceId, projectId: selection.projectId || undefined }
  return memoryHref(spaceId, view === 'memory' ? { view, reviewOnly: target.reviewOnly }
    : { view, status: target.status, resolution: target.resolution }, scope)
}

// 每次进入预览都使用独立对象，同一地址离开后再返回，旧回调也不能复活。
type PreviewScope = { spaceId: string; href: string }
export function createPreviewGuard() {
  let active: PreviewScope | null = null
  let lookup: AbortController | null = null
  function cancelLookup() { lookup?.abort(); lookup = null }
  return {
    enter(scope: PreviewScope) {
      active = scope
      return () => { active = null; cancelLookup() }
    },
    beginLookup() {
      cancelLookup()
      lookup = new AbortController()
      return lookup.signal
    },
    current(scope: PreviewScope, href: string, signal?: AbortSignal) {
      return active === scope && scope.href === href && (!signal || (signal === lookup?.signal && !signal.aborted))
    },
    cancelLookup,
  }
}

export function accessibleLibrarySpace(target: LibraryTarget | null, spaces: readonly { id: string }[]): string {
  return target?.spaceId && spaces.some(space => space.id === target.spaceId) ? target.spaceId : ''
}
