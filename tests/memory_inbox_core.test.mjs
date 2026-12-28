import test from 'node:test'
import assert from 'node:assert/strict'
import { configureLanguage } from '../web/src/core/i18n.ts'
import { accessibleLibrarySpace, changeMemoryScope, createPreviewGuard, matchesMemoryScope, memoryHref, readLibraryTarget, validMemoryScope } from '../web/src/core/library-navigation.ts'
import { candidateDocument, candidateDraftEditor, candidateKind, candidateRecovery, checkedDetail, memoryListPath, memoryScopeOptions, resolutionHint, resolutionLabel, reviewBody, reviewStatus, sameSuggestion, sourceHint, suggestion, validReceipt, verifiedRecord } from '../web/src/library/memory-inbox.ts'
import { memoryProjectLabel, memorySaveBody, memoryValidation } from '../web/src/library/project-memory.ts'

const spaceId = '1'.repeat(32), documentId = '2'.repeat(32), id = '3'.repeat(32), sourceId = '4'.repeat(32)
const entryId = '11aaa333-7777-4ee4-8831-9cca3ccc3434'
const candidate = {
  id, projectId: 'east', projectName: '东区', sourceId, sourceName: '笔记',
  title: '统一名称', kind: 'decision', content: '<b>保持原样</b>\n条目', source: 'AI 自述的来源',
  submittedBy: '演示账号', status: 'pending', resolution: 'needs_evidence', createdAt: '2026-12-27T11:00:00Z',
}
const detail = { candidate, documentId, revision: 'a'.repeat(64), entries: [], readOnly: false }
const first = { ...detail, documentId: '', revision: '' }
const receipt = { id, status: 'accepted', resolution: 'manual', entryId, documentId, revision: 'b'.repeat(64) }

test('记忆中心深链定位空间、文档与条目，不给不存在的空间回退权限', () => {
  const href = memoryHref(spaceId, { view: 'memory', documentId, entryId })
  for (const link of [href, href.slice(1)]) {
    const target = readLibraryTarget(link)
    assert.deepEqual(target, { view: 'memory', spaceId, documentId, entryId })
    assert.equal(accessibleLibrarySpace(target, [{ id: spaceId }]), spaceId)
    assert.equal(accessibleLibrarySpace(target, [{ id: sourceId }]), '')
  }
  assert.equal(readLibraryTarget('/library?view=memory&entry=old').entryId, undefined)
})

test('确认箱深链保留状态与候选，过滤错配的文档参数和非法候选 ID', () => {
  for (const status of ['pending', 'accepted', 'ignored']) {
    const href = memoryHref(spaceId, { view: 'candidates', candidateId: id, status })
    assert.deepEqual(readLibraryTarget(href + '&document=old&bookmark=old&entry=old'), {
      view: 'candidates', spaceId, status, candidateId: id, documentId: '',
    })
  }
  for (const value of ['../wrong', 'A'.repeat(32), '0'.repeat(31), id + '0', '']) {
    assert.deepEqual(readLibraryTarget('/library?view=candidates&status=invalid&candidate=' + encodeURIComponent(value)),
      { view: 'candidates', spaceId: '', documentId: '', status: 'pending' })
  }
  assert.equal(readLibraryTarget('/library?view=board').view, 'board')
  assert.equal(readLibraryTarget('/library?view=unknown').view, undefined)
})

test('搜索请求明确空间、翻页和状态，特殊字符不会成为额外参数', () => {
  const q = '研发 &status=ignored + 1'
  for (const view of ['memory', 'candidates']) {
    const url = new URL(memoryListPath(spaceId, view, 'accepted', ' ' + q + ' ', 30), 'https://example.invalid')
    assert.equal(url.pathname, '/spaces/' + spaceId + '/project-memory' + (view === 'memory' ? '' : '/candidates'))
    assert.deepEqual(url.searchParams.getAll('status'), view === 'memory' ? [] : ['accepted'])
    assert.equal(url.searchParams.get('q'), q)
    assert.equal(url.searchParams.get('offset'), '30')
    assert.equal(url.searchParams.get('limit'), '30')
  }
  assert.equal(memoryListPath(spaceId, 'memory', 'pending', ' ', 0), '/spaces/' + spaceId + '/project-memory?offset=0&limit=30')
})

