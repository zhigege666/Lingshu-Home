import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { BookOpen, ChevronDown, ChevronRight, FileText, Folder, FolderOpen, Link2, LockKeyhole, MoreHorizontal, Plus, RefreshCw, Search, Settings2, Star, X } from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
import { messageOf, request } from '../core/api'
import { getLocale, t } from '../core/i18n'
import { requestNavigation } from '../core/navigation'
import { createPreviewGuard, memoryHref, type LibraryTarget, type MemoryScope } from '../core/library-navigation'
import { MemoryList, MemoryNavigation } from './MemoryList'
import { CandidateReview } from './CandidateReview'
import { formatUpdated } from '../core/presentation'
import type { Bootstrap, Dashboard, Dataset, NavigationData } from '../core/types'
import type { DocumentPage, ListedDocumentSource, DocumentSourceList, LibraryBookmark, LibraryDocument, LibraryItem } from '../core/library-types'
import { AppHeader } from '../components/AppHeader'
import HeaderSpaceSelect from '../components/HeaderSpaceSelect'
import AccountMenu from '../components/AccountMenu'
import { ModuleNav } from '../components/ModuleNav'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { StyledSelect } from '../components/ui/select'
import { Empty, ErrorMessage, Loading } from '../components/Shared'
import { BookmarkPanel, DocumentPanel, NewDocumentDialog } from './Panels'
import './library.css'

type Props = { bootstrap: Bootstrap; dashboard: Dashboard; target: LibraryTarget; onHome: () => void; onManage: () => void; onProfile: () => void; onLogin: () => void; onLogout: () => Promise<void>; onSpaceChange: (id: string) => void }
type Selection = { kind: 'bookmark' | 'document'; id: string }
type FolderNode = { path: string; name: string; children: Map<string, FolderNode> }
function LibraryMenu({ canManage, loading, onManage, onRefresh }: { canManage: boolean; loading: boolean; onManage: () => void; onRefresh: () => void }) {
  const afterClose = useRef<(() => void) | null>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  return <DropdownMenu.Root modal={false}><DropdownMenu.Trigger asChild><Button ref={trigger} type="button" variant="ghost" size="icon" aria-label={t('资料库操作', 'Library actions')}><MoreHorizontal size={19}/></Button></DropdownMenu.Trigger>
    <DropdownMenu.Portal><DropdownMenu.Content className="admin-ui library-page-menu" align="end" sideOffset={6} collisionPadding={12} onCloseAutoFocus={event => { const action = afterClose.current; afterClose.current = null; if (action) { event.preventDefault(); trigger.current?.focus({ preventScroll: true }); action() } }}>
      {canManage && <DropdownMenu.Item onSelect={() => { afterClose.current = onManage }}><Folder size={16}/>{t('管理目录', 'Manage directories')}</DropdownMenu.Item>}
      <DropdownMenu.Item disabled={loading} onSelect={() => { afterClose.current = onRefresh }}><RefreshCw size={16}/>{t('刷新资料库', 'Refresh library')}</DropdownMenu.Item>
    </DropdownMenu.Content></DropdownMenu.Portal>
  </DropdownMenu.Root>
}
function folderTree(documents: LibraryDocument[], sourceId: string): FolderNode[] {
  const root: FolderNode = { name: '', path: '', children: new Map() }
  for (const document of documents.filter(item => item.sourceId === sourceId)) {
    let cursor = root, path = ''
    for (const segment of document.relativePath.split('/').slice(0, -1)) {
      path = path ? `${path}/${segment}` : segment
      if (!cursor.children.has(segment)) cursor.children.set(segment, { name: segment, path, children: new Map() })
      cursor = cursor.children.get(segment)!
    }
  }
  return [...root.children.values()]
}
function FolderBranch({ nodes, active, onSelect, depth = 0 }: { nodes: FolderNode[]; active: string; onSelect: (path: string) => void; depth?: number }) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  return <ul className="library-folder-tree">{nodes.sort((a, b) => a.name.localeCompare(b.name, getLocale())).map(node => <li key={node.path}>
    <div className={`library-tree-line ${active === node.path ? 'active' : ''}`} style={{ paddingLeft: Math.min(depth, 8) * 12 }}>
      {node.children.size > 0 ? <button type="button" className="library-tree-toggle" aria-expanded={expanded.has(node.path)} aria-label={t('展开或收起 {name}', 'Expand or collapse {name}', { name: node.name })} onClick={() => setExpanded(current => { const next = new Set(current); next.has(node.path) ? next.delete(node.path) : next.add(node.path); return next })}>{expanded.has(node.path) ? <ChevronDown size={13}/> : <ChevronRight size={13}/>}</button> : <span className="library-tree-spacer"/>}
      <button type="button" onClick={() => onSelect(node.path)} aria-current={active === node.path ? 'true' : undefined}><Folder size={15}/><span title={node.path}>{node.name}</span></button>
    </div>
    {expanded.has(node.path) && <FolderBranch nodes={[...node.children.values()]} active={active} onSelect={onSelect} depth={depth + 1}/>}
  </li>)}</ul>
}

