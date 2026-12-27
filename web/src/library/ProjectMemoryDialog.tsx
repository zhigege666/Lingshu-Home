import { useRef, useState, type FormEvent } from 'react'
import { ApiError, messageOf, request } from '../core/api'
import { t } from '../core/i18n'
import { memoryHref } from '../core/library-navigation'
import type { Suggestion } from './memory-inbox'
import type { DocumentDetail, MemoryCheck, ProjectMemory, ProjectMemoryEntry } from '../core/library-types'
import { useUnsavedChanges } from '../core/useUnsavedChanges'
import { ErrorMessage, Field, handleFormInvalid, Modal } from '../components/Shared'
import DiscardChangesDialog from '../components/DiscardChangesDialog'
import { Button } from '../components/ui/button'
import { Checkbox } from '../components/ui/checkbox'
import { StyledSelect } from '../components/ui/select'
import { Textarea } from '../components/ui/textarea'
import { MemoryEvidenceFields, MemoryReference } from './MemoryEvidence'
import { checkMemoryReadback, expectedMemoryEntry, memoryEvidenceError, memoryKind, memoryProjectLabel, memorySaveBody, memoryValidation, recoveryPending, sameEntry, type EvidenceScope } from './project-memory'

type Props = {
  doc: DocumentDetail; memory: ProjectMemory; initial: ProjectMemoryEntry; writable: boolean
  onClose: (refresh: boolean) => void; onSaved: (message: string) => void
}
type Receipt = { documentId: string; revision: string; relativePath: string; entry: ProjectMemoryEntry }
type Review = { state: 'unread'; indexPending: boolean; expected: ProjectMemoryEntry } | { state: 'review' | 'blocked' | 'recovery'; current?: ProjectMemoryEntry; check?: MemoryCheck; revision: string }

export function MemoryRecoveryNotice({ spaceId, sourceId, projectId, keepDraft = false, enabled = true }: {
  spaceId: string; sourceId: string; projectId: string; keepDraft?: boolean; enabled?: boolean
}) {
  return <div className="memory-recovery-notice" role="alert">
    <span>{t('请在 AI 记忆确认箱核对未入库条目。若建议已忽略，请先备份原件，由维护者从历史恢复不含该条目且保留其他已确认内容的版本。仅含该条目的原件也可移出目录。处理后请重新扫描目录。',
      'Check unconfirmed entries in the AI memory inbox. If the suggestion was ignored, back up the file first. Have a maintainer restore a version that excludes this entry and preserves all confirmed entries. A file containing only this entry can also be moved out of the directory. Then rescan the directory.')}</span>
    {enabled && <a href={memoryHref(spaceId, { view: 'candidates', sourceId, projectId })} target={keepDraft ? '_blank' : undefined} rel="noopener noreferrer">
      {t('打开确认箱', 'Open inbox')}
    </a>}
  </div>
}

function entryText(entry: ProjectMemoryEntry) {
  return [memoryKind(entry.kind) + ' · ' + entry.title, entry.content, t('来源 · ', 'Source · ') + entry.source].join('\n')
}

export function MemoryFields<T extends Suggestion>({ draft, setDraft, locked, kindLabel = memoryKind, evidenceScope, check }: {
  draft: T; setDraft: (value: T) => void; locked: boolean; kindLabel?: typeof memoryKind
  evidenceScope?: EvidenceScope; check?: MemoryCheck
}) {
  return <>
    <Field label={t('类别', 'Type')}><StyledSelect value={draft.kind} disabled={locked}
      options={(['decision', 'fact', 'question'] as const).map(value => ({ value, label: kindLabel(value) }))}
      onValueChange={value => setDraft({ ...draft, kind: value as ProjectMemoryEntry['kind'] })}/></Field>
    <Field label={t('标题', 'Title')}><Textarea required rows={1} value={draft.title} readOnly={locked}
      onChange={event => setDraft({ ...draft, title: event.target.value })}/></Field>
    <Field label={t('原文', 'Content')}><Textarea className="memory-body-input" required rows={5} value={draft.content} readOnly={locked}
      onChange={event => setDraft({ ...draft, content: event.target.value })}/></Field>
    <Field label={t('来源', 'Source')}><Textarea required rows={2} value={draft.source} readOnly={locked}
      placeholder={t('例如会议记录、文档路径或会话编号', 'Meeting notes, document path or session ID')}
      onChange={event => setDraft({ ...draft, source: event.target.value })}/></Field>
    {evidenceScope && <MemoryEvidenceFields scope={evidenceScope} draft={draft} locked={locked} check={check}
      onChange={patch => setDraft({ ...draft, ...patch })}/>}
  </>
}

