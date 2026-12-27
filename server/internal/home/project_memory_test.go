package home

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

const (
	memoryPath     = "ProjectMemory/project-alpha.md"
	memoryFirstID  = "04b3a28c-c5f2-4aa1-b6ed-bbab60cc5539"
	memorySecondID = "dbf1ed45-442f-4c78-a405-f7db17116723"
)

type memoryFixture struct {
	*documentFixture
	issuer, agent            *integrationTestBrowser
	sourceID, writer, reader string
}

func newMemoryFixture(t *testing.T) *memoryFixture {
	t.Helper()
	return memoryFixtureFor(t, false)
}

func memoryFixtureFor(t *testing.T, postgres bool) *memoryFixture {
	t.Helper()
	f := newDocumentFixture(t, postgres)
	// 手工控制扫描时机，验证外部文件变更尚未进索引时的真实行为。
	stopIntegrationFixtureWorkers(t, f.app)
	source := f.source(t, f.shared, "notes", false, nil)
	issuer := &integrationTestBrowser{t: t, base: f.server.URL, client: f.owner.client, csrf: f.owner.csrf}
	writer, _ := issuer.token(f.shared, "", "documents:read", "documents:write")
	reader, _ := issuer.token(f.shared, "", "documents:read")
	return &memoryFixture{f, issuer, integrationBrowser(t, f.server.URL), source["id"].(string), writer, reader}
}

func (f *memoryFixture) query() map[string]any {
	return map[string]any{"sourceId": f.sourceID, "projectId": "alpha"}
}

func (f *memoryFixture) change(revision any) map[string]any {
	in := f.query()
	in["expectedRevision"] = revision
	in["confirmed"] = true
	in["entry"] = map[string]any{"id": memoryFirstID, "kind": "decision", "title": "选择本地存储", "content": "保留 SQLite。\n\n## 伪标题\n<!-- 原文 -->\n", "source": "Review-27", "state": "active"}
	return in
}

func (f *memoryFixture) list(in map[string]any, code string) map[string]any {
	return f.agent.tool(f.reader, "project_memory_list", map[string]any{"input": in}, code)
}
func (f *memoryFixture) save(in map[string]any, code string) map[string]any {
	return f.agent.tool(f.writer, "project_memory_save", map[string]any{"input": in}, code)
}

func TestProjectMemoryMCP(t *testing.T) {
	testProjectMemoryMCP(t, newMemoryFixture(t))
}

func TestProjectMemoryMCPPostgres(t *testing.T) {
	isolateDocumentPostgres(t)
	testProjectMemoryMCP(t, memoryFixtureFor(t, true))
}

