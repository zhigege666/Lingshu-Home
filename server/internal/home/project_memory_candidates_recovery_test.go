package home

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProjectMemoryCandidateRecovery(t *testing.T) {
	f := newMemoryInbox(t, false)
	file := filepath.Join(f.root, "notes", memoryPath)
	source := "/spaces/" + f.shared + "/document-sources/" + f.sourceID
	ignore := map[string]any{"action": "ignore"}
	var prior map[string]any
	for i, id := range []string{memoryFirstID, memorySecondID} {
		in := f.proposal(id)
		path := f.inbox + "/" + f.propose(in, "")["id"].(string)
		preview := f.owner.ok("GET", path, nil)
		body := memoryAcceptanceFor(preview)
		// 首建让审核回执事务失败，追加让索引失败。两者都必须保留待审状态和磁盘原件。
		target := "status ON project_memory_candidates"
		if i == 1 {
			target = "revision ON documents"
		}
		before := activityEventCount(t, f.documentFixture)
		db := f.app.store.DB
		if _, err := db.Exec("CREATE TRIGGER fail_candidate BEFORE UPDATE OF " + target + " BEGIN SELECT RAISE(ABORT,'injected failure'); END"); err != nil {
			t.Fatal(err)
		}
		failed := statusWant(t, f.owner, 503, "POST", path+"/review", body)
		if _, err := db.Exec("DROP TRIGGER fail_candidate"); err != nil {
			t.Fatal(err)
		}
		if failed["code"] != "document_index_pending" || activityEventCount(t, f.documentFixture) != before || f.propose(in, "")["status"] != "pending" {
			t.Fatal("文件已写入、数据库回滚后必须明确返回不确定结果，不能误记正式活动或审核通过")
		}
		original, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		got, err := parseProjectMemory("alpha", string(original))
		if err != nil || len(got.Entries) != i+1 {
			t.Fatal("文件未按预期落盘")
		}
		statusWant(t, f.owner, 409, "POST", path+"/review", ignore)
		statusWant(t, f.owner, 409, "POST", path+"/review", body)
		if i == 0 {
			view := f.owner.ok("GET", path, nil)
			if view["recoveryRequired"] != true || view["recoveryEntry"] != nil || view["documentError"] != "project_memory_unindexed" || view["readOnly"] != true || view["documentId"] != "" || view["revision"] != documentHash(original) {
				t.Fatal("已写入未索引的原件不能当作首次创建")
			}
			f.owner.ok("POST", source+"/scan", map[string]any{})
		} else if got.Entries[1].ID != prior["entryId"] {
			t.Fatal("追加改写了原条目")
		}
		// 原件随后被手动修改时，即便校验已失败，也不能把含预留 UUID 的候选忽略。
		if err := os.WriteFile(file, append(original, '!'), 0600); err != nil {
			t.Fatal(err)
		}
		statusWant(t, f.owner, 409, "POST", path+"/review", ignore)
		if broken := f.owner.ok("GET", path, nil); broken["recoveryRequired"] != true || broken["recoveryEntry"] != nil || broken["documentError"] != "project_memory_format" || broken["readOnly"] != true {
			t.Fatal("格式损坏时不能隐藏补记提示或推测原件条目")
		}
		if err := os.WriteFile(file, original, 0600); err != nil {
			t.Fatal(err)
		}
		view := f.owner.ok("GET", path, nil)
		if view["recoveryRequired"] != true || view["readOnly"] != false || !reflect.DeepEqual(view["recoveryEntry"], body["entry"]) {
			t.Fatal("重新打开应精确恢复已写入的四项人工内容")
		}
		// 两次保存使用同一标题。已确认的旧条目必须保留，未补记的 UUID 仅能出现在恢复草稿中。
		for _, readOnly := range []bool{true, false} {
			if _, err := db.Exec("UPDATE document_sources SET read_only=? WHERE id=?", readOnly, f.sourceID); err != nil {
				t.Fatal(err)
			}
			preview := f.owner.ok("GET", path, nil)
			formal := preview["entries"].([]any)
			if preview["readOnly"] != readOnly || !reflect.DeepEqual(preview["recoveryEntry"], body["entry"]) ||
				len(formal) != i || i > 0 && integrationObject(t, formal[0])["id"] != prior["entryId"] {
				t.Fatal("恢复草稿不得混入正式比较条目，也不得隐藏另一条同题正式记忆")
			}
		}
		wrong := memoryAcceptanceFor(view)
		wrong["entry"].(map[string]any)["title"] = "不同的内容"
		statusWant(t, f.owner, 409, "POST", path+"/review", wrong)
		statusWant(t, f.owner, 409, "POST", path+"/review", ignore)
		prior = f.owner.ok("POST", path+"/review", memoryAcceptanceFor(view))
		if done := f.owner.ok("GET", path, nil); done["recoveryRequired"] != nil || done["recoveryEntry"] != nil || len(done["entries"].([]any)) != i+1 {
			t.Fatal("已接受后不应再返回恢复信息")
		}
		// 列表回读会直接检查磁盘，另查数据库才能证明首建重扫和追加补记都修复了工作索引。
		var revision, indexed string
		query := f.app.store.Query("SELECT revision,search_text FROM documents WHERE space_id=? AND source_id=? AND id=? AND relative_path=?")
		if err := db.QueryRowContext(t.Context(), query, f.shared, f.sourceID, prior["documentId"], memoryPath).Scan(&revision, &indexed); err != nil {
			t.Fatal(err)
		}
		if revision != documentHash(original) || indexed != string(original) {
			t.Fatalf("第 %d 次补记后索引修订或正文没有恢复到实际落盘内容", i+1)
		}
		current := f.list(f.query(), "")
		if prior["status"] != "accepted" || prior["entryId"] != got.Entries[0].ID || prior["revision"] != documentHash(original) || current["revision"] != prior["revision"] || current["total"] != float64(i+1) {
			t.Fatal("重读后仅能补记完全相同的条目，不得覆盖或重复追加")
		}
	}
}

