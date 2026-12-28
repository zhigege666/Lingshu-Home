import { appendMemoryScope, matchesMemoryScope, resolutionFilter, type MemoryScope, type CandidateStatus, type LibraryTarget, type MemoryView } from '../core/library-navigation.ts'
import type { MemoryMetadata, ProjectMemoryEntry } from '../core/library-types'
import { t } from '../core/i18n.ts'
import { memoryKind, memoryProjectLabel } from './project-memory.ts'

export type Project = { projectId: string; projectName?: string; sourceId: string; sourceName: string }
export type MemoryProject = Project & {
  documentId: string; revision: string; activeCount: number; retiredCount: number; reviewCount: number; readOnly: boolean
}
export type Suggestion = Pick<ProjectMemoryEntry, 'kind' | 'title' | 'content' | 'source'> & MemoryMetadata
type Resolution = 'verified_document' | 'verified_run' | 'manual' | 'duplicate' | 'conflict' |
  'expired' | 'evidence_changed' | 'needs_evidence' | 'question' | 'verification_failed'
export type Candidate = Project & Suggestion & {
  id: string; status: CandidateStatus; resolution: Resolution; createdAt: string; submittedBy: string
  reviewedAt?: string; documentId?: string; entryId?: string; evidenceType?: 'delivery'
}
export type CandidateDetail = {
  candidate: Candidate; documentId: string; revision: string; projectName?: string
  recoveryRequired?: boolean; recoveryEntry?: Suggestion
  entries: (ProjectMemoryEntry & { issues?: string[] })[]; readOnly: boolean; documentError?: 'project_memory_format' | 'project_memory_unindexed' | 'project_memory_recovery_required'
}
export type ReviewAction = 'accept' | 'ignore'
export type ReviewReceipt = {
  id: string; status: 'accepted' | 'ignored'; resolution: 'manual'; documentId?: string; entryId?: string; revision?: string
}
export type MemoryPage = {
  items: (MemoryProject | Candidate)[]; total: number; nextOffset: number | null; pendingCount: number
}

export function sourceHint(sourceId: string, items: readonly { sourceId: string }[]) {
  const short = (id: string) => id.slice(0, 4) + '…' + id.slice(-4)
  const hint = short(sourceId)
  return items.some(item => item.sourceId !== sourceId && short(item.sourceId) === hint) ? sourceId : hint
}

function repeatedNames(values: Iterable<string | undefined>) {
  const names = new Set<string>(), repeated = new Set<string>()
  for (const name of values) {
    if (!name) continue
    if (names.has(name)) repeated.add(name)
    names.add(name)
  }
  return repeated
}

// 目录异步加载、脱机或刚发生变化时也保留地址栏指定的值，绝不将显式范围替换为“全部”。
export function memoryScopeOptions(items: readonly Project[], scope: MemoryScope) {
  const bySource = new Map(items.map(item => [item.sourceId, item.sourceName]))
  const repeated = repeatedNames(bySource.values())
  const sources = [...bySource].map(([value, name]) => ({
    value, label: repeated.has(name) ? name + ' · ' + sourceHint(value, items) : name, title: name + ' · ' + value,
  }))
  // 仅同源重名时将项目键前置，窄屏收起下拉框后也能看清所选项目。
  const scoped = items.filter(item => item.sourceId === scope.sourceId)
  const duplicates = repeatedNames(scoped.map(item => item.projectName))
  const projects = scoped.map(item => ({
    value: item.projectId,
    label: item.projectName && duplicates.has(item.projectName) ? item.projectId + ' · ' + item.projectName : memoryProjectLabel(item),
  }))
  const missingSource = !!scope.sourceId && !bySource.has(scope.sourceId)
  const missingProject = !!scope.projectId && !projects.some(item => item.value === scope.projectId)
  if (missingSource && scope.sourceId) sources.push({ value: scope.sourceId, label: sourceHint(scope.sourceId, items), title: scope.sourceId })
  if (missingProject && scope.projectId) projects.push({ value: scope.projectId, label: scope.projectId })
  return { sources, projects, missing: missingSource || missingProject }
}

export function candidateKind(kind: Suggestion['kind']) {
  return kind === 'question' ? t('问题', 'Question') : memoryKind(kind)
}