test('草稿、AI 自述来源和实际提交身份隔离，无依据时新增与更新只写四字段和原件校验值', () => {
  const draft = suggestion(candidate)
  assert.equal(sameSuggestion(candidate, draft), true)
  assert.equal(memoryValidation(draft), '')
  assert.equal(draft.source, 'AI 自述的来源')
  assert.equal(draft.submittedBy, undefined)
  for (const field of ['kind', 'title', 'content', 'source']) assert.equal(sameSuggestion(candidate, { ...draft, [field]: 'changed' }), false)
  draft.title = '修改后的标题'
  assert.equal(candidate.title, '统一名称')
  assert.equal(memoryValidation({ ...draft, title: '  ' }).length > 0, true)
  for (const target of [first, detail]) {
    assert.deepEqual(reviewBody('accept', target, { ...candidate, ...draft, extra: true }), {
      action: 'accept', expectedDocumentId: target.documentId, expectedRevision: target.revision, entry: draft,
    })
    assert.deepEqual(reviewBody('ignore', target, draft), { action: 'ignore' })
  }
})

test('原件无法识别时隐藏不可验证的项目跳转，按文档源和精确路径指向全部资料', () => {
  const accepted = { ...detail, candidate: { ...candidate, status: 'accepted', documentId: id } }
  assert.deepEqual(candidateDocument(detail), { documentId, hint: '' })
  assert.deepEqual(candidateDocument(accepted), { documentId: id, hint: '' })
  assert.equal(candidateDocument({ ...detail, documentError: 'project_memory_recovery_required' }).documentId, documentId)
  assert.equal(candidateDocument({ ...detail, documentError: 'project_memory_unindexed' }).documentId, '')
  for (const lang of ['zh-CN', 'en']) {
    configureLanguage(lang)
    try {
      for (const item of [detail, accepted, first]) {
        const result = candidateDocument({ ...item, documentError: 'project_memory_format' })
        assert.equal(result.documentId, '')
        assert.ok(result.hint.includes(candidate.sourceName))
        assert.ok(result.hint.includes('ProjectMemory/project-east.md'))
        assert.ok(result.hint.includes(lang === 'en' ? 'All resources' : '全部资料'))
        assert.ok(result.hint.includes(lang === 'en' ? 'history' : '历史'))
      }
    } finally { configureLanguage('zh-CN') }
  }
})

test('只读、已有但未索引和格式错误只允许忽略，已处理记录没有写入路径', () => {
  for (const target of [
    { ...detail, readOnly: true }, { ...detail, documentError: 'project_memory_format' },
    { ...detail, documentId: '', readOnly: true, documentError: 'project_memory_unindexed' },
    { ...detail, revision: 'wrong' }, { ...detail, documentId: 'wrong' },
    { ...detail, revision: '' }, { ...detail, documentId: '' }, { ...first, documentId: undefined },
  ]) {
    assert.equal(reviewBody('accept', target, candidate), null)
    assert.deepEqual(reviewBody('ignore', target, candidate), { action: 'ignore' })
  }
  for (const status of ['accepted', 'ignored']) {
    const target = { ...detail, candidate: { ...candidate, status } }
    assert.equal(reviewBody('accept', target, candidate), null)
    assert.equal(reviewBody('ignore', target, candidate), null)
  }
})

