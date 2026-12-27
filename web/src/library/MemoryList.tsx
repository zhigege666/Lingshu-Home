import { useEffect, useMemo, useRef, useState } from 'react'
import { BookOpen, ChevronRight, FolderOpen, Inbox, LockKeyhole } from 'lucide-react'
import { messageOf, request } from '../core/api'
import { t } from '../core/i18n'
import { changeMemoryScope, matchesMemoryScope, memoryHref, resolutionFilter, validMemoryScope, type MemoryScope, type LibraryTarget, type MemoryView } from '../core/library-navigation'
import { requestNavigation } from '../core/navigation'
import { formatUpdated } from '../core/presentation'
import { Empty, ErrorMessage, Loading } from '../components/Shared'
import { Button } from '../components/ui/button'
import { Checkbox } from '../components/ui/checkbox'
import { StyledSelect } from '../components/ui/select'
import { memoryProjectLabel } from './project-memory'
import { candidateKind, memoryListPath, memoryPath, memoryScopeOptions, resolutionLabel, reviewStatus, sourceHint, type MemoryPage, type Project } from './memory-inbox'
import './memory-workspace.css'

function navigate(href: string) {
  requestNavigation(() => { window.location.hash = href })
}

export function MemoryNavigation({ spaceId, view, count, enabled, scope }: {
  spaceId: string; view?: MemoryView; count?: number; enabled: boolean; scope: MemoryScope
}) {
  return <>
    {view && <button onClick={() => navigate('/library?space=' + encodeURIComponent(spaceId))}>
      <FolderOpen size={19}/>{t('全部资料', 'All resources')}</button>}
    {enabled && <>
      <button className={view === 'memory' ? 'active' : ''} aria-current={view === 'memory' ? 'page' : undefined}
        disabled={scope.invalidScope} onClick={() => navigate(memoryHref(spaceId, { view: 'memory' }, scope))}>
        <BookOpen size={19}/>{t('记忆中心', 'Memory center')}</button>
      <button className={view === 'candidates' ? 'active' : ''} aria-current={view === 'candidates' ? 'page' : undefined}
        disabled={scope.invalidScope} onClick={() => navigate(memoryHref(spaceId, { view: 'candidates' }, scope))}>
        <Inbox size={19}/>{t('AI 记忆确认箱', 'AI memory inbox')}
        {count !== undefined && <span className={count ? 'memory-count' : 'memory-count is-empty'} aria-label={t('待确认 {count} 条', '{count} pending', { count })}>{count}</span>}
      </button>
    </>}
  </>
}

type Props = {
  spaceId: string; view: MemoryView; query: string; target: LibraryTarget
  refreshToken: number; onCount: (value: number | undefined) => void
}
function ScopeFilters({ spaceId, view, target, refreshToken }: Props) {
  const [items, setItems] = useState<Project[]>()
  const [error, setError] = useState(false)
  const [retry, setRetry] = useState(0)
  const { sourceId, projectId } = target
  useEffect(() => {
    const abort = new AbortController()
    setError(false)
    request<{ items: Project[] }>(memoryPath(spaceId) + '/scopes', { signal: abort.signal }).then(result => {
      if (abort.signal.aborted) return
      if (!Array.isArray(result.items) || result.items.some(item => !item?.sourceId || !item.projectId || !validMemoryScope(item))) {
        setError(true); return
      }
      setItems(result.items)
    }).catch(() => { if (!abort.signal.aborted) setError(true) })
    return () => abort.abort()
  }, [spaceId, refreshToken, retry])
  const { sources, projects, missing } = useMemo(() => memoryScopeOptions(items || [], { sourceId, projectId }),
    [items, sourceId, projectId])
  return <div className="memory-scope-filters">
    <StyledSelect aria-label={t('文档源', 'Document source')} value={sourceId || ''}
      title={sources.find(item => item.value === sourceId)?.title}
      options={[{ value: '', label: t('全部文档源', 'All document sources') }, ...sources]}
      disabled={!sources.length} onValueChange={value => navigate(changeMemoryScope(spaceId, view, target, { sourceId: value }))}/>
    <StyledSelect aria-label={t('项目', 'Project')} value={projectId || ''}
      title={!sourceId ? t('请先选择文档源', 'Choose a document source first') : projects.find(item => item.value === projectId)?.label}
      options={[{ value: '', label: t('全部项目', 'All projects') }, ...projects]}
      disabled={!sourceId || !projects.length} onValueChange={value => navigate(changeMemoryScope(spaceId, view, target, { projectId: value }))}/>
    {error || (items && missing) ? <p role="status">
      {error ? t('筛选选项读取失败，已保留当前范围。', 'Could not load filters. Your selection is unchanged.')
        : t('当前范围不在可选目录中，请核对文档源和项目。', 'This selection is not listed. Check the document source and project.')}
      <Button variant="ghost" size="xs" onClick={() => setRetry(value => value + 1)}>{t('重试', 'Retry')}</Button>
    </p> : !items && <p role="status">{t('正在读取筛选选项…', 'Loading filters…')}</p>}
  </div>
}

