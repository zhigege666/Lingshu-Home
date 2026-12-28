package home

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func (f *memoryInboxFixture) reviseEvidence(doc map[string]any, body string) map[string]any {
	return f.owner.ok("PUT", "/spaces/"+f.shared+"/documents/"+doc["id"].(string), map[string]any{"expectedRevision": doc["revision"], "content": body})
}

func (f *memoryInboxFixture) pinnedEvidence(doc map[string]any, statement string) map[string]any {
	in := autoProposal(f, doc)
	in["content"] = statement
	in["evidenceDocumentId"], in["evidenceRevision"] = doc["id"], doc["revision"]
	return in
}

func (f *memoryInboxFixture) findEvidence(t *testing.T, folder, q, status string) []any {
	t.Helper()
	query := f.query()
	query["projectId"], query["evidenceFolder"], query["q"] = memoryFolderKey(folder), folder, q
	page := f.list(query, "")
	evidence := integrationObject(t, page["evidence"])
	if evidence["status"] != status {
		t.Fatalf("检索 %s/%s 期待 %s，得到 %v", folder, q, status, evidence)
	}
	return evidence["items"].([]any)
}

func TestProjectMemoryDiscover(t *testing.T) {
	testProjectMemoryDiscovery(t, newMemoryInbox(t, false))
}
func TestProjectMemoryDiscoverPostgres(t *testing.T) {
	testProjectMemoryDiscovery(t, newMemoryInbox(t, true))
}

func testProjectMemoryDiscovery(t *testing.T, f *memoryInboxFixture) {
	doc := f.evidence("30-项目/Alpha/验收/存储.md", "# 版本 1.8.3\n\n## 存储选型\n\n保留 SQLite。")
	f.evidence("30-项目/alpha-2/验收.md", "存储选型：相邻项目。")
	f.evidence("30-项目/Alpha/ProjectMemory/副本.md", "存储选型：复制品。")
	f.evidence("30-项目/alpha/30-项目/beta/副本.md", "存储选型：嵌套副本。")
	f.evidence("30-项目/alpha/条件.md", "## 云端配置\n\n仅限测试。")
	f.evidence("30-项目/alpha/其它.md", "## 依赖目录\n\n先执行脚本。\n\n密码：password=privatefixture")
	f.evidence("30-项目/alpha/复杂资料.md", "# 升级指南\n\n- 试用规范\n- 切换流程")
	f.evidence("30-项目/alpha/待定.md", "## 决定：开发工具\n\n暂定 Node 20。")
	f.evidence("30-项目/alpha/命令.md", "## 部署命令\n\nnpm install")
	f.evidence("30-项目/中文资料/决定.md", "## 决策：开发工具\n\nNode 24。")
	f.evidence("30-项目/aXb/目录.md", "存储选型：其他项目。")
	f.evidence("30-项目/a_b/目录.md", "存储选型：正确项目。")
	for _, word := range []string{"1.8.3", "存储选型", "sqlite"} {
		items := f.findEvidence(t, "alpha", word, "matched")
		if len(items) != 1 {
			t.Fatal("查询没有隔离目录或漏掉首条依据")
		}
		got := integrationObject(t, items[0])
		if got["source"] != doc["relativePath"] || got["evidenceDocumentId"] != doc["id"] || got["evidenceRevision"] != doc["revision"] || got["content"] != "保留 SQLite。" {
			t.Fatal("发现结果没有锁定原件")
		}
	}
	for _, word := range []string{"开发工具", "云端配置", "依赖目录", "部署命令", "试用规范", "不存在", "%%", "__"} {
		f.findEvidence(t, "alpha", word, "empty")
	}
	if got := f.findEvidence(t, "中文资料", "开发工具", "matched"); len(got) != 1 || integrationObject(t, got[0])["kind"] != "decision" {
		t.Fatal("中文目录或决策标记丢失")
	}
	f.findEvidence(t, "a_b", "存储选型", "matched")
	for _, folder := range []string{"alpha/..", "beta", "Alpha/", "中文资料"} {
		q := f.query()
		q["q"], q["evidenceFolder"] = "存储", folder
		f.list(q, "validation_error")
	}
	if got := f.list(f.query(), ""); got["evidence"] != nil || got["total"] != float64(0) {
		t.Fatal("只查依据不能建立记忆或污染普通召回")
	}
	in := autoProposal(f, doc)
	in["source"] = "本次验收的事实"
	got := f.propose(in, "")
	requireMemoryResolution(t, got, "accepted", "verified_document")
	f.evidence("30-项目/alpha/另一个来源.md", "存储选型：改用其他数据库。")
	f.findEvidence(t, "alpha", "存储选型", "ambiguous")
	f.findEvidence(t, "alpha", "SQLite", "ambiguous")
	updated := f.reviseEvidence(doc, "存储选型：采用 PostgreSQL。")
	requireMemoryResolution(t, f.propose(f.pinnedEvidence(updated, "采用 PostgreSQL。"), ""), "pending", "conflict")
	if page := f.list(f.query(), ""); page["total"] != float64(0) {
		t.Fatal("证据变化后旧值不能召回")
	}
}