test('回执须对应候选、操作和原文档，缺少文档、条目或修订时不能判为成功', () => {
  assert.equal(validReceipt('ignore', detail, { id, status: 'ignored', resolution: 'manual' }), true)
  assert.equal(validReceipt('ignore', detail, receipt), false)
  for (const target of [first, detail]) {
    assert.equal(validReceipt('accept', target, receipt), true)
    assert.equal(validReceipt('accept', target, null), false)
    for (const change of [{ id: sourceId }, { resolution: 'verified_run' }, { status: 'ignored' }, { entryId: '' }, { documentId: '' }, { revision: '' },
      { entryId: 'wrong' }, { documentId: 'wrong' }, { revision: 'wrong' }]) {
      assert.equal(validReceipt('accept', target, { ...receipt, ...change }), false)
    }
  }
  assert.equal(validReceipt('accept', detail, { ...receipt, documentId: spaceId }), false)
})

test('回读允许原件修订变更，保留人工草稿并拒绝换源、换项目、换提交人或换原始建议', () => {
  const local = { ...suggestion(candidate), content: '独立的人工编辑' }
  const updated = { ...detail, revision: 'c'.repeat(64), entries: [{ ...suggestion(candidate), id: entryId, state: 'active' }] }
  assert.equal(checkedDetail(id, updated, detail), updated)
  assert.equal(reviewBody('accept', updated, local).expectedRevision, updated.revision)
  for (const field of ['id', 'sourceId', 'projectId', 'projectName', 'submittedBy', 'createdAt', 'kind', 'title', 'content', 'source']) {
    assert.throws(() => checkedDetail(id, { ...updated, candidate: { ...candidate, [field]: 'other' } }, detail))
  }
  const resolved = checkedDetail(id, { ...updated, candidate: { ...candidate, ...receipt } }, detail)
  assert.equal(resolved.candidate.status, 'accepted')
  assert.equal(reviewBody('accept', resolved, local), null)
  assert.equal(local.content, '独立的人工编辑')
  for (const bad of [null, {}, { ...detail, entries: undefined }, { ...detail, readOnly: undefined }]) {
    assert.throws(() => checkedDetail(id, bad))
  }
})

test('项目名保留稳定键，中英文处理状态随站点语言一致切换', () => {
  assert.equal(memoryProjectLabel(candidate), '东区 · east')
  const statuses = ['pending', 'accepted', 'ignored']
  assert.deepEqual(statuses.map(reviewStatus), ['待确认', '已接受', '已忽略'])
  configureLanguage('en')
  try { assert.deepEqual(statuses.map(reviewStatus), ['Pending', 'Accepted', 'Ignored']) }
  finally { configureLanguage('zh-CN') }
})

test('落盘后索引回滚禁止忽略，重扫前不能接受，重扫后仅允许按实际落盘的内容补记', () => {
  const local = { ...suggestion(candidate), title: '用户本地编辑' }
  const unindexed = { ...detail, documentId: '', documentError: 'project_memory_unindexed', readOnly: true, recoveryRequired: true }
  assert.equal(reviewBody('ignore', unindexed, local), null)
  assert.equal(reviewBody('accept', unindexed, local), null)
  const saved = { ...local, title: '已写入的值' }
  const scanned = checkedDetail(id, { ...detail, revision: 'e'.repeat(64), recoveryRequired: true, recoveryEntry: saved }, unindexed)
  assert.equal(reviewBody('ignore', scanned, saved), null)
  assert.equal(reviewBody('accept', scanned, local), null)
  assert.equal(reviewBody('accept', { ...scanned, readOnly: true }, saved), null)
  assert.equal(reviewBody('accept', { ...scanned, recoveryEntry: undefined }, saved), null)
  assert.deepEqual(reviewBody('accept', scanned, saved), {
    action: 'accept', expectedDocumentId: documentId, expectedRevision: scanned.revision, entry: saved,
  })
  assert.equal(local.title, '用户本地编辑')
  assert.equal(candidate.title, '统一名称')
})

