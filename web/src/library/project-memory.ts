import type { DocumentDetail, LibraryDocument, MemoryCheck, MemoryMetadata, ProjectMemory, ProjectMemoryEntry } from '../core/library-types'
import { t } from '../core/i18n.ts'
import { activityDocumentHref, validActivityDate } from '../core/document-activity.ts'

export function memoryKind(kind: ProjectMemoryEntry['kind']) {
  if (kind === 'decision') return t('决策', 'Decision')
  if (kind === 'fact') return t('事实', 'Fact')
  return t('待确认', 'Open question')
}

export function memoryProjectLabel(memory: Pick<ProjectMemory, 'projectId' | 'projectName'>) {
  return memory.projectName ? memory.projectName + ' · ' + memory.projectId : memory.projectId
}

export function memoryFileWarning(memory: ProjectMemory | undefined, action: string) {
  if (!memory) return ''
  if (action === 'publish') return t('发布快照包含全部有效和已退役条目及其来源。后续修改或退役不会撤回已发布的内容。', 'The snapshot includes all active and retired entries and their sources. Editing or retiring an entry later will not withdraw the published content.')
  if (action === 'rename') return t('重命名会解除此文件与原项目的绑定。以后保存该项目的记忆时，可能会在原路径新建文件。', 'Renaming disconnects this file from its project. A later save for that project may create a new file at the original path.')
  return ''
}

export function memoryIssueLabel(issue: string) {
  switch (issue) {
    case 'pending_recovery': return t('条目尚未确认入库', 'Entry not confirmed')
    case 'expired': return t('已到复核日期', 'Review due')
    case 'conflict': return t('同标题记忆冲突', 'Conflicting entries with this title')
    case 'evidence_changed': return t('依据已变更', 'Evidence changed')
    case 'evidence_missing': return t('依据缺失或不可用', 'Evidence missing or unavailable')
    default: return t('待复核', 'Needs review')
  }
}

export function memoryEvidenceError(code: string) {
  if (code === 'project_memory_evidence_missing') return t('依据文档不可用，请重新选择同一目录的普通文档或解除关联。', 'Evidence unavailable. Choose another document in the same directory or unlink it.')
  if (code === 'project_memory_evidence_changed') return t('依据版本已变更，请重新核验后选择要使用的版本。若仍提示变更，请重新扫描目录。', 'Evidence changed. Recheck and select the version to use. If this persists, rescan the directory.')
  return ''
}

export function reviewDue(date?: string, now = new Date()) {
  return !!date && date <= now.toISOString().slice(0, 10)
}

export function recoveryPending(memory: ProjectMemory) {
  return Object.values(memory.checks || {}).some(check => check.issues.includes('pending_recovery'))
}

// Markdown 中的 active 只表示尚未退役。默认可引用、待复核和已退役三组必须互斥。
export function memoryEntryView(memory: ProjectMemory, entry: ProjectMemoryEntry) {
  return memoryIssues(memory, entry).length ? 'review' : entry.state
}

export function memoryOverview(memory: ProjectMemory, entryId?: string, reviewOnly = false) {
  const counts = { active: 0, review: 0, retired: 0 }
  let linked: ProjectMemoryEntry | undefined
  for (const entry of memory.entries) {
    counts[memoryEntryView(memory, entry)]++
    if (entry.id === entryId) linked = entry
  }
  // 明确定位的条目可能在编辑后转组，按回读结果定位；无目标时保留待复核筛选。
  const initialView = linked ? memoryEntryView(memory, linked) : reviewOnly || (!counts.active && counts.review) ? 'review' : 'active'
  return { counts, linked, initialView } as const
}

export function memoryIssues(memory: ProjectMemory, entry: ProjectMemoryEntry) {
  return entryIssues(entry, memory.checks?.[entry.id]?.issues || [])
}