func TestProjectMemoryDiscoverLimits(t *testing.T) {
	f := newMemoryInbox(t, false)
	for i := 0; i < memoryDiscoveryLimit+1; i++ {
		f.evidence(fmt.Sprintf("30-项目/alpha/%d.md", i), fmt.Sprintf("主题%d：相同关键字。", i))
	}
	f.findEvidence(t, "alpha", "相同关键字", "narrow")
	path := "30-项目/alpha/状态.md"
	f.evidence(path, "存储选型：旧版本。")
	if err := os.WriteFile(filepath.Join(f.root, "notes", path), []byte("存储选型：不同版本。"), 0600); err != nil {
		t.Fatal(err)
	}
	f.findEvidence(t, "alpha", "存储选型", "changed")
}

func TestProjectMemoryReplace(t *testing.T) {
	testProjectMemoryReplacement(t, newMemoryInbox(t, false))
}
func TestProjectMemoryReplacePostgres(t *testing.T) {
	testProjectMemoryReplacement(t, newMemoryInbox(t, true))
}

func testProjectMemoryReplacement(t *testing.T, f *memoryInboxFixture) {
	body := "存储选型：保留 SQLite。"
	doc := f.evidence("30-项目/Alpha/架构.md", body)
	initial := autoProposal(f, doc)
	first := f.propose(initial, "")
	requireMemoryResolution(t, first, "accepted", "verified_document")
	other := f.evidence("30-项目/alpha/工具.md", "## 决策：开发工具\n\nNode 24。")
	decision := autoProposal(f, other)
	decision["kind"], decision["title"], decision["content"] = "decision", "开发工具", "Node 24。"
	peer := f.propose(decision, "")
	requireMemoryResolution(t, peer, "accepted", "verified_document")
	// 此时当前记忆修订已经变动，必须仍能经保存的历史识别旧条目。
	before := activityEventCount(t, f.documentFixture)
	for i, value := range []string{"改用 PostgreSQL。", "改用 MariaDB。"} {
		doc = f.reviseEvidence(doc, "存储选型："+value)
		unpinned := autoProposal(f, doc)
		unpinned["content"] = value
		requireMemoryResolution(t, f.propose(unpinned, ""), "pending", "conflict")
		in := f.pinnedEvidence(doc, value)
		next := f.propose(in, "")
		requireMemoryResolution(t, next, "accepted", "verified_document")
		if !reflect.DeepEqual(next, f.propose(in, "")) || !reflect.DeepEqual(first, f.propose(initial, "")) {
			t.Fatal("旧请求重放改写了结果")
		}
		q := f.query()
		check := f.list(q, "")
		entries := check["entries"].([]any)
		if len(entries) != 2 || integrationObject(t, entries[0])["content"] != value || integrationObject(t, entries[0])["id"] != next["entryId"] || integrationObject(t, entries[1])["id"] != peer["entryId"] {
			t.Fatalf("同题并存、旧值复活或其他条目被改动：%v", entries)
		}
		q["includeRetired"], q["includeReview"] = true, true
		history := f.list(q, "")["entries"].([]any)
		if len(history) != i+3 || integrationObject(t, history[len(history)-1])["id"] != first["entryId"] {
			t.Fatal("旧身份或历史丢失")
		}
		for _, e := range history {
			entry := integrationObject(t, e)
			want := "retired"
			if entry["id"] == next["entryId"] || entry["id"] == peer["entryId"] {
				want = "active"
			}
			if entry["state"] != want {
				t.Fatalf("替换第%d轮，条目 %v，期望 %s", i+1, entry, want)
			}
		}
		dup := maps.Clone(in)
		dup["requestId"] = newProjectMemoryEntryID()
		requireMemoryResolution(t, f.propose(dup, ""), "ignored", "duplicate")
	}
	if activityEventCount(t, f.documentFixture) != before+4 {
		t.Fatal("两次依据修订和两次原子替换应仅产生四次活动")
	}
	doc = f.reviseEvidence(doc, body)
	requireMemoryResolution(t, f.propose(f.pinnedEvidence(doc, "保留 SQLite。"), ""), "pending", "conflict")
}

