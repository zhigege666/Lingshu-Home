package home

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectMemoryLinks(t *testing.T) {
	testProjectMemoryLinks(t, newMemoryFixture(t))
}

func TestProjectMemoryLinksPostgres(t *testing.T) {
	isolateDocumentPostgres(t)
	testProjectMemoryLinks(t, memoryFixtureFor(t, true))
}

func testProjectMemoryLinks(t *testing.T, f *memoryFixture) {
	t.Helper()
	base := "/spaces/" + f.shared
	create := func(path, body string) map[string]any {
		return f.owner.ok("POST", base+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": path, "content": body})
	}
	evidence := create("evidence.md", "# 工作依据\n事实说明")
	id := evidence["id"].(string)
	url := base + "/project-memory/links?documentId="
	read := func(query string) map[string]any { return f.owner.ok("GET", url+id+query, nil) }
	if got := read(""); !reflect.DeepEqual(got, map[string]any{"items": []any{}, "total": float64(0), "nextOffset": nil}) {
		t.Fatalf("没有关联的普通文档应有空回链，得到 %v", got)
	}
	entry := projectMemoryEntry{ID: memoryFirstID, Title: "现行决定", Content: "项目事实", State: "active", Kind: "decision", Source: "原始文档",
		EvidenceDocumentID: id, EvidenceRevision: evidence["revision"].(string)}
	retired := entry
	retired.ID, retired.State, retired.Title = memorySecondID, "retired", "旧决定"
	quoted := projectMemoryEntry{ID: "dbf1ed45-442f-4c78-a405-f7db17116724", Title: "只出现 ID", Content: "引用行\n" + projectMemoryEvidenceLabel + id, State: "active", Kind: "fact", Source: "讨论"}
	body := projectMemoryMarkdown("alpha", "示例项目", []projectMemoryEntry{entry, retired, quoted})
	memory := create(memoryPath, body)
	create("ProjectMemory/project-mismatch.md", body)
	copyDoc := create("ordinary-name.md", body)
	// 外部复制的记忆文档可以携带其他目录的 ID，不能因 ID 相同而显示回链或原文标题。
	archive := f.source(t, f.shared, "archive", true, map[string]string{memoryPath: body})
	f.source(t, f.personal, "private", true, map[string]string{memoryPath: body})
	foreign := f.query()
	foreign["sourceId"], foreign["includeReview"] = archive["id"], true
	check := integrationObject(t, integrationObject(t, f.list(foreign, "")["checks"])[entry.ID])
	if !reflect.DeepEqual(check, map[string]any{"issues": []any{"evidence_missing"}}) {
		t.Fatalf("跨来源条目不得获取依据详情，得到 %v", check)
	}
	for _, doc := range []map[string]any{memory, copyDoc} {
		statusWant(t, f.owner, 404, "GET", url+doc["id"].(string), nil)
		input := f.change(memory["revision"])
		input["entry"].(map[string]any)["evidenceDocumentId"] = doc["id"]
		input["entry"].(map[string]any)["evidenceRevision"] = doc["revision"]
		f.save(input, "project_memory_evidence_missing")
	}
	for i, expected := range []projectMemoryEntry{entry, retired} {
		q, next := "&limit=1", any(float64(1))
		if i == 1 {
			q, next = "&limit=1&offset=1", nil
		}
		page := read(q)
		item := map[string]any{"projectId": "alpha", "projectName": "示例项目", "documentId": memory["id"], "entryId": expected.ID, "title": expected.Title, "state": expected.State}
		if !reflect.DeepEqual(page, map[string]any{"items": []any{item}, "total": float64(2), "nextOffset": next}) {
			t.Fatalf("回链条目、身份、退役状态或分页不正确，得到 %v", page)
		}
	}
	if got := read("&offset=1000000"); got["total"] != float64(2) || got["nextOffset"] != nil || len(got["items"].([]any)) != 0 {
		t.Fatal("末页外不能丢失总数")
	}
	for _, invalid := range []string{"", strings.Repeat("A", 32), id + "&documentId=" + id, id + "&limit=0", id + "&offset=-1"} {
		statusWant(t, f.owner, 400, "GET", url+invalid, nil)
	}
	statusWant(t, f.owner, 404, "GET", "/spaces/"+f.personal+"/project-memory/links?documentId="+id, nil)
	f.agent.object("GET", "/api/v1"+url+id, nil, 403, f.reader)
	f.agent.object("GET", "/api/v1"+url+id, nil, 403, f.writer)
	f.owner.ok("POST", documentURL(f.shared, evidence)+"/publish", map[string]any{"expectedRevision": evidence["revision"], "expectedMetadataRevision": evidence["metadataRevision"]})
	visitor := newCoreBrowser(t, f.server.URL)
	visitor.bootstrap()
	visitor.ok("GET", documentURL(f.shared, evidence), nil)
	statusWant(t, visitor, 401, "GET", url+id, nil)
	// 目标文档修订变化后仍可定位旧引用，但不能使用旧索引中已不复存在的记忆。
	f.owner.ok("PUT", documentURL(f.shared, evidence), map[string]any{"expectedRevision": evidence["revision"], "content": "# 已更新依据"})
	updated := read("")
	if updated["total"] != float64(2) {
		t.Fatal("依据修订变化不应移除已有回链")
	}
	links := updated["items"].([]any)
	if !reflect.DeepEqual(integrationObject(t, links[0])["issues"], []any{"evidence_changed"}) || integrationObject(t, links[1])["issues"] != nil {
		t.Fatalf("只有未退役条目应提示依据修订变化，得到 %v", links)
	}
	if err := os.WriteFile(filepath.Join(f.root, "notes", memoryPath), []byte("# 已替换的普通资料"), 0640); err != nil {
		t.Fatal(err)
	}
	if got := read(""); got["total"] != float64(0) {
		t.Fatal("仍在展示已失效原件的索引回链")
	}
	original := filepath.Join(f.root, "notes", "evidence.md")
	if err := os.Rename(original, original+".away"); err != nil {
		t.Fatal(err)
	}
	statusWant(t, f.owner, 404, "GET", url+id, nil)
}

func TestProjectMemoryReviewViews(t *testing.T) {
	f := newMemoryInbox(t, false)
	receipt := f.propose(f.proposal(newProjectMemoryEntryID()), "")
	doc := f.evidence("design.md", "# 设计依据")
	linked := projectMemoryEntry{ID: memoryFirstID, Title: "存储选型", Content: "采用 SQLite。", State: "active", Kind: "decision", Source: "设计依据",
		EvidenceDocumentID: doc["id"].(string), EvidenceRevision: doc["revision"].(string), ReviewOn: "2000-01-01"}
	// 冲突的另一条没有引用当前资料，不能因回链筛选而使冲突消失。
	other := projectMemoryEntry{ID: memorySecondID, Title: "存储选型", Content: "采用 PostgreSQL。", State: "active", Kind: "decision", Source: "讨论"}
	valid := linked
	valid.ID, valid.Title, valid.ReviewOn = newProjectMemoryEntryID(), "备份", ""
	f.evidence(memoryPath, projectMemoryMarkdown("alpha", "测试项目", []projectMemoryEntry{linked, other, valid}))
	inbox := f.inbox + "/" + receipt["id"].(string)
	links := "/spaces/" + f.shared + "/project-memory/links?documentId=" + linked.EvidenceDocumentID
	verify := func(issues, validIssues any) {
		t.Helper()
		compare := f.owner.ok("GET", inbox, nil)["entries"].([]any)
		backlinks := f.owner.ok("GET", links, nil)["items"].([]any)
		if len(compare) != 3 || len(backlinks) != 2 || !reflect.DeepEqual(integrationObject(t, compare[1])["issues"], []any{"conflict"}) {
			t.Fatalf("对比须保留完整冲突，回链仅展示引用本资料的条目，得到 %v 和 %v", compare, backlinks)
		}
		for _, rows := range [][]any{compare, backlinks} {
			first, last := integrationObject(t, rows[0]), integrationObject(t, rows[len(rows)-1])
			if first["state"] != "active" || !reflect.DeepEqual(first["issues"], issues) || !reflect.DeepEqual(last["issues"], validIssues) {
				t.Fatalf("对比和回链都应区分需复核的未退役条目，得到 %v", rows)
			}
		}
	}
	verify([]any{"expired", "conflict"}, nil)
	if got := f.list(f.query(), ""); got["total"] != float64(1) {
		t.Fatalf("人工对比的需复核记录不应进入默认引用，得到 %v", got)
	}
	if err := os.WriteFile(filepath.Join(f.root, "notes", "design.md"), []byte("# 原件已修改"), 0640); err != nil {
		t.Fatal(err)
	}
	verify([]any{"expired", "conflict", "evidence_changed"}, []any{"evidence_changed"})
	if got := f.list(f.query(), ""); got["total"] != float64(0) {
		t.Fatal("原件外部变化后不应继续引用旧版本")
	}
}
