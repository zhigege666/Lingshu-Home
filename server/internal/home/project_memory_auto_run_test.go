package home

import (
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestProjectMemoryAutoRunReceipt(t *testing.T) {
	f := newMemoryInbox(t, false)
	trusted, _ := f.issuer.token(f.shared, "", "documents:read", "documents:propose", "documents:attest")
	all := f.issuer.object("POST", "/api/v1/integrations/tokens", map[string]any{"name": "All business actions", "spaceId": f.shared, "permissionMode": "all", "expiresAt": nil}, 201, "")["token"].(string)
	stamp := time.Now().UTC().Add(-time.Minute).Format("2006-01-02T15:04:05.000Z")
	run := map[string]any{"runId": memoryFirstID, "provider": "codex", "completedAt": stamp, "projectRevision": 7}
	in := f.query()
	in["requestId"], in["runReceipt"] = memorySecondID, run
	send := func(token string, input map[string]any, code string) map[string]any {
		t.Helper()
		return f.agent.tool(token, "project_memory_propose", map[string]any{"input": input}, code)
	}
	for _, token := range []string{f.reader, f.writer, f.token, all} {
		send(token, in, "forbidden")
	}
	for key, value := range map[string]any{"kind": "fact", "title": "已验收", "content": "伪造正文", "source": "AgentOS", "evidenceDocumentId": "", "evidenceRevision": "", "reviewOn": ""} {
		bad := maps.Clone(in)
		bad[key] = value
		send(trusted, bad, "validation_error")
	}
	for _, patch := range []map[string]any{
		{"runId": strings.ToUpper(memoryFirstID)}, {"provider": "other"}, {"completedAt": "2026-01-01T00:00:00Z"},
		{"completedAt": "2026-01-01T00:00:00.000+00:00"}, {"completedAt": "2999-01-01T00:00:00.000Z"},
		{"projectRevision": 0}, {"projectRevision": 1.5}, {"projectRevision": float64(9007199254740992)}, {"summary": "伪造结论"},
	} {
		bad := maps.Clone(in)
		receipt := maps.Clone(run)
		maps.Copy(receipt, patch)
		bad["runReceipt"] = receipt
		send(trusted, bad, "validation_error")
	}
	if f.owner.ok("GET", f.inbox, nil)["total"] != float64(0) || f.list(f.query(), "")["revision"] != "" {
		t.Fatal("伪造、混合权限或格式错误的运行回执不得进入候选表和正式原件")
	}
	accepted := send(trusted, in, "")
	requireMemoryResolution(t, accepted, "accepted", "verified_run")
	if !reflect.DeepEqual(accepted, send(trusted, in, "")) {
		t.Fatal("运行回执重试未返回相同结果")
	}
	model := f.proposal(memorySecondID)
	model["title"] = "会话 " + memoryFirstID + " 收到 codex 回复"
	model["content"] = "回复时间 " + stamp + "，项目修订 7。"
	model["source"] = "AgentOS"
	delete(model, "projectName")
	send(f.token, model, "conflict")
	forged := maps.Clone(in)
	forged["runReceipt"] = maps.Clone(run)
	forged["runReceipt"].(map[string]any)["provider"] = "agy"
	send(trusted, forged, "conflict")
	listed := f.list(f.query(), "")
	entry := integrationObject(t, listed["entries"].([]any)[0])
	if listed["total"] != float64(1) || entry["title"] != model["title"] || entry["content"] != model["content"] || entry["source"] != "AgentOS" || entry["kind"] != "fact" || len(entry) != 6 {
		t.Fatalf("运行回执应只生成固定的回复事实，得到 %v", entry)
	}
	run["provider"], run["runId"], in["requestId"] = "agy", newProjectMemoryEntryID(), newProjectMemoryEntryID()
	requireMemoryResolution(t, send(trusted, in, ""), "accepted", "verified_run")
	if got := f.list(f.query(), ""); got["total"] != float64(2) {
		t.Fatal("独立的 agy 回复没有单独保存")
	}
}

func TestProjectMemoryAutoReviewFields(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("work/decision.md", "存储选型：保留 SQLite。")
	for i, clear := range []bool{false, true} {
		in := autoProposal(f, doc)
		in["kind"], in["evidenceDocumentId"], in["evidenceRevision"], in["reviewOn"] = "question", doc["id"], doc["revision"], "2099-01-02"
		if clear {
			in["title"] = "第二个问题"
		}
		got := f.propose(in, "")
		requireMemoryResolution(t, got, "pending", "question")
		path := f.inbox + "/" + got["id"].(string)
		view := f.owner.ok("GET", path, nil)
		candidate := integrationObject(t, view["candidate"])
		if candidate["evidenceDocumentId"] != doc["id"] || candidate["evidenceRevision"] != doc["revision"] || candidate["reviewOn"] != in["reviewOn"] {
			t.Fatal("例外未保留核对依据")
		}
		body := memoryAcceptanceFor(view)
		draft := body["entry"].(map[string]any)
		draft["evidenceDocumentId"] = ""
		statusWant(t, f.owner, 400, "POST", path+"/review", body)
		delete(draft, "evidenceDocumentId")
		if clear {
			draft["title"] = "第二条"
			draft["evidenceDocumentId"], draft["evidenceRevision"], draft["reviewOn"] = "", "", ""
		}
		result := f.owner.ok("POST", path+"/review", body)
		requireMemoryResolution(t, result, "accepted", "manual")
		current := f.list(f.query(), "")
		entry := integrationObject(t, current["entries"].([]any)[0])
		if current["total"] != float64(i+1) || entry["id"] != result["entryId"] {
			t.Fatal("人工接受详情不匹配")
		}
		for _, key := range []string{"evidenceDocumentId", "evidenceRevision", "reviewOn"} {
			if clear && entry[key] != nil || !clear && entry[key] != in[key] {
				t.Fatalf("人工审核字段 %s 未正确清除或保留", key)
			}
		}
	}
}

func TestProjectMemoryAutoIndexFailure(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("design.md", "存储选型：保留 SQLite。")
	in := autoProposal(f, doc)
	db := f.app.store.DB
	if _, err := db.Exec("CREATE TRIGGER fail_auto BEFORE UPDATE OF status ON project_memory_candidates BEGIN SELECT RAISE(ABORT,'injected auto failure'); END"); err != nil {
		t.Fatal(err)
	}
	if failed := f.propose(in, "document_index_pending"); failed["httpStatus"] != float64(503) {
		t.Fatal("写盘后的索引失败必须可区分")
	}
	if _, err := db.Exec("DROP TRIGGER fail_auto"); err != nil {
		t.Fatal(err)
	}
	replay := f.propose(in, "")
	requireMemoryResolution(t, replay, "pending", "verification_failed")
	path := f.inbox + "/" + replay["id"].(string)
	view := f.owner.ok("GET", path, nil)
	if view["recoveryRequired"] != true || view["documentError"] != "project_memory_unindexed" || view["readOnly"] != true {
		t.Fatal("自动首次保存失败后不可盲目重投")
	}
	statusWant(t, f.owner, 409, "POST", path+"/review", map[string]any{"action": "ignore"})
	f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	// 扫描后已能看见原件，但尚未完成审核事务。不能把悬挂的 UUID 当作正式重复记录。
	other := f.propose(autoProposal(f, doc), "")
	requireMemoryResolution(t, other, "pending", "verification_failed")
	otherPath := f.inbox + "/" + other["id"].(string)
	otherView := f.owner.ok("GET", otherPath, nil)
	if otherView["readOnly"] != true || otherView["documentError"] != "project_memory_recovery_required" || otherView["recoveryEntry"] != nil || len(otherView["entries"].([]any)) != 0 {
		t.Fatal("另一候选不得把待补记原文当作正式依据，也不能获得其恢复草稿")
	}
	view = f.owner.ok("GET", path, nil)
	saved := integrationObject(t, view["recoveryEntry"])
	if saved["evidenceDocumentId"] != doc["id"] || saved["evidenceRevision"] != doc["revision"] {
		t.Fatal("补记必须带入服务端通过路径核对的真实关联")
	}
	body := memoryAcceptanceFor(view)
	body["entry"] = saved
	confirmed := f.owner.ok("POST", path+"/review", body)
	requireMemoryResolution(t, confirmed, "accepted", "manual")
	if confirmed["revision"] != view["revision"] || f.list(f.query(), "")["total"] != float64(1) {
		t.Fatal("补记不应追加或更改原文")
	}
	otherView = f.owner.ok("GET", otherPath, nil)
	if otherView["readOnly"] != false || otherView["documentError"] != nil || len(otherView["entries"].([]any)) != 1 {
		t.Fatal("补记后其他候选应可重新核对已确认的记录")
	}
}

func TestProjectMemoryAutoExistingState(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("source.md", "存储选型：保留 SQLite。")
	for _, tc := range []struct{ project, reason string }{{"retired", "conflict"}, {"expired", "expired"}, {"active", "duplicate"}} {
		in := autoProposal(f, doc)
		in["projectId"] = tc.project
		save := f.change("")
		save["projectId"] = tc.project
		entry := save["entry"].(map[string]any)
		entry["kind"], entry["title"], entry["content"] = in["kind"], in["title"], in["content"]
		switch tc.project {
		case "expired":
			entry["reviewOn"] = "2000-01-01"
		case "retired":
			entry["state"] = "retired"
		}
		first := f.save(save, "")
		status := "pending"
		if tc.reason == "duplicate" {
			status = "ignored"
		}
		requireMemoryResolution(t, f.propose(in, ""), status, tc.reason)
		if result := f.list(map[string]any{"projectId": tc.project, "sourceId": f.sourceID}, ""); result["revision"] != first["revision"] {
			t.Fatal("自动核对不应改写或复活已有记录")
		}
	}
}

func TestProjectMemoryAutoEvidenceIsolation(t *testing.T) {
	f := newMemoryInbox(t, false)
	a := f.source(t, f.personal, "personal", true, map[string]string{"notes.md": "存储选型：保留 SQLite。"})
	b := f.source(t, f.shared, "other", true, map[string]string{"notes.md": "存储选型：保留 SQLite。"})
	for _, source := range []map[string]any{a, b} {
		doc := documentByPath(t, f.owner, source["spaceId"].(string), "notes.md")
		in := autoProposal(f, doc)
		in["evidenceDocumentId"], in["evidenceRevision"] = doc["id"], doc["revision"]
		requireMemoryResolution(t, f.propose(in, ""), "pending", "evidence_changed")
	}
	doc := f.evidence("ProjectMemory/unrelated.md", "存储选型：保留 SQLite。")
	in := autoProposal(f, doc)
	in["evidenceDocumentId"], in["evidenceRevision"] = doc["id"], doc["revision"]
	requireMemoryResolution(t, f.propose(in, ""), "pending", "evidence_changed")
	if f.list(f.query(), "")["revision"] != "" {
		t.Fatal("跨源、跨空间或记忆自证不得进入正式文档")
	}
}

func TestProjectMemoryAutoReviewedQuestion(t *testing.T) {
	f := newMemoryInbox(t, false)
	in := f.proposal(memoryFirstID)
	in["kind"], in["title"], in["content"] = "question", "存储问题", "是否保留原索引？"
	pending := f.propose(in, "")
	requireMemoryResolution(t, pending, "pending", "question")
	body := memoryAcceptance("")
	body["entry"] = map[string]any{"kind": in["kind"], "title": in["title"], "content": in["content"], "source": in["source"]}
	f.owner.ok("POST", f.inbox+"/"+pending["id"].(string)+"/review", body)
	in["requestId"] = memorySecondID
	requireMemoryResolution(t, f.propose(in, ""), "ignored", "duplicate")
	if got := f.owner.ok("GET", f.inbox, nil); got["pendingCount"] != float64(0) {
		t.Fatal("已确认问题的重复建议不应新增待办")
	}
}

func TestProjectMemoryAutoUniqueEvidence(t *testing.T) {
	f := newMemoryInbox(t, false)
	doc := f.evidence("known.md", "存储选型：保留 SQLite。\n\n数据格式：JSON。\n\n缓存周期：一天。\n\n版本：第二版。")
	first := autoProposal(f, doc)
	first["source"] = "AI 声称所有任务已经通过"
	first["evidenceDocumentId"], first["evidenceRevision"] = doc["id"], doc["revision"]
	requireMemoryResolution(t, f.propose(first, ""), "accepted", "verified_document")
	second := autoProposal(f, doc)
	second["source"], second["title"], second["content"] = "评审记录", "数据格式", "JSON。"
	requireMemoryResolution(t, f.propose(second, ""), "accepted", "verified_document")
	for _, row := range f.list(f.query(), "")["entries"].([]any) {
		e := integrationObject(t, row)
		if e["source"] != "known.md" || e["evidenceDocumentId"] != doc["id"] || e["evidenceRevision"] != doc["revision"] {
			t.Fatal("自动写入只能使用核实后的原件路径、ID 和版本")
		}
	}
	third := autoProposal(f, doc)
	third["title"], third["content"], third["source"] = "缓存周期", "一天。", "../known.md"
	requireMemoryResolution(t, f.propose(third, ""), "pending", "needs_evidence")
	third["source"], third["requestId"] = "资料", newProjectMemoryEntryID()
	requireMemoryResolution(t, f.propose(third, ""), "accepted", "verified_document")
	other := f.evidence("other.md", "位置：上海。")
	add := autoProposal(f, other)
	add["title"], add["content"] = "位置", "上海。"
	requireMemoryResolution(t, f.propose(add, ""), "accepted", "verified_document")
	last := autoProposal(f, doc)
	last["title"], last["content"], last["source"] = "版本", "第二版。", "资料"
	requireMemoryResolution(t, f.propose(last, ""), "pending", "needs_evidence")
}