type EntryState = Pick<ProjectMemoryEntry, 'state' | 'reviewOn'>
function entryIssues(entry: EntryState, issues: string[]) {
  if (issues.includes('pending_recovery')) return ['pending_recovery']
  if (entry.state !== 'active') return []
  // 条目打开后可能跨过 UTC 零点。仅补充已到期的日期，其他检查仍以服务端结果为准。
  return entry.reviewOn && reviewDue(entry.reviewOn) && !issues.includes('expired') ? [...issues, 'expired'] : issues
}

// 候选对照和文档回链把复核原因放在每行。原件中的 active 不保证这条记忆仍可直接引用。
export function memoryRowStatus(entry: EntryState & { issues?: string[] }) {
  const issues = entryIssues(entry, entry.issues || [])
  if (!issues.length) return { review: false, label: entry.state === 'retired' ? t('已退役', 'Retired') : t('有效', 'Active') }
  const labels = new Set([t('待复核', 'Needs review'), ...issues.map(memoryIssueLabel)])
  return { review: true, label: [...labels].join(' · ') }
}

function normalizedTitle(value: string) {
  return value.trim().replace(/\s+/gu, ' ').toLowerCase()
}

export function visibleEntries(memory: ProjectMemory, state: ProjectMemoryEntry['state'] | 'review', query: string, kind: ProjectMemoryEntry['kind'] | '' = '', conflictTitle = '') {
  const q = query.trim().toLowerCase()
  const compare = normalizedTitle(conflictTitle)
  const projectMatch = memoryProjectLabel(memory).toLowerCase().includes(q)
  return memory.entries.filter(entry =>
    memoryEntryView(memory, entry) === state &&
    (!compare || (normalizedTitle(entry.title) === compare && !memory.checks?.[entry.id]?.issues.includes('pending_recovery'))) &&
    (!kind || entry.kind === kind) && (projectMatch ||
      [entry.title, entry.content, entry.source, memoryKind(entry.kind), memory.checks?.[entry.id]?.documentTitle, entry.evidenceDocumentId]
        .some(text => text?.toLowerCase().includes(q))))
}

export type EvidenceScope = { spaceId: string; sourceId: string }

export function evidenceListPath({ spaceId, sourceId }: EvidenceScope, query: string, offset: number) {
  const params = new URLSearchParams({ sourceId, limit: '20', offset: String(offset) })
  if (query.trim()) params.set('q', query.trim())
  return '/spaces/' + encodeURIComponent(spaceId) + '/documents?' + params
}

export function memoryBacklinksPath(spaceId: string, documentId: string, offset: number) {
  const params = new URLSearchParams({ documentId, offset: String(offset), limit: '30' })
  return '/spaces/' + encodeURIComponent(spaceId) + '/project-memory/links?' + params
}

// 列表仅用于定位。选择时重新读取同一原件，排除项目记忆、改名副本和已失效文档。
export function ordinaryDocument(doc: LibraryDocument & Partial<DocumentDetail>, scope: EvidenceScope) {
  return doc.spaceId === scope.spaceId && doc.sourceId === scope.sourceId && doc.status === 'ready' && !doc.unavailableReason &&
    !!doc.relativePath && !/^ProjectMemory(?:\/|$)/i.test(doc.relativePath) && !doc.title.startsWith('Project memory · ') &&
    !doc.projectMemory && !doc.content?.includes('<!-- lingshu-project-memory:v') && /^[0-9a-f]{32}$/.test(doc.id)
}

export function checkedEvidence(doc: DocumentDetail, scope: EvidenceScope, documentId: string) {
  return doc.id === documentId && ordinaryDocument(doc, scope) && typeof doc.content === 'string' && /^[0-9a-f]{64}$/.test(doc.revision)
    ? { evidenceDocumentId: doc.id, evidenceRevision: doc.revision } : null
}

// 有效条目的标题来自服务端同源检查。候选和退役记录可能只有复制来的编号，
// 须回读核对空间、来源及文档身份，绝不能直接把原始编号拼成可访问的链接。
export function evidenceReference(scope: EvidenceScope, entry: MemoryMetadata, check?: MemoryCheck, doc?: DocumentDetail) {
  const id = entry.evidenceDocumentId
  if (!scope.spaceId || !scope.sourceId || !id || !/^[0-9a-f]{32}$/.test(id) || check?.issues.includes('evidence_missing')) return null
  if (doc ? !checkedEvidence(doc, scope, id) : !check?.documentTitle) return null
  return {
    href: activityDocumentHref(scope.spaceId, id),
    title: doc?.title ?? check?.documentTitle,
    changed: doc ? doc.revision !== entry.evidenceRevision : check?.issues.includes('evidence_changed'),
  }
}