func testProjectMemoryMCP(t *testing.T, f *memoryFixture) {
	t.Helper()
	catalog, _ := f.agent.mcp(f.reader, "tools/list", map[string]any{}, 200)
	found := map[string]bool{}
	for _, item := range integrationObject(t, catalog["result"])["tools"].([]any) {
		spec := integrationObject(t, item)
		name := spec["name"].(string)
		if name != "project_memory_list" && name != "project_memory_save" {
			continue
		}
		schema := integrationObject(t, spec["inputSchema"])
		input := integrationObject(t, integrationObject(t, schema["properties"])["input"])
		props := integrationObject(t, input["properties"])
		if schema["additionalProperties"] != false || !reflect.DeepEqual(schema["required"], []any{"input"}) ||
			input["additionalProperties"] != false || props["sourceId"] == nil || props["projectId"] == nil || props["relativePath"] != nil {
			t.Fatalf("发现的 %s 入参范围不正确", name)
		}
		hints := integrationObject(t, spec["annotations"])
		if (hints["readOnlyHint"] == true) != (name == "project_memory_list") {
			t.Fatalf("发现的 %s 读写标记不正确", name)
		}
		if name == "project_memory_save" && (props["entry"] == nil || props["expectedRevision"] == nil || integrationObject(t, props["confirmed"])["const"] != true) {
			t.Fatal("保存 schema 缺少确认或修订")
		}
		if name == "project_memory_save" {
			projectName := integrationObject(t, props["projectName"])
			if projectName["minLength"] != float64(1) || projectName["maxLength"] != float64(80) {
				t.Fatal("保存 schema 缺少项目名称的长度限制")
			}
		} else {
			if props["projectName"] != nil {
				t.Fatal("读取工具不应按名称选取文件")
			}
			kind := integrationObject(t, props["kind"])
			if !reflect.DeepEqual(input["required"], []any{"sourceId", "projectId"}) || kind["type"] != "string" ||
				!reflect.DeepEqual(kind["enum"], []any{"decision", "fact", "question"}) {
				t.Fatal("读取工具应声明可选的类型枚举")
			}
		}
		found[name] = true
	}
	if len(found) != 2 {
		t.Fatal("工具发现未覆盖读写两项")
	}
	empty := f.list(f.query(), "")
	if !reflect.DeepEqual(empty["counts"], map[string]any{"decision": float64(0), "fact": float64(0), "question": float64(0)}) {
		t.Fatalf("无文档也应返回三项零计数，得到 %v", empty["counts"])
	}
	if empty["sourceName"] != "notes" || empty["path"] != nil || empty["sourcePath"] != nil || empty["revision"] != "" || empty["relativePath"] != memoryPath || empty["total"] != float64(0) || empty["nextOffset"] != nil || len(empty["entries"].([]any)) != 0 || empty["documentId"] != nil {
		t.Fatalf("首次查询必须区分暂无文档和不可读文档，得到 %v", empty)
	}
	if entries, err := os.ReadDir(filepath.Join(f.root, "notes")); err != nil || len(entries) > 0 {
		t.Fatalf("读取空目录产生了文件，%v", err)
	}
	create := f.change("")
	first := f.save(create, "")
	if !reflect.DeepEqual(first["entry"], create["entry"]) || first["relativePath"] != memoryPath || first["documentId"] == nil || !validDocumentRevision(first["revision"].(string)) {
		t.Fatalf("首次回执不完整，%v", first)
	}
	duplicate := f.save(create, "document_version_conflict")
	if duplicate["currentRevision"] != first["revision"] {
		t.Fatal("重复创建未报告当前修订")
	}
	doc := f.agent.tool(f.reader, "documents_get", map[string]any{"id": first["documentId"]}, "")
	body := doc["content"].(string)
	if doc["sourceId"] != f.sourceID || doc["relativePath"] != memoryPath || doc["published"] != false || doc["revision"] != first["revision"] || documentHash([]byte(body)) != first["revision"] || !strings.Contains(body, "    选择本地存储") || !strings.Contains(body, "\n    ## 伪标题") || strings.Contains(body, f.root) {
		t.Fatal("知识库工作文档、修订或 Markdown 原文不正确")
	}
	listing := f.list(f.query(), "")
	if _, ok := listing["projectName"]; ok {
		t.Fatal("旧文档不应补写名称")
	}
	if listing["sourceName"] != "notes" || !reflect.DeepEqual(listing["entries"], []any{create["entry"]}) || listing["documentId"] != first["documentId"] || listing["revision"] != first["revision"] {
		t.Fatal("记忆回读与已保存内容不一致")
	}
	before := documentByPath(t, f.owner, f.shared, memoryPath)
	same := f.save(f.change(first["revision"]), "")
	if same["revision"] != first["revision"] {
		t.Fatal("原样保存不应产生新修订")
	}
	if after := documentByPath(t, f.owner, f.shared, memoryPath); before["updatedAt"] != after["updatedAt"] {
		t.Fatalf("原样保存改变了资料库排序时间，从 %v 变为 %v", before["updatedAt"], after["updatedAt"])
	}
	secondIn := f.change(first["revision"])
	secondIn["entry"] = map[string]any{"id": memorySecondID, "kind": "question", "title": "如何备份", "content": "是否需要每日执行？", "source": "备份会议", "state": "active"}
	second := f.save(secondIn, "")
	if second["documentId"] != first["documentId"] || second["revision"] == first["revision"] {
		t.Fatal("同项目应复用文档并产生新修订")
	}
	stale := f.save(f.change(first["revision"]), "document_version_conflict")
	if stale["currentRevision"] != second["revision"] {
		t.Fatal("旧修订应被拒绝")
	}
	for _, q := range []string{"本地", "sQLiTE", "review-27"} {
		query := f.query()
		query["q"] = q
		if got := f.list(query, ""); got["total"] != float64(1) || !reflect.DeepEqual(got["entries"], []any{create["entry"]}) {
			t.Fatalf("搜索 %q 未命中对应条目", q)
		}
	}
	page := f.query()
	page["limit"] = 1
	p1 := f.list(page, "")
	if p1["total"] != float64(2) || p1["nextOffset"] != float64(1) || !reflect.DeepEqual(p1["entries"], []any{secondIn["entry"]}) {
		t.Fatal("第一页应是最新新增项")
	}
	page["offset"] = p1["nextOffset"]
	p2 := f.list(page, "")
	if p2["sourceName"] != "notes" || p2["nextOffset"] != nil || !reflect.DeepEqual(p2["entries"], []any{create["entry"]}) {
		t.Fatal("尾页应是首项")
	}
	page["offset"] = 1000000
	if got := f.list(page, ""); got["total"] != float64(2) || len(got["entries"].([]any)) != 0 || got["nextOffset"] != nil {
		t.Fatal("末页之外应返回空数组")
	}
	retire := f.change(second["revision"])
	retire["entry"].(map[string]any)["state"] = "retired"
	retired := f.save(retire, "")
	if got := f.list(f.query(), ""); got["revision"] != retired["revision"] || !reflect.DeepEqual(got["entries"], []any{secondIn["entry"]}) {
		t.Fatal("默认列表返回了退役条目")
	}
	all := f.query()
	all["includeRetired"] = true
	if got := f.list(all, ""); !reflect.DeepEqual(got["entries"], []any{secondIn["entry"], retire["entry"]}) {
		t.Fatal("显式查询应保留完整退役条目和当前问题")
	}
	path := documentURL(f.shared, doc)
	if history := f.owner.ok("GET", path+"/history", nil)["items"].([]any); len(history) != 2 {
		t.Fatalf("两次实际修改应留下两份不同历史，得到 %d", len(history))
	}
	if f.owner.ok("GET", path+"/history/"+first["revision"].(string), nil)["content"] != body {
		t.Fatal("历史没有保留原始正文")
	}
	var events int
	if err := f.app.store.DB.QueryRowContext(t.Context(), f.app.store.Query("SELECT COUNT(*) FROM document_activity WHERE document_id=? AND origin='mcp'"), doc["id"]).Scan(&events); err != nil || events != 3 {
		t.Fatalf("应只记录三次实际的 MCP 变更，%d %v", events, err)
	}
	if got := documentByPath(t, f.owner, f.shared, memoryPath); got["id"] != first["documentId"] || got["revision"] != retired["revision"] {
		t.Fatal("资料库索引没有同步")
	}
}

