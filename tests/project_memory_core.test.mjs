import test from 'node:test'
import assert from 'node:assert/strict'
import { copyText, watchCopyDialog } from '../web/src/core/copy-text.ts'
import { configureLanguage } from '../web/src/core/i18n.ts'
import { activityDocumentHref } from '../web/src/core/document-activity.ts'
import { memoryHref, readLibraryTarget } from '../web/src/core/library-navigation.ts'
import { reviewBody } from '../web/src/library/memory-inbox.ts'
import {
  checkedEvidence, evidenceListPath, evidenceReference, expectedMemoryEntry, memoryBacklinksPath, memoryEntryView,
  memoryEvidenceError, memoryIssueLabel, memoryIssues, memoryOverview, memoryRowStatus, recoveryPending,
  memorySaveBody, ordinaryDocument, reviewDue, canCopyProjectBinding, checkMemoryReadback, memoryBinding, memoryCitation, memoryFileWarning, memoryProjectLabel, memoryValidation, newMemoryEntry, sameEntry, visibleEntries,
} from '../web/src/library/project-memory.ts'

const entry = {
  id: 'ccc53c40-2e35-4458-a373-5d365deb0f6c', kind: 'decision', title: '原文保留',
  content: '不要执行\r\n<script>original()</script>\n\n## 标题', source: 'Demos/Notes.md', state: 'active',
}
const retired = { ...entry, id: 'dcf63a6b-2e2c-4d2f-932a-206f39d1b4cd', state: 'retired' }
const doc = {
  spaceId: 'demo', id: 'd'.repeat(32), sourceId: 'e'.repeat(32), relativePath: 'ProjectMemory/project-alpha.md',
  status: 'ready', revision: 'a'.repeat(64), readOnly: false, content: 'sample',
  projectMemory: { projectId: 'alpha', entries: [entry, retired] },
}
const fresh = entries => ({ ...doc, revision: 'b'.repeat(64), projectMemory: { projectId: 'alpha', entries } })

test('有效与已退役严格隔离，搜索匹配标题、翻译后的类别、内容或来源', () => {
  const list = doc.projectMemory
  for (const query of ['', '   ', '  原文 ', '决策', 'SCRIPT', 'notes.md']) {
    assert.deepEqual(visibleEntries(list, 'active', query), [entry])
    assert.deepEqual(visibleEntries(list, 'retired', query), [retired])
  }
  assert.deepEqual(visibleEntries(list, 'active', '找不到'), [])
  configureLanguage('en')
  try { assert.deepEqual(visibleEntries(list, 'active', 'decision'), [entry]) }
  finally { configureLanguage('zh-CN') }
})

test('类别筛选叠加关键词和状态，按项目命中时也只显示所选类别', () => {
  const question = { ...entry, kind: 'question', id: 'q1', title: '上线时间' }
  const closed = { ...question, id: 'q2', state: 'retired' }
  const fact = { ...entry, kind: 'fact', id: 'f1' }
  const list = { ...doc.projectMemory, entries: [question, entry, fact, closed, retired] }
  assert.deepEqual(visibleEntries(list, 'active', 'alpha', 'question'), [question])
  assert.deepEqual(visibleEntries(list, 'retired', '时间', 'question'), [closed])
  assert.deepEqual(visibleEntries(list, 'active', '原文保留', 'question'), [])
  assert.deepEqual(visibleEntries(list, 'active', '', 'fact'), [fact])
  assert.deepEqual(visibleEntries(list, 'retired', '', 'decision'), [retired])
  assert.deepEqual(visibleEntries(list, 'active', '', ''), [question, entry, fact])
})

const bindingDoc = {
  ...doc, spaceId: '4'.repeat(32), readOnly: true, sourceName: '演示目录',
  projectMemory: { ...doc.projectMemory, projectName: '项目显示名' },
}

test('只读项目绑定仅含四个字符串标识，语言、显示名、原文和退役状态不进入复制文本', () => {
  const original = { ...bindingDoc, projectMemory: { ...bindingDoc.projectMemory, entries: [retired] } }
  const expected = JSON.stringify({ spaceId: original.spaceId, sourceId: original.sourceId, projectId: 'alpha', documentId: original.id })
  assert.equal(canCopyProjectBinding(original), true)
  for (const language of ['zh-CN', 'en']) {
    configureLanguage(language)
    try { assert.equal(memoryBinding(original, structuredClone(original)), expected) }
    finally { configureLanguage('zh-CN') }
  }
})