test('同名目录显示短标识，短标识冲突时展示完整目录 ID', () => {
  const other = '4444' + '5'.repeat(24) + '4444'
  const rows = [candidate, { ...candidate, sourceId: other }]
  assert.equal(sourceHint(sourceId, [candidate]), '4444…4444')
  assert.equal(sourceHint(sourceId, rows), sourceId)
  assert.equal(sourceHint(other, rows), other)
})

test('直接修改记忆必须携带原文档 ID，人工合并后仍使用已核对的最新修订', () => {
  const entry = { ...suggestion(candidate), id: entryId, state: 'active' }
  for (const revision of [detail.revision, receipt.revision]) {
    assert.deepEqual(memorySaveBody({ id: documentId, sourceId }, candidate.projectId, revision, entry),
      { sourceId, projectId: candidate.projectId, expectedDocumentId: documentId, expectedRevision: revision, confirmed: true, entry })
  }
})

test('候选的问题类型与待确认状态分别显示，其他类型沿用记忆的类别', () => {
  assert.equal(candidateKind('question'), '问题')
  assert.notEqual(candidateKind('question'), reviewStatus('pending'))
  assert.equal(candidateKind('decision'), '决策')
  assert.equal(candidateKind('fact'), '事实')
  configureLanguage('en')
  try { assert.equal(candidateKind('question'), 'Question') }
  finally { configureLanguage('zh-CN') }
})

test('相对链接按最新请求生效，后退、切换预览或换空间使旧成功、失败及删除回调全部失效', () => {
  const guard = createPreviewGuard()
  const scope = { spaceId, href: memoryHref(spaceId, { view: 'memory', documentId }) }
  const enter = guard.enter(scope)
  const first = guard.beginLookup()
  const last = guard.beginLookup()
  assert.equal(first.aborted, true)
  assert.equal(guard.current(scope, scope.href, first), false)
  assert.equal(guard.current(scope, scope.href, last), true)
  const another = memoryHref(spaceId, { view: 'candidates', candidateId: id })
  assert.equal(guard.current(scope, another, last), false)
  assert.equal(guard.current(scope, another), false)
  enter()
  assert.equal(last.aborted, true)
  for (const next of [{ ...scope, spaceId: sourceId }, { ...scope }]) {
    const leave = guard.enter(next)
    assert.equal(guard.current(scope, scope.href), false)
    assert.equal(guard.current(scope, scope.href, last), false)
    assert.equal(guard.current(next, next.href), true)
    leave()
  }
  assert.equal(guard.current(scope, scope.href), false)
})

test('项目待复核筛选保留到文档深链和分页请求，确认箱不会继承', () => {
  for (const selected of [undefined, documentId]) {
    const href = memoryHref(spaceId, { view: 'memory', reviewOnly: true, documentId: selected })
    const target = readLibraryTarget(href)
    assert.equal(target.reviewOnly, true)
    assert.equal(target.documentId, selected || '')
    const url = new URL(memoryListPath(spaceId, 'memory', 'pending', '项目', 30, target), 'https://example.invalid')
    assert.equal(url.searchParams.get('reviewOnly'), 'true')
    assert.equal(url.searchParams.get('offset'), '30')
    assert.equal(url.searchParams.has('status'), false)
  }
  for (const flag of ['false', '0', 'other']) assert.equal(readLibraryTarget('/library?view=memory&reviewOnly=' + flag).reviewOnly, undefined)
  assert.equal(readLibraryTarget('/library?view=candidates&reviewOnly=true').reviewOnly, undefined)
  assert.equal(memoryListPath(spaceId, 'candidates', 'pending', '', 0, { reviewOnly: true }).includes('reviewOnly'), false)
})