func TestProjectMemoryCandidateDocumentIdentity(t *testing.T) {
	f := newMemoryInbox(t, false)
	create := f.change("")
	create["expectedDocumentId"] = newID()
	f.save(create, "validation_error")
	create["expectedDocumentId"] = ""
	first := f.save(create, "")
	path := f.inbox + "/" + f.propose(f.proposal(memoryFirstID), "")["id"].(string)
	preview := f.owner.ok("GET", path, nil)
	documents := "/spaces/" + f.shared + "/documents"
	old := documents + "/" + first["documentId"].(string)
	content := f.owner.ok("GET", old, nil)["content"]
	f.owner.ok("POST", old+"/rename", map[string]any{"relativePath": "moved.md", "expectedRevision": first["revision"]})
	replacement := f.owner.ok("POST", documents, map[string]any{"sourceId": f.sourceID, "relativePath": memoryPath, "content": content})
	if replacement["revision"] != first["revision"] || replacement["id"] == first["documentId"] {
		t.Fatal("测试未构造同修订的新文档")
	}
	// 普通保存也要以相同的 ID/修订组合保护浏览器编辑器和已升级的 MCP 调用方。
	savePath := "/spaces/" + f.shared + "/project-memory"
	edit := f.change(first["revision"])
	edit["entry"].(map[string]any)["title"] = "不应覆盖替代文档"
	for _, bad := range []any{nil, "", 42, "bad-id"} {
		edit["expectedDocumentId"] = bad
		f.save(edit, "validation_error")
		statusWant(t, f.owner, 400, "POST", savePath, edit)
	}
	edit["expectedDocumentId"] = first["documentId"]
	f.save(edit, "conflict")
	statusWant(t, f.owner, 409, "POST", savePath, edit)
	if f.owner.ok("GET", documentURL(f.shared, replacement), nil)["content"] != content {
		t.Fatal("直接保存覆盖了替代文档")
	}
	statusWant(t, f.owner, 400, "POST", path+"/review", memoryAcceptance(first["revision"]))
	statusWant(t, f.owner, 409, "POST", path+"/review", memoryAcceptanceFor(preview))
	current := f.owner.ok("GET", path, nil)
	if current["documentId"] != replacement["id"] || current["revision"] != first["revision"] || integrationObject(t, current["candidate"])["status"] != "pending" {
		t.Fatal("已预览的文档被替换后，未重新确认不得写入")
	}
	done := f.owner.ok("POST", path+"/review", memoryAcceptanceFor(current))
	if done["documentId"] != replacement["id"] {
		t.Fatal("重新预览未绑定新文档")
	}
	edit["expectedDocumentId"], edit["expectedRevision"] = replacement["id"], done["revision"]
	edit["entry"].(map[string]any)["title"] = "已重读文档"
	saved := f.save(edit, "")
	statusWant(t, f.owner, 409, "POST", savePath, edit)
	edit["expectedRevision"] = saved["revision"]
	if last := f.owner.ok("POST", savePath, edit); last["documentId"] != replacement["id"] || last["revision"] != saved["revision"] {
		t.Fatal("相同文档的 HTTP 与 MCP 修订未对齐")
	}
}

