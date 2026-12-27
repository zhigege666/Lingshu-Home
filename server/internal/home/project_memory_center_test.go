package home

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectMemoryCenterSQLite(t *testing.T) {
	testProjectMemoryCenter(t, newMemoryFixture(t))
}

func TestProjectMemoryCenterPostgres(t *testing.T) {
	isolateDocumentPostgres(t)
	testProjectMemoryCenter(t, memoryFixtureFor(t, true))
}

func testProjectMemoryCenter(t *testing.T, f *memoryFixture) {
	t.Helper()
	path := "/spaces/" + f.shared + "/project-memory"
	page := func(query string) map[string]any {
		return f.owner.ok("GET", path+query, nil)
	}
	empty := map[string]any{"items": []any{}, "total": float64(0), "nextOffset": nil, "pendingCount": float64(0)}
	if got := page(""); !reflect.DeepEqual(got, empty) {
		t.Fatalf("初始目录应为空，得到 %v", got)
	}
	input := f.change("")
	input["projectName"] = "工作台 École"
	first := f.save(input, "")
	entries := []projectMemoryEntry{
		{ID: memoryFirstID, Kind: "decision", State: "retired", Title: "旧记录", Content: "目录不展示正文", Source: "旧会议"},
		{ID: memorySecondID, Kind: "fact", State: "active", Title: "参考资料", Content: "新记录", Source: "议题"},
	}
	body := projectMemoryMarkdown("alpha", "", entries)
	files := map[string]string{
		memoryPath:                                     body,
		"ProjectMemory/project-wrong.md":               body,
		"ProjectMemory/project-bad.md":                 "# 普通手改文档",
		"ProjectMemory/project-edited.md":              projectMemoryMarkdown("edited", "", entries) + "人工改动",
		"ProjectMemory/project-invalid.md":             projectMemoryMarkdown("invalid", "", append(entries, entries[0])),
		"ProjectMemory/project-Upper.md":               projectMemoryMarkdown("Upper", "", entries),
		"ProjectMemory/project-sk-abcdefghijklmnop.md": projectMemoryMarkdown("sk-abcdefghijklmnop", "", entries),
		"projectmemory/project-alpha.md":               body,
		"other/" + memoryPath:                          body,
	}
	for i := range 32 {
		key := fmt.Sprintf("proj_%02d", i)
		files[projectMemoryPathPrefix+key+".md"] = projectMemoryMarkdown(key, "", entries[:1])
	}
	// 更多普通资料排在最前面，项目不能因资料列表的 500 条上限被截断。
	for i := range 501 {
		files[fmt.Sprintf("general-%03d.md", i)] = "# 普通资料"
	}
	archive := f.source(t, f.shared, "Archive", true, files)
	f.source(t, f.personal, "Personal", true, map[string]string{memoryPath: body})
	_, err := f.app.store.DB.ExecContext(t.Context(), f.app.store.Query("UPDATE documents SET updated_at=? WHERE source_id=? AND relative_path LIKE ?"), "2099-01-01T00:00:00Z", archive["id"], "general-%")
	if err != nil {
		t.Fatal(err)
	}

	all := page("?limit=100")
	items := all["items"].([]any)
	if all["total"] != float64(34) || len(items) != 34 || all["nextOffset"] != nil || all["pendingCount"] != float64(0) {
		t.Fatalf("目录未正确过滤、分批读取或隔离空间，total=%v，条数=%d", all["total"], len(items))
	}
	head, tail := page(""), page("?offset=30")
	if head["total"] != float64(34) || head["nextOffset"] != float64(30) || tail["total"] != float64(34) || tail["nextOffset"] != nil ||
		!reflect.DeepEqual(head["items"], items[:30]) || !reflect.DeepEqual(tail["items"], items[30:]) {
		t.Fatal("目录分页顺序、尾页或总数错误")
	}
	beyond := page("?limit=1&offset=1000000")
	if beyond["total"] != float64(34) || beyond["nextOffset"] != nil || len(beyond["items"].([]any)) != 0 {
		t.Fatal("越过末页应返回空数组并保留总数")
	}
	expected := map[string]any{"sourceId": f.sourceID, "sourceName": "notes", "projectId": "alpha", "projectName": "工作台 École",
		"activeCount": float64(1), "retiredCount": float64(0), "reviewCount": float64(0), "readOnly": false, "documentId": first["documentId"], "revision": first["revision"]}
	for _, q := range []string{"工作台", " école ", "NOTES", f.sourceID} {
		got := page("?q=" + url.QueryEscape(q))
		if got["total"] != float64(1) || !reflect.DeepEqual(got["items"], []any{expected}) {
			t.Fatalf("搜索 %q 未返回唯一的工作摘要或泄露了额外字段，得到 %v", q, got)
		}
	}
	duplicates := page("?q=ALPHA&limit=1")
	second := page("?q=ALPHA&offset=1&limit=1")
	if duplicates["total"] != float64(2) || duplicates["nextOffset"] != float64(1) || second["nextOffset"] != nil {
		t.Fatal("不同来源的同名项目必须按两份文档分页")
	}
	var archived map[string]any
	for _, got := range []map[string]any{duplicates, second} {
		row := integrationObject(t, got["items"].([]any)[0])
		if row["sourceId"] == archive["id"] {
			archived = row
		}
	}
	if archived == nil || archived["documentId"] == first["documentId"] || archived["revision"] != documentHash([]byte(body)) ||
		archived["projectName"] != nil || archived["activeCount"] != float64(1) || archived["retiredCount"] != float64(1) || archived["readOnly"] != true {
		t.Fatalf("只读源或退役计数错误，得到 %v", archived)
	}
	if retired := page("?q=proj_"); retired["total"] != float64(32) || integrationObject(t, retired["items"].([]any)[0])["activeCount"] != float64(0) {
		t.Fatal("只含退役项的真实项目仍应显示")
	}
	for _, q := range []string{"%", "Project memory", "目录不展示正文", "旧会议", "Personal", f.sourceID[:8]} {
		if got := page("?q=" + url.QueryEscape(q)); !reflect.DeepEqual(got, empty) {
			t.Fatalf("搜索 %q 未按项目名、键和来源字面匹配", q)
		}
	}
	// 外部编辑尚未重扫时，目录沿用工作索引，详情始终读取原件。
	if err := os.WriteFile(filepath.Join(f.root, "notes", memoryPath), []byte("# 外部更改"), 0640); err != nil {
		t.Fatal(err)
	}
	detail := f.owner.ok("GET", "/spaces/"+f.shared+"/documents/"+first["documentId"].(string), nil)
	if detail["projectMemory"] != nil || !reflect.DeepEqual(page("?q=notes")["items"], []any{expected}) {
		t.Fatal("索引摘要与重新读取的文件详情语义错误")
	}
	sourcePath := "/spaces/" + f.shared + "/document-sources/"
	f.owner.ok("POST", sourcePath+f.sourceID+"/scan", map[string]any{})
	statusWant(t, f.owner, 204, "DELETE", sourcePath+archive["id"].(string)+"?expectedRevision="+archive["revision"].(string), nil)
	if got := page(""); !reflect.DeepEqual(got, empty) {
		t.Fatal("重扫失效或已解绑的来源仍出现在目录")
	}
}