function sameMemoryDocument(original: DocumentDetail, latest: DocumentDetail) {
  return latest.spaceId === original.spaceId && latest.id === original.id && latest.sourceId === original.sourceId &&
    latest.relativePath === original.relativePath && latest.projectMemory?.projectId === original.projectMemory?.projectId &&
    latest.status === 'ready' && latest.content !== undefined && !latest.unavailableReason && !!latest.revision
}

export function canCopyProjectBinding(doc: DocumentDetail) {
  const key = doc.projectMemory?.projectId
  // 与 Home 的 ID 及项目键规则一致。旧文档也可能包含新写入已禁止的凭据前缀。
  return [doc.spaceId, doc.sourceId, doc.id].every(id => typeof id === 'string' && /^[0-9a-f]{32}$/.test(id)) &&
    typeof key === 'string' && /^[a-z0-9][a-z0-9_-]{0,95}$/.test(key) &&
    !/\b(?:(?:lhp|lgt|lsc)_[\w-]{24,}|(?:sk-|gh[opsur]_|github_pat_)[\w-]{12,})/.test(key) &&
    doc.status === 'ready' && !doc.unavailableReason && !!doc.relativePath && !!doc.content && !!doc.revision
}

// 换机只传四个定位标识。回读只读工作文档即可，不打包名称、原文、路径或授权信息。
export function memoryBinding(original: DocumentDetail, latest: DocumentDetail) {
  if (!canCopyProjectBinding(original) || !latest.projectMemory || !sameMemoryDocument(original, latest) ||
    latest.revision !== original.revision || !latest.content) return ''
  return JSON.stringify({ spaceId: latest.spaceId, sourceId: latest.sourceId, projectId: latest.projectMemory.projectId, documentId: latest.id })
}

// 仅传入已打开的快照不够。复制前必须回读，并确认用户看到的修订和有效条目仍匹配。
export function memoryCitation(original: DocumentDetail, entry: ProjectMemoryEntry, doc: DocumentDetail) {
  if (!doc.projectMemory || entry.state !== 'active' || doc.revision !== original.revision ||
    memoryIssues(doc.projectMemory, entry).length || checkMemoryReadback(original, doc, entry) !== 'matched') return ''
  const heading = t('项目记忆 · {id} · {kind}（仅供参考）', 'Project memory · {id} · {kind} (reference only)', {
    id: memoryProjectLabel(doc.projectMemory), kind: memoryKind(entry.kind),
  })
  const text = [entry.title, entry.content, t('来源 · ', 'Source · ') + entry.source].join('\n')
  return [heading, '> ' + text.replace(/\r\n?|\n/g, '\n> '), doc.relativePath,
    'sourceId=' + doc.sourceId + ' · documentId=' + doc.id + ' · entryId=' + entry.id + ' · revision=' + doc.revision,
    ...(entry.evidenceDocumentId ? ['evidenceDocumentId=' + entry.evidenceDocumentId + ' · evidenceRevision=' + entry.evidenceRevision] : []),
    ...(entry.reviewOn ? ['reviewOn=' + entry.reviewOn + ' UTC'] : [])].join('\n')
}

export function newMemoryEntry(): ProjectMemoryEntry {
  // 普通 HTTP 页面没有 randomUUID，沿用 Home 的 getRandomValues 生成 v4 UUID。
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 15) | 64
  bytes[8] = (bytes[8] & 63) | 128
  const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('')
  const id = [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join('-')
  return { id, kind: 'fact', title: '', content: '', source: '', state: 'active' }
}