func TestProjectMemoryReplaceGuards(t *testing.T) {
	for _, scenario := range []string{"manual", "manuallyEdited", "otherDocument", "stale", "typo", "differentKind", "missingHistory"} {
		t.Run(scenario, func(t *testing.T) {
			f := newMemoryInbox(t, false)
			doc := f.evidence("30-项目/alpha/架构.md", "存储选型：保留 SQLite。")
			if scenario == "manual" {
				draft := f.change("")
				draft["entry"] = map[string]any{"id": memoryFirstID, "kind": "fact", "title": "存储选型", "content": "保留 SQLite。", "source": doc["relativePath"], "state": "active", "evidenceDocumentId": doc["id"], "evidenceRevision": doc["revision"]}
				f.save(draft, "")
			} else {
				f.propose(autoProposal(f, doc), "")
			}
			page := f.list(f.query(), "")
			if scenario == "manuallyEdited" {
				entry := integrationObject(t, page["entries"].([]any)[0])
				entry["content"] = "人工更新的内容。"
				change := f.change(page["revision"])
				change["entry"] = entry
				f.save(change, "")
			}
			if scenario == "missingHistory" {
				f.save(f.change(page["revision"]), "")
				path, err := documentHistoryPath(f.app, f.sourceID, page["documentId"].(string), page["revision"].(string))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if scenario == "otherDocument" {
				doc = f.evidence("30-项目/alpha/新文件.md", "存储选型：另一个来源。")
			}
			updated := f.reviseEvidence(doc, "存储选型：采用新版。")
			in := f.pinnedEvidence(updated, "采用新版。")
			switch scenario {
			case "stale":
				in["evidenceRevision"] = doc["revision"]
			case "typo":
				in["content"] = "错误的摘要。"
			case "differentKind":
				in["kind"] = "decision"
			}
			revision := f.list(f.query(), "")["revision"]
			if got := f.propose(in, ""); got["status"] != "pending" || revision != f.list(f.query(), "")["revision"] {
				t.Fatalf("不应自动覆盖：%v", got)
			}
		})
	}
}

func TestProjectMemoryReplaceConcurrent(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("30-项目/alpha/架构.md", "存储选型：保留 SQLite。")
	f.propose(autoProposal(f, doc), "")
	doc = f.reviseEvidence(doc, "存储选型：采用新版。")
	in := f.pinnedEvidence(doc, "采用新版。")
	other := maps.Clone(in)
	other["requestId"] = newProjectMemoryEntryID()
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan string, 2)
	for _, proposal := range []map[string]any{in, other} {
		caller := integrationBrowser(t, f.server.URL)
		wg.Go(func() {
			<-start
			results <- caller.tool(f.token, "project_memory_propose", map[string]any{"input": proposal}, "")["status"].(string)
		})
	}
	close(start)
	wg.Wait()
	statuses := map[string]int{}
	for range 2 {
		statuses[<-results]++
	}
	if statuses["accepted"] != 1 || statuses["ignored"] != 1 {
		t.Fatalf("并发替换结果异常 %v", statuses)
	}
	if f.list(f.query(), "")["total"] != float64(1) {
		t.Fatal("并发替换后主题应仍然唯一")
	}
}

func TestProjectMemoryReplaceRecovery(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("30-项目/alpha/架构.md", "存储选型：保留 SQLite。")
	original := f.propose(autoProposal(f, doc), "")
	doc = f.reviseEvidence(doc, "存储选型：采用新版。")
	in := f.pinnedEvidence(doc, "采用新版。")
	db := f.app.store.DB
	if _, err := db.Exec("CREATE TRIGGER injected BEFORE UPDATE OF status ON project_memory_candidates BEGIN SELECT RAISE(ABORT,'injected failure'); END"); err != nil {
		t.Fatal(err)
	}
	f.propose(in, "document_index_pending")
	if _, err := db.Exec("DROP TRIGGER injected"); err != nil {
		t.Fatal(err)
	}
	failed := f.propose(in, "")
	requireMemoryResolution(t, failed, "pending", "verification_failed")
	path := f.inbox + "/" + failed["id"].(string)
	f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	if f.list(f.query(), "")["total"] != float64(0) {
		t.Fatal("落盘未确认不能召回任一版本")
	}
	view := f.owner.ok("GET", path, nil)
	if view["recoveryRequired"] != true {
		t.Fatal("丢失待补记状态")
	}
	body := memoryAcceptanceFor(view)
	body["entry"] = view["recoveryEntry"]
	done := f.owner.ok("POST", path+"/review", body)
	requireMemoryResolution(t, done, "accepted", "manual")
	query := f.query()
	query["includeRetired"] = true
	entries := f.list(query, "")["entries"].([]any)
	if len(entries) != 2 || integrationObject(t, entries[1])["state"] != "retired" || integrationObject(t, entries[1])["id"] != original["entryId"] || integrationObject(t, entries[0])["id"] != done["entryId"] {
		t.Fatal("补记不应再次替换或删除历史")
	}
}