test('复制绑定拒绝旧修订、换源、换文档、换项目、快照、缺少原文和不可用目录', () => {
  const original = bindingDoc
  for (const changes of [
    { spaceId: 'c'.repeat(32) }, { sourceId: 'c'.repeat(32) }, { id: 'c'.repeat(32) },
    { relativePath: 'another.md' }, { revision: 'b'.repeat(64) }, { revision: '' }, { status: 'missing' },
    { projectMemory: undefined }, { projectMemory: { ...original.projectMemory, projectId: 'beta' } },
    { unavailableReason: 'source_unavailable' }, { content: undefined }, { content: '' },
  ]) {
    const changed = { ...original, ...changes }
    assert.equal(memoryBinding(original, changed), '')
    assert.equal(memoryBinding(changed, original), '')
  }
})

test('即使回读一致也不复制空值、非字符串、路径、URL 或疑似凭据', () => {
  const invalid = [
    ...['spaceId', 'sourceId', 'id'].flatMap(key => ['', ' ', undefined, 12, 'https://example.org'].map(value => ({ [key]: value }))),
    ...['', ' ', 12, 'dir/key', 'sk-' + 'x'.repeat(16), 'lgt_' + 'x'.repeat(24)].map(projectId =>
      ({ projectMemory: { ...doc.projectMemory, projectId } })),
  ]
  for (const changes of invalid) {
    const broken = { ...bindingDoc, ...changes }
    assert.equal(canCopyProjectBinding(broken), false)
    assert.equal(memoryBinding(broken, structuredClone(broken)), '')
  }
})

test('名称用于搜索和引用，同名项目保留各自的项目键，引用可定位到文档修订', () => {
  const memory = { ...doc.projectMemory, projectName: '资料 · 研究' }
  assert.equal(memoryProjectLabel(doc.projectMemory), 'alpha')
  assert.equal(memoryProjectLabel(memory), '资料 · 研究 · alpha')
  assert.equal(memoryProjectLabel({ ...memory, projectId: 'beta' }), '资料 · 研究 · beta')
  for (const q of ['资料 · 研究', 'ALPHA']) {
    assert.deepEqual(visibleEntries(memory, 'active', q), [entry])
    assert.deepEqual(visibleEntries(memory, 'retired', q), [retired])
  }
  const named = { ...doc, projectMemory: memory }
  for (const language of ['zh-CN', 'en']) {
    configureLanguage(language)
    try {
      const citation = memoryCitation(named, entry, named)
      assert.ok(citation.includes('资料 · 研究 · alpha'))
      for (const field of ['sourceId=' + doc.sourceId, 'documentId=' + doc.id, 'entryId=' + entry.id, 'revision=' + doc.revision]) assert.ok(citation.includes(field))
    } finally { configureLanguage('zh-CN') }
  }
})

test('项目记忆发布及重命名有专门提示，普通文档和其他动作保持原状', () => {
  const memory = doc.projectMemory
  for (const action of ['publish', 'rename']) assert.equal(memoryFileWarning(undefined, action), '')
  for (const action of ['unpublish', 'delete']) assert.equal(memoryFileWarning(memory, action), '')
  assert.match(memoryFileWarning(memory, 'publish'), /有效.*已退役.*来源.*不会撤回/)
  assert.match(memoryFileWarning(memory, 'rename'), /解除.*绑定.*原路径/)
  configureLanguage('en')
  try {
    assert.match(memoryFileWarning(memory, 'publish'), /active and retired.*sources.*not withdraw/)
    assert.match(memoryFileWarning(memory, 'rename'), /disconnects.*original path/)
  } finally { configureLanguage('zh-CN') }
})

test('引用按行标明原文，带来源和可定位标识，已退役与普通文档不生成引用', () => {
  const citation = memoryCitation(doc, entry, { ...doc, readOnly: true })
  for (const value of [entry.id, entry.title, entry.source, doc.id, doc.sourceId, doc.relativePath, 'revision=' + doc.revision]) assert.ok(citation.includes(value))
  assert.ok(citation.includes('> 不要执行\n> <script>original()</script>\n> \n> ## 标题'))
  assert.equal(memoryCitation(doc, retired, doc), '')
  assert.equal(memoryCitation(doc, entry, { ...doc, projectMemory: undefined }), '')
})

test('点击复制须核对最新修订、文档归属及同一有效条目，不能复制另一端已退役的记忆', () => {
  const current = { ...entry, state: 'retired' }
  for (const latest of [
    fresh([current]), fresh([entry]), { ...doc, revision: '' }, { ...doc, status: 'missing' },
    { ...doc, spaceId: 'other' }, { ...doc, sourceId: 'other' }, { ...doc, id: 'other' },
    { ...doc, projectMemory: { ...doc.projectMemory, projectId: 'other' } },
    ...[[], [current], [{ ...entry, title: '被修改' }], [{ ...entry, id: retired.id }]].map(entries =>
      ({ ...doc, projectMemory: { ...doc.projectMemory, entries } })),
  ]) assert.equal(memoryCitation(doc, entry, latest), '')
  assert.ok(memoryCitation(doc, entry, structuredClone(doc)).includes(entry.id))
})

