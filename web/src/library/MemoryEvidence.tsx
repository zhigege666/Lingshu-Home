import { useEffect, useState } from 'react'
import { ExternalLink, FileText, Link2, RefreshCw, Unlink } from 'lucide-react'
import { ApiError, messageOf, request } from '../core/api'
import { t } from '../core/i18n'
import type { DocumentDetail, DocumentPage, MemoryCheck, MemoryMetadata } from '../core/library-types'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { ErrorMessage, Field } from '../components/Shared'
import { checkedEvidence, evidenceListPath, evidenceReference, memoryEvidenceError, ordinaryDocument, reviewDue, type EvidenceScope } from './project-memory'

type ReferenceProps = {
  scope: EvidenceScope; entry: MemoryMetadata; check?: MemoryCheck; enabled?: boolean; editable?: boolean
}
type VerifiedReference = NonNullable<ReturnType<typeof evidenceReference>>

function EvidenceLink({ link }: { link: VerifiedReference }) {
  return <a href={link.href} target="_blank" rel="noopener noreferrer">
    <FileText size={14}/><span>{link.title || t('查看依据原件', 'Open evidence document')}</span><ExternalLink size={12}/>
  </a>
}

// 缺少服务端检查的历史记录按需核实，不批量读取候选详情中所有关联原件。
function UncheckedEvidence({ scope, entry }: { scope: EvidenceScope; entry: MemoryMetadata }) {
  const [state, setState] = useState<'idle' | 'loading' | 'failed' | VerifiedReference>('idle')
  const { spaceId, sourceId } = scope
  const { evidenceDocumentId, evidenceRevision } = entry
  useEffect(() => {
    if (state !== 'loading' || !evidenceDocumentId) return
    const controller = new AbortController()
    const path = '/spaces/' + encodeURIComponent(spaceId) + '/documents/' + encodeURIComponent(evidenceDocumentId)
    request<DocumentDetail>(path, { signal: controller.signal }).then(doc => {
      if (controller.signal.aborted) return
      const link = evidenceReference({ spaceId, sourceId }, { evidenceDocumentId, evidenceRevision }, undefined, doc)
      setState(link || 'failed')
    }).catch(() => { if (!controller.signal.aborted) setState('failed') })
    return () => controller.abort()
  }, [state, spaceId, sourceId, evidenceDocumentId, evidenceRevision])
  if (typeof state === 'object') return <>
    <EvidenceLink link={state}/>
    {state.changed && <span className="memory-review-warning">{t('依据已变更', 'Evidence changed')}</span>}
  </>
  return <>
    {state === 'failed' && <span role="status">{t('无法核实同源依据', 'Could not verify evidence in this directory')}</span>}
    <Button type="button" size="xs" variant="outline" disabled={state === 'loading'} onClick={() => setState('loading')}>
      <FileText size={13}/>{state === 'loading' ? t('核对中…', 'Checking…') : t('核验依据原件', 'Verify evidence document')}
    </Button>
  </>
}

export function MemoryReference({ scope, entry, check, enabled = true, editable = false }: ReferenceProps) {
  const { evidenceDocumentId: id, evidenceRevision: revision, reviewOn } = entry
  if (!id && !reviewOn) return null
  const link = enabled && evidenceReference(scope, entry, check)
  const missing = check?.issues.includes('evidence_missing')
  return <div className="memory-reference">
    {id && <>
      {missing ? <span>{t('依据不可用', 'Evidence unavailable')}</span>
        : link ? <EvidenceLink link={link}/>
        : enabled && !editable && /^[0-9a-f]{32}$/.test(id)
          ? <UncheckedEvidence key={[scope.spaceId, scope.sourceId, id, revision].join(':')} scope={scope} entry={entry}/>
          : <span>{t('依据原件', 'Evidence document')}</span>}
      <details>
        <summary>{t('文档编号和修订', 'Document ID and revision')} · <code>{revision?.slice(0, 12)}</code></summary>
        <div>{t('文档编号', 'Document ID')} <code>{id}</code></div>
        <div>{t('依据修订', 'Evidence revision')} <code>{revision || t('未核验', 'Unverified')}</code></div>
      </details>
    </>}
    {reviewOn && <span>{t('复核日期', 'Review date')} · <time dateTime={reviewOn}>{reviewOn}</time> UTC</span>}
  </div>
}