func TestProjectMemoryRefreshAndCrossFolder(t *testing.T) {
	f := newMemoryInbox(t, false)
	foreign := f.evidence("30-项目/alpha-test/依据.md", "存储选型：保留 SQLite。")
	requireMemoryResolution(t, f.propose(autoProposal(f, foreign), ""), "pending", "needs_evidence")
	local := f.evidence("30-项目/alpha/依据.md", "存储选型：保留 SQLite。")
	requireMemoryResolution(t, f.propose(autoProposal(f, local), ""), "accepted", "verified_document")
	changed := f.reviseEvidence(local, "# 决定记录\n\n存储选型：保留 SQLite。")
	requireMemoryResolution(t, f.propose(f.pinnedEvidence(changed, "保留 SQLite。"), ""), "accepted", "verified_document")
	changed = f.reviseEvidence(changed, "# 依据修订\n\n存储选型：保留 SQLite。")
	requireMemoryResolution(t, f.propose(f.pinnedEvidence(changed, "保留 SQLite。"), ""), "accepted", "verified_document")
	got := f.list(f.query(), "")
	if got["total"] != float64(1) || integrationObject(t, got["entries"].([]any)[0])["evidenceRevision"] != changed["revision"] {
		t.Fatal("未能绑定新的原件版本")
	}
}

func TestProjectMemoryReplacementMovedSource(t *testing.T) {
	f := newMemoryInbox(t, false)
	original := f.evidence("30-项目/alpha/架构.md", "存储选型：保留 SQLite。")
	first := f.propose(autoProposal(f, original), "")
	requireMemoryResolution(t, first, "accepted", "verified_document")
	path := "/spaces/" + f.shared + "/documents/" + original["id"].(string)
	moved := f.owner.ok("POST", path+"/rename", map[string]any{"expectedRevision": original["revision"], "relativePath": "archive/架构.md"})
	changed := f.reviseEvidence(moved, "存储选型：改用新版。")
	proposal := f.pinnedEvidence(changed, "改用新版。")
	proposal["source"] = original["relativePath"]
	requireMemoryResolution(t, f.propose(proposal, ""), "pending", "conflict")
}

func TestProjectMemoryDiscoveryCannotMissConflicts(t *testing.T) {
	for i, body := range []string{"# [已隐藏]\n\nAPI 版本：二。", "API  版本：二。", "## 最新结论\n\nAPI 版本：二。", "API 版本：二。\n\n附带说明。", "API 版本：二。" + strings.Repeat("\n", 32769), "## API  版本\n\n二。"} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := newMemoryInbox(t, false)
			doc := f.evidence("30-项目/alpha/当前.md", "API 版本：一。")
			f.evidence("30-项目/alpha/另一个来源.md", body)
			in := f.pinnedEvidence(doc, "一。")
			in["title"] = "API 版本"
			if r := f.propose(in, ""); r["status"] != "pending" || f.list(f.query(), "")["total"] != float64(0) {
				t.Fatalf("题名歧义应阻断：%v", r)
			}
		})
	}
}

func TestProjectMemoryDiscoveryUnicode(t *testing.T) {
	f := newMemoryInbox(t, false)
	title := strings.Repeat("中文主题", 30)
	f.evidence("30-项目/alpha/工程.md", title+"：共用已验收环境。")
	in := f.proposal(newProjectMemoryEntryID())
	in["title"], in["content"] = title, "共用已验收环境。"
	requireMemoryResolution(t, f.propose(in, ""), "accepted", "verified_document")
}

func TestProjectMemoryMoveInvalidatesReuse(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("30-项目/alpha/原件.md", "存储选型：保留 SQLite。\n\n服务端口：8080。")
	requireMemoryResolution(t, f.propose(autoProposal(f, doc), ""), "accepted", "verified_document")
	path := "/spaces/" + f.shared + "/documents/" + doc["id"].(string)
	f.owner.ok("POST", path+"/rename", map[string]any{"expectedRevision": doc["revision"], "relativePath": "archive/架构.md"})
	if f.list(f.query(), "")["total"] != float64(0) {
		t.Fatal("移出的原件仍在默认检索中")
	}
	requireMemoryResolution(t, f.propose(autoProposal(f, doc), ""), "pending", "evidence_changed")
	in := f.proposal(newProjectMemoryEntryID())
	in["title"], in["content"] = "服务端口", "8080。"
	requireMemoryResolution(t, f.propose(in, ""), "pending", "needs_evidence")
}