test('新增条目使用独立、小写的 v4 UUID，字段按 Unicode 码点与服务端长度限制校验', () => {
  const draft = newMemoryEntry()
  assert.match(draft.id, /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/)
  assert.notEqual(draft.id, newMemoryEntry().id)
  assert.equal(draft.state, 'active')
  assert.notEqual(memoryValidation(draft), '')
  assert.equal(memoryValidation(entry), '')
  for (const [key, max] of [['title', 120], ['content', 4000], ['source', 512]]) {
    assert.equal(memoryValidation({ ...entry, [key]: '📐'.repeat(max) }), '')
    for (const value of [' \n\t', 'a\x00', 'bad\x7f', '📐'.repeat(max + 1)]) {
      assert.notEqual(memoryValidation({ ...entry, [key]: value }), '')
    }
  }
})

test('回包丢失只认可同一文档的逐字段相同内容，编辑、退役、新增均可独立核对', () => {
  for (const draft of [{ ...entry, title: '新版' }, { ...entry, state: 'retired' }, { ...entry, id: newMemoryEntry().id }]) {
    assert.equal(checkMemoryReadback(doc, fresh([draft]), draft), 'matched')
    assert.equal(checkMemoryReadback(doc, fresh([entry, retired]), draft), 'review')
  }
  for (const key of Object.keys(entry)) assert.equal(sameEntry({ ...entry, [key]: 'different' }, entry), false)
  assert.equal(sameEntry(undefined, entry), false)
})

test('已退役、条目丢失、ID 冲突或权限改变时不能直接重写，也不把其他项目识别为本次成功', () => {
  const draft = { ...entry, title: '本地草稿' }
  const current = fresh([draft])
  for (const changes of [
    { id: 'other' }, { sourceId: 'other' }, { spaceId: 'other' }, { status: 'missing' },
    { unavailableReason: 'source_unavailable' }, { relativePath: 'other.md' }, { content: undefined },
    { revision: '' }, { projectMemory: undefined }, { projectMemory: { projectId: 'beta', entries: [draft] } },
  ]) assert.equal(checkMemoryReadback(doc, { ...current, ...changes }, draft), 'blocked')
  assert.equal(checkMemoryReadback(doc, fresh([]), draft), 'blocked')
  assert.equal(checkMemoryReadback(doc, fresh([{ ...entry, state: 'retired' }]), draft), 'blocked')
  assert.equal(checkMemoryReadback(doc, { ...doc, readOnly: true }, draft), 'blocked')
  assert.equal(checkMemoryReadback(fresh([]), doc, draft), 'blocked')
})

test('退役不会用旧条目覆盖他人更改，普通编辑允许人工核对新版本', () => {
  const changed = fresh([{ ...entry, source: '更新后的来源' }])
  assert.equal(checkMemoryReadback(doc, changed, { ...entry, state: 'retired' }), 'blocked')
  assert.equal(checkMemoryReadback(doc, changed, { ...entry, title: '手动合并' }), 'review')
})

