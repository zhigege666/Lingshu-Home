import { memo, useEffect, useMemo, useRef, useState } from 'react'
import { ArrowLeft, Check, FileText, Pencil, X } from 'lucide-react'
import { ApiError, messageOf, request } from '../core/api'
import { t } from '../core/i18n'
import { memoryHref, type CandidateStatus, type MemoryScope, type ResolutionFilter } from '../core/library-navigation'
import { requestNavigation } from '../core/navigation'
import { formatUpdated } from '../core/presentation'
import { useUnsavedChanges } from '../core/useUnsavedChanges'
import { Button } from '../components/ui/button'
import { Checkbox } from '../components/ui/checkbox'
import { ErrorMessage, Loading, Modal } from '../components/Shared'
import DiscardChangesDialog from '../components/DiscardChangesDialog'
import { memoryEvidenceError, memoryProjectLabel, memoryRowStatus, memoryValidation, type EvidenceScope } from './project-memory'
import { MemoryReference } from './MemoryEvidence'
import { MemoryFields, MemoryRecoveryNotice } from './ProjectMemoryDialog'
import {
  candidateDocument, candidateDraftEditor, candidateKind, candidateRecovery, checkedDetail, memoryPath, resolutionHint, resolutionLabel, reviewBody, reviewStatus, sameSuggestion, suggestion, validReceipt,
  type CandidateDetail, type ReviewAction, type ReviewReceipt, type Suggestion,
} from './memory-inbox'

type Props = {
  spaceId: string; scope: MemoryScope; status: CandidateStatus; resolution?: ResolutionFilter; id: string; enabled: boolean; onChanged: () => void
}

export function CandidateReview({ id, spaceId, scope, status, resolution, enabled, onChanged }: Props) {
  const [detail, setDetail] = useState<CandidateDetail>()
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  const back = useRef<HTMLButtonElement>(null)
  const path = memoryPath(spaceId) + '/candidates/' + encodeURIComponent(id)
  function close() {
    requestNavigation(() => { window.location.hash = memoryHref(spaceId, { view: 'candidates', status, resolution }, scope) })
  }
  useEffect(() => {
    back.current?.focus({ preventScroll: true })
  }, [id])
  useEffect(() => {
    if (!enabled || detail) return
    const abort = new AbortController()
    setError('')
    request<CandidateDetail>(path, { signal: abort.signal }).then(value => {
      if (!abort.signal.aborted) setDetail(checkedDetail(id, value, undefined, scope))
    }).catch(cause => { if (!abort.signal.aborted) setError(messageOf(cause)) })
    return () => abort.abort()
  }, [path, id, scope, enabled, detail, retry])
  return <aside className="library-preview candidate-preview" aria-label={t('核对建议', 'Review suggestion')}
    onKeyDown={event => {
      if (event.key === 'Escape' && !event.defaultPrevented && !event.nativeEvent.isComposing && event.currentTarget.contains(event.target as Node)) {
        event.preventDefault(); close()
      }
    }}>
    <div className="library-panel-controls">
      <Button ref={back} variant="ghost" size="sm" onClick={close}><ArrowLeft size={15}/>{t('返回列表', 'Back to list')}</Button>
      <span className="grow"/>
      {detail && <span className="memory-hint">{reviewStatus(detail.candidate.status)}</span>}
      <Button variant="ghost" size="icon-sm" onClick={close} aria-label={t('关闭预览', 'Close preview')}><X size={17}/></Button>
    </div>
    {!enabled && <p className="admin-info" role="status">{t('资料库已关闭，草稿仍保留在本页。', 'Library is disabled. Your draft remains on this page.')}</p>}
    {detail ? <Review detail={detail} scope={scope} path={path} spaceId={spaceId} enabled={enabled} onChanged={onChanged}
      onRead={setDetail} close={close}/> : error ? <div>
      <ErrorMessage error={error}/>
      <Button variant="outline" disabled={!enabled} onClick={() => setRetry(retry + 1)}>{t('重新读取', 'Reload')}</Button>
    </div> : enabled && <Loading/>}
  </aside>
}