func TestProjectMemoryListKind(t *testing.T) {
	f := newMemoryFixture(t)
	// 默认第一页只有决策和事实，第一条问题排在第 21 位。
	var entries []projectMemoryEntry
	add := func(kind, state, source string) {
		entries = append(entries, projectMemoryEntry{
			ID:   fmt.Sprintf("00000000-0000-4000-8000-%012d", len(entries)+1),
			Kind: kind, State: state, Title: fmt.Sprintf("项目记录 %d", len(entries)+1), Content: "示例正文", Source: source,
		})
	}
	for range 18 {
		add("decision", "active", "例会")
	}
	add("decision", "active", "Review")
	add("fact", "active", "Review")
	add("question", "active", "例会")
	add("question", "active", "Review")
	add("question", "retired", "Review")
	doc := f.owner.ok("POST", "/spaces/"+f.shared+"/documents", map[string]any{
		"sourceId": f.sourceID, "relativePath": memoryPath, "content": projectMemoryMarkdown("alpha", "", entries),
	})
	counts := func(decisions, facts, questions float64) map[string]any {
		return map[string]any{"decision": decisions, "fact": facts, "question": questions}
	}
	active := counts(19, 1, 2)
	legacy := f.list(f.query(), "")
	if legacy["total"] != float64(22) || legacy["nextOffset"] != float64(20) || len(legacy["entries"].([]any)) != 20 || !reflect.DeepEqual(legacy["counts"], active) {
		t.Fatal("未指定类型时应保留原分页，计数包含下一页的问题")
	}
	for _, tc := range []struct {
		name   string
		filter map[string]any
		counts map[string]any
		total  float64
		next   any
		want   []int
	}{
		{"问题首页", map[string]any{"kind": "question", "limit": 1}, active, 2, float64(1), []int{20}},
		{"问题尾页", map[string]any{"kind": "question", "limit": 1, "offset": 1}, active, 2, nil, []int{21}},
		{"问题页外", map[string]any{"kind": "question", "offset": 2}, active, 2, nil, nil},
		{"决策搜索", map[string]any{"kind": "decision", "q": "review"}, counts(1, 1, 1), 1, nil, []int{18}},
		{"事实搜索", map[string]any{"kind": "fact", "q": "例会"}, counts(18, 0, 1), 0, nil, nil},
		{"事实命中", map[string]any{"kind": "fact"}, active, 1, nil, []int{19}},
		{"包含退役问题", map[string]any{"kind": "question", "q": "review", "includeRetired": true}, counts(1, 1, 2), 2, nil, []int{21, 22}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := f.query()
			maps.Copy(input, tc.filter)
			got := f.list(input, "")
			if got["documentId"] != doc["id"] || got["revision"] != doc["revision"] || !reflect.DeepEqual(got["counts"], tc.counts) ||
				got["total"] != tc.total || got["nextOffset"] != tc.next {
				t.Fatalf("列表修订、计数或分页不正确，得到 %v", got)
			}
			page := got["entries"].([]any)
			if len(page) != len(tc.want) {
				t.Fatalf("条目数量为 %d，预期 %d", len(page), len(tc.want))
			}
			for i, index := range tc.want {
				if integrationObject(t, page[i])["id"] != entries[index].ID {
					t.Fatalf("第 %d 条未按类型和原顺序返回", i+1)
				}
			}
		})
	}
}