func TestProjectMemoryCandidateOrdinaryMarkdown(t *testing.T) {
	f := newMemoryInbox(t, false)
	docs := "/spaces/" + f.shared + "/documents"
	doc := f.owner.ok("POST", docs, map[string]any{"sourceId": f.sourceID, "relativePath": memoryPath, "content": "# 人工维护的文档"})
	path := f.inbox + "/" + f.propose(f.proposal(memoryFirstID), "")["id"].(string)
	view := f.owner.ok("GET", path, nil)
	if view["documentError"] != "project_memory_format" || view["readOnly"] != true || view["documentId"] != doc["id"] || len(view["entries"].([]any)) != 0 || view["candidate"] == nil {
		t.Fatal("手写文档应允许查看候选，不能当成空的记忆文档")
	}
	statusWant(t, f.owner, 409, "POST", path+"/review", memoryAcceptanceFor(view))
	result := f.owner.ok("POST", path+"/review", map[string]any{"action": "ignore"})
	if result["status"] != "ignored" || f.owner.ok("GET", documentURL(f.shared, doc), nil)["content"] != doc["content"] {
		t.Fatal("无法接受的候选可以安全忽略，不得改动已有普通 Markdown")
	}
}

func TestProjectMemoryCandidateSourceSearch(t *testing.T) {
	c := projectMemoryCandidate{ID: "abcdef0123456789abcdef0123456789",
		projectMemoryProposal: projectMemoryProposal{SourceID: "ffff1234ffff1234ffff1234ffff1234", ProjectID: "alpha"},
		SourceName:            "Notes",
	}
	if c.matches(c.ID[:7], "") || !c.matches(c.ID[:8], "") || !c.matches(c.ID, "") || c.matches(c.ID[1:10], "") {
		t.Fatal("候选 ID 仅支持至少 8 位的前缀或完整匹配")
	}
	if c.matches("f", "") || c.matches("ffff1234", "") || !c.matches(c.SourceID, "") || !c.matches("ote", "") || !c.matches("lph", "") {
		t.Fatal("来源 ID 应完整匹配，来源名称与项目键仍支持子串搜索")
	}
}

func TestProjectMemoryCandidateSourceLifecycle(t *testing.T) {
	f := newMemoryInbox(t, false)
	in := f.proposal(memoryFirstID)
	old := f.inbox + "/" + f.propose(in, "")["id"].(string)
	second := f.inbox + "/" + f.propose(f.proposal(memorySecondID), "")["id"].(string)
	moduleTestUpdate(t, f.owner, map[string]any{"documents": false})
	moduleTestDisabled(t, statusWant(t, f.owner, 403, "GET", f.inbox, nil), "documents")
	moduleTestDisabled(t, statusWant(t, f.owner, 403, "POST", old+"/review", memoryAcceptance("")), "documents")
	f.propose(in, "module_disabled")
	moduleTestUpdate(t, f.owner, map[string]any{"documents": true})
	sources := "/spaces/" + f.shared + "/document-sources"
	initial := integrationObject(t, f.owner.ok("GET", sources, nil)["items"].([]any)[0])
	src := sources + "/" + f.sourceID
	readOnly := f.owner.ok("PUT", src, map[string]any{"name": "notes", "readOnly": true, "expectedRevision": initial["revision"]})
	if f.owner.ok("GET", old, nil)["readOnly"] != true {
		t.Fatal("候选详情必须体现最新只读状态")
	}
	statusWant(t, f.owner, 403, "POST", old+"/review", memoryAcceptance(""))
	f.owner.ok("POST", second+"/review", map[string]any{"action": "ignore"})
	statusWant(t, f.owner, 204, "DELETE", src+"?expectedRevision="+readOnly["revision"].(string), nil)
	statusWant(t, f.owner, 404, "GET", old, nil)
	statusWant(t, f.owner, 404, "POST", old+"/review", map[string]any{"action": "ignore"})
	if page := f.owner.ok("GET", f.inbox, nil); page["total"] != float64(0) || page["pendingCount"] != float64(0) {
		t.Fatal("解绑后仍可读取候选或计数")
	}
	f.propose(in, "not_found")
	other := maps.Clone(in)
	other["sourceId"] = f.source(t, f.shared, "alternative", false, nil)["id"]
	if response := f.propose(other, "conflict"); response["httpStatus"] != float64(409) || response["id"] != nil || response["sourceId"] != nil {
		t.Fatal("解绑后同空间其他源复用请求 ID 必须返回冲突，且不能泄漏旧候选")
	}
}