func TestProjectMemoryCenterAccess(t *testing.T) {
	f := newMemoryFixture(t)
	path := "/spaces/" + f.shared + "/project-memory"
	first := f.save(f.change(""), "")
	docPath := "/spaces/" + f.shared + "/documents/" + first["documentId"].(string)
	doc := f.owner.ok("GET", docPath, nil)
	f.owner.ok("POST", docPath+"/publish", map[string]any{"expectedRevision": doc["revision"], "expectedMetadataRevision": doc["metadataRevision"]})
	visitor := newCoreBrowser(t, f.server.URL)
	visitor.bootstrap()
	statusWant(t, visitor, 401, "GET", path, nil)
	f.agent.object("GET", "/api/v1"+path, nil, 403, f.reader)
	f.agent.object("GET", "/api/v1"+path, nil, 403, f.writer)
	for _, query := range []string{"limit=0", "limit=101", "limit=", "offset=-1", "offset=1000001", "offset=x", "limit=1&limit=2", "q=a&q=b", "q=%00", "q=" + strings.Repeat("x", 1025)} {
		if got := statusWant(t, f.owner, 400, "GET", path+"?"+query, nil); got["code"] != "validation_error" {
			t.Fatal("非法目录参数未返回 validation_error")
		}
	}
	// 即使仍有完整的发布快照，变成普通资料的工作原文也不再是记忆。
	f.owner.ok("PUT", docPath, map[string]any{"content": "# 普通资料", "expectedRevision": doc["revision"]})
	if public := visitor.ok("GET", docPath, nil); public["revision"] != doc["revision"] {
		t.Fatal("测试前置的发布快照未保留")
	}
	if got := f.owner.ok("GET", path, nil); got["total"] != float64(0) {
		t.Fatal("目录意外使用了已发布的正文")
	}
	f.owner.ok("PUT", "/settings", map[string]any{"siteName": "Document library fixture", "mode": ModePrivateMulti, "registrationEnabled": false})
	f.owner.bootstrap()
	f.owner.ok("POST", "/auth/login", map[string]any{"username": "owner", "password": "document fixture password"})
	f.owner.bootstrap()
	f.owner.ok("POST", "/admin/users", map[string]any{"username": "member", "displayName": "Member", "password": "member directory fixture password"})
	member := integrationBrowser(t, f.server.URL)
	member.boot()
	member.call("POST", "/api/v1/auth/login", map[string]any{"username": "member", "password": "member directory fixture password"}, 200, "")
	member.boot()
	for _, suffix := range []string{"", "/scopes"} {
		member.object("GET", "/api/v1"+path+suffix, nil, 403, "")
		member.object("GET", "/api/v1/spaces/"+f.personal+"/project-memory"+suffix, nil, 404, "")
	}
	f.owner.ok("PUT", "/settings", map[string]any{"siteName": "Document library fixture", "mode": ModePrivateMulti, "registrationEnabled": false, "modules": map[string]any{"documents": false}})
	moduleTestDisabled(t, statusWant(t, f.owner, 403, "GET", path, nil), "documents")
}