test('自动、人工、去重只在对应历史中筛选，开关详情保留筛选，错配参数不传服务器', () => {
  for (const status of ['pending', 'accepted', 'ignored']) {
    for (const resolution of ['automatic', 'manual', 'duplicate', 'wrong']) {
      const valid = (status === 'accepted' && ['manual', 'automatic'].includes(resolution)) ||
        (status === 'ignored' && ['manual', 'duplicate'].includes(resolution))
      const expected = valid ? resolution : undefined
      const raw = readLibraryTarget('/library?view=candidates&status=' + status + '&resolution=' + resolution)
      assert.equal(raw.resolution, expected)
      for (const candidateId of [id, undefined]) {
        const href = memoryHref(spaceId, { view: 'candidates', status, resolution, candidateId })
        assert.equal(readLibraryTarget(href).resolution, expected)
        const url = new URL(memoryListPath(spaceId, 'candidates', status, '核验', 60, { resolution }), 'https://example.invalid')
        assert.equal(url.searchParams.get('resolution'), expected || null)
      }
    }
  }
  assert.equal(memoryListPath(spaceId, 'memory', 'accepted', '', 0, { resolution: 'manual' }).includes('resolution'), false)
})

test('确认箱按服务端核验类型区分交付与运行记录，来源文案不会改变旧回执', () => {
  const run = { ...candidate, status: 'accepted', resolution: 'verified_run', source: 'Git delivery' }
  const delivery = { ...run, evidenceType: 'delivery', source: 'AgentOS' }
  for (const language of ['zh-CN', 'en']) {
    configureLanguage(language)
    try {
      assert.equal(resolutionLabel(run), language === 'en' ? 'Auto-saved from run' : '运行核实 · 自动入库')
      assert.equal(verifiedRecord(run).title, language === 'en' ? 'Run record' : '运行记录')
      assert.equal(resolutionLabel(delivery), language === 'en' ? 'Auto-saved from delivery' : '交付核实 · 自动入库')
      assert.equal(verifiedRecord(delivery).title, language === 'en' ? 'Delivery record' : '交付记录')
      assert.equal(verifiedRecord({ ...delivery, resolution: 'manual' }), undefined)
    } finally { configureLanguage('zh-CN') }
  }
  assert.equal('evidenceType' in suggestion(delivery), false)
})

test('自动入库区分文档与运行依据，自动去重区别人工忽略，待确认原因均有说明', () => {
  for (const language of ['zh-CN', 'en']) {
    configureLanguage(language)
    try {
      const auto = ['verified_document', 'verified_run', 'manual'].map(resolution => resolutionLabel({ status: 'accepted', resolution }))
      assert.equal(new Set(auto).size, 3)
      assert.notEqual(resolutionLabel({ status: 'ignored', resolution: 'duplicate' }), resolutionLabel({ status: 'ignored', resolution: 'manual' }))
      const exceptions = ['conflict', 'expired', 'evidence_changed', 'needs_evidence', 'question', 'verification_failed']
      const labels = exceptions.map(resolution => resolutionLabel({ status: 'pending', resolution }))
      assert.equal(new Set(labels).size, exceptions.length)
      for (const reason of exceptions) assert.ok(resolutionHint(reason))
    } finally { configureLanguage('zh-CN') }
  }
})

const metadata = { evidenceDocumentId: 'f'.repeat(32), evidenceRevision: 'e'.repeat(64), reviewOn: '2027-01-15' }
const linked = { ...detail, candidate: { ...candidate, ...metadata } }

test('已核实绑定与复核日随编辑保留，省略字段不等于手工清空，运行回执不会随建议提交', () => {
  const draft = suggestion({ ...linked.candidate, runReceipt: 'never-accepted' })
  assert.deepEqual(draft, { ...suggestion(candidate), ...metadata })
  assert.deepEqual(reviewBody('accept', linked, draft).entry, draft)
  const withoutKeys = suggestion(candidate)
  assert.deepEqual(reviewBody('accept', linked, withoutKeys).entry, withoutKeys)
  assert.deepEqual(reviewBody('accept', linked, { ...draft, reviewOn: '' }).entry, { ...draft, reviewOn: '' })
  const unlink = { ...draft, evidenceDocumentId: '', evidenceRevision: '' }
  assert.deepEqual(reviewBody('accept', linked, unlink).entry, unlink)
  assert.equal(reviewBody('accept', linked, { ...draft, evidenceRevision: undefined }), null)
  assert.equal(reviewBody('accept', linked, { ...draft, evidenceDocumentId: '' }), null)
  assert.deepEqual(reviewBody('ignore', linked, draft), { action: 'ignore' })
  assert.equal(sameSuggestion(suggestion(candidate), { ...suggestion(candidate), reviewOn: '' }), true)
})