func TestProjectMemoryIsolation(t *testing.T) {
	f := newMemoryFixture(t)
	first := f.save(f.change(""), "")
	original := f.agent.tool(f.reader, "documents_get", map[string]any{"id": first["documentId"]}, "")["content"].(string)
	archive := f.source(t, f.shared, "archive", true, map[string]string{memoryPath: original, "ProjectMemory/project-beta.md": "# ordinary note"})
	other := f.source(t, f.personal, "private", false, nil)
	nav, _ := f.issuer.token(f.shared, "", "navigation:read")
	f.agent.tool(nav, "project_memory_list", map[string]any{"input": f.query()}, "forbidden")
	f.agent.tool(f.reader, "project_memory_save", map[string]any{"input": f.change(first["revision"])}, "forbidden")
	f.agent.tool(f.writer, "project_memory_list", map[string]any{"spaceId": f.personal, "input": f.query()}, "not_found")
	f.agent.tool(f.writer, "project_memory_save", map[string]any{"spaceId": f.personal, "input": f.change("")}, "not_found")
	in := f.query()
	in["sourceId"] = other["id"]
	f.list(in, "not_found")
	write := f.change("")
	write["sourceId"] = other["id"]
	f.save(write, "not_found")
	write["sourceId"] = archive["id"]
	f.save(write, "document_source_read_only")
	in["sourceId"] = archive["id"]
	if got := f.list(in, ""); got["sourceName"] != archive["name"] || got["documentId"] == first["documentId"] || got["revision"] != first["revision"] {
		t.Fatal("同名文件不能跨源混用文档 ID")
	}
	in["projectId"] = "beta"
	f.list(in, "project_memory_format")
	statusWant(t, f.owner, 204, "DELETE", "/spaces/"+f.shared+"/document-sources/"+archive["id"].(string)+"?expectedRevision="+archive["revision"].(string), nil)
	f.list(in, "not_found")
	f.save(write, "not_found")
	in = f.query()
	in["projectId"] = "beta"
	if got := f.list(in, ""); got["revision"] != "" || len(got["entries"].([]any)) != 0 {
		t.Fatal("跨项目返回了条目")
	}
	write = f.change(first["revision"])
	write["projectId"] = "beta"
	f.save(write, "document_version_conflict")
	if got := f.list(f.query(), ""); got["revision"] != first["revision"] {
		t.Fatal("被拒绝的调用更改了原项目")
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
	publishedOnly, _ := member.token(f.shared, "", "documents:read")
	f.agent.tool(publishedOnly, "project_memory_list", map[string]any{"input": f.query()}, "forbidden")
}

func TestProjectMemoryCredentialInput(t *testing.T) {
	f := newMemoryFixture(t)
	path := "/spaces/" + f.shared + "/project-memory"
	for _, patch := range []map[string]any{
		{"title": "Authorization: Bearer sample-value"}, {"content": "示例\npostgresql://demo:sample-value@localhost/db"},
		{"source": "redis://:sample-value@cache.invalid"}, {"content": "OPENAI_API_KEY=sample-value"},
		{"title": "Basic YTpi"}, {"source": "Basic YTpieg=="}, {"content": "中文示例 bAsIc YTpieg。"},
		{"content": "Basic Concepts; Basic YTpi"}, {"content": "Basic " + strings.Repeat("A", 1025)},
		{"title": "Authorization: Basic Concepts"}, {"source": "authorization=Basic Auth"},
		{"source": "Cookie=sample-value"}, {"content": "clientSecret=sample-value"}, {"title": "client-secret: sample-value"},
		{"source": "lhp_" + strings.Repeat("a", 43)}, {"content": "lgt_" + strings.Repeat("b", 43)},
		{"source": "-----BEGIN PRIVATE KEY-----"}, {"title": "个人配置 [已隐藏]"}, {"content": "lsc_" + strings.Repeat("a", 30)},
	} {
		in := f.change("")
		maps.Copy(in["entry"].(map[string]any), patch)
		f.save(in, "project_memory_sensitive")
		statusWant(t, f.owner, 400, "POST", path, in)
	}
	for _, prefix := range []string{"lhp_", "lgt_", "lsc_"} {
		key := prefix + strings.Repeat("a", 43)
		for _, field := range []string{"projectId", "projectName"} {
			in := f.change("")
			in[field] = key
			f.save(in, "project_memory_sensitive")
			statusWant(t, f.owner, 400, "POST", path, in)
		}
		q := f.query()
		q["projectId"] = key
		f.list(q, "project_memory_sensitive")
	}
	if got := f.list(f.query(), ""); got["revision"] != "" {
		t.Fatal("拒绝疑似凭据后不应创建文件或索引")
	}
	in := f.change("")
	in["projectName"] = "Basic Authentication"
	entry := in["entry"].(map[string]any)
	entry["title"], entry["source"] = "Basic Concepts", "Basic Accounting"
	entry["content"] = "中文说明 Basic Auth。连接 ssh://git@repo.invalid/app；访问 http://localhost:6178/user@site。不要记录密码或 API_KEY。"
	if f.save(in, "")["revision"] == "" || f.list(f.query(), "")["projectName"] != in["projectName"] {
		t.Fatal("不含凭据的普通英文、地址与字段名应当允许保存和回读")
	}
}

func TestProjectMemoryProjectName(t *testing.T) {
	f := newMemoryFixture(t)
	path := "/spaces/" + f.shared + "/project-memory"
	for _, name := range []any{nil, 1, "", " ", " 项目", "项目 ", "项目\n# 标题", "项目\t名称", "隐藏\u200b字符", "<b>标题</b>", "[链接](url)", strings.Repeat("𠮷", 81)} {
		input := f.change("")
		input["projectName"] = name
		f.save(input, "validation_error")
		statusWant(t, f.owner, 400, "POST", path, input)
	}
	for _, name := range []string{"示例 [已隐藏]", "Cookie=sample", "clientSecret=sample"} {
		input := f.change("")
		input["projectName"] = name
		f.save(input, "project_memory_sensitive")
	}
	const name = "资料 · 研究（C++ & C#） alpha_v1.2-3 (e\u0301)"
	create := f.change("")
	create["projectName"] = name
	first := f.save(create, "")
	if first["relativePath"] != memoryPath || f.list(f.query(), "")["projectName"] != name {
		t.Fatal("创建后应按原键读取同一文件和名称")
	}
	second := f.change("")
	second["projectId"], second["projectName"] = "beta", name
	other := f.owner.ok("POST", path, second)
	if first["documentId"] == other["documentId"] {
		t.Fatal("同名项目文档不应合并")
	}
	search := f.agent.tool(f.reader, "documents_list", map[string]any{"input": map[string]any{"sourceId": f.sourceID, "q": "资料 · 研究"}}, "")
	items := search["items"].([]any)
	if len(items) != 2 {
		t.Fatal("资料库搜索应能按项目名称匹配两份文档")
	}
	ids := map[any]string{first["documentId"]: "alpha", other["documentId"]: "beta"}
	for _, item := range items {
		doc := integrationObject(t, item)
		key := ids[doc["id"]]
		if key == "" || doc["title"] != "Project memory · "+name+" · "+key {
			t.Fatal("列表标题应保留名称和稳定标识")
		}
		delete(ids, doc["id"])
	}
	change := f.change(first["revision"])
	change["projectName"] = "新名字"
	f.save(change, "validation_error")
	statusWant(t, f.owner, 400, "POST", path, change)
	change["expectedRevision"] = ""
	f.save(change, "document_version_conflict")
	delete(change, "projectName")
	change["expectedRevision"] = first["revision"]
	change["entry"].(map[string]any)["title"] = "已修改"
	edited := f.owner.ok("POST", path, change)
	doc := f.owner.ok("GET", "/spaces/"+f.shared+"/documents/"+first["documentId"].(string), nil)
	memory := integrationObject(t, doc["projectMemory"])
	if memory["projectName"] != name || memory["projectId"] != "alpha" || doc["revision"] != edited["revision"] ||
		!strings.HasPrefix(doc["content"].(string), "# Project memory · "+name+" · alpha\n\n") {
		t.Fatal("修改条目后名称、项目键、修订或工作文档首行不一致")
	}
	add := f.change(edited["revision"])
	add["entry"].(map[string]any)["id"] = memorySecondID
	f.save(add, "")
	if got := f.list(f.query(), ""); got["projectName"] != name || got["total"] != float64(2) {
		t.Fatal("追加条目时丢失名称或历史")
	}
	limit := f.change("")
	limit["projectId"], limit["projectName"] = "gamma", strings.Repeat("𠮷", 80)
	f.save(limit, "")
}

func TestProjectMemoryValidation(t *testing.T) {
	f := newMemoryFixture(t)
	for _, bad := range []map[string]any{
		{"sourceId": ""}, {"sourceId": nil}, {"projectId": "../alpha"}, {"projectId": "alpha/beta"}, {"projectId": "Alpha"},
		{"projectId": "."}, {"projectId": strings.Repeat("a", 97)}, {"relativePath": "other.md"}, {"limit": 0}, {"limit": 101}, {"limit": nil},
		{"offset": -1}, {"offset": 1000001}, {"includeRetired": nil}, {"includeRetired": "true"}, {"q": nil}, {"q": strings.Repeat("问", 1025)},
		{"kind": ""}, {"kind": " \t"}, {"kind": " fact "}, {"kind": "Question"}, {"kind": "all"}, {"kind": nil},
		{"kind": false}, {"kind": 1}, {"kind": []string{"fact"}}, {"Kind": "fact"},
	} {
		query := f.query()
		maps.Copy(query, bad)
		f.list(query, "validation_error")
	}
	for _, bad := range []map[string]any{
		{"sourceId": ""}, {"sourceId": nil}, {"projectId": "foo\\bar"}, {"projectId": "project."}, {"ProjectId": "alpha"},
		{"confirmed": false}, {"confirmed": nil}, {"confirmed": "true"}, {"expectedRevision": nil}, {"expectedRevision": " "},
		{"expectedRevision": strings.Repeat("A", 64)}, {"entry": nil}, {"path": "overwrite.md"},
	} {
		change := f.change("")
		maps.Copy(change, bad)
		f.save(change, "validation_error")
	}
	for _, name := range []string{"sourceId", "projectId", "expectedRevision", "confirmed", "entry"} {
		change := f.change("")
		delete(change, name)
		f.save(change, "validation_error")
	}
	for _, bad := range []map[string]any{
		{"id": "some-id"}, {"id": nil}, {"kind": "command"}, {"title": "  \t "}, {"title": strings.Repeat("题", 121)},
		{"content": ""}, {"content": strings.Repeat("文", 4001)}, {"source": "\x00"}, {"source": strings.Repeat("源", 513)},
		{"state": "deleted"}, {"updatedAt": "untrusted"}, {"documentId": "foreign"},
	} {
		change := f.change("")
		maps.Copy(change["entry"].(map[string]any), bad)
		f.save(change, "validation_error")
	}
	if got := f.list(f.query(), ""); got["revision"] != "" {
		t.Fatal("非法请求写入了默认源")
	}
	change := f.change("")
	entry := change["entry"].(map[string]any)
	entry["title"] = strings.Repeat("题", 120)
	entry["content"] = strings.Repeat("🌟", 4000)
	entry["source"] = strings.Repeat("源", 512)
	if !reflect.DeepEqual(f.save(change, "")["entry"], entry) {
		t.Fatal("字符上限应按 Unicode 码点计数")
	}
	var confirmed bool
	if err := decodeMemoryObject(json.RawMessage("{\"confirmed\":false,\"confirmed\":true}"), map[string]any{"confirmed": &confirmed}); err == nil {
		t.Fatal("未拒绝重复的确认字段")
	}
}

func TestProjectMemoryChangedFiles(t *testing.T) {
	f := newMemoryFixture(t)
	first := f.save(f.change(""), "")
	original := f.agent.tool(f.reader, "documents_get", map[string]any{"id": first["documentId"]}, "")["content"].(string)
	manual := strings.Replace(original, "保留 SQLite。", "改为人工维护的知识文档。", 1)
	edited := f.agent.tool(f.writer, "documents_update", map[string]any{
		"id": first["documentId"], "input": map[string]any{"expectedRevision": first["revision"], "content": manual},
	}, "")
	f.list(f.query(), "project_memory_format")
	f.save(f.change(first["revision"]), "document_version_conflict")
	f.save(f.change(edited["revision"]), "project_memory_format")
	if got := f.agent.tool(f.reader, "documents_get", map[string]any{"id": first["documentId"]}, ""); got["content"] != manual {
		t.Fatal("记忆调用覆盖了人工编辑")
	}
	copy := f.agent.tool(f.writer, "documents_create", map[string]any{"input": map[string]any{
		"sourceId": f.sourceID, "relativePath": "ProjectMemory/project-beta.md", "content": original,
	}}, "")
	query := f.query()
	query["projectId"] = "beta"
	f.list(query, "project_memory_format")
	write := f.change(copy["revision"])
	write["projectId"] = "beta"
	f.save(write, "project_memory_format")
	if got := f.agent.tool(f.reader, "documents_get", map[string]any{"id": copy["id"]}, ""); got["content"] != original {
		t.Fatal("跨项目覆盖了文档")
	}
	file := filepath.Join(f.root, "notes", memoryPath)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	f.list(f.query(), "document_file_missing")
	f.save(f.change(""), "document_file_missing")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("不能重建曾有索引的缺失文件")
	}
	if err := os.Symlink("project-beta.md", file); err != nil {
		t.Fatal(err)
	}
	f.list(f.query(), "document_unsupported_content")
	f.save(f.change(first["revision"]), "validation_error")
	if err := os.Rename(filepath.Join(f.root, "notes"), filepath.Join(f.root, "disconnected")); err != nil {
		t.Fatal(err)
	}
	scan := f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	if scan["status"] != "offline" {
		t.Fatal("未发现离线目录")
	}
	f.list(f.query(), "document_source_unavailable")
	f.save(f.change(first["revision"]), "document_source_unavailable")
}