func TestProjectMemoryCenterChangedIndex(t *testing.T) {
	f := newMemoryFixture(t)
	first := f.save(f.change(""), "")
	item := projectMemoryCenterItem{SourceID: f.sourceID, ProjectID: "alpha", DocumentID: first["documentId"].(string), Revision: first["revision"].(string)}
	batch := []projectMemoryCenterItem{item}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := f.app.projectMemoryCenterBodies(ctx, f.shared, batch); !errors.Is(err, context.Canceled) {
		t.Fatalf("已取消请求仍在读取正文，%v", err)
	}
	stale := f.change(first["revision"])
	stale["entry"].(map[string]any)["state"] = "retired"
	updated := f.save(stale, "")
	if bodies, err := f.app.projectMemoryCenterBodies(t.Context(), f.shared, batch); err != nil || len(bodies) != 0 {
		t.Fatal("两次查询之间修订已变化，不能把新正文当作旧修订")
	}
	batch[0].Revision = updated["revision"].(string)
	if bodies, err := f.app.projectMemoryCenterBodies(t.Context(), f.personal, batch); err != nil || len(bodies) != 0 {
		t.Fatal("分批读取未再次限制空间")
	}
	for _, tc := range []struct {
		statement, id string
		want          float64
	}{
		{"UPDATE documents SET status='missing' WHERE id=?", item.DocumentID, 0},
		{"UPDATE documents SET status='ready' WHERE id=?", item.DocumentID, 1},
		{"UPDATE document_sources SET status='offline' WHERE id=?", f.sourceID, 0},
	} {
		if _, err := f.app.store.DB.ExecContext(t.Context(), f.app.store.Query(tc.statement), tc.id); err != nil {
			t.Fatal(err)
		}
		if got := f.owner.ok("GET", "/spaces/"+f.shared+"/project-memory", nil); got["total"] != tc.want {
			t.Fatalf("来源或文档可用性过滤错误，期望 %v，得到 %v", tc.want, got)
		}
	}
}

func TestProjectMemoryCenterReviewCounts(t *testing.T) {
	f := newMemoryFixture(t)
	base := "/spaces/" + f.shared
	create := func(path, body string) map[string]any {
		return f.owner.ok("POST", base+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": path, "content": body})
	}
	doc := create("basis.md", "# 原依据")
	entries := make([]projectMemoryEntry, 5)
	for i := range entries {
		entries[i] = projectMemoryEntry{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", i), Kind: "fact", Title: fmt.Sprintf("项目记录 %d", i), Content: "事实", Source: "项目说明", State: "active"}
	}
	// 四条在用记录中只有一条关联发生变化，退役记录即使引用同一依据也不重复计入复核。
	for _, i := range []int{0, 4} {
		entries[i].EvidenceDocumentID = doc["id"].(string)
		entries[i].EvidenceRevision = doc["revision"].(string)
	}
	entries[4].State = "retired"
	create(memoryPath, projectMemoryMarkdown("alpha", "", entries))
	center := base + "/project-memory"
	if got := f.owner.ok("GET", center+"?q=ALPHA&reviewOnly=true", nil); got["total"] != float64(0) {
		t.Fatal("正常关联不应进入待复核筛选")
	}
	f.owner.ok("PUT", documentURL(f.shared, doc), map[string]any{"expectedRevision": doc["revision"], "content": "# 依据已变化"})
	normal := f.list(f.query(), "")
	if normal["total"] != float64(3) {
		t.Fatalf("默认检索应仅返回三条有效记录，得到 %v", normal["total"])
	}
	for _, q := range []string{"", "?q=ALPHA&reviewOnly=true", "?reviewOnly=false"} {
		got := f.owner.ok("GET", center+q, nil)
		if got["total"] != float64(1) || len(got["items"].([]any)) != 1 {
			t.Fatalf("筛选 %q 未返回预期项目，得到 %v", q, got)
		}
		item := integrationObject(t, got["items"].([]any)[0])
		if item["activeCount"] != normal["total"] || item["reviewCount"] != float64(1) || item["retiredCount"] != float64(1) {
			t.Fatalf("有效、待复核、退役应分别为 3、1、1，得到 %v", item)
		}
	}
}