export function MemoryList(props: Props) {
  const { spaceId, view, query, target, refreshToken } = props
  const { status = 'pending', reviewOnly, resolution, sourceId, projectId } = target
  if (target.invalidScope) return <div>
    <ErrorMessage error={t('链接中的文档源或项目无效。项目必须指定所属文档源。', 'Invalid document source or project in the link. A project requires a document source.')}/>
    <Button variant="outline" onClick={() => navigate(memoryHref(spaceId, { view }))}>{t('清除范围筛选', 'Clear source and project filters')}</Button>
  </div>
  return <>
    <ScopeFilters {...props}/>
    <div className="memory-index-heading">
      {view === 'memory' ? <>
        <h2>{t('项目记忆', 'Project memory')}</h2>
        <label className="memory-review-only"><Checkbox checked={!!reviewOnly}
          onCheckedChange={value => navigate(memoryHref(spaceId, { view, reviewOnly: value }, target))}/>
          {t('仅看待复核', 'Needs review')}</label>
        <p>{t('项目记忆记录下次接手要用的事实、决策和待解问题。知识文档保留完整背景和依据。',
          'Project memory keeps facts, decisions and open questions for the next handoff. Knowledge documents preserve the full context and evidence.')}
          {reviewOnly && ' ' + t('列表按最近索引统计，打开项目时重新核对原件。', 'Counts use the latest index. Opening a project checks the original file.')}</p>
      </> : <>
        <div className="library-editor-tabs" role="group" aria-label={t('确认状态', 'Review status')}>
          {(['pending', 'accepted', 'ignored'] as const).map(value =>
            <button key={value} type="button" className={value === status ? 'active' : ''} aria-pressed={value === status}
              onClick={() => navigate(memoryHref(spaceId, { view, status: value }, target))}>{reviewStatus(value)}</button>)}
        </div>
        {status === 'pending' ? <p>{t('能核实的建议自动入库，这里只列出需要你判断的建议。', 'Verified suggestions are saved automatically. Only exceptions need your review.')}</p>
          : <StyledSelect aria-label={t('按处理方式筛选', 'Filter by review method')} value={resolution || ''}
            options={[
              { value: '', label: t('全部方式', 'All methods') },
              status === 'accepted' ? { value: 'automatic', label: t('自动入库', 'Automatic') } : { value: 'duplicate', label: t('自动去重', 'Duplicates') },
              { value: 'manual', label: status === 'accepted' ? t('人工接受', 'Manual') : t('人工忽略', 'Manual') },
            ]}
            onValueChange={value => navigate(memoryHref(spaceId, { view, status, resolution: resolutionFilter(status, value) }, target))}/>}
      </>}
    </div>
    <MemoryRows key={JSON.stringify([spaceId, view, sourceId, projectId, status, resolution, reviewOnly, query, refreshToken])} {...props}/>
  </>
}