// 原件格式损坏时无法从结构化详情校验项目归属。给出原件位置，不绕过项目范围检查。
export function candidateDocument(detail: CandidateDetail) {
  const { candidate, documentError } = detail
  if (documentError === 'project_memory_format') {
    const path = 'ProjectMemory/project-' + candidate.projectId + '.md'
    return { documentId: '', hint: t('项目记忆格式无法识别。请在“全部资料”选择文档源“{source}”，按路径 {path} 核对原文和历史。若尚未收录，请先重新扫描目录。',
      'Unrecognized project memory format. In All resources, select the document source “{source}” and check the file and history at {path}. If it is not indexed, rescan the directory first.',
      { source: candidate.sourceName, path }) }
  }
  if (documentError === 'project_memory_unindexed') {
    return { documentId: '', hint: t('项目文件尚未建索引，请让管理员重新扫描目录后再确认。', 'The project file is not indexed. Ask the owner to rescan the directory before accepting.') }
  }
  return { documentId: candidate.status === 'accepted' ? candidate.documentId : detail.documentId, hint: '' }
}

export function reviewStatus(status: CandidateStatus) {
  if (status === 'accepted') return t('已接受', 'Accepted')
  if (status === 'ignored') return t('已忽略', 'Ignored')
  return t('待确认', 'Pending')
}

export function verifiedRecord({ resolution, evidenceType }: Pick<Candidate, 'resolution' | 'evidenceType'>) {
  if (resolution !== 'verified_run') return
  return evidenceType === 'delivery'
    ? { label: t('交付核实 · 自动入库', 'Auto-saved from delivery'), title: t('交付记录', 'Delivery record') }
    : { label: t('运行核实 · 自动入库', 'Auto-saved from run'), title: t('运行记录', 'Run record') }
}

export function resolutionLabel(candidate: Pick<Candidate, 'resolution' | 'status' | 'evidenceType'>) {
  const record = verifiedRecord(candidate)
  if (record) return record.label
  const { resolution, status } = candidate
  switch (resolution) {
    case 'verified_document': return t('文档核实 · 自动入库', 'Auto-saved from document')
    case 'duplicate': return t('自动去重', 'Duplicate skipped')
    case 'manual': return status === 'accepted' ? t('人工接受', 'Manually accepted') : t('人工忽略', 'Manually ignored')
    case 'conflict': return t('同一主题有冲突', 'Conflicting statements')
    case 'expired': return t('已到复核日', 'Review due')
    case 'evidence_changed': return t('依据已变化', 'Evidence changed')
    case 'question': return t('需要答复', 'Needs an answer')
    case 'verification_failed': return t('核对未完成', 'Verification incomplete')
    case 'needs_evidence': return t('依据不足', 'Insufficient evidence')
    default: return reviewStatus(status)
  }
}

export function resolutionHint(resolution: Resolution) {
  switch (resolution) {
    case 'conflict': return t('请比对同题原文和已有记忆（含已退役条目）。手动接受会新增一条，旧值会保留。', 'Compare the sources and existing entries for this topic, including retired ones. Manual acceptance adds an entry and keeps earlier values.')
    case 'expired': return t('请确认内容仍然有效，并在需要时调整复核日期。', 'Check whether this still applies and adjust the review date if needed.')
    case 'evidence_changed': return t('原依据已变更或无法定位，请重新核对依据。', 'The evidence changed or could not be found. Check the source document again.')
    case 'question': return t('问题需要人判断是否值得保留。', 'Decide whether to keep this open question.')
    case 'verification_failed': return t('暂时无法核实原件，请检查目录和原文。', 'Verification could not finish. Check the directory and the original file.')
    case 'needs_evidence': return t('现有依据无法完整支持建议，请核对原文或补充依据。', 'The evidence does not fully support this suggestion. Check the source or add evidence.')
    case 'duplicate': return t('内容与已有记忆重复，未新增条目。', 'An existing entry already covers this suggestion. No entry was added.')
    default: return ''
  }
}

export function memoryPath(spaceId: string) {
  return '/spaces/' + encodeURIComponent(spaceId) + '/project-memory'
}

export function memoryListPath(spaceId: string, view: MemoryView, status: CandidateStatus, q: string, offset: number,
  filters: MemoryScope & Pick<LibraryTarget, 'reviewOnly' | 'resolution'> = {}) {
  const query = new URLSearchParams({ offset: String(offset), limit: '30' })
  if (q.trim()) query.set('q', q.trim())
  if (view === 'candidates') {
    query.set('status', status)
    const resolution = resolutionFilter(status, filters.resolution)
    if (resolution) query.set('resolution', resolution)
  } else if (filters.reviewOnly) query.set('reviewOnly', 'true')
  appendMemoryScope(query, filters)
  return memoryPath(spaceId) + (view === 'candidates' ? '/candidates?' : '?') + query
}

export function suggestion({ kind, title, content, source, evidenceDocumentId, evidenceRevision, reviewOn }: Suggestion): Suggestion {
  return { kind, title, content, source, ...(evidenceDocumentId ? { evidenceDocumentId } : {}),
    ...(evidenceRevision ? { evidenceRevision } : {}), ...(reviewOn ? { reviewOn } : {}) }
}