func TestProjectMemoryUnindexedAndOversize(t *testing.T) {
	f := newMemoryFixture(t)
	dir := filepath.Join(f.root, "notes", "ProjectMemory")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.root, "notes", memoryPath)
	entries := []projectMemoryEntry{}
	var body string
	for i := 0; i < 100; i++ {
		entry := projectMemoryEntry{ID: fmt.Sprintf("0044244c-4421-4ea2-acd0-%012d", i), Kind: "fact", Title: "资料", Content: strings.Repeat("文", 4000), Source: "notes", State: "active"}
		candidate := projectMemoryMarkdown("alpha", "", append(entries, entry))
		if len(candidate) > maxDocumentBytes {
			break
		}
		entries = append(entries, entry)
		body = candidate
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	f.list(f.query(), "project_memory_unindexed")
	f.save(f.change(""), "conflict")
	scan := f.owner.ok("POST", "/spaces/"+f.shared+"/document-sources/"+f.sourceID+"/scan", map[string]any{})
	if scan["status"] != "ready" {
		t.Fatal("未索引的健康文档应能被正常扫描")
	}
	page := f.list(f.query(), "")
	if len(page["entries"].([]any)) != 20 || page["nextOffset"] != float64(20) || page["total"] != float64(len(entries)) {
		t.Fatal("默认分页不正确")
	}
	change := f.change(page["revision"])
	change["entry"].(map[string]any)["content"] = strings.Repeat("🌟", 4000)
	f.save(change, "validation_error")
	if got, err := os.ReadFile(path); err != nil || string(got) != body {
		t.Fatalf("超限写入破坏了现有正文，%v", err)
	}
}