test('依据、版本或复核日任一变化均受草稿保护，回读不能将建议替换为变更后的源数据', () => {
  for (const key of Object.keys(metadata)) {
    const changed = { ...linked.candidate, [key]: 'changed' }
    assert.equal(sameSuggestion(changed, linked.candidate), false)
    assert.throws(() => checkedDetail(id, { ...linked, candidate: changed }, linked))
    assert.equal(reviewBody('accept', { ...linked, recoveryRequired: true, recoveryEntry: suggestion(linked.candidate) }, changed), null)
  }
})

test('索引恢复只补记已落盘的依据和日期，原件曾解除的绑定必须显式清除', () => {
  const saved = { ...suggestion(candidate), title: '人工编辑后的原件', ...metadata, reviewOn: '2027-02-01' }
  const recovered = { ...linked, recoveryRequired: true, recoveryEntry: saved }
  assert.deepEqual(reviewBody('accept', recovered, saved).entry, saved)
  assert.equal(reviewBody('accept', recovered, linked.candidate), null)
  const unlinked = suggestion(candidate)
  assert.deepEqual(reviewBody('accept', { ...linked, recoveryRequired: true, recoveryEntry: unlinked }, unlinked).entry,
    { ...unlinked, evidenceDocumentId: '', evidenceRevision: '', reviewOn: '' })
})

test('原件写入后重扫再转只读仍展示独立补记稿，权限恢复且文档正常才允许补记', () => {
  const recoveryEntry = { ...suggestion(candidate), title: '实际落盘的内容' }
  const official = { ...recoveryEntry, id: entryId, state: 'active' }
  const scanned = { ...detail, recoveryRequired: true, recoveryEntry, entries: [official] }
  const readOnly = checkedDetail(id, { ...scanned, readOnly: true }, scanned)
  assert.deepEqual(candidateRecovery(readOnly), { recovery: recoveryEntry, canRecover: false })
  assert.deepEqual(readOnly.entries, [official])
  assert.equal(reviewBody('accept', readOnly, recoveryEntry), null)
  assert.equal(reviewBody('ignore', readOnly, recoveryEntry), null)
  for (const change of [
    { documentError: 'project_memory_format' }, { documentError: 'project_memory_unindexed' },
    { documentError: 'project_memory_recovery_required' }, { revision: '' }, { documentId: '' },
  ]) {
    const broken = { ...scanned, ...change }
    assert.deepEqual(candidateRecovery(broken), { recovery: recoveryEntry, canRecover: false })
    assert.equal(reviewBody('accept', broken, recoveryEntry), null)
  }
  const restored = checkedDetail(id, scanned, readOnly)
  assert.deepEqual(candidateRecovery(restored), { recovery: recoveryEntry, canRecover: true })
  assert.deepEqual(reviewBody('accept', restored, recoveryEntry).entry, recoveryEntry)
  assert.deepEqual(candidateRecovery({ ...restored, recoveryEntry: undefined }), { recovery: undefined, canRecover: false })
  assert.deepEqual(candidateRecovery({ ...restored, candidate: { ...candidate, status: 'accepted' } }), { recovery: undefined, canRecover: false })
})