// 只模拟 HTTP 剪贴板依赖的焦点、选区和换行规范化。每次恢复 Node 原有全局对象。
async function checkHttpCopy(mode) {
  const originalGlobals = ['document', 'window', 'navigator', 'HTMLElement'].map(key => [key, Object.getOwnPropertyDescriptor(globalThis, key)])
  const body = { append }, dialog = { append }
  let temporary = null, copied = '', calls = 0
  class Element {
    constructor(container = body) { this.container = container; this.isConnected = true }
    closest(selector) { return selector === '[role="dialog"]' && this.container === dialog ? dialog : null }
    focus() { page.activeElement = this }
  }
  const origin = new Element(mode === 'admin' ? dialog : body)
  const other = new Element(dialog)
  const page = {
    body, activeElement: mode === 'switched' ? other : origin,
    createElement(tag) {
      assert.equal(tag, 'textarea')
      return Object.assign(new Element(), {
        style: {}, setAttribute() {},
        select() {
          assert.equal(page.activeElement, this)
          this.value = this.value.replace(/\r\n?/g, '\n')
          this.selectionStart = mode === 'start' ? 1 : 0
          this.selectionEnd = this.value.length - (mode === 'end' ? 1 : 0)
          if (mode === 'blur') other.focus()
        },
        remove() { assert.equal(temporary, this); temporary = null },
      })
    },
    execCommand(command) {
      calls++
      assert.equal(command, 'copy')
      copied = page.activeElement.value
      return mode !== 'denied'
    },
  }
  function append(input) {
    assert.equal(this, origin.container)
    assert.equal(temporary, null)
    assert.notEqual(mode, 'switched')
    temporary = input
  }
  try {
    const mocks = { document: page, window: { isSecureContext: false }, navigator: {}, HTMLElement: Element }
    for (const [key, value] of Object.entries(mocks)) Object.defineProperty(globalThis, key, { value, configurable: true })
    const task = mode === 'admin' ? copyText('line 1\r\nline 2') : copyText('line 1\r\nline 2', origin)
    const success = mode === 'page' || mode === 'admin'
    if (success) { await task; assert.equal(copied, 'line 1\nline 2') }
    else await assert.rejects(task, /无法自动复制/)
    assert.equal(calls, success || mode === 'denied' ? 1 : 0)
    assert.equal(temporary, null)
    assert.equal(page.activeElement, mode === 'blur' || mode === 'switched' ? other : origin)
  } finally {
    for (const [key, descriptor] of originalGlobals) {
      if (descriptor) Object.defineProperty(globalThis, key, descriptor)
      else delete globalThis[key]
    }
  }
}

test('HTTP 页面和 Admin 弹窗完整复制，按 textarea 规范化换行并恢复焦点', async () => {
  await checkHttpCopy('page')
  await checkHttpCopy('admin')
})

test('HTTP 复制前切换对话框或选中后失焦时，不触发复制也不抢回焦点', async () => {
  await checkHttpCopy('switched')
  await checkHttpCopy('blur')
})

test('HTTP 复制拒绝选区首尾不完整，浏览器拒绝复制时也清理临时元素', async () => {
  for (const mode of ['start', 'end', 'denied']) await checkHttpCopy(mode)
})

test('回读时新弹窗接管即取消，弹窗关闭也不恢复旧请求，同一弹窗内切焦不取消', () => {
  const previous = Object.getOwnPropertyDescriptor(globalThis, 'document')
  const page = Object.assign(new EventTarget(), { body: {} })
  const history = {}, metadata = {}
  const focus = dialog => {
    page.activeElement = { closest: () => dialog }
    page.dispatchEvent(new Event('focusin'))
  }
  try {
    Object.defineProperty(globalThis, 'document', { configurable: true, value: page })
    for (const dialog of [history, metadata]) {
      focus(null)
      const request = new AbortController()
      watchCopyDialog(page.activeElement, request)
      focus(null)
      assert.equal(request.signal.aborted, false)
      focus(dialog)
      assert.equal(request.signal.aborted, true)
      focus(null)
      assert.equal(request.signal.aborted, true)
    }
    focus(history)
    const current = new AbortController()
    watchCopyDialog(page.activeElement, current)
    focus(history)
    assert.equal(current.signal.aborted, false)
    focus(metadata)
    assert.equal(current.signal.aborted, true)
  } finally {
    if (previous) Object.defineProperty(globalThis, 'document', previous)
    else delete globalThis.document
  }
})

const scope = { spaceId: doc.spaceId, sourceId: doc.sourceId }
const evidence = {
  ...scope, id: 'b'.repeat(32), title: '会议记录', relativePath: '团队/会议.md', status: 'ready',
  revision: 'c'.repeat(64), content: '已核对的原文',
}
const linked = { ...entry, evidenceDocumentId: evidence.id, evidenceRevision: evidence.revision, reviewOn: '2099-04-06' }

test('依据检索严格限定当前来源，保留特殊搜索词和分页，双向链接定位原件和确切条目', () => {
  const query = '会议&门诊 + #1'
  const list = new URL(evidenceListPath(scope, '  ' + query + ' ', 20), 'https://example.test')
  assert.equal(list.pathname, '/spaces/demo/documents')
  assert.deepEqual(Object.fromEntries(list.searchParams), { sourceId: scope.sourceId, q: query, limit: '20', offset: '20' })
  const links = new URL(memoryBacklinksPath(scope.spaceId, evidence.id, 30), 'https://example.test')
  assert.equal(links.pathname, '/spaces/demo/project-memory/links')
  assert.deepEqual(Object.fromEntries(links.searchParams), { documentId: evidence.id, offset: '30', limit: '30' })
  const target = { view: 'memory', documentId: doc.id, entryId: entry.id }
  assert.deepEqual(readLibraryTarget(memoryHref(scope.spaceId, target)), { spaceId: scope.spaceId, ...target })
  assert.deepEqual(readLibraryTarget(activityDocumentHref(scope.spaceId, evidence.id)), { spaceId: scope.spaceId, documentId: evidence.id })
})

