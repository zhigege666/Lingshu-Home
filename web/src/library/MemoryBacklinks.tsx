import { useEffect, useState } from 'react'
import { Link2 } from 'lucide-react'
import { messageOf, request } from '../core/api'
import { t } from '../core/i18n'
import { memoryHref } from '../core/library-navigation'
import type { ProjectMemory, ProjectMemoryEntry } from '../core/library-types'
import { Button } from '../components/ui/button'
import { memoryBacklinksPath, memoryProjectLabel, memoryRowStatus } from './project-memory'

type Backlink = Pick<ProjectMemory, 'projectId' | 'projectName'> & Pick<ProjectMemoryEntry, 'title' | 'state'> & {
  documentId: string; entryId: string; issues?: string[]
}
type LinksPage = { items: Backlink[]; total: number; nextOffset: number | null }

export function MemoryBacklinks({ spaceId, sourceId, documentId }: { spaceId: string; sourceId: string; documentId: string }) {
  const [page, setPage] = useState<LinksPage>()
  const [offset, setOffset] = useState(0)
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  useEffect(() => {
    const abort = new AbortController()
    setError(''); setPage(undefined)
    request<LinksPage>(memoryBacklinksPath(spaceId, documentId, offset), { signal: abort.signal })
      .then(value => { if (!abort.signal.aborted) setPage(value) })
      .catch(cause => { if (!abort.signal.aborted) setError(messageOf(cause)) })
    return () => abort.abort()
  }, [spaceId, documentId, offset, retry])
  // 未被记忆引用的普通文档无需占用阅读空间。回链加载失败也不影响原件。
  if (!error && !offset && !page?.items.length) return null
  return <section className="memory-backlinks" aria-label={t('引用此文档的记忆', 'Memory references')}>
    <h3><Link2 size={15}/>{t('引用此文档的记忆', 'Memory references')}{page && ' · ' + page.total}</h3>
    {error ? <div className="memory-evidence-actions">
      <p className="memory-hint" role="status">{t('暂时无法加载记忆关联。', 'Memory references unavailable.')}</p>
      <Button type="button" variant="outline" size="xs" onClick={() => setRetry(retry + 1)}>{t('重试', 'Retry')}</Button>
    </div> : !page ? <p role="status" className="memory-hint">{t('正在读取…', 'Loading…')}</p> : <>
      <div className="memory-backlink-items">{page.items.map(item => {
        const status = memoryRowStatus(item)
        return <a key={item.documentId + ':' + item.entryId}
          href={memoryHref(spaceId, { view: 'memory', sourceId, projectId: item.projectId, documentId: item.documentId, entryId: item.entryId })}>
          <bdi>{item.title}</bdi><small>{memoryProjectLabel(item)} · <span className={status.review ? 'memory-review-flag' : undefined}>{status.label}</span></small>
        </a>
      })}</div>
      {(offset > 0 || page.nextOffset != null) && <div className="memory-evidence-actions">
        <Button type="button" variant="ghost" size="xs" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 30))}>{t('上一页', 'Previous')}</Button>
        <Button type="button" variant="ghost" size="xs" disabled={page.nextOffset == null} onClick={() => setOffset(page.nextOffset ?? offset)}>{t('下一页', 'Next')}</Button>
      </div>}
    </>}
  </section>
}