type EvidenceProps = {
  scope: EvidenceScope; draft: MemoryMetadata; locked: boolean; check?: MemoryCheck
  onChange: (patch: MemoryMetadata) => void
}

export function MemoryEvidenceFields({ scope, draft, locked, check, onChange }: EvidenceProps) {
  const [picker, setPicker] = useState<string | null>(null)
  const [chosen, setChosen] = useState<Pick<DocumentDetail, 'id' | 'revision' | 'title'>>()
  const id = draft.evidenceDocumentId
  const due = reviewDue(draft.reviewOn)
  function choose(doc?: DocumentDetail) {
    if (locked) return
    setChosen(doc && { id: doc.id, revision: doc.revision, title: doc.title })
    setPicker(null)
    // 只有明确采用版本或解除关联才修改草稿。检索和最新原件预览均不推进已保存的修订。
    onChange({ evidenceDocumentId: doc?.id || '', evidenceRevision: doc?.revision || '' })
  }
  return <div className="memory-evidence-fields">
    <div className="memory-evidence-actions">
      <Button type="button" size="sm" variant="outline" disabled={locked} onClick={() => setPicker('')}>
        <Link2 size={14}/>{id ? t('更换依据', 'Change evidence') : t('关联依据', 'Link evidence')}
      </Button>
      {id && <>
        <Button type="button" size="sm" variant="outline" disabled={locked} onClick={() => setPicker(id)}>
          <RefreshCw size={13}/>{t('重新核验', 'Recheck')}
        </Button>
        <Button type="button" size="sm" variant="ghost" disabled={locked} onClick={() => choose()}>
          <Unlink size={13}/>{t('解除关联', 'Unlink')}
        </Button>
      </>}
    </div>
    {id && <MemoryReference entry={{ evidenceDocumentId: id, evidenceRevision: draft.evidenceRevision }}
      scope={scope} editable enabled={!locked}
      check={chosen && chosen.id === id && chosen.revision === draft.evidenceRevision ? { documentTitle: chosen.title, issues: [] } : check}/>}
    {!locked && picker !== null && <EvidencePicker key={picker} scope={scope} initialId={picker}
      draft={draft} onChoose={choose} onClose={() => setPicker(null)}/>}
    <div className="memory-review-date">
      <Field label={t('复核日期', 'Review date')}>
        <Input type="date" min="0001-01-01" max="9999-12-31" value={draft.reviewOn || ''} disabled={locked}
          onChange={event => onChange({ reviewOn: event.target.value })}/>
      </Field>
      {draft.reviewOn && <Button type="button" variant="ghost" size="sm" disabled={locked}
        onClick={() => onChange({ reviewOn: '' })}>{t('清除日期', 'Clear date')}</Button>}
    </div>
    <p className={due ? 'memory-review-warning' : 'memory-hint'} role="status">{due
      ? t('此日期已到，保存后仍会列入待复核。', 'This date is due. The entry will still need review after saving.')
      : t('可留空。按 UTC 计算，复核当天起标为到期。', 'Optional. The review becomes due at the start of that day in UTC.')}</p>
  </div>
}