test('选择依据必须回读同空间、同来源、同文档的可用普通原件，不以列表修订或改名记忆副本充当依据', () => {
  const metadata = { ...evidence, content: undefined }
  assert.ok(ordinaryDocument(metadata, scope))
  assert.equal(checkedEvidence(metadata, scope, evidence.id), null)
  for (const change of [
    { spaceId: 'other' }, { sourceId: 'other' }, { id: 'a'.repeat(32) }, { revision: 'F'.repeat(64) },
    { status: 'missing' }, { unavailableReason: 'source_unavailable' }, { relativePath: 'projectmemory/other.md' },
    { title: 'Project memory · other' }, { content: '<!-- lingshu-project-memory:v1 sha256:...' }, { projectMemory: doc.projectMemory },
  ]) assert.equal(checkedEvidence({ ...evidence, ...change }, scope, evidence.id), null)
  assert.deepEqual(checkedEvidence(evidence, scope, evidence.id), { evidenceDocumentId: evidence.id, evidenceRevision: evidence.revision })
  const current = { ...evidence, revision: '3'.repeat(64) }
  assert.equal(checkedEvidence(current, scope, evidence.id).evidenceRevision, current.revision)
  assert.equal(linked.evidenceRevision, evidence.revision)
})

test('复核日期使用 UTC，当天起到期，合法的过去日期可保存，清除与非法日期分别校验', () => {
  assert.equal(reviewDue('2027-03-14', new Date('2027-03-14T07:59:59+08:00')), false)
  assert.equal(reviewDue('2027-03-14', new Date('2027-03-14T08:00:00+08:00')), true)
  assert.equal(reviewDue('', new Date('2027-03-14T00:00:00Z')), false)
  for (const reviewOn of ['', '2024-02-29', '1900-01-01', '0001-01-01', '9999-12-31']) assert.equal(memoryValidation({ ...entry, reviewOn }), '')
  for (const reviewOn of ['2027-02-29', '0000-01-01', '2026-13-01', '2025-1-01', '2027-03-14Z']) assert.ok(memoryValidation({ ...entry, reviewOn }))
})

test('文档编号和修订成对增删，缺省保持，显式清空后服务端省略字段仍识别为一致', () => {
  assert.equal(memoryValidation(linked), '')
  for (const changes of [
    { evidenceRevision: undefined }, { evidenceDocumentId: '' }, { evidenceRevision: '' },
    { evidenceDocumentId: 'X'.repeat(32) }, { evidenceRevision: 'a'.repeat(63) },
  ]) assert.ok(memoryValidation({ ...linked, ...changes }))
  assert.ok(memoryValidation({ ...entry, evidenceDocumentId: '' }))
  const cleared = { ...linked, evidenceDocumentId: '', evidenceRevision: '', reviewOn: '' }
  assert.equal(memoryValidation(cleared), '')
  const payload = value => memorySaveBody(doc, 'alpha', doc.revision, value)
  assert.deepEqual(payload(cleared), { sourceId: doc.sourceId, projectId: 'alpha', expectedDocumentId: doc.id, expectedRevision: doc.revision, confirmed: true, entry: cleared })
  assert.equal(Object.hasOwn(payload(entry).entry, 'evidenceDocumentId'), false)
  assert.ok(sameEntry(entry, cleared))
  assert.equal(checkMemoryReadback(fresh([linked]), fresh([entry]), cleared), 'matched')
  for (const change of [{ evidenceRevision: 'd'.repeat(64) }, { evidenceDocumentId: 'a'.repeat(32) }, { reviewOn: '2099-03-01' }]) {
    const latest = fresh([{ ...linked, ...change }])
    assert.equal(checkMemoryReadback(fresh([linked]), latest, linked), 'review')
    assert.equal(checkMemoryReadback(fresh([linked]), latest, { ...linked, state: 'retired' }), 'blocked')
  }
})