function Original({ entry, scope, enabled, declared = false }: { entry: Suggestion; scope: EvidenceScope; enabled: boolean; declared?: boolean }) {
  return <div className="candidate-original">
    <span className={'memory-kind is-' + entry.kind}>{candidateKind(entry.kind)}</span>
    <h4>{entry.title}</h4>
    <p>{entry.content}</p>
    <p className="candidate-source"><strong>{declared ? t('AI 自述来源', 'Source claimed by AI') : t('来源', 'Source')}</strong>{entry.source}</p>
    <MemoryReference scope={scope} entry={entry} enabled={enabled}/>
  </div>
}

function DocumentLink({ spaceId, scope, documentId, entryId }: { spaceId: string; scope: MemoryScope; documentId: string; entryId?: string }) {
  return <a className="candidate-document" href={memoryHref(spaceId, { view: 'memory', documentId, entryId }, scope)}>
    <FileText size={14}/>{t('打开正式文档', 'Open project document')}</a>
}

// 单个原件最多可达 1 MiB。输入草稿时不重新渲染整份项目记忆。
const CurrentMemory = memo(function CurrentMemory({ detail, spaceId, scope, enabled }: { detail: CandidateDetail; scope: MemoryScope; spaceId: string; enabled: boolean }) {
  const { entries, candidate, documentId } = detail
  const accepted = candidate.status === 'accepted'
  const { documentId: linked, hint } = candidateDocument(detail)
  return <section className="candidate-current">
    <header><h3>{t('未退役记忆 · {count}', 'Non-retired entries · {count}', { count: entries.length })}</h3>
      {linked && <DocumentLink spaceId={spaceId} scope={scope} documentId={linked} entryId={candidate.entryId}/>}</header>
    {detail.documentError === 'project_memory_recovery_required' ? <MemoryRecoveryNotice spaceId={spaceId} sourceId={candidate.sourceId} projectId={candidate.projectId} keepDraft enabled={enabled}/>
      : hint ? <p role="alert" className="admin-conflict">{hint}</p>
      : !entries.length && <p className="memory-hint">{documentId ? t('当前项目暂无未退役条目。', 'This project has no non-retired entries.')
      : t('此项目还没有记忆文档。', 'No memory document exists for this project yet.')}</p>}
    {entries.map((item, index) => {
      const match = item.id === candidate.entryId
      const status = memoryRowStatus(item)
      const sameTitle = item.title.toLowerCase() === candidate.title.toLowerCase()
      return <details key={item.id} open={match || (!accepted && index === 0)}>
        <summary>{match ? <b>{t('接受的条目', 'Accepted entry')}</b> : sameTitle && <b>{t('同名', 'Same title')}</b>}{item.title}
          <small className={status.review ? 'memory-review-flag' : undefined}> · {status.label}</small></summary>
        <Original scope={{ spaceId, sourceId: candidate.sourceId }} enabled={enabled} entry={item}/>
      </details>
    })}
  </section>
})