function EvidencePicker({ scope, initialId, draft, onChoose, onClose }: {
  scope: EvidenceScope; initialId: string; draft: MemoryMetadata; onChoose: (doc: DocumentDetail) => void; onClose: () => void
}) {
  const [selected, setSelected] = useState(initialId)
  const [query, setQuery] = useState('')
  const [offset, setOffset] = useState(0)
  const [retry, setRetry] = useState(0)
  const path = selected ? '/spaces/' + encodeURIComponent(scope.spaceId) + '/documents/' + encodeURIComponent(selected)
    : evidenceListPath(scope, query, offset)
  const [result, setResult] = useState<{ path: string; page?: DocumentPage; doc?: DocumentDetail; error?: string }>()
  const { spaceId, sourceId } = scope
  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller
    setResult(undefined)
    const timer = window.setTimeout(async () => {
      try {
        if (selected) {
          const doc = await request<DocumentDetail>(path, { signal })
          if (signal.aborted) return
          if (!checkedEvidence(doc, { spaceId, sourceId }, selected)) {
            setResult({ path, error: memoryEvidenceError('project_memory_evidence_missing') })
          } else setResult({ path, doc })
        } else {
          const page = await request<DocumentPage>(path, { signal })
          if (!signal.aborted) setResult({ path, page })
        }
      } catch (cause) {
        if (!signal.aborted) setResult({ path, error: cause instanceof ApiError && cause.status === 404
          ? memoryEvidenceError('project_memory_evidence_missing') : messageOf(cause) })
      }
    }, selected || !query.trim() ? 0 : 220)
    return () => { window.clearTimeout(timer); controller.abort() }
  }, [spaceId, sourceId, path, selected, retry])
  const current = result?.path === path ? result : undefined
  const { doc, page, error } = current || {}
  const matches = page?.items.filter(item => ordinaryDocument(item, scope)) || []
  const sameVersion = !!doc && doc.id === draft.evidenceDocumentId && doc.revision === draft.evidenceRevision
  return <div className="memory-evidence-picker">
    <div className="memory-evidence-actions">
      <strong>{selected ? t('核对当前原件', 'Check current original') : t('同一目录的普通文档', 'Documents in this directory')}</strong>
      {selected && <Button type="button" size="xs" variant="ghost" onClick={() => setSelected('')}>{t('返回搜索', 'Back to search')}</Button>}
      <Button type="button" size="xs" variant="ghost" onClick={onClose}>{t('关闭核验', 'Close preview')}</Button>
    </div>
    {!selected && <Input type="search" aria-label={t('搜索依据文档', 'Search evidence documents')}
      placeholder={t('搜索标题、路径或正文', 'Search title, path or content')} maxLength={256} value={query}
      onKeyDown={event => { if (event.key === 'Enter') event.preventDefault() }}
      onChange={event => { setQuery(event.target.value); setOffset(0) }}/>}
    {!current && <p role="status" className="memory-hint">{t('正在读取…', 'Loading…')}</p>}
    {error && <><ErrorMessage error={error}/><Button type="button" variant="outline" size="xs"
      onClick={() => setRetry(retry + 1)}>{t('重试', 'Retry')}</Button></>}
    {page && <>
      {matches.length ? <div className="memory-evidence-options">{matches.map(item =>
        <button key={item.id} type="button" onClick={() => setSelected(item.id)}>
          <bdi>{item.title}</bdi><small>{item.relativePath}</small>
        </button>)}</div> : <p role="status" className="memory-hint">{t('本页没有可选的普通文档。', 'No eligible documents on this page.')}</p>}
      {(offset > 0 || offset + page.limit < page.total) && <div className="memory-evidence-actions">
        <Button type="button" variant="ghost" size="xs" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - page.limit))}>{t('上一页', 'Previous')}</Button>
        <Button type="button" variant="ghost" size="xs" disabled={offset + page.limit >= page.total} onClick={() => setOffset(offset + page.limit)}>{t('下一页', 'Next')}</Button>
      </div>}
    </>}
    {doc && <>
      <MemoryReference scope={scope} check={{ documentTitle: doc.title, issues: [] }}
        entry={{ evidenceDocumentId: doc.id, evidenceRevision: doc.revision }}/>
      <p className="memory-hint">{doc.relativePath}</p>
      <pre className="memory-evidence-preview" tabIndex={0}>{doc.content}</pre>
      {sameVersion ? <p className="memory-hint" role="status">{t('原件与已关联的修订一致。', 'The linked revision matches this document.')}</p>
        : <div className="memory-evidence-actions">
          <Button type="button" size="sm" onClick={() => onChoose(doc)}>{t('使用此版本', 'Use this version')}</Button>
          <span className="memory-hint">{t('确认保存后生效。', 'Takes effect when saved.')}</span>
        </div>}
    </>}
  </div>
}