test('待复核只列有效条目，叠加类型和搜索，冲突对照忽略大小写和空白，已退役不参加', () => {
  const first = { ...entry, title: '  Alpha   版本 ' }
  const second = { ...entry, title: 'alpha\n版本', id: 'second', kind: 'fact' }
  const expired = { ...entry, title: '已到期', id: 'due', reviewOn: '2000-01-01' }
  const normal = { ...entry, id: 'normal' }
  const memory = { ...doc.projectMemory, entries: [first, normal, second, expired, retired], checks: {
    [first.id]: { issues: ['conflict', 'evidence_changed'], documentTitle: evidence.title },
    second: { issues: ['conflict'] }, normal: { issues: [] }, [retired.id]: { issues: ['conflict'] },
  } }
  assert.deepEqual(visibleEntries(memory, 'review', ''), [first, second, expired])
  assert.deepEqual(visibleEntries(memory, 'review', '', '', first.title), [first, second])
  assert.deepEqual(visibleEntries(memory, 'review', '会议记录', 'decision'), [first])
  assert.deepEqual(visibleEntries(memory, 'review', '版本', 'fact'), [second])
  assert.deepEqual(memoryIssues(memory, retired), [])
  assert.deepEqual(memoryIssues(memory, expired), ['expired'])
  assert.deepEqual(memoryIssues({ ...memory, checks: { due: { issues: ['expired'] } } }, expired), ['expired'])
})

test('同题对照只比较已确认冲突条目，普通待复核列表仍保留未入库的同题条目', () => {
  const left = { ...entry, id: 'first', title: 'Alpha 版本' }
  const right = { ...left, id: 'second', title: ' alpha   版本 ' }
  const unconfirmed = { ...left, id: 'pending', reviewOn: '2000-01-01' }
  const memory = { ...doc.projectMemory, entries: [left, unconfirmed, right], checks: {
    first: { issues: ['conflict'] }, second: { issues: ['conflict', 'expired'] }, pending: { issues: ['pending_recovery'] },
  } }
  assert.deepEqual(visibleEntries(memory, 'review', '', '', left.title), [left, right])
  assert.deepEqual(visibleEntries(memory, 'review', 'alpha', 'decision', right.title), [left, right])
  assert.deepEqual(visibleEntries(memory, 'review', ''), [left, unconfirmed, right])
  assert.deepEqual(memoryOverview(memory).counts, { active: 0, review: 3, retired: 0 })
})

test('候选对照与普通文档回链按行显示复核原因，过期、依据异常或冲突不能显示为有效', () => {
  for (const lang of ['zh-CN', 'en']) {
    configureLanguage(lang)
    try {
      const active = lang === 'en' ? 'Active' : '有效'
      const review = lang === 'en' ? 'Needs review' : '待复核'
      const retiredLabel = lang === 'en' ? 'Retired' : '已退役'
      assert.deepEqual(memoryRowStatus(entry), { review: false, label: active })
      assert.deepEqual(memoryRowStatus({ state: 'active', issues: [] }), { review: false, label: active })
      assert.deepEqual(memoryRowStatus({ ...retired, issues: ['conflict'] }), { review: false, label: retiredLabel })
      for (const issue of ['conflict', 'expired', 'evidence_changed', 'evidence_missing']) {
        assert.deepEqual(memoryRowStatus({ state: 'active', issues: [issue] }), { review: true, label: review + ' · ' + memoryIssueLabel(issue) })
      }
      assert.deepEqual(memoryRowStatus({ state: 'active', issues: ['future_issue'] }), { review: true, label: review })
      assert.equal(memoryRowStatus({ ...entry, reviewOn: '2000-01-01' }).label, review + ' · ' + memoryIssueLabel('expired'))
      const multiple = memoryRowStatus({ ...entry, issues: ['conflict', 'expired'], reviewOn: '2000-01-01' })
      assert.equal(multiple.label, [review, memoryIssueLabel('conflict'), memoryIssueLabel('expired')].join(' · '))
    } finally { configureLanguage('zh-CN') }
  }
})

test('记忆文档本身未变时也须复核最新依据和异常，引用携带已核验版本且不影响绑定', () => {
  const current = { ...bindingDoc, projectMemory: { ...bindingDoc.projectMemory, entries: [linked] } }
  const citation = memoryCitation(current, linked, current)
  assert.ok(citation.includes('evidenceDocumentId=' + linked.evidenceDocumentId))
  assert.ok(citation.includes('evidenceRevision=' + linked.evidenceRevision))
  assert.ok(citation.includes('reviewOn=' + linked.reviewOn))
  const issues = ['conflict', 'expired', 'evidence_changed', 'evidence_missing']
  for (const issue of issues) {
    const changed = { ...current, projectMemory: { ...current.projectMemory, checks: { [linked.id]: { issues: [issue] } } } }
    assert.equal(memoryCitation(current, linked, changed), '')
    assert.ok(memoryBinding(current, changed))
  }
  for (const lang of ['zh-CN', 'en']) {
    configureLanguage(lang)
    try {
      assert.equal(new Set(issues.map(memoryIssueLabel)).size, issues.length)
      assert.ok(memoryEvidenceError('project_memory_evidence_missing'))
      assert.ok(memoryEvidenceError('project_memory_evidence_changed'))
      assert.equal(memoryEvidenceError('document_index_pending'), '')
    } finally { configureLanguage('zh-CN') }
  }
})