test('冲突重读后已核对的草稿再次编辑，正文、依据、版本或复核日期变化都清除确认', () => {
  const initial = suggestion(linked.candidate)
  let checked = false, draft = initial
  const edit = candidateDraftEditor(value => { draft = value }, value => { checked = value })
  for (const change of [
    { kind: 'fact' }, { title: '调整后的标题' }, { content: '调整后的正文' }, { source: '新来源' },
    { evidenceDocumentId: 'c'.repeat(32) }, { evidenceRevision: 'd'.repeat(64) },
    { evidenceDocumentId: '', evidenceRevision: '' }, { reviewOn: '2027-02-01' }, { reviewOn: '' },
  ]) {
    checked = true
    edit({ ...initial, ...change })
    assert.equal(checked, false)
    assert.deepEqual(draft, { ...initial, ...change })
    edit(initial)
    assert.equal(checked, false)
  }
})

test('文档源和项目准确贯穿项目复核、候选历史、跨页搜索及详情开关，切换视图只保留范围', () => {
  const scope = { sourceId, projectId: 'home_v2-a' }
  const project = readLibraryTarget(memoryHref(spaceId, { view: 'memory', ...scope, reviewOnly: true, documentId, entryId }))
  assert.deepEqual(project, { view: 'memory', spaceId, ...scope, reviewOnly: true, documentId, entryId })
  const inbox = readLibraryTarget(memoryHref(spaceId, { view: 'candidates' }, project))
  assert.deepEqual(inbox, { view: 'candidates', spaceId, ...scope, status: 'pending', documentId: '' })
  const record = readLibraryTarget(memoryHref(spaceId, { view: 'candidates', status: 'accepted', resolution: 'automatic', candidateId: id }, inbox))
  const close = readLibraryTarget(memoryHref(spaceId, { view: 'candidates', status: record.status, resolution: record.resolution }, record))
  assert.deepEqual(close, { ...inbox, status: 'accepted', resolution: 'automatic' })
  assert.deepEqual(readLibraryTarget(memoryHref(spaceId, { view: 'memory' }, close)), { spaceId, view: 'memory', documentId: '', ...scope })
  for (const target of [project, record]) {
    const q = '同名项目 &sourceId=other'
    const params = new URLSearchParams(memoryListPath(spaceId, target.view, target.status, q, 60, target).split('?')[1])
    assert.deepEqual(Object.fromEntries(params), { ...scope, q, offset: '60', limit: '30',
      ...(target === project ? { reviewOnly: 'true' } : { status: 'accepted', resolution: 'automatic' }) })
    assert.equal(params.getAll('sourceId').length, 1)
  }
})

test('切换项目或文档源关闭旧预览，保留复核或历史方式，跨源同键也要重新选项目', () => {
  const other = '5'.repeat(32)
  for (const view of ['memory', 'candidates']) {
    const filters = view === 'memory' ? { reviewOnly: true } : { status: 'ignored', resolution: 'duplicate' }
    const target = { view, spaceId, sourceId, projectId: 'east', documentId, candidateId: id, entryId, ...filters }
    const select = selection => readLibraryTarget(changeMemoryScope(spaceId, view, target, selection))
    const closed = { view, spaceId, documentId: '', ...filters }
    assert.deepEqual(select({ projectId: 'west' }), { ...closed, sourceId, projectId: 'west' })
    assert.deepEqual(select({ projectId: '' }), { ...closed, sourceId })
    assert.deepEqual(select({ sourceId: other }), { ...closed, sourceId: other })
    assert.deepEqual(select({ sourceId: '' }), closed)
    assert.deepEqual(readLibraryTarget('/library?view=' + view), { view, spaceId: '', documentId: '', ...(view === 'candidates' ? { status: 'pending' } : {}) })
  }
})

