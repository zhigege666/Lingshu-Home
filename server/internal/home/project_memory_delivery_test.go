package home

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testDeliveryBranch = "release_candidate"
const testDeliverySHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const testDeliveryBatch = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
const testDeliveryVersion = "cccccccccccccccccccccccccccccccc"
const testDeliveryApp = "dddddddddddddddddddddddddddddddd"
const testDeliveryName = "example-orders"

func deliveryTestInput(kind string) map[string]any {
	v := map[string]any{"type": kind, "repository": testDeliveryName, "branch": testDeliveryBranch, "commitId": testDeliverySHA}
	switch kind {
	case "pr":
		v["prId"] = "1234"
	case "build":
		v["batchId"] = testDeliveryBatch
		v["versionId"] = testDeliveryVersion
	}
	return v
}

func deliveryOKPR() map[string]any {
	return map[string]any{"httpStatus": 200, "code": "PR_STATUS_OK", "repositoryId": "pr-orders", "prId": "1234", "sourceCommit": testDeliverySHA, "targetBranch": testDeliveryBranch,
		"currentStep": "FINISH", "status": "SUCCESS", "merged": true, "commitMatches": true, "expectedChangeMerged": true, "terminal": true, "requiresReview": false}
}
func deliveryItem(name string) map[string]any {
	return map[string]any{"moduleName": name, "applicationId": testDeliveryApp, "branch": testDeliveryBranch, "commitId": testDeliverySHA,
		"status": map[string]any{"success": true, "raw": "1", "terminal": true}}
}
func deliveryOKBuild() map[string]any {
	return map[string]any{"httpStatus": 200, "code": "BUILD_STATUS_OK", "kind": "full", "batchId": testDeliveryBatch, "versionId": testDeliveryVersion, "iterationId": "-1",
		"sourcePage": 1, "sourcePageSize": 30, "applicationIds": []string{}, "historyVerified": true, "sourceComplete": true, "batch": map[string]any{"terminal": true},
		"matchedTotal": 1, "items": []map[string]any{deliveryItem(testDeliveryName)}, "view": map[string]any{"offset": 0, "returned": 1, "hasMore": false}}
}

type deliveryFixture struct {
	*memoryInboxFixture
	cfg              deliverySettings
	calls            atomic.Int32
	mode             atomic.Value
	waiting, release chan struct{}
}