// 文件移走后按原路径复制会沿用修订，编辑既有记忆时需要同时核对文档身份。
export function memorySaveBody(doc: DocumentDetail, projectId: string, expectedRevision: string, entry: ProjectMemoryEntry) {
  return { sourceId: doc.sourceId, projectId, expectedDocumentId: doc.id, expectedRevision, confirmed: true, entry }
}

// 冲突核对后，服务端会保留草稿没有指定的字段。仅用已核对的基线计算回执预期，
// 不能从提交后的回读结果推断预期，也不改变请求里的原始修订或显式清空操作。
export function expectedMemoryEntry(draft: ProjectMemoryEntry, baseline?: ProjectMemoryEntry) {
  if (!baseline || baseline.id !== draft.id) return draft
  return {
    ...draft,
    evidenceDocumentId: draft.evidenceDocumentId ?? baseline.evidenceDocumentId,
    evidenceRevision: draft.evidenceRevision ?? baseline.evidenceRevision,
    reviewOn: draft.reviewOn ?? baseline.reviewOn,
  }
}

export function memoryValidation(entry: Pick<ProjectMemoryEntry, 'title' | 'content' | 'source'> & MemoryMetadata) {
  const fields = [[entry.title, t('标题', 'Title'), 120], [entry.content, t('原文', 'Content'), 4000], [entry.source, t('来源', 'Source'), 512]] as const
  for (const [value, field, limit] of fields) {
    if (!value.trim()) return t('请填写{field}。', '{field} is required.', { field })
    if ([...value].length > limit) return t('{field}最多允许 {limit} 个字符。', '{field} cannot exceed {limit} characters.', { field, limit })
    if (/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f]/u.test(value)) return t('{field}含有无效控制字符。', '{field} contains invalid control characters.', { field })
  }
  const { evidenceDocumentId: id, evidenceRevision: revision, reviewOn } = entry
  const validPair = /^[0-9a-f]{32}$/.test(id || '') && /^[0-9a-f]{64}$/.test(revision || '')
  if (!validPair && !(id === undefined && revision === undefined) && !(id === '' && revision === '')) {
    return t('请同时指定依据文档和已核验版本，或解除关联。', 'Select the evidence document and its verified revision together, or unlink it.')
  }
  if (reviewOn && (!validActivityDate(reviewOn) || reviewOn.startsWith('0000-'))) {
    return t('请使用有效的复核日期，格式为 YYYY-MM-DD。', 'Enter a valid review date in YYYY-MM-DD format.')
  }
  return ''
}

export function sameEntry(a: ProjectMemoryEntry | undefined, b: ProjectMemoryEntry) {
  return a?.id === b.id && a.kind === b.kind && a.title === b.title && a.content === b.content && a.source === b.source && a.state === b.state &&
    (a.evidenceDocumentId ?? '') === (b.evidenceDocumentId ?? '') && (a.evidenceRevision ?? '') === (b.evidenceRevision ?? '') &&
    (a.reviewOn ?? '') === (b.reviewOn ?? '')
}

// 回读时不能把同路径的另一份文档当作保存目标，也不能把已退役的条目重新写为有效。
export function checkMemoryReadback(original: DocumentDetail, latest: DocumentDetail, draft: ProjectMemoryEntry) {
  if (!original.projectMemory || !latest.projectMemory || !sameMemoryDocument(original, latest)) return 'blocked'
  const current = latest.projectMemory.entries.find(entry => entry.id === draft.id)
  // 普通复核问题不影响保存回执；仅已落盘未补记的候选不能由普通保存认领。
  if (current && latest.projectMemory.checks?.[current.id]?.issues.includes('pending_recovery')) return 'blocked'
  if (sameEntry(current, draft)) return 'matched'
  const previous = original.projectMemory.entries.find(entry => entry.id === draft.id)
  if (latest.readOnly || (previous ? current?.state !== 'active' : !!current)) return 'blocked'
  // 退役只改状态，不允许旧正文覆盖其他人刚刚保存的内容。
  if (draft.state === 'retired' && !sameEntry(current, { ...draft, state: 'active' })) return 'blocked'
  return 'review'
}