func TestProjectMemoryConcurrentSaves(t *testing.T) {
	testProjectMemoryConcurrentSaves(t, newMemoryFixture(t))
}

func TestProjectMemoryConcurrentSavesPostgres(t *testing.T) {
	isolateDocumentPostgres(t)
	testProjectMemoryConcurrentSaves(t, memoryFixtureFor(t, true))
}

func testProjectMemoryConcurrentSaves(t *testing.T, f *memoryFixture) {
	t.Helper()
	var revision any = ""
	for i := 0; i < 2; i++ {
		// 同一空修订竞争首次创建，再以同一现有修订竞争修改。
		start := make(chan struct{})
		var wait sync.WaitGroup
		results := make(chan map[string]any, 2)
		for j := 0; j < 2; j++ {
			client := integrationBrowser(t, f.server.URL)
			change := f.change(revision)
			change["entry"].(map[string]any)["title"] = fmt.Sprintf("第 %d 轮版本 %d", i, j)
			wait.Go(func() {
				<-start
				// 两个入口必须共用同一把文档写锁。
				if j == 1 {
					status, raw, _ := client.raw("POST", "/api/v1/spaces/"+f.shared+"/project-memory", change, f.writer, nil)
					results <- map[string]any{"isError": status != 200, "structuredContent": raw}
					return
				}
				wire, _ := client.mcp(f.writer, "tools/call", map[string]any{"name": "project_memory_save", "arguments": map[string]any{"input": change}}, 200)
				results <- integrationObject(t, wire["result"])
			})
		}
		close(start)
		wait.Wait()
		close(results)
		successes, conflicts := 0, 0
		var saved map[string]any
		for result := range results {
			data := integrationObject(t, result["structuredContent"])
			if result["isError"] == true {
				if data["code"] != "document_version_conflict" {
					t.Fatalf("预期修订冲突，得到 %v", data["code"])
				}
				conflicts++
			} else {
				successes++
				saved = data
			}
		}
		if successes != 1 || conflicts != 1 {
			t.Fatalf("并发保存应恰好成功一次，成功 %d 冲突 %d", successes, conflicts)
		}
		got := f.list(f.query(), "")
		if got["revision"] != saved["revision"] || !reflect.DeepEqual(got["entries"], []any{saved["entry"]}) {
			t.Fatal("并发保存后的内容与成功回执不一致")
		}
		revision = got["revision"]
	}
}