func newDeliveryFixture(t *testing.T, pg bool) *deliveryFixture {
	t.Helper()
	f := &deliveryFixture{memoryInboxFixture: newMemoryInbox(t, pg), waiting: make(chan struct{}), release: make(chan struct{})}
	f.mode.Store("")
	token, tokenID := f.issuer.token(f.shared, "", "documents:read", "documents:propose")
	f.token = token
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/mcp" || r.Header.Get("Authorization") != "Bearer static-test-only" {
			t.Error("错误的核验目标或身份")
			w.WriteHeader(403)
			return
		}
		var req struct {
			Params struct {
				Name      string
				Arguments map[string]any
			}
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("请求错误")
			return
		}
		a := req.Params.Arguments
		rev := strings.Repeat("e", 64)
		status := f.mode.Load().(string)
		result := map[string]any{}
		if req.Params.Name == "gate_tool_describe" {
			result["structuredContent"] = map[string]any{"instance_id": a["instance_id"], "tool_ref": a["tool_ref"], "schema_revision": rev}
		} else {
			if req.Params.Name != "gate_tool_invoke" || a["schema_revision"] != rev {
				t.Error("必须使用当前修订")
				return
			}
			f.calls.Add(1)
			arg := a["arguments"].(map[string]any)
			if status == "concurrent" {
				close(f.waiting)
				select {
				case <-f.release:
				case <-r.Context().Done():
				}
				w.WriteHeader(503)
				return
			}
			if status == "error" {
				w.WriteHeader(503)
				return
			}
			if status == "revoke" {
				// 在等上游时，模拟本地管理员撤销这枚令牌。两个写锁都应可立即取得。
				select {
				case f.app.documentGate <- struct{}{}:
					defer func() { <-f.app.documentGate }()
				default:
					t.Error("核验期间不应持有文档写锁")
					w.WriteHeader(500)
					return
				}
				select {
				case f.app.writeGate <- struct{}{}:
					defer func() { <-f.app.writeGate }()
				default:
					t.Error("核验期间不应持有全局写锁")
					w.WriteHeader(500)
					return
				}
				if _, err := f.app.store.DB.ExecContext(r.Context(), f.app.store.Query("UPDATE integration_tokens SET revoked_at=? WHERE id=?"), nowUTC(), tokenID); err != nil {
					t.Error(err)
					w.WriteHeader(500)
					return
				}
			}
			if status == "changed" {
				p := f.app.config.deliveryFile
				data, err := os.ReadFile(p)
				if err != nil {
					t.Error(err)
					return
				}
				if err = os.WriteFile(p, []byte(strings.Replace(string(data), "static-test-only", "rotated-test-only", 1)), 0600); err != nil {
					t.Error(err)
				}
			}
			var value any
			text := false
			switch a["tool_ref"] {
			case "mcp.tfs-mcp.tfs_get_branch":
				if arg["project"] != "Demo" || arg["repositoryId"] != "git-orders" || arg["branchName"] != testDeliveryBranch || len(arg) != 3 {
					t.Error("分支查询范围有误")
				}
				value = map[string]any{"name": testDeliveryBranch, "objectId": testDeliverySHA}
				text = true
			case "mcp.tfs-mcp.tfs_check_commit_work_items":
				if arg["project"] != "Demo" || arg["repositoryId"] != "git-orders" || arg["commitId"] != testDeliverySHA || len(arg) != 3 {
					t.Error("工作项查询范围有误")
				}
				value = map[string]any{"commitId": testDeliverySHA, "hasWorkItems": true, "workItemCount": 1, "workItems": []string{"42"}}
				text = true
			case "mcp.admin-mcp.wxp_pr_status":
				p := arg["input"].(map[string]any)
				if p["repositoryId"] != "pr-orders" || p["prId"] != "1234" || p["expectedSourceCommit"] != testDeliverySHA || len(p) != 3 {
					t.Error("PR 查询范围有误")
				}
				pr := deliveryOKPR()
				switch status {
				case "upper-sha":
					pr["sourceCommit"] = strings.ToUpper(testDeliverySHA)
				case "unverified":
					pr["expectedChangeMerged"] = nil
				case "wrong-branch":
					pr["targetBranch"] = "next"
				case "wrong-pr":
					pr["prId"] = "12345"
				case "review":
					pr["requiresReview"] = true
				case "accepted":
					pr["currentStep"] = "PROGRESSING"
					pr["merged"] = false
					pr["accepted"] = true
				case "wrong-repo":
					pr["repositoryId"] = "other"
				case "wrong-sha":
					pr["sourceCommit"] = strings.Repeat("e", 40)
				case "missing":
					delete(pr, "requiresReview")
				case "only-text":
					text = true
				}
				value = map[string]any{"result": pr}
			case "mcp.admin-mcp.wxp_build_status":
				p := arg["input"].(map[string]any)
				expectedBatch := testDeliveryBatch
				if id, ok := strings.CutPrefix(status, "batch-id:"); ok {
					expectedBatch = id
				}
				if p["kind"] != "full" || p["versionId"] != testDeliveryVersion || p["batchId"] != expectedBatch || p["sourcePage"] != float64(1) || p["sourcePageSize"] != float64(30) || p["iterationId"] != "-1" || p["branch"] != nil || p["moduleName"] != nil {
					t.Error("未锁定原构建范围")
				}
				b := deliveryOKBuild()
				b["batchId"] = expectedBatch
				detail := b["items"].([]map[string]any)[0]
				view := b["view"].(map[string]any)
				switch status {
				case "failed":
					detail["status"] = map[string]any{"raw": "2", "success": false, "terminal": true}
				case "cancelled":
					detail["status"] = map[string]any{"raw": "3", "success": false, "terminal": true}
				case "skipped":
					detail["status"] = map[string]any{"raw": "7", "success": nil, "terminal": true}
				case "batch":
					b["batchId"] = testDeliveryApp
				case "version":
					b["versionId"] = testDeliveryApp
				case "history":
					b["historyVerified"] = false
				case "source":
					b["sourceComplete"] = false
				case "not-done":
					b["batch"] = map[string]any{"terminal": false}
				case "app":
					b["applicationIds"] = []string{testDeliveryApp}
				case "only-text":
					text = true
				case "broken":
					view["hasMore"] = true
				case "split":
					detail["commitId"] = strings.Repeat("d", 40)
					b["items"] = []map[string]any{detail, deliveryItem("other")}
					b["matchedTotal"] = 2
					view["returned"] = 2
				case "later", "duplicate":
					page := p["view"].(map[string]any)
					index, _ := page["offset"].(float64)
					if index > 0 && page["continuation"] != fmt.Sprint(index) {
						t.Error("分页游标未延续")
					}
					view["offset"] = index
					b["matchedTotal"] = 6
					if index < 5 {
						if status == "later" || index != 0 {
							detail["moduleName"] = "other"
						}
						view["hasMore"] = true
						view["nextOffset"] = index + 1
						view["continuation"] = fmt.Sprint(index + 1)
					}
				}
				value = map[string]any{"result": b}
			default:
				t.Error("发出了非许可工具")
				return
			}
			if text {
				raw, _ := json.Marshal(value)
				result["content"] = []any{map[string]any{"type": "text", "text": string(raw)}}
			} else {
				result["structuredContent"] = value
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	t.Cleanup(server.Close)
	f.cfg = deliverySettings{GateURL: server.URL + "/mcp", GateToken: "static-test-only", ProposerTokenID: tokenID, SourceID: f.sourceID, ProjectID: "alpha", Branch: testDeliveryBranch,
		Repositories: map[string]deliveryRepository{testDeliveryName: {Project: "Demo", RepositoryID: "git-orders", PRRepositoryID: "pr-orders"}}}
	f.app.config.deliveryFile = filepath.Join(t.TempDir(), "delivery.json")
	data, _ := json.Marshal(f.cfg)
	if err := os.WriteFile(f.app.config.deliveryFile, data, 0600); err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *deliveryFixture) delivery(kind string) map[string]any {
	in := f.query()
	in["projectName"] = "alpha"
	in["requestId"] = newProjectMemoryEntryID()
	in["delivery"] = deliveryTestInput(kind)
	return in
}

func TestProjectMemoryDelivery(t *testing.T) { testVerifiedDelivery(t, newDeliveryFixture(t, false)) }
func TestProjectMemoryDeliveryPostgres(t *testing.T) {
	testVerifiedDelivery(t, newDeliveryFixture(t, true))
}
func testVerifiedDelivery(t *testing.T, f *deliveryFixture) {
	t.Helper()
	for i, k := range []string{"git", "pr", "build"} {
		in := f.delivery(k)
		if k == "git" {
			in["delivery"].(map[string]any)["workItemId"] = "42"
		}
		got := f.propose(in, "")
		requireMemoryResolution(t, got, "accepted", "verified_run")
		if got["evidenceType"] != "delivery" {
			t.Fatal("未标明交付核验")
		}
		count := f.calls.Load()
		if again := f.propose(in, ""); again["entryId"] != got["entryId"] || count != f.calls.Load() || again["evidenceType"] != "delivery" {
			t.Fatal("重放不应重查或重复写")
		}
		bad := maps.Clone(in)
		bad["delivery"] = maps.Clone(in["delivery"].(map[string]any))
		bad["delivery"].(map[string]any)["commitId"] = strings.Repeat("f", 40)
		f.propose(bad, "conflict")
		in["requestId"] = newProjectMemoryEntryID()
		requireMemoryResolution(t, f.propose(in, ""), "ignored", "duplicate")
		page := f.list(f.query(), "")
		if page["total"] != float64(i+1) {
			t.Fatal("已采纳数量错误")
		}
		var row map[string]any
		for _, item := range page["entries"].([]any) {
			entry := integrationObject(t, item)
			if entry["id"] == got["entryId"] {
				if row != nil {
					t.Fatal("条目 ID 重复")
				}
				row = entry
			}
		}
		if row["id"] != got["entryId"] || row["kind"] != "fact" || !strings.Contains(row["content"].(string), testDeliverySHA) {
			t.Fatal("条目内容不符")
		}
		view := f.owner.ok("GET", f.inbox+"/"+got["id"].(string), nil)
		if integrationObject(t, view["candidate"])["evidenceType"] != "delivery" {
			t.Fatal("详情缺少交付类型")
		}
	}
	if f.calls.Load() != 8 {
		t.Fatalf("探测次数不符 %d", f.calls.Load())
	}
}

func TestProjectMemoryDeliveryNegative(t *testing.T) {
	f := newDeliveryFixture(t, false)
	for _, tc := range []struct {
		kind  string
		modes []string
	}{
		{"pr", []string{"wrong-pr", "only-text", "unverified", "wrong-branch", "wrong-sha", "wrong-repo", "accepted", "review", "missing", "error"}},
		{"build", []string{"failed", "only-text", "skipped", "cancelled", "batch", "version", "app", "history", "source", "not-done", "split", "broken", "duplicate"}},
	} {
		for _, mode := range tc.modes {
			f.mode.Store(mode)
			code := "delivery_unconfirmed"
			if mode == "only-text" || mode == "error" {
				code = "delivery_unavailable"
			}
			f.propose(f.delivery(tc.kind), code)
		}
	}
	f.mode.Store("")
	for _, m := range []map[string]any{{"workItemId": "43"}, {"commitId": strings.Repeat("c", 40)}} {
		in := f.delivery("git")
		maps.Copy(in["delivery"].(map[string]any), m)
		f.propose(in, "delivery_unconfirmed")
	}
	n := f.calls.Load()
	for _, m := range []map[string]any{{"type": "x"}, {"commitId": "abcdef0"}, {"commitId": strings.Repeat("0", 40)}, {"branch": "../"}, {"workItemId": 1}, {"prId": "7"}, {"outcome": "success"}, {"token": "x"}} {
		in := f.delivery("git")
		maps.Copy(in["delivery"].(map[string]any), m)
		f.propose(in, "validation_error")
	}
	for _, field := range []string{"title", "content", "kind", "source", "evidenceDocumentId", "evidenceRevision", "reviewOn", "runReceipt"} {
		in := f.delivery("git")
		in[field] = ""
		f.propose(in, "validation_error")
	}
	for _, m := range []map[string]any{{"branch": "other"}, {"repository": "other"}} {
		in := f.delivery("git")
		maps.Copy(in["delivery"].(map[string]any), m)
		f.propose(in, "forbidden")
	}
	bad := f.delivery("git")
	bad["projectId"] = "other"
	f.propose(bad, "forbidden")
	other, _ := f.issuer.token(f.shared, "", "documents:read", "documents:propose")
	f.agent.tool(other, "project_memory_propose", map[string]any{"input": f.delivery("git")}, "forbidden")
	if n != f.calls.Load() {
		t.Fatal("校验失败后访问了外部服务")
	}
	f.mode.Store("changed")
	f.propose(f.delivery("git"), "delivery_unconfirmed")
	if f.list(f.query(), "")["total"] != float64(0) || f.owner.ok("GET", f.inbox, nil)["total"] != float64(0) {
		t.Fatal("无效提议不应留下候选")
	}
}

func TestProjectMemoryDeliveryLaterPage(t *testing.T) {
	f := newDeliveryFixture(t, false)
	f.mode.Store("later")
	requireMemoryResolution(t, f.propose(f.delivery("build"), ""), "accepted", "verified_run")
	if f.calls.Load() != 6 {
		t.Fatal("末页未核对")
	}
}
func TestProjectMemoryDeliveryFailedModule(t *testing.T) {
	f := newDeliveryFixture(t, false)
	f.mode.Store("failed")
	in := f.delivery("build")
	in["delivery"].(map[string]any)["outcome"] = "failure"
	requireMemoryResolution(t, f.propose(in, ""), "accepted", "verified_run")
	if !strings.Contains(integrationObject(t, f.list(f.query(), "")["entries"].([]any)[0])["content"].(string), "构建失败") {
		t.Fatal("不得倒置失败含义")
	}
}

func TestProjectMemoryDeliveryScope(t *testing.T) {
	if _, err := readDeliverySettings(""); err == nil {
		t.Fatal("未配置时不允许发起核验")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if (deliverySettings{}).read(ctx, "wxp_workflow", map[string]string{}, nil) == nil {
		t.Fatal("未授权工具")
	}
}

func TestProjectMemoryDeliveryRevocation(t *testing.T) {
	f := newDeliveryFixture(t, false)
	f.mode.Store("revoke")
	f.propose(f.delivery("git"), "unauthorized")
	if f.calls.Load() != 1 || f.owner.ok("GET", f.inbox, nil)["total"] != float64(0) || len(documentItems(t, f.owner, f.shared, "")) != 0 {
		t.Fatal("核验期间撤权后仍写入了记忆")
	}
}

func TestProjectMemoryDeliveryPrivateSettings(t *testing.T) {
	f := newDeliveryFixture(t, false)
	path := f.app.config.deliveryFile
	for _, url := range []string{"http://example.invalid/mcp", "https://user:pass@invalid/mcp", "https://example.invalid/mcp?q=1", "https://example.invalid/api"} {
		cfg := f.cfg
		cfg.GateURL = url
		raw, _ := json.Marshal(cfg)
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readDeliverySettings(path); err == nil || strings.Contains(err.Error(), cfg.GateToken) {
			t.Fatal("不安全的核验地址或错误泄露凭据")
		}
	}
	raw, _ := json.Marshal(f.cfg)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readDeliverySettings(path); err == nil {
		t.Fatal("权限过宽的配置不应生效")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Skip(err)
	}
	if _, err := readDeliverySettings(link); err == nil {
		t.Fatal("不应跟随符号链接")
	}
}

func TestProjectMemoryDeliveryConcurrentReceipt(t *testing.T) {
	f := newDeliveryFixture(t, false)
	in := f.delivery("git")
	f.mode.Store("concurrent")
	client := integrationBrowser(t, f.server.URL)
	ready := make(chan map[string]any, 1)
	go func() {
		defer close(ready)
		ready <- client.tool(f.token, "project_memory_propose", map[string]any{"input": in}, "")
	}()
	select {
	case <-f.waiting:
	case <-time.After(5 * time.Second):
		close(f.release)
		t.Fatal("未收到并发核验")
	}
	f.mode.Store("")
	var winner map[string]any
	func() {
		defer close(f.release)
		winner = f.propose(in, "")
	}()
	other := <-ready
	if winner["status"] != "accepted" || winner["entryId"] != other["entryId"] || winner["id"] != other["id"] || f.calls.Load() != 2 ||
		f.list(f.query(), "")["total"] != float64(1) || f.owner.ok("GET", f.inbox+"?status=accepted", nil)["total"] != float64(1) {
		t.Fatal("第二次核验失败后未回读并发提交的唯一结果")
	}
}

func TestProjectMemoryDeliveryBuildIdentifiers(t *testing.T) {
	v := deliveryTestInput("build")
	v["batchId"] = "b1"
	v["versionId"] = "v1"
	v["iterationId"] = "Sprint_12-3"
	v["sourcePage"] = 10000
	ids := make([]string, 100)
	for i := range ids {
		ids[i] = fmt.Sprintf("App_%d", i)
	}
	v["applicationIds"] = ids
	parse := func() error { raw, _ := json.Marshal(v); _, err := parseDelivery(raw); return err }
	if err := parse(); err != nil {
		t.Fatal(err)
	}
	for field, bad := range map[string]any{"batchId": "x.y", "versionId": strings.Repeat("a", 65), "sourcePage": 10001, "applicationIds": append(ids, "App_101"), "iterationId": "A/B"} {
		old := v[field]
		v[field] = bad
		if parse() == nil {
			t.Fatal("不合法的构建字段", field)
		}
		v[field] = old
	}
	f := newDeliveryFixture(t, false)
	name := strings.Repeat("r", 60)
	f.cfg.Repositories[name] = f.cfg.Repositories[testDeliveryName]
	data, _ := json.Marshal(f.cfg)
	if err := os.WriteFile(f.app.config.deliveryFile, data, 0600); err != nil {
		t.Fatal(err)
	}
	v["repository"] = name
	batch := strings.Repeat("b", 64)
	v["batchId"] = batch
	raw, _ := json.Marshal(v)
	p := projectMemoryProposal{SourceID: f.sourceID, ProjectID: "alpha", ProjectName: "alpha"}
	if _, err := p.prepareDelivery(f.app.config.deliveryFile, raw); err != nil {
		t.Fatal(err)
	}
	if len([]rune(p.Title)) > 120 || !strings.Contains(p.Content, batch) {
		t.Fatal("长批次号缺失或标题超长")
	}
}

func TestProjectMemoryDeliveryBatchCaseAndCommit(t *testing.T) {
	f := newDeliveryFixture(t, false)
	f.mode.Store("upper-sha")
	requireMemoryResolution(t, f.propose(f.delivery("pr"), ""), "accepted", "verified_run")
	for _, batch := range []string{"bA", "ba", "Ba"} {
		f.mode.Store("batch-id:" + batch)
		in := f.delivery("build")
		in["delivery"].(map[string]any)["batchId"] = batch
		requireMemoryResolution(t, f.propose(in, ""), "accepted", "verified_run")
		in["requestId"] = newProjectMemoryEntryID()
		requireMemoryResolution(t, f.propose(in, ""), "ignored", "duplicate")
	}
	if f.list(f.query(), "")["total"] != float64(4) {
		t.Fatal("不同批次不能被同题去重或误报为冲突")
	}
	name := strings.Repeat("r", 60)
	f.cfg.Repositories[name] = f.cfg.Repositories[testDeliveryName]
	data, _ := json.Marshal(f.cfg)
	if err := os.WriteFile(f.app.config.deliveryFile, data, 0600); err != nil {
		t.Fatal(err)
	}
	var last string
	for _, mid := range []string{"b", "c"} {
		d := deliveryTestInput("build")
		d["repository"] = name
		d["batchId"] = strings.Repeat("a", 32) + mid + strings.Repeat("a", 31)
		raw, _ := json.Marshal(d)
		p := projectMemoryProposal{SourceID: f.sourceID, ProjectID: "alpha", ProjectName: "alpha"}
		if _, err := p.prepareDelivery(f.app.config.deliveryFile, raw); err != nil {
			t.Fatal(err)
		}
		if last == p.Title || len([]rune(p.Title)) > 120 {
			t.Fatal("标题应区分不同的长批次并保持限长")
		}
		last = p.Title
	}
}
