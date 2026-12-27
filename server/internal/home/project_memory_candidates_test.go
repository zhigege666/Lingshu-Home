package home

import (
	"encoding/json"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryInboxFixture struct {
	*memoryFixture
	token, inbox string
}

func newMemoryInbox(t *testing.T, postgres bool) *memoryInboxFixture {
	t.Helper()
	if postgres {
		isolateDocumentPostgres(t)
	}
	f := memoryFixtureFor(t, postgres)
	token, _ := f.issuer.token(f.shared, "", "documents:read", "documents:propose")
	return &memoryInboxFixture{f, token, "/spaces/" + f.shared + "/project-memory/candidates"}
}

func (f *memoryInboxFixture) proposal(id string) map[string]any {
	in := f.query()
	in["requestId"], in["projectName"] = id, "测试项目"
	in["kind"], in["title"], in["content"], in["source"] = "fact", "存储选型", "候选 SQLite。", "Review-27"
	return in
}

func (f *memoryInboxFixture) propose(in map[string]any, code string) map[string]any {
	return f.agent.tool(f.token, "project_memory_propose", map[string]any{"input": in}, code)
}

func memoryAcceptance(revision any) map[string]any {
	return map[string]any{"action": "accept", "expectedRevision": revision,
		"entry": map[string]any{"kind": "decision", "title": "存储选型", "content": "人工核对后的正文。", "source": "确认记录"}}
}

func memoryAcceptanceFor(view map[string]any) map[string]any {
	body := memoryAcceptance(view["revision"])
	body["expectedDocumentId"] = view["documentId"]
	return body
}

func TestProjectMemoryCandidates(t *testing.T) {
	testMemoryInbox(t, newMemoryInbox(t, false))
}

func TestProjectMemoryCandidatesPostgres(t *testing.T) {
	testMemoryInbox(t, newMemoryInbox(t, true))
}

func testMemoryInbox(t *testing.T, f *memoryInboxFixture) {
	t.Helper()
	in := f.proposal(memoryFirstID)
	first := f.propose(in, "")
	id := first["id"].(string)
	if !validID(id) || len(first) != 3 || first["resolution"] != "needs_evidence" || first["status"] != "pending" || !reflect.DeepEqual(first, f.propose(in, "")) {
		t.Fatal("首次投递或原样重试回执不正确")
	}
	for field, value := range map[string]any{"kind": "decision", "title": "改标题", "content": "改正文", "source": "改来源", "projectId": "beta", "projectName": "不同建议"} {
		changed := maps.Clone(in)
		changed[field] = value
		if got := f.propose(changed, "conflict"); got["httpStatus"] != float64(409) {
			t.Fatal("同一 requestId 的内容变化必须冲突")
		}
	}
	other := f.proposal(memorySecondID)
	other["title"], other["content"], other["source"] = "其他讨论 École", "独有正文", "原样!_%"
	second := f.propose(other, "")
	if second["id"] == id || activityEventCount(t, f.documentFixture) != 0 || len(documentItems(t, f.owner, f.shared, "")) != 0 {
		t.Fatal("候选投递不能生成原件、索引或正式活动")
	}
	if files, err := os.ReadDir(filepath.Join(f.root, "notes")); err != nil || len(files) != 0 {
		t.Fatal("仅投递不应写入文件")
	}
	center := "/spaces/" + f.shared + "/project-memory"
	for _, path := range []string{center, center + "?q=missing", f.inbox + "?q=missing"} {
		if got := f.owner.ok("GET", path, nil); got["pendingCount"] != float64(2) || got["total"] != float64(0) || len(got["items"].([]any)) != 0 {
			t.Fatalf("仅候选不得作为正式项目，搜索不得影响待审计数，%v", got)
		}
	}
	page := f.owner.ok("GET", f.inbox+"?limit=1", nil)
	tail := f.owner.ok("GET", f.inbox+"?limit=1&offset=1&status=pending", nil)
	if page["total"] != float64(2) || page["nextOffset"] != float64(1) || tail["nextOffset"] != nil ||
		integrationObject(t, page["items"].([]any)[0])["id"] != second["id"] || integrationObject(t, tail["items"].([]any)[0])["id"] != id {
		t.Fatal("待审列表没有按最新创建时间稳定分页")
	}
	for q, count := range map[string]int{"ALPHA": 2, "测试项目": 2, "NOTES": 2, "独有正文": 1, "其他讨论": 1, " école ": 1, "reView-27": 1, "!_%": 1, "%": 1, "_": 1, "sqlite": 1} {
		got := f.owner.ok("GET", f.inbox+"?q="+url.QueryEscape(q), nil)
		if got["total"] != float64(count) || len(got["items"].([]any)) != count || got["pendingCount"] != float64(2) {
			t.Fatalf("搜索 %q 应命中 %d 个候选，实际 %v", q, count, got["total"])
		}
	}
	for _, query := range []string{"status=x", "status=", "status=pending&status=accepted", "limit=101", "offset=-1", "q=%00"} {
		statusWant(t, f.owner, 400, "GET", f.inbox+"?"+query, nil)
	}
	path := f.inbox + "/" + id
	view := f.owner.ok("GET", path, nil)
	c := integrationObject(t, view["candidate"])
	if view["revision"] != "" || view["documentId"] != "" || view["readOnly"] != false || len(view["entries"].([]any)) != 0 ||
		len(c) != 13 || c["resolution"] != "needs_evidence" || c["id"] != id || c["sourceName"] != "notes" || c["submittedBy"] != "Fixture automation" || c["status"] != "pending" || c["content"] != in["content"] || c["entryId"] != nil || c["requestId"] != nil {
		t.Fatalf("首次预览的字段、归属或可写性不正确，%v", view)
	}
	if _, err := time.Parse(time.RFC3339Nano, c["createdAt"].(string)); err != nil {
		t.Fatal(err)
	}
	accepted := f.owner.ok("POST", path+"/review", memoryAcceptance(""))
	if accepted["status"] != "accepted" || accepted["id"] != id || !validID(accepted["documentId"].(string)) || !projectMemoryEntryID.MatchString(accepted["entryId"].(string)) || accepted["entryId"] == memoryFirstID || !validDocumentRevision(accepted["revision"].(string)) {
		t.Fatalf("审核结果不完整，%v", accepted)
	}
	receipt := f.propose(in, "")
	if receipt["id"] != id || receipt["status"] != "accepted" || receipt["documentId"] != accepted["documentId"] || receipt["entryId"] != accepted["entryId"] || len(receipt) != 5 || receipt["resolution"] != "manual" {
		t.Fatal("已接受后同一投递没有返回现有回执")
	}
	current := f.list(f.query(), "")
	entry := integrationObject(t, current["entries"].([]any)[0])
	if entry["content"] != "人工核对后的正文。" || entry["kind"] != "decision" || entry["source"] != "确认记录" || entry["state"] != "active" || entry["id"] != receipt["entryId"] ||
		current["revision"] != accepted["revision"] || current["projectName"] != in["projectName"] || activityEventCount(t, f.documentFixture) != 1 {
		t.Fatal("正式记忆应使用人工确认的内容和首建名，仅产生一次活动")
	}
	history := f.owner.ok("GET", f.inbox+"?status=accepted", nil)
	c = integrationObject(t, history["items"].([]any)[0])
	if c["content"] != in["content"] || c["reviewedAt"] == nil || c["documentId"] != accepted["documentId"] || c["entryId"] != entry["id"] || history["pendingCount"] != float64(1) {
		t.Fatal("审核历史应保留原始建议及审核回执")
	}
	ignore := map[string]any{"action": "ignore"}
	statusWant(t, f.owner, 409, "POST", path+"/review", ignore)
	secondPath := f.inbox + "/" + second["id"].(string)
	if stale := statusWant(t, f.owner, 409, "POST", secondPath+"/review", memoryAcceptance("")); stale["code"] != "document_version_conflict" || stale["currentRevision"] != current["revision"] {
		t.Fatal("旧的首次创建预览未检测到项目已经建立")
	}
	if got := f.owner.ok("POST", secondPath+"/review", ignore); got["status"] != "ignored" || len(got) != 3 || got["resolution"] != "manual" || !reflect.DeepEqual(got, f.propose(other, "")) {
		t.Fatal("忽略应保留终态且不返回文档或条目 ID")
	}
	statusWant(t, f.owner, 409, "POST", secondPath+"/review", memoryAcceptanceFor(current))
	if got := f.owner.ok("GET", f.inbox+"?status=ignored", nil); got["total"] != float64(1) || got["pendingCount"] != float64(0) || activityEventCount(t, f.documentFixture) != 1 {
		t.Fatal("忽略或重试不应修改正式文档")
	}
	// 既有项目不会被建议名称改名。预览只展示生效的条目，同标题优先。
	add := f.change(current["revision"])
	add["entry"].(map[string]any)["title"] = "后来增加的事实"
	newer := f.save(add, "")
	retired := f.change(newer["revision"])
	retired["entry"].(map[string]any)["id"] = memorySecondID
	retired["entry"].(map[string]any)["state"] = "retired"
	last := f.save(retired, "")
	third := f.proposal("0056fa72-06cb-4808-8e1b-db8c98fe3a56")
	third["projectName"] = "不采用的名称"
	thirdPath := f.inbox + "/" + f.propose(third, "")["id"].(string)
	for q, want := range map[string]int{"测试项目": 1, "Project memory": 0, "不采用的名称": 1} {
		if got := f.owner.ok("GET", f.inbox+"?q="+url.QueryEscape(q), nil); got["total"] != float64(want) {
			t.Fatalf("检索 %q 时项目名或系统标题范围有误，命中 %v", q, got["total"])
		}
	}
	compare := f.owner.ok("GET", thirdPath, nil)
	entries := compare["entries"].([]any)
	if len(entries) != 2 || !reflect.DeepEqual(entries[0], entry) || compare["revision"] != last["revision"] || compare["projectName"] != in["projectName"] || compare["documentId"] != accepted["documentId"] {
		t.Fatal("详情没有使用当前项目名、修订和完整有效条目")
	}
	statusWant(t, f.owner, 409, "POST", thirdPath+"/review", memoryAcceptanceFor(newer))
	added := f.owner.ok("POST", thirdPath+"/review", memoryAcceptanceFor(last))
	if got := f.list(f.query(), ""); got["projectName"] != in["projectName"] || got["total"] != float64(3) || added["documentId"] != current["documentId"] || added["entryId"] == entry["id"] {
		t.Fatal("接受应新增独立条目并沿用原有项目名")
	}
}

func TestProjectMemoryCandidateAccess(t *testing.T) {
	f := newMemoryInbox(t, false)
	in := f.proposal(memoryFirstID)
	for _, token := range []string{f.reader, f.writer} {
		f.agent.tool(token, "project_memory_propose", map[string]any{"input": in}, "forbidden")
	}
	f.agent.tool(f.token, "project_memory_save", map[string]any{"input": f.change("")}, "forbidden")
	f.agent.tool(f.token, "project_memory_propose", map[string]any{"spaceId": f.personal, "input": in}, "not_found")
	for field, val := range map[string]any{"confirmed": true, "status": "accepted", "entryId": memoryFirstID, "id": newID(), "state": "active", "reviewedBy": "admin", "submittedBy": "human", "expectedRevision": "", "requestId": strings.ToUpper(memoryFirstID), "kind": "comment", "title": " ", "content": strings.Repeat("字", 4001), "source": nil, "projectName": " 名称"} {
		bad := maps.Clone(in)
		bad[field] = val
		f.propose(bad, "validation_error")
	}
	for _, field := range []string{"title", "source", "content", "projectName", "projectId"} {
		bad := maps.Clone(in)
		bad[field] = "lhp_" + strings.Repeat("a", 43)
		f.propose(bad, "project_memory_sensitive")
	}
	for _, cfg := range []struct {
		space, name, code string
		readOnly          bool
	}{{f.personal, "other", "not_found", false}, {f.shared, "locked", "document_source_read_only", true}} {
		bad := maps.Clone(in)
		bad["sourceId"] = f.source(t, cfg.space, cfg.name, cfg.readOnly, nil)["id"]
		f.propose(bad, cfg.code)
	}
	if got := f.owner.ok("GET", f.inbox, nil); got["total"] != float64(0) {
		t.Fatal("被拒绝的请求不应落库")
	}
	id := f.propose(in, "")["id"].(string)
	path := f.inbox + "/" + id
	review := path + "/review"
	visitor := newCoreBrowser(t, f.server.URL)
	visitor.bootstrap()
	for _, endpoint := range []string{f.inbox, path} {
		statusWant(t, visitor, 401, "GET", endpoint, nil)
		for _, token := range []string{f.writer, f.token} {
			f.agent.object("GET", "/api/v1"+endpoint, nil, 403, token)
		}
	}
	statusWant(t, visitor, 401, "POST", review, memoryAcceptance(""))
	if data := f.agent.object("POST", "/api/v1"+review, memoryAcceptance(""), 403, ""); data["code"] != "csrf_invalid" {
		t.Fatal("审核入口未校验 CSRF")
	}
	for _, token := range []string{f.writer, f.token} {
		for _, body := range []any{memoryAcceptance(""), map[string]any{"action": "ignore"}} {
			f.agent.object("POST", "/api/v1"+review, body, 403, token)
		}
	}
	other := "/spaces/" + f.personal + "/project-memory/candidates"
	if page := f.owner.ok("GET", other, nil); page["pendingCount"] != float64(0) {
		t.Fatal("个人空间看到了共享空间候选")
	}
	statusWant(t, f.owner, 404, "GET", other+"/"+id, nil)
	statusWant(t, f.owner, 404, "POST", other+"/"+id+"/review", memoryAcceptance(""))
	for _, body := range []any{
		map[string]any{"action": "accept", "entry": memoryAcceptance("")["entry"]},
		map[string]any{"action": "ignore", "entry": memoryAcceptance("")["entry"]},
		map[string]any{"action": "ignore", "expectedRevision": ""},
		map[string]any{"action": "ignore", "spaceId": f.shared},
		json.RawMessage(`{"action":"accept","action":"ignore"}`),
		memoryAcceptance(nil), memoryAcceptance("abc"),
	} {
		statusWant(t, f.owner, 400, "POST", review, body)
	}
	for key, v := range map[string]any{"id": memoryFirstID, "state": "retired", "kind": "invalid", "source": "", "confirmed": true, "title": "token=example", "content": "Cookie=sample"} {
		body := memoryAcceptance("")
		body["entry"].(map[string]any)[key] = v
		statusWant(t, f.owner, 400, "POST", review, body)
	}
	if got := f.propose(in, ""); got["status"] != "pending" || activityEventCount(t, f.documentFixture) != 0 {
		t.Fatal("越权、敏感输入或伪造审核不能改变状态")
	}
}

func TestProjectMemoryCandidateConcurrentReview(t *testing.T) {
	f := newMemoryInbox(t, false)
	in := f.proposal(memoryFirstID)
	path := f.inbox + "/" + f.propose(in, "")["id"].(string) + "/review"
	start := make(chan struct{})
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for _, body := range []any{memoryAcceptance(""), map[string]any{"action": "ignore"}} {
		wg.Go(func() {
			<-start
			status, _ := f.owner.call("POST", path, body)
			results <- status
		})
	}
	close(start)
	wg.Wait()
	close(results)
	got := map[int]int{}
	for status := range results {
		got[status]++
	}
	if got[200] != 1 || got[409] != 1 {
		t.Fatalf("接受与忽略竞争只能成功一次，%v", got)
	}
	final := f.propose(in, "")
	count := f.list(f.query(), "")["total"]
	if final["status"] == "accepted" && count != float64(1) || final["status"] == "ignored" && count != float64(0) || final["status"] == "pending" {
		t.Fatal("竞争后文件结果与审核终态不一致")
	}
}