function Review({ detail, path, spaceId, scope, enabled, onChanged, onRead, close }: {
  detail: CandidateDetail; path: string; spaceId: string; scope: MemoryScope; enabled: boolean; onChanged: () => void
  onRead: (value: CandidateDetail) => void; close: () => void
}) {
  const { candidate } = detail
  const evidenceScope = useMemo(() => ({ spaceId, sourceId: candidate.sourceId }), [spaceId, candidate.sourceId])
  const fromRun = candidate.resolution === 'verified_run'
  const hint = resolutionHint(candidate.resolution)
  const [draft, setDraft] = useState(() => suggestion(candidate))
  const [editing, setEditing] = useState(false)
  const [indexPending, setIndexPending] = useState(!!detail.recoveryRequired)
  const [busy, setBusy] = useState(false)
  const [ignoring, setIgnoring] = useState(false)
  const [check, setCheck] = useState<'unread' | 'review' | 'replaced' | 'resolved'>()
  const fields = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (editing) fields.current?.querySelector<HTMLElement>('[role="combobox"]')?.focus()
  }, [editing])
  const [checked, setChecked] = useState(false)
  const editDraft = candidateDraftEditor(setDraft, setChecked)
  const [error, setError] = useState('')
  const [receipt, setReceipt] = useState<ReviewReceipt>()
  const running = useRef(false)
  const pending = candidate.status === 'pending'
  const dirty = !receipt && !sameSuggestion(candidate, draft)
  const recovering = pending && (indexPending || detail.recoveryRequired)
  // 已落盘的建议只能根据原件补记。回读不能替换用户正在编辑的草稿。
  const { recovery, canRecover } = candidateRecovery(detail)
  const locked = !enabled || busy || check === 'unread' || !pending
  const needsCheck = recovering || check === 'review' || check === 'replaced'
  const blocked = locked || (needsCheck && !checked)
  const guard = useUnsavedChanges(dirty || busy, busy, () => { editDraft(suggestion(candidate)); setEditing(false) })
  const title = memoryProjectLabel({ projectId: candidate.projectId,
    projectName: detail.documentId ? detail.projectName : candidate.projectName })

  // 只回读，不重发写入。其他人可能已完成审核，不能据此认定本地草稿已保存。
  async function readBack() {
    setChecked(false)
    try {
      const latest = checkedDetail(candidate.id, await request<CandidateDetail>(path), detail, scope)
      if (latest.recoveryRequired) setIndexPending(true)
      onRead(latest)
      const replaced = detail.documentId && detail.documentId !== latest.documentId
      setCheck(latest.candidate.status !== 'pending' ? 'resolved' : replaced ? 'replaced' : 'review')
      setError('')
      onChanged()
    } catch {
      setCheck('unread')
      setError(t('未能核实处理结果，草稿已保留。请重新读取，暂时不要重复提交。', 'Could not verify the result. Your draft is preserved. Reload before submitting again.'))
    }
  }

  async function review(action: ReviewAction | 'read') {
    if (running.current || !enabled || receipt || (action !== 'read' && blocked)) return
    if (recovering && action !== 'read' && (action !== 'accept' || !canRecover)) return
    setIgnoring(false)
    const entry = recovery || draft
    if (action === 'accept') {
      const problem = memoryValidation(entry)
      if (problem) { setError(problem); return }
    }
    running.current = true; setBusy(true); setError('')
    try {
      if (action === 'read') { await readBack(); return }
      const body = reviewBody(action, detail, entry)
      if (!body) { await readBack(); return }
      const result = await request<ReviewReceipt>(path + '/review', { method: 'POST', body })
      if (!validReceipt(action, detail, result)) { await readBack(); return }
      setReceipt(result)
      onRead({ ...detail, candidate: { ...candidate, ...result } })
      onChanged()
    } catch (cause) {
      const evidenceError = cause instanceof ApiError ? memoryEvidenceError(cause.code) : ''
      if (cause instanceof ApiError && cause.code === 'project_memory_recovery_required') {
        // 另一条建议已经落盘。重读其隔离状态，当前草稿仍可保留或忽略。
        await readBack()
      } else if (evidenceError) {
        setError(evidenceError)
        if (!recovering) setEditing(true)
      } else if (cause instanceof ApiError && cause.code === 'project_memory_sensitive') {
        setError(t('请移除标题、正文或来源中的疑似凭据或遮蔽文本。', 'Remove possible credentials or masked text from the title, content or source.'))
      } else if (cause instanceof ApiError && cause.status < 500 && ![408, 409, 412].includes(cause.status)) {
        setError(messageOf(cause))
      } else {
        if (cause instanceof ApiError && cause.code === 'document_index_pending') setIndexPending(true)
        await readBack()
      }
    } finally { running.current = false; setBusy(false) }
  }

  if (receipt) return <div className="candidate-result" role="status">
    <Check size={23}/><h2>{receipt.status === 'accepted' ? t('已写入项目记忆', 'Saved to project memory') : t('已忽略建议', 'Suggestion ignored')}</h2>
    <p>{title} · {receipt.status === 'accepted' ? (detail.recoveryEntry || draft).title : candidate.title}</p>
    {receipt.documentId && <DocumentLink spaceId={spaceId} scope={scope} documentId={receipt.documentId} entryId={receipt.entryId}/>}
    <Button variant="outline" size="sm" onClick={close}>{t('返回确认箱', 'Back to inbox')}</Button>
  </div>

  return <>
    <div className="candidate-body" role="region" tabIndex={0} aria-label={t('建议与当前记忆', 'Suggestion and current memory')}>
      <header className="candidate-heading">
        <h2>{title}</h2>
        {!recovering && <p className={'memory-resolution is-' + candidate.status}>
          <strong>{resolutionLabel(candidate)}</strong>{hint}</p>}
        <p>{candidate.sourceName} · {formatUpdated(candidate.createdAt)}</p>
        <details className="memory-source-id"><summary>{t('目录标识', 'Directory ID')}</summary><code>{candidate.sourceId}</code></details>
        <p><strong>{t('提交身份（令牌或账号）', 'Submitted by (token or account)')}</strong> <bdi>{candidate.submittedBy}</bdi></p>
        {candidate.reviewedAt && <p>{t('处理时间', 'Reviewed')} · {formatUpdated(candidate.reviewedAt)}</p>}
        {detail.documentId && candidate.projectName && candidate.projectName !== detail.projectName &&
          <p>{t('AI 建议项目名（不更改现有项目名）', 'Proposed name (existing name unchanged)')} · {candidate.projectName}</p>}
      </header>
      <div className="candidate-columns">
        <section className="candidate-proposal">
          <header><h3>{editing ? t('本地草稿', 'Your draft') : fromRun ? t('运行记录', 'Run record') : t('AI 原始建议', 'Original AI suggestion')}</h3>
            {!editing && pending && !recovering && !detail.readOnly && <Button variant="outline" size="sm" disabled={locked} onClick={() => setEditing(true)}>
              <Pencil size={13}/>{t('编辑建议', 'Edit suggestion')}</Button>}</header>
          {editing ? <>
            <div className="memory-form" ref={fields}><MemoryFields evidenceScope={evidenceScope} kindLabel={candidateKind} draft={draft} setDraft={editDraft} locked={locked || !!recovering || detail.readOnly}/></div>
            <details><summary>{t('查看 AI 原始建议', 'View original AI suggestion')}</summary><Original scope={evidenceScope} enabled={enabled} entry={candidate} declared/></details>
          </> : <Original scope={evidenceScope} enabled={enabled} entry={candidate} declared={!fromRun}/>}
        </section>
        {recovery ? <section className="candidate-current">
          <header><h3>{t('原件中已写入的条目', 'Entry already in the document')}</h3>
            {detail.documentId && <DocumentLink spaceId={spaceId} scope={scope} documentId={detail.documentId}/>}</header>
          <Original scope={evidenceScope} enabled={enabled} entry={recovery}/>
        </section> : <CurrentMemory detail={detail} scope={scope} spaceId={spaceId} enabled={enabled}/>}
      </div>
    </div>
    <footer className="candidate-footer">
      <ErrorMessage error={error}/>
      {recovering && <p role="alert" className="candidate-recovery">{canRecover
        ? t('原件已有这条记忆，处理记录待补记。补记不会新增条目。', 'The file already contains this entry. Complete the review record without adding another entry.')
        : recovery && detail.readOnly && !detail.documentError
          ? t('原件已写入，处理记录待补记。目录当前只读，恢复写入权限后请重新读取。', 'The entry was written but its review is incomplete. Reload after write access is restored to this directory.')
          : t('原件已写入，索引或处理记录尚未确认。请检查原件或重新扫描目录，再在这里重新读取。', 'The entry was written, but the index or review record is unconfirmed. Check the file or rescan its directory, then reload here.')}</p>}
      {canRecover && recovery && check !== 'unread' && <label className="candidate-check">
        <Checkbox checked={checked} onCheckedChange={setChecked} disabled={locked}/>
        {dirty && !sameSuggestion(draft, recovery)
          ? t('本地草稿与原件不同。我已另存所需内容，同意按原件补记并丢弃当前草稿。', 'My draft differs from the file. I saved what I need and agree to discard the draft and confirm the existing entry.')
          : t('我已核对原件，同意按原件内容补记处理结果。', 'I checked the file and want to confirm the entry as written.')}
      </label>}
      {!recovering && needsCheck && <label className="candidate-check"><Checkbox checked={checked} onCheckedChange={setChecked} disabled={locked}/>
        {check === 'replaced'
          ? t('原文档已更换。我已核对新文档和当前草稿，愿意继续处理。', 'The original document was replaced. I reviewed the new document and my draft before continuing.')
          : t('已重新读取。我已核对最新记忆与草稿，可以继续处理。', 'I checked the latest memory and draft after reloading and am ready to continue.')}</label>}
      {check === 'resolved' && <p role="status">{t('回读显示该建议已处理，请以处理记录为准。', 'This suggestion has already been reviewed. Check its review history.')}
        {dirty && t('本地草稿仍保留，可复制后离开。', 'Your local draft remains available to copy.')}</p>}
      {(check === 'unread' || recovering || (pending && detail.readOnly)) && <Button variant="outline" disabled={busy || !enabled}
        onClick={() => void review('read')}>{t('重新读取', 'Reload')}</Button>}
      {check !== 'unread' && canRecover && <Button disabled={blocked} onClick={() => void review('accept')}>
        {t('确认补记', 'Confirm existing entry')}</Button>}
      {pending && !recovering && check !== 'unread' && <>
        <p>{detail.documentError ? t('暂时无法写入，仍可忽略这条建议。', 'Saving is unavailable. You can still ignore the suggestion.')
          : detail.readOnly ? t('目录只读，仅可忽略建议。', 'Read-only directory. You can only ignore the suggestion.')
          : detail.documentId ? t('确认后新增一条记忆，保留已有条目。', 'Adds an entry and keeps existing entries.')
          : t('确认后将创建项目记忆文档。', 'Creates a new project memory document.')}</p>
        <Button variant="outline" disabled={blocked} onClick={() => setIgnoring(true)}>{t('忽略', 'Ignore')}</Button>
        {!detail.readOnly && <Button disabled={blocked} onClick={() => void review('accept')}>
          <Check size={15}/>{busy ? t('正在核对…', 'Checking…') : t('确认写入记忆', 'Confirm and save')}</Button>}
      </>}
    </footer>
    {ignoring && <Modal title={t('忽略这条建议？', 'Ignore this suggestion?')} busy={busy} onClose={() => setIgnoring(false)}
      description={dirty ? t('建议会保留在已忽略记录中，当前编辑将丢弃，原文档不会修改。', 'The suggestion stays in Ignored. Your edits will be discarded and the document will stay unchanged.')
        : t('建议会保留在已忽略记录中，原文档不会修改。', 'The suggestion stays in Ignored. The document will stay unchanged.')}>
      <div className="admin-form-footer">
        <Button variant="outline" autoFocus onClick={() => setIgnoring(false)}>{t('取消', 'Cancel')}</Button>
        <Button disabled={blocked} onClick={() => void review('ignore')}>{t('确认忽略', 'Confirm ignore')}</Button>
      </div>
    </Modal>}
    {guard.blocked && <DiscardChangesDialog onKeep={guard.keep} onDiscard={guard.discard}
      description={t('修改后的建议尚未写入项目记忆，离开将丢弃本地草稿。', 'Leaving will discard your unsaved suggestion draft.')}/>}
  </>
}