func TestProjectMemoryCandidateUnavailableFile(t *testing.T) {
	f := newMemoryInbox(t, false)
	f.save(f.change(""), "")
	in := f.proposal(memoryFirstID)
	path := f.inbox + "/" + f.propose(in, "")["id"].(string)
	preview := f.owner.ok("GET", path, nil)
	root := filepath.Join(f.root, "notes")
	file := filepath.Join(root, memoryPath)
	if err := os.Rename(file, file+".away"); err != nil {
		t.Fatal(err)
	}
	ignore := map[string]any{"action": "ignore"}
	statusWant(t, f.owner, 409, "POST", path+"/review", ignore)
	statusWant(t, f.owner, 409, "POST", path+"/review", memoryAcceptanceFor(preview))
	if err := os.Rename(root, root+".away"); err != nil {
		t.Fatal(err)
	}
	f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	f.propose(f.proposal(memorySecondID), "document_source_unavailable")
	statusWant(t, f.owner, 503, "POST", path+"/review", ignore)
	statusWant(t, f.owner, 503, "POST", path+"/review", memoryAcceptanceFor(preview))
	if page := f.owner.ok("GET", f.inbox, nil); page["pendingCount"] != float64(1) {
		t.Fatal("无法检查原件时必须保留待审状态")
	}
}

// 重扫后移开原件，用户便可忽略已不在项目中的建议。原件再被还原时，不能把该 UUID 当成已接受。
func TestProjectMemoryCandidateIgnoredRecovery(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("storage.md", "数据格式：JSON。\n\n存储选型：保留 SQLite。")
	confirmed := autoProposal(f, doc)
	confirmed["title"], confirmed["content"] = "数据格式", "JSON。"
	formal := f.propose(confirmed, "")
	requireMemoryResolution(t, formal, "accepted", "verified_document")
	confirmed["requestId"] = newProjectMemoryEntryID()
	requireMemoryResolution(t, f.propose(confirmed, ""), "ignored", "duplicate")

	in := autoProposal(f, doc)
	db := f.app.store.DB
	if _, err := db.Exec("CREATE TRIGGER fail_ignored_recovery BEFORE UPDATE OF revision ON documents BEGIN SELECT RAISE(ABORT,'simulated index failure'); END"); err != nil {
		t.Fatal(err)
	}
	f.propose(in, "document_index_pending")
	if _, err := db.Exec("DROP TRIGGER fail_ignored_recovery"); err != nil {
		t.Fatal(err)
	}
	failed := f.propose(in, "")
	requireMemoryResolution(t, failed, "pending", "verification_failed")
	path := f.inbox + "/" + failed["id"].(string)
	base := "/spaces/" + f.shared
	f.owner.ok("POST", base+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	query := f.query()
	query["includeReview"] = true
	before := f.list(query, "")
	reserved := integrationObject(t, before["entries"].([]any)[0])["id"].(string)
	if before["total"] != float64(2) || reserved == formal["entryId"] {
		t.Fatal("未构造出一条正式记忆和一条待补记记忆")
	}
	rename := base + "/documents/" + before["documentId"].(string) + "/rename"
	moved := f.owner.ok("POST", rename, map[string]any{"relativePath": "held.md", "expectedRevision": before["revision"]})
	ignored := f.owner.ok("POST", path+"/review", map[string]any{"action": "ignore"})
	requireMemoryResolution(t, ignored, "ignored", "manual")
	f.owner.ok("POST", rename, map[string]any{"relativePath": memoryPath, "expectedRevision": moved["revision"]})

	current := f.list(f.query(), "")
	if current["total"] != float64(1) || integrationObject(t, current["entries"].([]any)[0])["id"] != formal["entryId"] {
		t.Fatal("还原的未补记记录进入了默认检索，或正常去重隐藏了已确认记录")
	}
	review := f.list(query, "")
	check := integrationObject(t, integrationObject(t, review["checks"])[reserved])
	if !reflect.DeepEqual(check["issues"], []any{"pending_recovery"}) {
		t.Fatal("还原的预留 UUID 未保持未确认标记")
	}
	links := f.owner.ok("GET", base+"/project-memory/links?documentId="+doc["id"].(string), nil)
	if links["total"] != float64(1) || integrationObject(t, links["items"].([]any)[0])["entryId"] != formal["entryId"] {
		t.Fatal("已忽略的未补记条目进入了正式回链")
	}
	view := f.owner.ok("GET", path, nil)
	if len(view["entries"].([]any)) != 1 || view["recoveryEntry"] != nil || view["recoveryRequired"] != nil {
		t.Fatal("已忽略条目不得成为候选对照依据或重新打开补记")
	}
	requireMemoryResolution(t, f.propose(in, ""), "ignored", "manual")
	requireMemoryResolution(t, f.propose(autoProposal(f, doc), ""), "pending", "verification_failed")
}