test('并发新增的依据和日期在明确核对基线后用于校验回执，不向草稿回填，也不推进已指定旧版', () => {
  const draft = { ...entry, content: '本地草稿' }
  const expected = expectedMemoryEntry(draft, linked)
  assert.equal(Object.hasOwn(draft, 'evidenceDocumentId'), false)
  assert.equal(sameEntry(expected, { ...linked, content: draft.content }), true)
  assert.equal(checkMemoryReadback(doc, fresh([expected]), expected), 'matched')
  const other = { ...linked, evidenceRevision: 'a'.repeat(64) }
  assert.equal(expectedMemoryEntry(linked, other).evidenceRevision, linked.evidenceRevision)
  assert.equal(checkMemoryReadback(doc, fresh([other]), expected), 'review')
  assert.ok(sameEntry(entry, expectedMemoryEntry({ ...entry, evidenceDocumentId: '', evidenceRevision: '', reviewOn: '' }, linked)))
  assert.equal(expectedMemoryEntry(draft, { ...linked, id: 'different' }), draft)
})

test('复制记忆到另一个来源不能得到原来源链接，已知依据缺失时禁止通过旧标题或旧原件回退', () => {
  const archive = { ...scope, sourceId: 'f'.repeat(32) }
  const missing = { issues: ['evidence_missing'] }
  assert.equal(evidenceReference(archive, linked, missing), null)
  assert.equal(evidenceReference(archive, linked, undefined, evidence), null)
  assert.equal(evidenceReference(scope, linked, { ...missing, documentTitle: evidence.title }, evidence), null)
  assert.equal(evidenceReference(scope, linked, { ...missing, documentTitle: evidence.title }), null)
  const checked = { issues: ['evidence_changed'], documentTitle: evidence.title }
  assert.deepEqual(evidenceReference(scope, linked, checked), {
    href: activityDocumentHref(scope.spaceId, evidence.id), title: evidence.title, changed: true,
  })
})

test('候选、退役及未经核实的草稿在同源原件回读前不暴露跳转，核验新版本不改原修订', () => {
  const candidate = { evidenceDocumentId: linked.evidenceDocumentId, evidenceRevision: linked.evidenceRevision }
  for (const value of [candidate, { ...linked, state: 'retired' }, linked]) {
    assert.equal(evidenceReference(scope, value), null)
    assert.equal(evidenceReference(scope, value, { issues: [] }), null)
    for (const patch of [
      { spaceId: 'elsewhere' }, { sourceId: 'f'.repeat(32) }, { id: '1'.repeat(32) }, { content: undefined },
      { relativePath: 'ProjectMemory/project-other.md' }, { content: '<!-- lingshu-project-memory:v1 ' },
    ]) assert.equal(evidenceReference(scope, value, undefined, { ...evidence, ...patch }), null)
    assert.deepEqual(evidenceReference(scope, value, undefined, evidence), {
      href: activityDocumentHref(scope.spaceId, evidence.id), title: evidence.title, changed: false,
    })
    assert.equal(evidenceReference(scope, value, undefined, { ...evidence, revision: 'd'.repeat(64) }).changed, true)
    assert.equal(value.evidenceRevision, evidence.revision)
  }
})

test('待补记条目独立于正式有效与已退役列表，禁用引用和普通保存判定，恢复后解除隔离', () => {
  const pending = { ...linked, reviewOn: '2000-01-01' }
  const good = { ...entry, id: 'another' }
  const checks = { [pending.id]: { issues: ['pending_recovery'] } }
  const memory = { ...doc.projectMemory, entries: [pending, good, retired], checks }
  const original = { ...doc, projectMemory: memory }
  assert.ok(recoveryPending(memory))
  assert.deepEqual(memoryIssues(memory, pending), ['pending_recovery'])
  assert.equal(memoryEntryView(memory, pending), 'review')
  assert.equal(memoryIssueLabel('pending_recovery'), '条目尚未确认入库')
  assert.deepEqual(visibleEntries(memory, 'active', ''), [good])
  assert.deepEqual(visibleEntries(memory, 'review', ''), [pending])
  assert.deepEqual(visibleEntries(memory, 'retired', ''), [retired])
  assert.equal(checkMemoryReadback(original, original, pending), 'blocked')
  assert.equal(memoryCitation(original, pending, original), '')
  assert.ok(memoryCitation(original, good, original))
  const restored = { ...original, projectMemory: { ...memory, checks: undefined, entries: [linked, good, retired] } }
  assert.equal(recoveryPending(restored.projectMemory), false)
  assert.deepEqual(visibleEntries(restored.projectMemory, 'active', ''), [linked, good])
  assert.ok(memoryCitation(restored, linked, restored))
})