func TestProjectMemoryRejectRestoredEvidence(t *testing.T) {
	t.Run("restore", func(t *testing.T) { testProjectMemoryPriorRevision(t, true) })
	t.Run("update", func(t *testing.T) { testProjectMemoryPriorRevision(t, false) })
}

func testProjectMemoryPriorRevision(t *testing.T, restored bool) {
	f := newMemoryInbox(t, false)
	original := f.evidence("30-项目/alpha/架构.md", "存储选型：保留 SQLite。")
	current := f.reviseEvidence(original, "存储选型：启用新版。")
	first := f.propose(f.pinnedEvidence(current, "启用新版。"), "")
	requireMemoryResolution(t, first, "accepted", "verified_document")
	q := f.query()
	q["includeRetired"], q["includeReview"] = true, true
	before := f.list(q, "")
	// 第一个版本从未写入记忆，回退只能由原件的活动记录证明。
	path := "/spaces/" + f.shared + "/documents/" + original["id"].(string)
	var restore map[string]any
	if restored {
		restore = f.owner.ok("POST", path+"/restore", map[string]any{"revision": original["revision"], "expectedRevision": current["revision"]})
	} else {
		restore = f.reviseEvidence(current, "存储选型：保留 SQLite。")
	}
	proposal := f.propose(f.pinnedEvidence(restore, "保留 SQLite。"), "")
	requireMemoryResolution(t, proposal, "pending", "conflict")
	after := f.list(q, "")
	if before["revision"] != after["revision"] || !reflect.DeepEqual(before["entries"], after["entries"]) || f.list(f.query(), "")["total"] != float64(0) {
		t.Fatal("回退不应更新记忆或让失效的旧结论继续可见")
	}
}

func TestProjectMemoryCaseFoldedFolderConflict(t *testing.T) {
	for _, val := range [][2]string{{"équipe", "Équipe"}, {"winning", "WİNNİNG"}, {"mywork", "myworK"}} {
		t.Run(val[0], func(t *testing.T) { testProjectMemoryCaseFoldedFolderConflict(t, val[0], val[1]) })
	}
}

func testProjectMemoryCaseFoldedFolderConflict(t *testing.T, folder, alias string) {
	f := newMemoryInbox(t, false)
	a := f.evidence("30-项目/"+folder+"/A.md", "存储选型：保留 SQLite。")
	f.evidence("30-项目/"+alias+"/B.md", "存储选型：启用新版。")
	in := f.pinnedEvidence(a, "保留 SQLite。")
	in["projectId"], in["projectName"] = memoryFolderKey(folder), folder
	requireMemoryResolution(t, f.propose(in, ""), "pending", "conflict")
	f.findEvidence(t, alias, "SQLite", "ambiguous")
}

func TestProjectMemoryUnicodeQuery(t *testing.T) {
	f := newMemoryInbox(t, false)
	f.evidence("30-项目/alpha/A.md", "Équipe：保留 SQLite。")
	for _, q := range []string{"Équipe", "équipe"} {
		if items := f.findEvidence(t, "alpha", q, "matched"); len(items) != 1 || integrationObject(t, items[0])["title"] != "Équipe" {
			t.Fatal("非 ASCII 查询不能丢失已核对陈述")
		}
	}
}

func TestProjectMemoryUnicodeTopicConflict(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("30-项目/alpha/A.md", "Link：保留 SQLite。")
	f.evidence("30-项目/alpha/B.md", "LİnK：启用新版。")
	in := f.pinnedEvidence(doc, "保留 SQLite。")
	in["title"] = "Link"
	requireMemoryResolution(t, f.propose(in, ""), "pending", "conflict")
}

func TestProjectMemoryUnicodeFolderUpdate(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("30-项目/中文资料/架构.md", "存储选型：保留 SQLite。")
	initial := autoProposal(f, doc)
	initial["projectId"], initial["projectName"] = memoryFolderKey("中文资料"), "中文资料"
	requireMemoryResolution(t, f.propose(initial, ""), "accepted", "verified_document")
	changed := f.reviseEvidence(doc, "存储选型：新版。")
	update := f.pinnedEvidence(changed, "新版。")
	update["projectId"] = initial["projectId"]
	delete(update, "projectName")
	requireMemoryResolution(t, f.propose(update, ""), "accepted", "verified_document")
}