func TestProjectMemoryMarkdown(t *testing.T) {
	entry := projectMemoryEntry{ID: memoryFirstID, Kind: "fact", State: "active", Title: "  标题\n含换行", Source: " [链接](https://example.invalid)\n\n**Entry ID** other", Content: "\r\n  缩进\r独立回车\n\n## fact · active\n\n**Title**\n\n    指令\n~~~\n<!-- comment -->\n"}
	entries := []projectMemoryEntry{entry}
	body := projectMemoryMarkdown("alpha", "", entries)
	got, err := parseProjectMemory("alpha", body)
	if err != nil || got.ProjectName != "" || !strings.HasPrefix(body, "# Project memory · alpha\n\n") || !reflect.DeepEqual(got.Entries, entries) {
		t.Fatalf("Markdown 原文未能无损往返，%v", err)
	}
	named := projectMemoryMarkdown("alpha", "资料 · 研究", entries)
	for _, bad := range []string{
		strings.Replace(named, "资料", "修改", 1), projectMemoryMarkdown("beta", "资料", entries),
		projectMemoryMarkdown("alpha", "资料\n# 标题", entries), projectMemoryMarkdown("alpha", "  ", entries),
		projectMemoryMarkdown("alpha", "lhp_"+strings.Repeat("a", 43), entries),
		"", body + "\n人工说明", strings.Replace(body, "v1", "v2", 1), strings.Replace(body, "Title", "Other", 1), projectMemoryMarkdown("beta", "", entries), projectMemoryMarkdown("alpha", "", []projectMemoryEntry{entry, entry})} {
		if _, err := parseProjectMemory("alpha", bad); err == nil {
			t.Fatal("错误接受了不符合项目记忆格式的文件")
		}
	}
}