export default function LibraryView({ bootstrap, dashboard, target, onHome, onManage, onProfile, onLogin, onLogout, onSpaceChange }: Props) {
  const { documentId, bookmarkId } = target
  const view = target.view === 'board' ? undefined : target.view
  const isInbox = view === 'candidates'
  const memoryScope = useMemo<MemoryScope>(() => ({
    sourceId: target.sourceId, projectId: target.projectId, invalidScope: target.invalidScope,
  }), [target.sourceId, target.projectId, target.invalidScope])
  const scopeKey = JSON.stringify(memoryScope)
  const [pending, setPending] = useState<{ scope: MemoryScope; refresh: number; count?: number }>()
  const space = dashboard.space, identity = `${bootstrap.user?.id || 'visitor'}:${space.id}`
  const [sources, setSources] = useState<ListedDocumentSource[]>([]), [bookmarks, setBookmarks] = useState<LibraryBookmark[]>([])
  const [documents, setDocuments] = useState<LibraryDocument[]>([]), [total, setTotal] = useState(0)
  const [query, setQuery] = useState(''), [search, setSearch] = useState(''), [kind, setKind] = useState<'all' | 'bookmark' | 'document'>('all')
  const [section, setSection] = useState<'all' | 'favorites'>('all'), [sourceId, setSourceId] = useState(''), [folder, setFolder] = useState('')
  const [expandedSources, setExpandedSources] = useState<Set<string>>(new Set())
  const [selection, setSelection] = useState<Selection | null>(documentId ? { kind: 'document', id: documentId } : bookmarkId ? { kind: 'bookmark', id: bookmarkId } : null), [expandedPreview, setExpandedPreview] = useState(false)
  const [newDocument, setNewDocument] = useState(false), [loading, setLoading] = useState(true), [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState(''), [notice, setNotice] = useState(''), [refreshKey, setRefreshKey] = useState(0)
  // 同一范围内切换状态、关键词和分页不改变待确认数。切换范围和完成审核后等待相应列表的回执。
  const pendingCount = pending?.scope === memoryScope && pending.refresh === refreshKey ? pending.count : undefined
  const reportCount = useCallback((count?: number) => setPending({ scope: memoryScope, refresh: refreshKey, count }), [memoryScope, refreshKey])
  const requestGeneration = useRef(0)
  const moduleEnabled = bootstrap.modules?.documents !== false
  const [previewGuard] = useState(createPreviewGuard)
  const href = window.location.href
  const scope = useMemo(() => ({ spaceId: space.id, href }), [identity, href, selection, moduleEnabled, documentId, bookmarkId, target.entryId])
  useLayoutEffect(() => previewGuard.enter(scope), [previewGuard, scope])
  const current = (signal?: AbortSignal) => previewGuard.current(scope, window.location.href, signal)
  const canWrite = moduleEnabled && !!bootstrap.user && space.canEdit
  const canManage = moduleEnabled && bootstrap.user?.role === 'Owner'
  useEffect(() => {
    if (view) return
    if (documentId) { setSelection({ kind: 'document', id: documentId }); setExpandedPreview(false) }
    else if (bookmarkId) { setSelection({ kind: 'bookmark', id: bookmarkId }); setExpandedPreview(false) }
  }, [view, documentId, bookmarkId])
  useEffect(() => { const timer = setTimeout(() => setSearch(query.trim()), 250); return () => clearTimeout(timer) }, [query])
  useEffect(() => { if (!notice) return; const timer = setTimeout(() => setNotice(''), 6500); return () => clearTimeout(timer) }, [notice])
  useEffect(() => {
    if (!moduleEnabled || isInbox || (view && !space.canEdit)) return
    const abort = new AbortController()
    request<Dataset<NavigationData>>(`/spaces/${space.id}/navigation`, { signal: abort.signal }).then(value => setBookmarks(value.data.links)).catch(cause => { if (!abort.signal.aborted) setError(messageOf(cause)) })
    if (!view && bootstrap.user) request<DocumentSourceList>(`/spaces/${space.id}/document-sources`, { signal: abort.signal }).then(value => setSources(value.items)).catch(cause => { if (!abort.signal.aborted) setError(messageOf(cause)) })
    return () => abort.abort()
  }, [identity, refreshKey, moduleEnabled, view, isInbox, space.canEdit])
  useEffect(() => {
    if (!moduleEnabled || view) { requestGeneration.current++; setLoading(false); setLoadingMore(false); return }
    const abort = new AbortController(), generation = ++requestGeneration.current
    setLoading(true); setError(''); setLoadingMore(false)
    const parameters = new URLSearchParams({ q: search, limit: '500', offset: '0' })
    if (sourceId) parameters.set('sourceId', sourceId)
    request<DocumentPage>(`/spaces/${space.id}/documents?${parameters}`, { signal: abort.signal }).then(value => {
      if (generation === requestGeneration.current) { setDocuments(value.items); setTotal(value.total) }
    }).catch(cause => { if (!abort.signal.aborted) { setDocuments([]); setTotal(0); setError(messageOf(cause)) } }).finally(() => { if (!abort.signal.aborted) setLoading(false) })
    return () => abort.abort()
  }, [identity, sourceId, search, refreshKey, moduleEnabled, view])
  async function loadMore() {
    if (!moduleEnabled || loadingMore || documents.length >= total) return
    const generation = requestGeneration.current
    setLoadingMore(true); setError('')
    const parameters = new URLSearchParams({ q: search, limit: '500', offset: String(documents.length) })
    if (sourceId) parameters.set('sourceId', sourceId)
    try {
      const value = await request<DocumentPage>(`/spaces/${space.id}/documents?${parameters}`)
      if (generation === requestGeneration.current) { setDocuments(current => [...current, ...value.items.filter(item => !current.some(old => old.id === item.id))]); setTotal(value.total) }
    } catch (cause) { if (generation === requestGeneration.current) setError(messageOf(cause)) }
    finally { if (generation === requestGeneration.current) setLoadingMore(false) }
  }
  const filteredBookmarks = useMemo(() => {
    const normalized = search.toLocaleLowerCase(getLocale())
    return bookmarks.filter(item => !normalized || `${item.title} ${item.url} ${item.description} ${item.contextMarkdown || ''} ${item.tags.join(' ')}`.toLocaleLowerCase(getLocale()).includes(normalized))
      .filter(item => section !== 'favorites' || item.isFavorite)
  }, [bookmarks, search, section])
  const items = useMemo(() => {
    const result: LibraryItem[] = []
    if (kind !== 'document' && !sourceId) result.push(...filteredBookmarks.map(bookmark => ({ kind: 'bookmark' as const, bookmark })))
    if (kind !== 'bookmark' && section !== 'favorites') result.push(...documents.filter(item => !folder || item.relativePath.startsWith(`${folder}/`)).map(document => ({ kind: 'document' as const, document })))
    return result.sort((a, b) => {
      const left = a.kind === 'document' ? a.document : a.bookmark, right = b.kind === 'document' ? b.document : b.bookmark
      return (right.updatedAt || '').localeCompare(left.updatedAt || '') || left.title.localeCompare(right.title, getLocale())
    })
  }, [documents, filteredBookmarks, kind, section, sourceId, folder])
  const selectedBookmark = selection?.kind === 'bookmark' ? bookmarks.find(item => item.id === selection.id) : undefined
  const source = sources.find(item => item.id === sourceId)
  const refresh = useCallback(() => setRefreshKey(current => current + 1), [])
  function select(next: Selection | null, signal?: AbortSignal) {
    if (!current(signal)) return
    requestNavigation(() => {
      // 确认放弃草稿时可能已切换页面。删除回调与相对链接统一在实际导航前复核。
      if (!current(signal)) return
      previewGuard.cancelLookup()
      if (view === 'memory') window.location.hash = memoryHref(scope.spaceId, { view, documentId: next?.id, reviewOnly: !next && target.reviewOnly }, memoryScope)
      else setSelection(next)
      setExpandedPreview(false)
    })
  }
  function pickSection(next: typeof section) { setSection(next); setSourceId(''); setFolder(''); setKind(next === 'favorites' ? 'bookmark' : 'all') }
  function pickSource(id: string, path = '') { setSourceId(id); setFolder(path); setSection('all'); setKind('document') }
  async function openDocumentLink(id: string, path: string) {
    if (!moduleEnabled || !current()) return
    const signal = previewGuard.beginLookup()
    setError('')
    try {
      const parameters = new URLSearchParams({ sourceId: id, relativePath: path, limit: '1' })
      const value = await request<DocumentPage>(`/spaces/${scope.spaceId}/documents?${parameters}`, { signal })
      if (!current(signal)) return
      const linked = value.items[0]
      if (!linked || linked.spaceId !== scope.spaceId || linked.sourceId !== id || linked.relativePath !== path) {
        throw new Error(t('链接的文档不存在，或当前账号没有访问权限。', 'The linked document does not exist or is not accessible to this account.'))
      }
      select({ kind: 'document', id: linked.id }, signal)
    } catch (cause) { if (current(signal)) setError(messageOf(cause)) }
  }
  const visibleSources = sources.filter(item => item.enabled && item.status !== 'detached')
  // 专用视图跟随地址栏，后退、切换空间和已接受条目链接都不能沿用上一个预览。
  const preview = view ? (!target.invalidScope && documentId ? { kind: 'document' as const, id: documentId } : null) : selection
  const reviewing = isInbox && !target.invalidScope && !!target.candidateId && !!bootstrap.user && space.canEdit
  const title = isInbox ? t('AI 记忆确认箱', 'AI memory inbox') : view ? t('记忆中心', 'Memory center') : source ? folder ? `${source.name} / ${folder}` : source.name : section === 'favorites' ? t('收藏书签', 'Favorite bookmarks') : kind === 'bookmark' ? t('书签', 'Bookmarks') : kind === 'document' ? t('文档', 'Documents') : t('资料库', 'Library')
  const searchLabel = isInbox ? t('搜索项目、标题、内容或来源', 'Search projects, titles, content or sources')
    : view ? t('搜索项目名、项目键或目录', 'Search projects, keys or directories') : t('搜索书签、文档与说明', 'Search bookmarks, documents and notes')
  const memoryNavigation = <MemoryNavigation scope={memoryScope} spaceId={space.id} view={view} count={pendingCount} enabled={canWrite}/>
  return <div className={`admin-ui library-shell ${preview || reviewing ? 'has-preview' : ''} ${preview && expandedPreview ? 'preview-expanded' : ''} ${view ? 'memory-workspace' : ''} ${reviewing ? 'is-reviewing' : ''}`}>
    <AppHeader className="library-topbar" brandClassName="library-brand" siteName={bootstrap.siteName || 'Lingshu-Home'} onHome={onHome}
      navigation={<ModuleNav active="documents" modules={bootstrap.modules} canViewWork={!!bootstrap.user && space.canEdit} spaceId={space.id} onHome={onHome}/>}
      context={<h1 className="library-context-title" title={title}>{title}</h1>}
      search={<label className="library-search"><Search size={17}/><Input type="search" value={query} onChange={event => setQuery(event.target.value)} placeholder={searchLabel} aria-label={view ? searchLabel : t('搜索资料库', 'Search library')}/></label>}
      actionsClassName="library-page-actions" actions={<>{!view && canWrite && <Button onClick={() => requestNavigation(() => setNewDocument(true))}><Plus size={16}/>{t('新建文档', 'New document')}</Button>}<LibraryMenu canManage={canManage} loading={loading} onManage={onManage} onRefresh={view
        ? () => requestNavigation(() => { refresh(); if (reviewing) window.location.hash = memoryHref(space.id, { view: 'candidates', status: target.status, resolution: target.resolution }, memoryScope) }) : refresh}/></>}
      utilities={<><HeaderSpaceSelect bootstrap={bootstrap} value={space.id} onChange={id => requestNavigation(() => onSpaceChange(id))}/>{bootstrap.user ? <AccountMenu user={bootstrap.user} onProfile={onProfile} onAdmin={() => requestNavigation(() => { window.location.hash = '/admin' })} onLogout={() => requestNavigation(() => { void onLogout() })}/> : <Button variant="outline" onClick={onLogin}>{t('登录', 'Sign in')}</Button>}</>}/>
    <aside className="library-sidebar" aria-label={t('资料库筛选', 'Library filters')}>
      {view ? <nav className="library-sections">{memoryNavigation}</nav> : <>
      <nav className="library-sections">
        <button className={section === 'all' && !sourceId ? 'active' : ''} onClick={() => pickSection('all')}><FolderOpen size={19}/>{t('全部资料', 'All resources')}</button>
        <button className={section === 'favorites' ? 'active' : ''} onClick={() => pickSection('favorites')}><Star size={19}/>{t('收藏书签', 'Favorite bookmarks')}</button>
        {memoryNavigation}
      </nav>
      <div className="library-sources-heading"><h2>{t('文档目录', 'Document directories')}</h2>{canManage && <button aria-label={t('管理目录', 'Manage directories')} title={t('管理目录', 'Manage directories')} onClick={onManage}><Settings2 size={15}/></button>}</div>
      {visibleSources.map(item => <div className="library-source" key={item.id}>
        <div className={`library-source-line ${sourceId === item.id && !folder ? 'active' : ''}`}><button className="library-tree-toggle" aria-label={t('展开或收起 {name}', 'Expand or collapse {name}', { name: item.name })} aria-expanded={expandedSources.has(item.id)} onClick={() => setExpandedSources(current => { const next = new Set(current); next.has(item.id) ? next.delete(item.id) : next.add(item.id); return next })}>{expandedSources.has(item.id) ? <ChevronDown size={14}/> : <ChevronRight size={14}/>}</button><button className="library-source-select" onClick={() => pickSource(item.id)}><Folder size={18}/><span title={item.name}>{item.name}</span><small className={item.readOnly ? 'is-readonly' : ''}>{item.readOnly ? t('只读', 'Read only') : item.canWrite ? t('读写', 'Writable') : t('暂不可写', 'Writes paused')}</small></button></div>
        {expandedSources.has(item.id) && <FolderBranch nodes={folderTree(documents, item.id)} active={sourceId === item.id ? folder : ''} onSelect={path => pickSource(item.id, path)}/>}
        {['offline', 'error'].includes(item.status) && <p className="library-source-warning">{t('目录暂不可用', 'Directory unavailable')}</p>}
      </div>)}
      {!visibleSources.length && <p className="library-sidebar-hint">{bootstrap.user ? t('接入已有 Markdown 目录，让书签和文档一起管理。', 'Connect Markdown directories to manage documents alongside bookmarks.') : t('这里展示已发布的共享文档。', 'Published shared documents appear here.')}</p>}
      </>}
      <footer><LockKeyhole size={14}/>{space.kind === 'personal' ? t('仅当前账号可见', 'Visible only to this account') : t('文档需单独发布', 'Documents are published individually')}</footer>
    </aside>
    <main className="library-content" id="main-content">
      {!moduleEnabled && <div className="admin-info" role="status">{t('资料库已关闭。当前页面保留，未保存的文档草稿可以导出。', 'Library is disabled. This page is retained and unsaved document drafts can be exported.')}</div>}
      {(canWrite || view) && <nav className="memory-mobile-nav library-sections" aria-label={t('资料库视图', 'Library views')}>{memoryNavigation}</nav>}
      {view ? <>
        <ErrorMessage error={error}/>{notice && <p className="admin-info" role="status">{notice}</p>}
        {canWrite ? <MemoryList view={view} target={target} spaceId={space.id} query={search} refreshToken={refreshKey} onCount={reportCount}/>
          : moduleEnabled && <Empty title={t('没有访问权限', 'Access unavailable')} detail={t('仅能编辑此空间的登录账号可以查看项目记忆。', 'Sign in with edit access to this space to view project memory.')}/>}
      </> : <>
      <div className="library-filters"><div role="group" aria-label={t('资料类型', 'Resource type')}>{(['all', 'bookmark', 'document'] as const).map(value => <button key={value} type="button" className={kind === value ? 'active' : ''} onClick={() => { setKind(value); if (value !== 'document') { setSourceId(''); setFolder('') }; if (value !== 'bookmark' && section === 'favorites') setSection('all') }}>{value === 'all' ? t('全部', 'All') : value === 'bookmark' ? t('书签', 'Bookmarks') : t('文档', 'Documents')}</button>)}</div><span>{t('按更新时间排序', 'Sorted by last update')}</span>{!!visibleSources.length && <label className="library-mobile-source"><span>{t('目录', 'Directory')}</span><StyledSelect aria-label={t('筛选文档目录', 'Filter document directory')} value={sourceId || 'all'} onValueChange={value => { if (value === 'all') { setSourceId(''); setFolder('') } else pickSource(value) }} options={[{ value: 'all', label: t('全部目录', 'All directories') }, ...visibleSources.map(item => ({ value: item.id, label: item.name }))]}/></label>}{sourceId && <button className="library-clear-filter" onClick={() => { setSourceId(''); setFolder('') }}>{t('清除目录筛选', 'Clear directory filter')}<X size={13}/></button>}</div>
      <ErrorMessage error={error}/>{notice && <p className="admin-info" role="status">{notice}</p>}
      {loading ? <Loading text={t('正在读取资料库…', 'Loading library…')}/> : items.length ? <div className="library-list-scroll" role="region" aria-label={t('资料列表', 'Resources')} tabIndex={0}><table className="library-table"><thead><tr><th>{t('名称', 'Name')}</th><th>{t('来源', 'Source')}</th><th>{t('更新', 'Updated')}</th></tr></thead><tbody>{items.map(item => {
        const value = item.kind === 'document' ? item.document : item.bookmark, active = selection?.kind === item.kind && selection.id === value.id
        return <tr key={`${item.kind}:${value.id}`} className={active ? 'active' : ''} onClick={() => select({ kind: item.kind, id: value.id })}><td><button className="library-row-title" type="button" data-resource-id={value.id} aria-pressed={active} onClick={event => { event.stopPropagation(); select({ kind: item.kind, id: value.id }) }}><span className={`library-item-icon ${item.kind}`}>{item.kind === 'document' ? <FileText size={20}/> : <Link2 size={20}/>}</span><span><strong>{value.title}{item.kind === 'bookmark' && item.bookmark.isFavorite && <Star size={12}/>}</strong><small title={item.kind === 'document' ? item.document.relativePath : item.bookmark.description || item.bookmark.url}>{item.kind === 'document' ? item.document.relativePath : item.bookmark.description || item.bookmark.url}</small></span></button></td><td><span className={`library-source-badge ${item.kind}`}>{item.kind === 'document' ? item.document.sourceName : t('本地书签', 'Bookmark')}</span>{item.kind === 'document' && item.document.readOnly && <small className="library-readonly">{t('只读', 'Read only')}</small>}{item.kind === 'document' && item.document.status === 'missing' && <small className="library-missing">{t('文件缺失', 'Missing file')}</small>}</td><td><time dateTime={value.updatedAt} title={formatUpdated(value.updatedAt)}>{value.updatedAt ? new Date(value.updatedAt).toLocaleDateString(getLocale()) : '—'}</time></td></tr>
      })}</tbody></table></div> : <Empty title={search || sourceId ? t('没有找到匹配的资料', 'No matching resources') : t('资料库还没有内容', 'Your library is empty')} detail={search ? t('换个关键词，或清除目录和类型筛选。', 'Try another keyword or clear the directory and type filters.') : t('保留原始文件的目录接入后，文档会出现在这里。', 'Documents appear here after connecting their original directories.')}>{canManage && <Button variant="outline" onClick={onManage}>{t('接入文档目录', 'Connect a directory')}</Button>}</Empty>}
      <footer className="library-list-footer"><span>{t('已显示 {count} 项', '{count} items shown', { count: items.length })}{kind !== 'bookmark' && section !== 'favorites' && total > documents.length ? t(' · 文档已加载 {loaded}/{total}', ' · Documents loaded: {loaded}/{total}', { loaded: documents.length, total }) : ''}</span>{kind !== 'bookmark' && section !== 'favorites' && total > documents.length && <Button variant="outline" size="sm" disabled={loadingMore} onClick={loadMore}>{loadingMore ? t('正在加载…', 'Loading…') : t('加载更多文档', 'Load more documents')}</Button>}</footer>
      </>}
    </main>
    {reviewing && <CandidateReview key={scopeKey + target.candidateId} scope={memoryScope} id={target.candidateId!} spaceId={space.id} enabled={canWrite}
      status={target.status || 'pending'} resolution={target.resolution} onChanged={refresh}/>}
    {preview && (!view || space.canEdit) && <aside className="library-preview" aria-label={t('资料预览', 'Resource preview')}>{preview.kind === 'document' ? <DocumentPanel key={scopeKey + preview.id + ':' + (target.entryId || '') + ':' + !!target.reviewOnly} memoryScope={view ? memoryScope : undefined} reviewOnly={target.reviewOnly} space={space} bootstrap={bootstrap} documentId={preview.id} entryId={target.entryId} refreshToken={refreshKey} bookmarks={bookmarks} onClose={() => select(null)} expanded={expandedPreview} onExpand={() => setExpandedPreview(value => !value)} onChanged={refresh} onDeleted={() => { if (current()) { select(null); refresh() } }} onDocumentLink={openDocumentLink} onNotice={message => { if (current()) setNotice(message) }}/> : selectedBookmark ? <BookmarkPanel key={selectedBookmark.id} bookmark={selectedBookmark} space={space} bootstrap={bootstrap} onClose={() => select(null)} expanded={expandedPreview} onExpand={() => setExpandedPreview(value => !value)} onReload={refresh} onSaved={value => { setBookmarks(current => current.map(item => item.id === value.id ? value : item)); setNotice(t('使用说明已保存', 'Usage notes saved')) }} onDocumentLink={id => select({ kind: 'document', id })}/> : <Empty title={t('该书签已不存在', 'This bookmark no longer exists')}><Button onClick={() => select(null)}>{t('关闭', 'Close')}</Button></Empty>}</aside>}
    {newDocument && <NewDocumentDialog spaceId={space.id} sources={sources} preferredSourceId={sourceId} preferredFolder={folder} onClose={() => setNewDocument(false)} onManage={() => { setNewDocument(false); onManage() }} onCreated={value => { setNewDocument(false); setSelection({ kind: 'document', id: value.id }); setNotice(t('文档已保存到原始目录', 'Document saved to its directory')); refresh() }}/>}
  </div>
}