export function ProjectMemoryDialog({ doc, memory, initial, writable, onClose, onSaved }: Props) {
  const [draft, setDraft] = useState(initial)
  const [review, setReview] = useState<Review | null>(null)
  const [checked, setChecked] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const running = useRef(false)
  const evidenceScope = { spaceId: doc.spaceId, sourceId: doc.sourceId }
  const previous = memory.entries.find(item => item.id === initial.id)
  const expected = review?.state === 'unread' ? review.expected
    : expectedMemoryEntry(draft, review?.state === 'review' ? review.current : previous)
  const retiring = initial.state === 'retired'
  const dirty = !sameEntry(draft, initial)
  const guard = useUnsavedChanges(dirty || busy, busy)
  const close = () => guard.requestLeave(() => onClose(!!review))
  const spacePath = '/spaces/' + encodeURIComponent(doc.spaceId)
  const canSave = writable && !recoveryPending(memory) && !!doc.revision && !busy && (dirty || retiring) && (!review || (review.state === 'review' && checked))

  // 回包不明或修订冲突时只回读。草稿与当前原文分开保留，核对后才能再次确认。
  async function readCurrent(indexPending: boolean) {
    setChecked(false)
    try {
      const latest = await request<DocumentDetail>(spacePath + '/documents/' + encodeURIComponent(doc.id))
      const result = checkMemoryReadback(doc, latest, expected)
      if (result === 'matched') {
        onSaved(indexPending
          ? t('原文与本次修改一致，索引可能未更新，请重新扫描目录。', 'The file matches your change. Rescan the directory to update its index.')
          : t('已回读原文，当前内容与本次修改一致。', 'The current file matches your change.'))
        return
      }
      if (latest.projectMemory && recoveryPending(latest.projectMemory)) {
        setReview({ state: 'recovery', revision: '' }); setError('')
        return
      }
      if (result === 'blocked' || indexPending) {
        setReview({ state: 'blocked', revision: '' })
        setError(indexPending ? t('目录索引待更新，请保留草稿并重新扫描目录。', 'Keep your draft and rescan the directory before making more changes.')
          : t('文档或条目已变更，不能直接覆盖。请复制需要保留的草稿，关闭后检查最新原文。', 'This document or entry can no longer be overwritten. Copy your draft, then close to inspect the latest file.'))
        return
      }
      setReview({ state: 'review', current: latest.projectMemory!.entries.find(item => item.id === draft.id),
        check: latest.projectMemory!.checks?.[draft.id], revision: latest.revision })
      setError(t('未确认保存。已回读最新版本，请核对后再决定是否保存。', 'Save not confirmed. Compare your draft with the current version before saving again.'))
    } catch {
      setReview({ state: 'unread', indexPending, expected })
      setError(t('未能核实原文，草稿已保留。请重新读取，暂时不要重复保存。', 'Could not verify the file. Your draft is preserved. Reload before saving again.'))
    }
  }

  async function save(event: FormEvent) {
    event.preventDefault()
    if (!canSave || running.current) return
    const problem = memoryValidation(draft)
    if (problem) { setError(problem); return }
    running.current = true; setBusy(true); setError('')
    try {
      const expectedRevision = review?.state === 'review' ? review.revision : doc.revision
      const body = memorySaveBody(doc, memory.projectId, expectedRevision, draft)
      const receipt = await request<Receipt>(spacePath + '/project-memory', { method: 'POST', body })
      if (receipt?.documentId !== doc.id || receipt.relativePath !== doc.relativePath || !receipt.revision || !sameEntry(receipt.entry, expected)) {
        await readCurrent(false)
        return
      }
      onSaved(retiring ? t('记忆已退役，可在“已退役”中查阅。', 'Entry retired. Find it under Retired.') : t('项目记忆已保存。', 'Project memory saved.'))
    } catch (cause) {
      if (cause instanceof ApiError && cause.code === 'project_memory_sensitive') setError(t('请先移除标题、正文或来源中的疑似凭据和遮蔽文本。', 'Remove credentials or masked text from the title, content and source.'))
      else if (cause instanceof ApiError && cause.code === 'project_memory_recovery_required') setReview({ state: 'recovery', revision: '' })
      else if (cause instanceof ApiError && memoryEvidenceError(cause.code)) setError(memoryEvidenceError(cause.code))
      else if (cause instanceof ApiError && cause.status < 500 && ![408, 409, 412].includes(cause.status)) setError(messageOf(cause))
      else await readCurrent(cause instanceof ApiError && cause.code === 'document_index_pending')
    } finally { running.current = false; setBusy(false) }
  }
  async function retryRead() {
    if (running.current || review?.state !== 'unread') return
    running.current = true; setBusy(true)
    try { await readCurrent(review.indexPending) } finally { running.current = false; setBusy(false) }
  }
  const title = retiring ? t('退役这条记忆？', 'Retire this entry?') : previous ? t('编辑项目记忆', 'Edit project memory') : t('新增项目记忆', 'Add project memory')
  const description = memoryProjectLabel(memory) + ' · ' + (retiring
    ? t('退役后保留原文，不再列入有效记忆。', 'The original text will remain available under Retired.')
    : t('确认后将写入当前项目的 Markdown 原文件。', 'Confirm to update the current project’s Markdown file.'))
  const locked = !writable || busy || review?.state === 'unread' || review?.state === 'recovery'
  return <>
    <Modal title={title} description={description} busy={busy} onClose={close}>
      <form className="memory-form" onSubmit={save} onInvalidCapture={event => handleFormInvalid(event, setError)}>
        {retiring ? <div className="memory-comparison" tabIndex={0}>{entryText(draft)}
          <MemoryReference entry={draft} scope={evidenceScope} check={memory.checks?.[draft.id]} enabled={writable}/>
        </div> : <MemoryFields draft={draft} setDraft={value => { setDraft(value); setChecked(false) }} locked={locked}
          evidenceScope={evidenceScope}
          check={draft.evidenceDocumentId === initial.evidenceDocumentId && draft.evidenceRevision === initial.evidenceRevision ? memory.checks?.[initial.id] : undefined}/>}
        {review?.state === 'recovery' && <MemoryRecoveryNotice spaceId={doc.spaceId} sourceId={doc.sourceId} projectId={memory.projectId} enabled={writable} keepDraft/>}
        {!writable && <p className="admin-info" role="status">{t('目前无法写入。草稿已保留，请检查资料库和目录权限。', 'Saving is unavailable. Your draft is preserved. Check Library and directory access.')}</p>}
        {review?.state === 'review' && <>
          <div className="memory-comparison" tabIndex={0}>{review.current
            ? t('当前原文', 'Current entry') + '\n' + entryText(review.current)
            : t('最新文档中尚无这个条目。', 'The entry is not in the latest file.')}
            {review.current && <MemoryReference entry={review.current} scope={evidenceScope} check={review.check} enabled={writable}/>}
          </div>
          {!sameEntry(expected, draft) && <p className="memory-hint">
            {t('草稿未指定的依据或复核日期会沿用上方当前原文中的值。', 'Evidence or review dates left unspecified in the draft will stay as shown in the current entry.')}
          </p>}
          <label className="memory-acknowledge"><Checkbox checked={checked} onCheckedChange={setChecked} disabled={busy}/>
            {t('我已核对最新版本，继续使用当前草稿。', 'I reviewed the current version and want to use this draft.')}</label>
        </>}
        <footer className="admin-form-footer">
          <ErrorMessage error={error}/>
          <Button type="button" variant="outline" disabled={busy} onClick={close}>{t('取消', 'Cancel')}</Button>
          {review?.state === 'unread' ? <Button type="button" disabled={busy || !writable} onClick={retryRead}>{t('重新读取', 'Reload')}</Button>
            : <Button type="submit" disabled={!canSave}>{busy ? t('正在核对…', 'Checking…')
              : retiring ? t('确认退役', 'Confirm retirement') : t('确认保存', 'Confirm save')}</Button>}
        </footer>
      </form>
    </Modal>
    {guard.blocked && <DiscardChangesDialog onKeep={guard.keep} onDiscard={guard.discard}
      description={t('项目记忆尚未保存。离开将放弃当前草稿。', 'Leaving will discard your unsaved memory draft.')}/>}
  </>
}