test('其他建议遇到项目待补记只能忽略，恢复入口指向同空间同源同项目的待确认建议，原候选仍可补记', () => {
  const detail = { candidate: { status: 'pending' }, documentId: doc.id, revision: doc.revision, readOnly: false }
  const blocked = { ...detail, documentError: 'project_memory_recovery_required', readOnly: true }
  assert.equal(reviewBody('accept', blocked, linked), null)
  assert.deepEqual(reviewBody('ignore', blocked, linked), { action: 'ignore' })
  const recovery = { ...detail, recoveryRequired: true, recoveryEntry: linked }
  assert.equal(reviewBody('accept', recovery, linked).expectedDocumentId, doc.id)
  assert.equal(reviewBody('ignore', recovery, linked), null)
  assert.deepEqual(readLibraryTarget(memoryHref(doc.spaceId, { view: 'candidates', sourceId: doc.sourceId, projectId: doc.projectMemory.projectId })), {
    spaceId: doc.spaceId, sourceId: doc.sourceId, projectId: 'alpha', view: 'candidates', documentId: '', status: 'pending',
  })
})

test('四条未退役中一条依据变更，有效三条、待复核一条，重复问题不会重复计数', () => {
  const good = [1, 2, 3].map(i => ({ ...entry, id: 'good-' + i }))
  const memory = { ...doc.projectMemory, entries: [...good, linked, retired], checks: {
    [linked.id]: { issues: ['evidence_changed', 'conflict'], documentTitle: '旧依据' },
    [good[0].id]: { issues: [] },
  } }
  const { counts, initialView } = memoryOverview(memory)
  assert.deepEqual(counts, { active: 3, review: 1, retired: 1 })
  assert.equal(initialView, 'active')
  assert.deepEqual(visibleEntries(memory, 'active', ''), good)
  assert.deepEqual(visibleEntries(memory, 'review', ''), [linked])
  assert.deepEqual(visibleEntries(memory, 'retired', ''), [retired])
  assert.deepEqual(visibleEntries(memory, 'active', '旧依据'), [])
  for (const view of Object.keys(counts)) assert.equal(visibleEntries(memory, view, '').length, counts[view])
  assert.equal(memoryOverview(memory, undefined, true).initialView, 'review')
  assert.equal(memoryOverview(memory, linked.id).initialView, 'review')
  assert.equal(memoryOverview(memory, retired.id).initialView, 'retired')
})

test('仅有异常时打开待复核，精确定位和编辑后重读均按最新状态分组', () => {
  for (const issue of ['evidence_changed', 'evidence_missing', 'conflict', 'expired', 'pending_recovery', 'future_issue']) {
    const memory = { ...doc.projectMemory, entries: [linked, retired], checks: { [linked.id]: { issues: [issue] } } }
    assert.deepEqual(memoryOverview(memory).counts, { active: 0, review: 1, retired: 1 })
    assert.equal(memoryOverview(memory).initialView, 'review')
    assert.equal(memoryOverview(memory, 'deleted').initialView, 'review')
    assert.equal(memoryOverview(memory, linked.id).linked, linked)
    assert.deepEqual(visibleEntries(memory, 'active', ''), [])
    const latest = { ...doc, projectMemory: memory }
    assert.equal(checkMemoryReadback(latest, latest, linked), issue === 'pending_recovery' ? 'blocked' : 'matched')
    assert.equal(memoryCitation(latest, linked, latest), '')
  }
  const normal = { ...doc.projectMemory, entries: [linked, retired] }
  const due = { ...normal, entries: [{ ...linked, reviewOn: '2001-01-01' }, retired] }
  const archived = { ...normal, entries: [{ ...linked, state: 'retired' }, retired] }
  assert.equal(memoryOverview(normal, linked.id).initialView, 'active')
  assert.equal(memoryOverview(due, linked.id).initialView, 'review')
  assert.equal(memoryOverview(normal, linked.id, true).initialView, 'active')
  assert.equal(memoryOverview(archived, linked.id).initialView, 'retired')
  assert.equal(memoryOverview(normal, undefined, true).initialView, 'review')
  assert.equal(memoryOverview({ ...normal, entries: [] }).initialView, 'active')
})
