package home

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestProjectMemoryHealthMarkdown(t *testing.T) {
	entry := projectMemoryEntry{ID: memoryFirstID, Kind: "fact", State: "active", Title: "方案", Content: "事实", Source: "来源"}
	legacy := "# Project memory · alpha\n\n## fact · active\n\n**Title**\n\n    方案\n\n**Content**\n\n    事实\n\n**Source**\n\n    来源\n\n**Entry ID** " + memoryFirstID
	sign := func(text string) string {
		return text + "\n\n<!-- lingshu-project-memory:v1 sha256:" + documentHash([]byte(text)) + " -->\n"
	}
	if got := projectMemoryMarkdown("alpha", "", []projectMemoryEntry{entry}); got != sign(legacy) {
		t.Fatal("无元数据的旧文档发生格式变化")
	}
	entry.ReviewOn = "2028-02-29"
	entry.EvidenceDocumentID, entry.EvidenceRevision = strings.Repeat("e", 32), strings.Repeat("f", 64)
	entry.Content = "保留原文\n**Evidence document** " + strings.Repeat("a", 32) + "\n**Review on** 2001-01-01"
	body := projectMemoryMarkdown("alpha", "", []projectMemoryEntry{entry})
	memory, err := parseProjectMemory("alpha", body)
	if err != nil || len(memory.Entries) != 1 || memory.Entries[0] != entry {
		t.Fatalf("证据、日期或正文缩进未正确回读，%v", err)
	}
	// 即使重算校验和，额外行、重复字段、半组关联和非法日期也不能成为正式条目。
	for _, tail := range []string{
		"**Evidence document** " + entry.EvidenceDocumentID,
		"**Evidence revision** " + entry.EvidenceRevision,
		"**Review on** 2027-02-29", "**Review on** 2028-2-29", "**Review on** 0000-01-01",
		"**Review on** 2027-01-01\n**Review on** 2027-01-02",
		"**Other** 2027-01-01",
	} {
		if _, err := parseProjectMemory("alpha", sign(legacy+"\n"+tail)); err == nil {
			t.Fatalf("错误接受了非法元数据 %q", tail)
		}
	}
	got := projectMemoryChecks([]projectMemoryEntry{entry}, map[string]projectMemoryEvidenceState{
		entry.EvidenceDocumentID: {revision: entry.EvidenceRevision},
	}, nil, "2028-02-28")
	if check, ok := got[entry.ID]; !ok || check.Issues == nil || len(check.Issues) != 0 {
		t.Fatal("有效的无标题依据仍须给出检查结果和空问题数组")
	}
}

func TestProjectMemoryHealthPermissions(t *testing.T) {
	f := newMemoryInbox(t, false)
	archive := f.source(t, f.shared, "archive", true, nil)
	for _, tc := range []struct {
		token          string
		write, propose bool
	}{{f.reader, false, false}, {f.writer, true, false}, {f.token, false, true}} {
		for _, sourceID := range []string{f.sourceID, archive["id"].(string)} {
			in := f.query()
			in["sourceId"] = sourceID
			page := f.agent.tool(tc.token, "project_memory_list", map[string]any{"input": in}, "")
			if page["canWrite"] != (sourceID == f.sourceID && tc.write) || page["canPropose"] != (sourceID == f.sourceID && tc.propose) || page["canAttest"] != nil {
				t.Fatalf("空项目权限与令牌或来源不一致，得到 %v", page)
			}
		}
	}
}

func TestProjectMemoryHealthEvidence(t *testing.T) {
	testProjectMemoryHealthEvidence(t, newMemoryFixture(t))
}

func TestProjectMemoryHealthEvidencePostgres(t *testing.T) {
	isolateDocumentPostgres(t)
	testProjectMemoryHealthEvidence(t, memoryFixtureFor(t, true))
}