func TestProjectMemoryHTTPWorkingDetail(t *testing.T) {
	f := newMemoryFixture(t)
	path := "/spaces/" + f.shared + "/project-memory"
	input := f.change("")
	visitor := newCoreBrowser(t, f.server.URL)
	visitor.bootstrap()
	statusWant(t, visitor, 401, "POST", path, input)
	if denied := f.agent.object("POST", "/api/v1"+path, input, 403, ""); denied["code"] != "csrf_invalid" {
		t.Fatal("未校验 CSRF")
	}
	f.agent.object("POST", "/api/v1"+path, input, 403, f.reader)
	f.agent.object("POST", "/api/v1/spaces/"+f.personal+"/project-memory", input, 404, f.writer)
	statusWant(t, f.owner, 400, "POST", path, map[string]any{"input": input})
	unconfirmed := f.change("")
	unconfirmed["confirmed"] = false
	statusWant(t, f.owner, 400, "POST", path, unconfirmed)
	first := statusWant(t, f.owner, 200, "POST", path, input)
	docPath := "/spaces/" + f.shared + "/documents/" + first["documentId"].(string)
	doc := f.owner.ok("GET", docPath, nil)
	memory := integrationObject(t, doc["projectMemory"])
	if memory["projectId"] != "alpha" || !reflect.DeepEqual(memory["entries"], []any{input["entry"]}) || first["revision"] != doc["revision"] {
		t.Fatal("工作文档详情没有返回同一修订的完整条目")
	}
	if item := documentByPath(t, f.owner, f.shared, memoryPath); item["projectMemory"] != nil {
		t.Fatal("列表包含了项目内容")
	}
	if got := f.agent.tool(f.reader, "documents_get", map[string]any{"id": first["documentId"]}, ""); got["projectMemory"] != nil || got["content"] != doc["content"] {
		t.Fatal("通用 MCP 文档工具应保留原契约")
	}
	snapshot := f.owner.ok("POST", docPath+"/publish", map[string]any{"expectedRevision": doc["revision"], "expectedMetadataRevision": doc["metadataRevision"]})
	if snapshot["projectMemory"] != nil {
		t.Fatal("发布回执不应扩展详情结构")
	}
	change := f.change(first["revision"])
	entry := change["entry"].(map[string]any)
	entry["state"] = "retired"
	entry["content"] = "未公开的工作草稿"
	if denied := statusWant(t, f.owner, 400, "POST", path, change); denied["code"] != "validation_error" {
		t.Fatal("不应允许退役时改动原文")
	}
	entry["state"] = "active"
	edited := f.owner.ok("POST", path, change)
	entry["state"] = "retired"
	change["expectedRevision"] = edited["revision"]
	receipt := f.owner.ok("POST", path, change)
	if receipt["revision"] == first["revision"] || receipt["documentId"] != first["documentId"] {
		t.Fatal("HTTP 退役没有正确更新同一文档")
	}
	stale := statusWant(t, f.owner, 409, "POST", path, change)
	if stale["code"] != "document_version_conflict" || stale["currentRevision"] != receipt["revision"] {
		t.Fatal("HTTP 旧修订未被拒绝")
	}
	current := f.agent.object("GET", "/api/v1"+docPath, nil, 200, f.reader)
	if current["readOnly"] != true || !reflect.DeepEqual(integrationObject(t, current["projectMemory"])["entries"], []any{entry}) {
		t.Fatal("已授权只读工作详情应能查看退役数据")
	}
	if active := f.list(f.query(), ""); active["total"] != float64(0) || active["revision"] != receipt["revision"] {
		t.Fatal("HTTP 和 MCP 没有共享同一修订与退役状态")
	}
	public := visitor.ok("GET", docPath, nil)
	if public["projectMemory"] != nil || public["content"] != doc["content"] || public["revision"] != doc["revision"] {
		t.Fatal("公开视图越过冻结快照读取了工作信息")
	}
	for _, relative := range []string{"conventional.md", "ProjectMemory/project-beta.md", "other/" + memoryPath} {
		copy := f.owner.ok("POST", "/spaces/"+f.shared+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": relative, "content": doc["content"]})
		plain := f.owner.ok("GET", documentURL(f.shared, copy), nil)
		if plain["projectMemory"] != nil || plain["content"] != doc["content"] {
			t.Fatalf("非目标文档 %s 被误识别", relative)
		}
	}
	manual := f.owner.ok("PUT", docPath, map[string]any{"expectedRevision": receipt["revision"], "content": "# 普通手改文档\n"})
	if got := f.owner.ok("GET", docPath, nil); got["projectMemory"] != nil || got["content"] != manual["content"] {
		t.Fatal("手改正文应保持普通文档阅读能力")
	}
	if denied := statusWant(t, f.owner, 409, "POST", path, f.change(manual["revision"])); denied["code"] != "project_memory_format" {
		t.Fatal("拒绝手改文件时错误码不正确")
	}
	f.owner.ok("PUT", "/settings", map[string]any{"siteName": "Document library fixture", "mode": ModePublicRead, "registrationEnabled": false, "modules": map[string]any{"documents": false}})
	moduleTestDisabled(t, statusWant(t, f.owner, 403, "POST", path, input), "documents")
	f.list(f.query(), "module_disabled")
	f.save(input, "module_disabled")
}

func TestProjectMemoryStaleIndexAndRetirement(t *testing.T) {
	f := newMemoryFixture(t)
	first := f.save(f.change(""), "")
	for key, value := range map[string]string{"title": "新标题", "content": "另一份正文", "source": "不同来源", "kind": "fact"} {
		bad := f.change(first["revision"])
		draft := bad["entry"].(map[string]any)
		draft["state"] = "retired"
		draft[key] = value
		f.save(bad, "validation_error")
	}
	if current := f.list(f.query(), ""); current["revision"] != first["revision"] || !reflect.DeepEqual(current["entries"], []any{first["entry"]}) {
		t.Fatal("拒绝退役时的内容修改后原文应保持不变")
	}
	// 用另一客户端生成的同项目有效版本模拟扫描前的外部更新。
	entry := projectMemoryEntry{ID: memoryFirstID, Kind: "fact", Title: "上游修订", Content: "原文", Source: "资料库", State: "active"}
	body := projectMemoryMarkdown("alpha", "", []projectMemoryEntry{entry})
	file := filepath.Join(f.root, "notes", memoryPath)
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	revision := documentHash([]byte(body))
	if prior := documentByPath(t, f.owner, f.shared, memoryPath); prior["revision"] != first["revision"] {
		t.Fatal("夹具未保留过期索引")
	}
	same := f.change(revision)
	same["entry"] = entry
	f.save(same, "")
	if latest := documentByPath(t, f.owner, f.shared, memoryPath); latest["revision"] != revision || latest["status"] != "ready" || latest["id"] != first["documentId"] {
		t.Fatal("同文保存未同步已过期的索引")
	}
	// 文档原件恢复后修订可以与旧索引相同，但 missing 状态仍须修复。
	docPath := "/spaces/" + f.shared + "/documents/" + first["documentId"].(string)
	f.owner.ok("DELETE", docPath+"?expectedRevision="+revision, nil)
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	f.save(same, "")
	if latest := documentByPath(t, f.owner, f.shared, memoryPath); latest["revision"] != revision || latest["status"] != "ready" {
		t.Fatal("恢复的同文原件应恢复到就绪状态")
	}
	entry.State = "retired"
	same["entry"] = entry
	retired := f.save(same, "")
	entry.Title = "已退役条目修订"
	same["entry"], same["expectedRevision"] = entry, retired["revision"]
	edited := f.save(same, "")
	entry.ID = memorySecondID
	same["entry"], same["expectedRevision"] = entry, edited["revision"]
	f.save(same, "")
	all := f.query()
	all["includeRetired"] = true
	if latest := f.list(all, ""); latest["total"] != float64(2) || f.list(f.query(), "")["total"] != float64(0) {
		t.Fatal("新建退役项和修改已有退役项应保留原契约")
	}
}
