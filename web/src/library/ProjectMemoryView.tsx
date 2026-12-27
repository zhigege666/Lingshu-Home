import { useLayoutEffect, useRef, useState } from 'react'
import { Archive, CircleHelp, Copy, FileCheck2, GitBranch, Pencil, Plus, Search } from 'lucide-react'
import { copyText, watchCopyDialog } from '../core/copy-text'
import { t } from '../core/i18n'
import type { DocumentDetail, ProjectMemory, ProjectMemoryEntry } from '../core/library-types'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { StyledSelect } from '../components/ui/select'
import { Textarea } from '../components/ui/textarea'
import { Modal } from '../components/Shared'
import { MemoryReference } from './MemoryEvidence'
import { canCopyProjectBinding, memoryBinding, memoryCitation, memoryIssueLabel, memoryIssues, memoryKind, memoryOverview, newMemoryEntry, recoveryPending, visibleEntries } from './project-memory'
import { MemoryRecoveryNotice, ProjectMemoryDialog } from './ProjectMemoryDialog'
import './project-memory.css'

type Props = {
  enabled: boolean; draft: ProjectMemoryEntry | null; setDraft: (entry: ProjectMemoryEntry | null) => void
  doc: DocumentDetail; entryId?: string; reviewOnly?: boolean; memory: ProjectMemory; writable: boolean; dialogOpen: boolean
  readCurrent: (signal: AbortSignal) => Promise<DocumentDetail>; onCopyError: (message: string) => void
  onChanged: (savedEntryId?: string) => void; onNotice: (message: string) => void
}

const kindIcon = { decision: GitBranch, fact: FileCheck2, question: CircleHelp }