func testProjectMemoryHealthEvidence(t *testing.T, f *memoryFixture) {
	t.Helper()
	path := "/spaces/" + f.shared + "/project-memory"
	evidence := f.owner.ok("POST", "/spaces/"+f.shared+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": "basis.md", "content": "# 当前依据\n完整事实"})
	change := func(revision any, fields map[string]any) map[string]any {
		request := f.change(revision)
		maps.Copy(request["entry"].(map[string]any), fields)
		return request
	}
	for _, fields := range []map[string]any{
		{"evidenceDocumentId": evidence["id"]}, {"evidenceRevision": ""},
		{"evidenceDocumentId": evidence["id"], "evidenceRevision": strings.Repeat("F", 64)},
		{"evidenceDocumentId": strings.Repeat("a", 31), "evidenceRevision": evidence["revision"]},
		{"reviewOn": "2027-02-29"}, {"reviewOn": nil}, {"reviewOn": "2027-01-01T00:00:00Z"},
	} {
		statusWant(t, f.owner, 400, "POST", path, change("", fields))
	}
	f.save(change("", map[string]any{"evidenceDocumentId": evidence["id"], "evidenceRevision": strings.Repeat("1", 64)}), "project_memory_evidence_changed")
	for _, target := range []struct{ space, name string }{{f.shared, "archive"}, {f.personal, "private"}} {
		f.source(t, target.space, target.name, true, map[string]string{target.name + ".md": "# 其他来源标题"})
		other := documentByPath(t, f.owner, target.space, target.name+".md")
		f.save(change("", map[string]any{"evidenceDocumentId": other["id"], "evidenceRevision": other["revision"]}), "project_memory_evidence_missing")
	}
	if got := f.list(f.query(), ""); got["documentId"] != nil {
		t.Fatal("校验失败创建了记忆文档")
	}
	metadata := map[string]any{"evidenceDocumentId": evidence["id"], "evidenceRevision": evidence["revision"], "reviewOn": "2099-12-31"}
	initial := f.save(change("", metadata), "")
	first := integrationObject(t, initial["entry"])
	if first["evidenceDocumentId"] != evidence["id"] || first["reviewOn"] != "2099-12-31" {
		t.Fatal("保存回执缺少元数据")
	}
	linked := f.list(f.query(), "")
	check := integrationObject(t, integrationObject(t, linked["checks"])[memoryFirstID])
	if check["documentTitle"] != "当前依据" || !reflect.DeepEqual(check["issues"], []any{}) || linked["total"] != float64(1) {
		t.Fatalf("普通工作原件未被正确识别，%v", linked)
	}
	f.save(change(initial["revision"], map[string]any{"evidenceDocumentId": initial["documentId"], "evidenceRevision": initial["revision"]}), "project_memory_evidence_missing")
	// 旧客户端更新时省略关联和日期，不能覆盖已保存的内容。
	edit := f.save(change(initial["revision"], map[string]any{"title": "新标题"}), "")
	before := integrationObject(t, edit["entry"])
	for key, value := range metadata {
		if before[key] != value {
			t.Fatalf("旧版编辑丢失 %s", key)
		}
	}
	evidencePath := filepath.Join(f.root, "notes", "basis.md")
	external := "# 外部修改\n替换后的事实"
	if err := os.WriteFile(evidencePath, []byte(external), 0640); err != nil {
		t.Fatal(err)
	}
	if got := f.list(f.query(), ""); got["total"] != float64(0) || got["checks"] != nil || integrationObject(t, got["counts"])["decision"] != float64(0) {
		t.Fatalf("失效依据仍进入默认检索或计数，%v", got)
	}
	review := f.query()
	review["includeReview"] = true
	verify := func(issue, title string) {
		t.Helper()
		memory := f.owner.ok("GET", "/spaces/"+f.shared+"/documents/"+initial["documentId"].(string), nil)["projectMemory"]
		for _, view := range []map[string]any{integrationObject(t, memory), f.list(review, "")} {
			check := integrationObject(t, integrationObject(t, view["checks"])[memoryFirstID])
			if !reflect.DeepEqual(check["issues"], []any{issue}) || title == "" && check["documentTitle"] != nil || title != "" && check["documentTitle"] != title {
				t.Fatalf("检查结果不正确，%v", check)
			}
		}
	}
	verify("evidence_changed", "外部修改")
	if got := f.owner.ok("GET", path+"?reviewOnly=true", nil); got["total"] != float64(0) {
		t.Fatal("未重扫的目录应反映原索引")
	}
	f.save(change(edit["revision"], nil), "project_memory_evidence_changed")
	refreshed := map[string]any{"evidenceDocumentId": evidence["id"], "evidenceRevision": documentHash([]byte(external))}
	f.save(change(edit["revision"], refreshed), "project_memory_evidence_changed")
	f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	if got := f.owner.ok("GET", path+"?reviewOnly=true", nil); got["total"] != float64(1) || integrationObject(t, got["items"].([]any)[0])["reviewCount"] != float64(1) {
		t.Fatal("重扫后未统计变更的依据")
	}
	current := f.save(change(edit["revision"], refreshed), "")
	if err := os.Rename(evidencePath, evidencePath+".away"); err != nil {
		t.Fatal(err)
	}
	verify("evidence_missing", "")
	f.save(change(current["revision"], nil), "project_memory_evidence_missing")
	for _, patch := range []map[string]any{
		{"state": "retired", "reviewOn": ""},
		{"state": "retired", "evidenceDocumentId": "", "evidenceRevision": ""},
	} {
		f.save(change(current["revision"], patch), "validation_error")
	}
	retired := f.save(change(current["revision"], map[string]any{"state": "retired"}), "")
	if got := integrationObject(t, retired["entry"]); got["evidenceRevision"] != refreshed["evidenceRevision"] || got["reviewOn"] != "2099-12-31" {
		t.Fatal("退役必须保留旧关联及日期")
	}
	cleared := f.save(change(retired["revision"], map[string]any{"evidenceDocumentId": "", "evidenceRevision": "", "reviewOn": ""}), "")
	if got := integrationObject(t, cleared["entry"]); got["evidenceRevision"] != nil || got["evidenceDocumentId"] != nil || got["reviewOn"] != nil {
		t.Fatal("显式清除后仍保留关联或复核日期")
	}
}

func TestProjectMemoryHealthConflictAcrossPages(t *testing.T) {
	f := newMemoryFixture(t)
	entries := make([]projectMemoryEntry, 24)
	for i := range entries {
		entries[i] = projectMemoryEntry{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", i), Kind: "fact", State: "active", Title: fmt.Sprintf("记录 %d", i), Content: "A  B", Source: "项目会议"}
	}
	entries[0].Title = "  REVIEW\t事项 "
	entries[0].Source = "只命中第一页"
	entries[20].Title, entries[20].Kind = "review  事项", "decision"
	entries[21].Title, entries[21].Content, entries[21].State = "review  事项", "退役内容", "retired"
	entries[1].ReviewOn = time.Now().UTC().Format(time.DateOnly)
	entries[2].ReviewOn = "2099-12-31"
	entries[3].Title, entries[4].Title, entries[4].Content = "同一事实", "同一事实", " a\n b "
	entries[5].Title, entries[22].Title, entries[22].Content = "冲突", "冲突", "不同正文"
	entries[22].ReviewOn = "2000-01-01"
	f.owner.ok("POST", "/spaces/"+f.shared+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": memoryPath, "content": projectMemoryMarkdown("alpha", "", entries)})
	if got := f.list(f.query(), ""); got["total"] != float64(18) || integrationObject(t, got["counts"])["fact"] != float64(18) || got["nextOffset"] != nil {
		t.Fatalf("默认检索未先过滤跨页冲突、到期及退役，得到 %v", got)
	}
	page := f.query()
	page["q"], page["kind"], page["limit"] = "只命中第一页", "fact", 1
	if got := f.list(page, ""); got["total"] != float64(0) || got["checks"] != nil {
		t.Fatal("过滤后另一页的冲突被忽略")
	}
	page["includeReview"] = true
	visible := f.list(page, "")
	checks := integrationObject(t, visible["checks"])
	if visible["total"] != float64(1) || len(checks) != 1 || !reflect.DeepEqual(integrationObject(t, checks[entries[0].ID])["issues"], []any{"conflict"}) {
		t.Fatalf("人工复核未返回当前页的冲突标记，%v", visible)
	}
	all := f.query()
	all["includeReview"], all["includeRetired"], all["limit"] = true, true, 100
	got := f.list(all, "")
	checks = integrationObject(t, got["checks"])
	if got["total"] != float64(24) || len(checks) != 5 || checks[entries[21].ID] != nil ||
		!reflect.DeepEqual(integrationObject(t, checks[entries[1].ID])["issues"], []any{"expired"}) ||
		!reflect.DeepEqual(integrationObject(t, checks[entries[22].ID])["issues"], []any{"expired", "conflict"}) {
		t.Fatalf("日期、归一或复核条目计数不正确，%v", checks)
	}
	path := "/spaces/" + f.shared + "/project-memory"
	center := f.owner.ok("GET", path+"?reviewOnly=true", nil)
	if item := integrationObject(t, center["items"].([]any)[0]); item["reviewCount"] != float64(5) || item["activeCount"] != float64(18) || item["retiredCount"] != float64(1) {
		t.Fatalf("24 条记忆应分为 18 条有效、5 条待复核、1 条退役，得到 %v", item)
	}
	statusWant(t, f.owner, 400, "GET", path+"?reviewOnly=invalid", nil)
	statusWant(t, f.owner, 400, "GET", path+"?reviewOnly=true&reviewOnly=false", nil)
}