// 选择某项时保留分页。搜索、状态或者空间改变后，从第一页开始并中止上次读取。
function MemoryRows({ spaceId, view, query, target, onCount }: Props) {
  const [offset, setOffset] = useState(0)
  const [retry, setRetry] = useState(0)
  const [page, setPage] = useState<MemoryPage>()
  const [error, setError] = useState('')
  const activeRow = useRef<HTMLAnchorElement | null>(null)
  const selectedId = target.candidateId || target.documentId
  useEffect(() => {
    if (!selectedId && activeRow.current?.isConnected) {
      activeRow.current.focus({ preventScroll: true })
      activeRow.current = null
    }
  }, [selectedId])
  const status = target.status || 'pending'
  const path = memoryListPath(spaceId, view, status, query, offset, target)
  useEffect(() => {
    const abort = new AbortController()
    setPage(undefined); setError('')
    request<MemoryPage>(path, { signal: abort.signal }).then(result => {
      if (abort.signal.aborted) return
      if (result.items.some(item => !matchesMemoryScope(target, item))) {
        throw new Error(t('返回的列表与所选范围不符，请重新读取。', 'Results do not match the selected scope. Reload the list.'))
      }
      setPage(result); onCount(result.pendingCount)
    }).catch(cause => {
      if (!abort.signal.aborted) { setError(messageOf(cause)); onCount(undefined) }
    })
    return () => abort.abort()
  }, [path, retry, onCount])

  if (error) return <div><ErrorMessage error={error}/><Button variant="outline" onClick={() => setRetry(retry + 1)}>{t('重新读取', 'Reload')}</Button></div>
  if (!page) return <Loading/>
  const projects = view === 'memory'
  const empty = query ? t('未找到匹配项', 'No matches')
    : projects && target.reviewOnly ? t('暂无待复核项目', 'No projects need review')
    : projects && target.sourceId ? t('所选范围暂无正式记忆', 'No saved memory in this selection')
    : projects ? t('还没有项目记忆', 'No project memory yet')
    : status === 'pending' ? t('没有待确认的建议', 'No pending suggestions') : t('暂无处理记录', 'No reviews yet')
  return <>
    {page.items.length ? <div className="memory-index" role="region" tabIndex={0}
      aria-label={projects ? t('项目列表', 'Projects') : t('候选列表', 'Suggestions')}>
      {page.items.map(item => {
        const candidate = 'submittedBy' in item
        const selected = candidate ? item.id === target.candidateId : item.documentId === target.documentId
        const href = candidate ? memoryHref(spaceId, { view: 'candidates', status, resolution: target.resolution, candidateId: item.id }, target)
          : memoryHref(spaceId, { view: 'memory', reviewOnly: target.reviewOnly, documentId: item.documentId }, target)
        return <a className="memory-index-row" key={href} href={href}
          ref={node => { if (node && selected) activeRow.current = node }} aria-current={selected ? 'true' : undefined}
          data-candidate-id={candidate ? item.id : undefined} data-document-id={candidate ? undefined : item.documentId}>
          <span className="memory-row-summary">
            <strong>{candidate ? item.title : item.projectName || item.projectId}</strong>
            <span>{candidate ? memoryProjectLabel(item) : item.projectName && <code>{item.projectId}</code>}
              {candidate || item.projectName ? ' · ' : ''}{item.sourceName} <code title={item.sourceId}>{sourceHint(item.sourceId, page.items)}</code></span>
            {candidate && <span className="memory-row-content">{item.content}</span>}
          </span>
          <span className="memory-row-meta">
            {candidate ? <>
              <span className={'memory-resolution is-' + item.status}>{resolutionLabel(item)}</span>
              <span className={'memory-kind is-' + item.kind}>{candidateKind(item.kind)}</span>
              <time dateTime={item.reviewedAt || item.createdAt}>{formatUpdated(item.reviewedAt || item.createdAt)}</time>
            </> : <>
              <span>{t('有效 {count}', '{count} active', { count: item.activeCount })}</span>
              <span>{t('已退役 {count}', '{count} retired', { count: item.retiredCount })}</span>
              {item.reviewCount > 0 && <span className="memory-needs-review">{t('待复核 {count}', '{count} to review', { count: item.reviewCount })}</span>}
              {item.readOnly && <span><LockKeyhole size={12}/>{t('只读', 'Read only')}</span>}
            </>}
          </span>
          <ChevronRight size={16} aria-hidden="true"/>
        </a>
      })}
    </div> : <Empty title={empty} detail={query ? t('换个关键词或清空搜索。', 'Try another keyword or clear the search.')
      : projects && target.reviewOnly ? t('取消筛选可查看全部项目。', 'Clear this filter to see all projects.')
      : projects && target.sourceId ? t('仅有候选建议的项目可在 AI 记忆确认箱查看。', 'Projects with only suggestions appear in the AI memory inbox.')
      : projects ? t('项目记忆首次写入后，对应项目会出现在这里。', 'Projects appear here when the first entry is saved.')
      : status === 'pending' ? t('可在“已接受”和“已忽略”查看处理记录。', 'Check Accepted and Ignored for review history.') : undefined}/>}
    <footer className="library-list-footer memory-pager">
      <span role="status">{page.total ? t('第 {first}–{last} 项，共 {count} 项', '{first}–{last} of {count}',
        { first: offset + 1, last: offset + page.items.length, count: page.total }) : t('共 0 项', '0 items')}</span>
      {offset > 0 && <Button variant="outline" size="sm" onClick={() => setOffset(Math.max(0, offset - 30))}>{t('上一页', 'Previous')}</Button>}
      {page.nextOffset != null && <Button variant="outline" size="sm" onClick={() => setOffset(page.nextOffset!)}>{t('下一页', 'Next')}</Button>}
    </footer>
  </>
}