export function sameSuggestion(a: Suggestion, b: Suggestion) {
  return a.kind === b.kind && a.title === b.title && a.content === b.content && a.source === b.source &&
    (a.evidenceDocumentId || '') === (b.evidenceDocumentId || '') && (a.evidenceRevision || '') === (b.evidenceRevision || '') &&
    (a.reviewOn || '') === (b.reviewOn || '')
}

function validDocument(documentId?: string, revision?: string) {
  return typeof documentId === 'string' && /^[0-9a-f]{32}$/.test(documentId) &&
    typeof revision === 'string' && /^[0-9a-f]{64}$/.test(revision)
}

// 核对只对当时看到的草稿生效。包括重新选择依据和清除日期在内，修改后都需要重新核对。
export function candidateDraftEditor(setDraft: (draft: Suggestion) => void, setChecked: (checked: boolean) => void) {
  return (value: Suggestion) => { setDraft(value); setChecked(false) }
}

// 已落盘的条目单独展示。目录转为只读或文档暂时异常时，仍能核对原件，但不能补记。
export function candidateRecovery(detail: CandidateDetail) {
  const recovery = detail.candidate.status === 'pending' && detail.recoveryRequired ? detail.recoveryEntry : undefined
  const canRecover = !!recovery && !detail.readOnly && !detail.documentError && validDocument(detail.documentId, detail.revision)
  return { recovery, canRecover }
}

// 接受携带核对过的原件身份、修订、条目与依据。忽略不会写入草稿或项目文件。
export function reviewBody(action: ReviewAction, detail: CandidateDetail, draft: Suggestion) {
  if (detail.candidate.status !== 'pending') return null
  // 原件可能已落盘，但候选状态和索引尚未提交。只能按已核验的原件原样补记。
  if (detail.recoveryRequired && (action === 'ignore' || !detail.recoveryEntry ||
    !sameSuggestion(detail.recoveryEntry, draft) || !detail.documentId)) return null
  if (action === 'ignore') return { action }
  const creating = detail.documentId === '' && detail.revision === ''
  if (detail.readOnly || detail.documentError || (!creating && !validDocument(detail.documentId, detail.revision))) return null
  const entry = suggestion(draft)
  if ((draft.evidenceDocumentId === undefined) !== (draft.evidenceRevision === undefined) ||
    !!entry.evidenceDocumentId !== !!entry.evidenceRevision) return null
  // 协议中的省略表示保留原建议。仅在明确清除已有字段时发送空串，恢复也遵守同一约定。
  if (detail.candidate.evidenceDocumentId && (draft.evidenceDocumentId === '' || (detail.recoveryRequired && !entry.evidenceDocumentId))) {
    entry.evidenceDocumentId = ''
    entry.evidenceRevision = ''
  }
  if (detail.candidate.reviewOn && (draft.reviewOn === '' || (detail.recoveryRequired && !entry.reviewOn))) entry.reviewOn = ''
  return { action, expectedDocumentId: detail.documentId, expectedRevision: detail.revision, entry }
}

export function validReceipt(action: ReviewAction, detail: CandidateDetail, receipt: ReviewReceipt | null) {
  if (!receipt || receipt.id !== detail.candidate.id || receipt.resolution !== 'manual') return false
  if (action === 'ignore') return receipt.status === 'ignored'
  return receipt.status === 'accepted' && validDocument(receipt.documentId, receipt.revision) &&
    typeof receipt.entryId === 'string' && /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(receipt.entryId) &&
    (!detail.documentId || detail.documentId === receipt.documentId)
}

// 回读保留本地编辑。账号、原始输入或目标改变后，不把旧草稿交给另一条建议。
export function checkedDetail(id: string, latest: CandidateDetail, original?: CandidateDetail, scope: MemoryScope = {}) {
  const current = latest?.candidate, previous = original?.candidate
  if (current?.id !== id || !Array.isArray(latest.entries) || typeof latest.readOnly !== 'boolean' ||
    !['pending', 'accepted', 'ignored'].includes(current.status) ||
    (previous && (current.projectId !== previous.projectId || current.sourceId !== previous.sourceId ||
      current.projectName !== previous.projectName || current.createdAt !== previous.createdAt ||
      current.submittedBy !== previous.submittedBy || !sameSuggestion(previous, current)))) {
    throw new Error(t('回读结果与所选建议不符，请重新读取。', 'The response does not match this suggestion. Reload it.'))
  }
  if (!matchesMemoryScope(scope, current)) {
    throw new Error(t('此建议不属于所选文档源或项目，请返回列表核对。', 'This suggestion is outside the selected document source or project. Check the list.'))
  }
  return latest
}