export function ProjectMemoryView({ doc, enabled, draft, setDraft, entryId, reviewOnly, memory, writable, dialogOpen, readCurrent, onCopyError, onChanged, onNotice }: Props) {
  const { counts, linked, initialView } = memoryOverview(memory, entryId, reviewOnly)
  const target = useRef<HTMLElement>(null)
  const [view, setView] = useState<ProjectMemoryEntry['state'] | 'review' | 'raw'>(initialView)
  const [conflictTitle, setConflictTitle] = useState('')
  useLayoutEffect(() => { target.current?.scrollIntoView({ block: 'nearest' }) }, [entryId])
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState<ProjectMemoryEntry['kind'] | ''>('')
  const pending = useRef<AbortController | null>(null)
  const [copying, setCopying] = useState('')
  const [manualCopy, setManualCopy] = useState<{ text: string; binding: boolean } | null>(null)
  const bindingHelp = t('在另一台电脑的 AgentOS 项目中粘贴并核对绑定。复制不会授予访问权限。', 'Paste and verify the binding in the AgentOS project on your other computer. Copying grants no access.')
  // 历史、关联等弹窗由上层打开，阅读区不会卸载。弹窗接管时就取消旧回读，不等待自动聚焦。
  useLayoutEffect(() => {
    if (!enabled) setManualCopy(null)
    return () => pending.current?.abort()
  }, [doc, view, draft, dialogOpen, enabled])
  const recovering = recoveryPending(memory)
  const tabs = [
    ['active', t('有效', 'Active') + ' ' + counts.active],
    ['review', t('待复核', 'Needs review') + ' ' + counts.review],
    ['retired', t('已退役', 'Retired') + ' ' + counts.retired],
    ['raw', t('Markdown 原文', 'Markdown source')],
  ] as const
  const entries = view === 'raw' ? [] : visibleEntries(memory, view, query, kind, conflictTitle)
  async function copy(entry?: ProjectMemoryEntry) {
    if (!enabled || dialogOpen || pending.current) return
    const origin = document.activeElement
    const controller = new AbortController()
    const { signal } = controller
    watchCopyDialog(origin, controller)
    pending.current = controller
    setCopying(entry?.id ?? 'binding'); onCopyError(''); onNotice('')
    try {
      const latest = await readCurrent(signal)
      if (signal.aborted) return
      if (entry && latest.projectMemory && memoryIssues(latest.projectMemory, entry).length) {
        onCopyError(t('该记忆需要复核，未复制。请重新读取并核对条目。', 'This entry needs review. Nothing copied. Reload and check the entry.'))
        return
      }
      const text = entry ? memoryCitation(doc, entry, latest) : memoryBinding(doc, latest)
      if (!text) {
        onCopyError(entry
          ? t('文档或记忆已变更，未复制。请重新读取后选择有效条目。', 'The document or entry changed. Nothing copied. Reload and choose an active entry.')
          : t('项目绑定无法核实，未复制。请重新读取文档后重试。', 'Could not verify the project binding. Nothing copied. Reload and try again.'))
        return
      }
      try {
        await copyText(text, origin)
        if (!signal.aborted) onNotice(entry
          ? t('已复制引用和来源。', 'Reference and source copied.')
          : t('已复制项目绑定。', 'Project binding copied. ') + bindingHelp)
      } catch {
        // 部分浏览器在异步回读后不再允许写剪贴板，仅提供刚刚核验的文本供手动复制。
        if (!signal.aborted) setManualCopy({ text, binding: !entry })
      }
    } catch {
      if (!signal.aborted) onCopyError(t('未能核实最新原文，未复制。请重新读取后重试。', 'Could not verify the file. Nothing copied. Reload and try again.'))
    } finally {
      controller.abort()
      pending.current = null; setCopying('')
    }
  }
  return <section className="library-document-body memory-reader" aria-label={t('项目记忆', 'Project memory')}>
    <div className="memory-controls">
      <div className="library-editor-tabs" role="group" aria-label={t('记忆视图', 'Memory view')}>
        {tabs.map(([value, label]) => <button key={value} type="button" className={view === value ? 'active' : ''}
          aria-pressed={view === value} onClick={() => { setConflictTitle(''); setView(value) }}>{label}</button>)}
      </div>
      <div className="memory-tools">
        <Button variant="outline" size="sm" title={bindingHelp} disabled={!enabled || !!copying || !canCopyProjectBinding(doc)} onClick={() => void copy()}>
          <Copy size={14}/>{copying === 'binding' ? t('核对中…', 'Checking…') : t('复制项目绑定', 'Copy project binding')}
        </Button>
        {writable && view === 'active' && <Button size="sm" disabled={recovering} onClick={() => setDraft(newMemoryEntry())}><Plus size={15}/>{t('新增记忆', 'Add entry')}</Button>}
      </div>
    </div>
    {recovering && <MemoryRecoveryNotice spaceId={doc.spaceId} sourceId={doc.sourceId} projectId={memory.projectId} enabled={enabled}/>}
    {entryId && !linked && <p role="status" className="memory-hint">{t('当前文档中已找不到该条目，请核对历史版本。', 'This entry is no longer in the document. Check its history.')}</p>}
    {view === 'raw' ? <pre className="memory-raw" tabIndex={0}>{doc.content}</pre> : <>
      <div className="memory-filters">
        <label className="memory-search"><Search size={15} aria-hidden="true"/>
          <Input type="search" aria-label={t('搜索项目记忆', 'Search project memory')} value={query} onChange={event => setQuery(event.target.value)}
            placeholder={t('搜索项目、标题、原文或来源', 'Search project, title, text or source')}/>
        </label>
        <StyledSelect aria-label={t('按记忆类型筛选', 'Filter by memory type')} value={kind}
          options={[{ value: '', label: t('全部类型', 'All types') },
            ...(['decision', 'fact', 'question'] as const).map(value => ({ value, label: memoryKind(value) }))]}
          onValueChange={value => setKind(value as typeof kind)}/>
        {conflictTitle && <Button variant="outline" size="sm" onClick={() => setConflictTitle('')}>
          {t('退出同标题对照', 'End comparison')}
        </Button>}
      </div>
      <div key={view} className="memory-entries" role="region" tabIndex={0} aria-label={t('记忆条目', 'Memory entries')}>
        {conflictTitle && <p className="memory-hint">{t('正在对照“{title}”。请核对类别和原文，修正或退役不再适用的记录。', 'Comparing “{title}”. Check the type and content, then correct or retire obsolete entries.', { title: conflictTitle })}</p>}
        {view === 'retired' && <p className="memory-hint">{t('已退役的记忆仅供追溯，不再作为有效引用。', 'Retired entries are kept only for historical context.')}</p>}
        {!entries.length && <p role="status" className="memory-empty">{query.trim() || kind
          ? t('当前视图没有匹配项，请调整类型或搜索词。', 'No matches here. Change the type or search term.')
          : view === 'review' ? t('暂无待复核记忆。', 'No entries need review.')
          : view === 'active' ? t('暂无有效记忆。', 'No active entries.') : t('暂无已退役记忆。', 'No retired entries.')}</p>}
        {entries.map(entry => {
          const Icon = kindIcon[entry.kind]
          const issues = memoryIssues(memory, entry)
          return <article className="memory-entry" key={entry.id} ref={entry.id === entryId ? target : undefined}
            aria-current={entry.id === entryId ? 'true' : undefined} data-entry-id={entry.id} data-state={entry.state}>
            <header>
              <span className={'memory-kind is-' + entry.kind}><Icon size={15} aria-hidden="true"/>{memoryKind(entry.kind)}</span>
              {entry.state === 'active' ? <div className="memory-actions">
                <Button variant="ghost" size="xs" disabled={!enabled || !!copying || !!issues.length}
                  title={issues.length ? t('复核完成后可复制引用。', 'Review this entry before copying.') : undefined} onClick={() => void copy(entry)}><Copy size={13}/>
                  {copying === entry.id ? t('核对中…', 'Checking…') : t('复制引用', 'Copy reference')}</Button>
                {writable && <>
                  <Button variant="ghost" size="xs" disabled={recovering} onClick={() => setDraft(entry)}><Pencil size={13}/>{t('编辑条目', 'Edit entry')}</Button>
                  <Button variant="ghost" size="xs" disabled={recovering} onClick={() => setDraft({ ...entry, state: 'retired' })}><Archive size={13}/>{t('退役', 'Retire')}</Button>
                </>}
              </div> : <span className="memory-hint">{t('已退役', 'Retired')}</span>}
            </header>
            <h3>{entry.title}</h3>
            {!!issues.length && <div className="memory-issues">
              {issues.map(issue => <span key={issue}>{memoryIssueLabel(issue)}</span>)}
              {issues.includes('conflict') && !conflictTitle && <Button variant="ghost" size="xs"
                onClick={() => { setKind(''); setQuery(''); setView('review'); setConflictTitle(entry.title) }}>
                {t('对照同标题条目', 'Compare entries')}
              </Button>}
            </div>}
            <p className="memory-text">{entry.content}</p>
            <p className="memory-source"><span>{t('来源', 'Source')}</span><span>{entry.source}</span></p>
            <MemoryReference scope={{ spaceId: doc.spaceId, sourceId: doc.sourceId }} entry={entry}
              check={memory.checks?.[entry.id]} enabled={enabled}/>
            {!!issues.length && writable && !recovering && <p className="memory-hint memory-resolution">
              {issues.includes('evidence_changed') || issues.includes('evidence_missing')
                ? t('编辑条目可重新核验、换用其他依据或解除关联。', 'Edit the entry to recheck, replace or unlink its evidence.')
                : issues.includes('expired') ? t('复核后，请在编辑条目时更新或清除日期。', 'After review, edit the entry to update or clear the date.')
                : t('请核对同标题记忆，修正或退役不适用的条目。', 'Compare the entries and correct or retire obsolete ones.')}
            </p>}
          </article>
        })}
      </div>
    </>}
    {enabled && manualCopy && <Modal title={manualCopy.binding ? t('手动复制项目绑定', 'Copy project binding manually') : t('手动复制引用', 'Copy reference manually')}
      onClose={() => setManualCopy(null)}
      description={t('浏览器未允许自动复制。请选中下方文本并按 Ctrl 或 ⌘ + C。', 'Automatic copy was blocked. Select the text and press Ctrl or ⌘ + C.')}>
      {manualCopy.binding && <p className="memory-hint">{bindingHelp}</p>}
      <Textarea readOnly rows={manualCopy.binding ? 5 : 8} value={manualCopy.text}
        aria-label={manualCopy.binding ? t('项目绑定', 'Project binding') : t('引用和来源', 'Reference and source')} onFocus={event => event.currentTarget.select()}/>
    </Modal>}
    {draft && <ProjectMemoryDialog doc={doc} memory={memory} initial={draft} writable={writable && !recovering}
      onClose={refresh => { setDraft(null); if (refresh) onChanged() }}
      onSaved={message => { setDraft(null); onNotice(message); onChanged(draft.id) }}/>}
  </section>
}