test('链接中的空值、重复参数、非法编号和无源项目均阻止查询，不静默扩大范围', () => {
  for (const view of ['memory', 'candidates']) {
    for (const query of ['sourceId=', 'sourceId=short', 'sourceId=' + 'A'.repeat(32), 'projectId=east',
      'sourceId=' + sourceId + '&sourceId=' + sourceId, ...['', 'A', '-abc', 'a'.repeat(97), 'a%2Fb', 'a&projectId=b'].map(p => 'sourceId=' + sourceId + '&projectId=' + p)]) {
      const target = readLibraryTarget('#/library?view=' + view + '&' + query)
      assert.equal(target.invalidScope, true, query)
      assert.equal(matchesMemoryScope(target, candidate), false)
      assert.throws(() => memoryListPath(spaceId, view, 'pending', '', 0, target))
      assert.throws(() => memoryHref(spaceId, { view }, target))
    }
  }
  assert.equal(validMemoryScope({ sourceId, projectId: 'a'.repeat(96) }), true)
  assert.equal(validMemoryScope({ sourceId }), true)
  assert.equal(validMemoryScope({}), true)
  assert.deepEqual(readLibraryTarget('/library?sourceId=bad&projectId=bad'), { spaceId: '', documentId: '' })
})

test('选择器按源区分重名项目和候选项目，加载中或目录不完整时保留深链标识', () => {
  const other = '5'.repeat(32)
  const rows = [candidate, { ...candidate, projectId: 'west' }, { ...candidate, sourceId: other, projectName: undefined }]
  const scope = { sourceId, projectId: 'west' }
  const options = memoryScopeOptions(rows, scope)
  assert.deepEqual(options.sources.map(row => row.label), ['笔记 · 4444…4444', '笔记 · 5555…5555'])
  assert.deepEqual(options.projects.map(row => row.label), ['east · 东区', 'west · 东区'])
  assert.equal(options.missing, false)
  assert.deepEqual(memoryScopeOptions(rows, { sourceId: other }).projects, [{ value: 'east', label: 'east' }])
  assert.deepEqual(memoryScopeOptions(rows, {}).projects, [])
  for (const partial of [[], [rows[0]], [rows[2]]]) {
    const missing = memoryScopeOptions(partial, scope)
    assert.equal(missing.missing, true)
    assert.ok(missing.sources.some(row => row.value === sourceId))
    assert.ok(missing.projects.some(row => row.value === 'west' && row.label === 'west'))
  }
})

test('窄屏选择器仅给同源重名项目键前置，其他源和列表继续按名称优先显示', () => {
  const projectName = '灵枢协作工作台', other = '5'.repeat(32)
  const rows = [
    { ...candidate, projectName, projectId: 'workbench' }, { ...candidate, projectName, projectId: 'agentos' },
    candidate, { ...candidate, sourceId: other, projectName, projectId: 'notes' },
  ]
  assert.deepEqual(memoryScopeOptions(rows, { sourceId, projectId: 'agentos' }).projects, [
    { value: 'workbench', label: 'workbench · 灵枢协作工作台' },
    { value: 'agentos', label: 'agentos · 灵枢协作工作台' },
    { value: 'east', label: '东区 · east' },
  ])
  assert.deepEqual(memoryScopeOptions(rows, { sourceId: other }).projects, [{ value: 'notes', label: '灵枢协作工作台 · notes' }])
  assert.equal(memoryProjectLabel(rows[0]), '灵枢协作工作台 · workbench')
})

test('候选详情初读及回读和文档详情均必须符合源与项目，普通文档不能冒充项目', () => {
  const scope = { sourceId, projectId: 'east' }
  assert.equal(checkedDetail(id, detail, undefined, scope), detail)
  assert.equal(matchesMemoryScope({ sourceId }, { sourceId }), true)
  assert.equal(matchesMemoryScope(scope, { sourceId }), false)
  for (const mismatch of [{ sourceId: '5'.repeat(32), projectId: 'east' }, { sourceId, projectId: 'west' }]) {
    assert.equal(matchesMemoryScope(mismatch, candidate), false)
    assert.throws(() => checkedDetail(id, detail, undefined, mismatch))
    assert.throws(() => checkedDetail(id, detail, detail, mismatch))
  }
})
