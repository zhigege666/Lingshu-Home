package home

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestProjectMemoryScopes(t *testing.T) {
	testProjectMemoryScopes(t, newMemoryInbox(t, false))
}

func TestProjectMemoryScopesPostgres(t *testing.T) {
	testProjectMemoryScopes(t, newMemoryInbox(t, true))
}

func testProjectMemoryScopes(t *testing.T, f *memoryInboxFixture) {
	t.Helper()
	center := "/spaces/" + f.shared + "/project-memory"
	scopes := center + "/scopes"
	if got := f.owner.ok("GET", scopes, nil); !reflect.DeepEqual(got, map[string]any{"items": []any{}}) {
		t.Fatal("空来源不应生成虚构项目")
	}
	project := func(key, name, reviewOn string) string {
		entry := projectMemoryEntry{ID: memoryFirstID, Kind: "fact", Title: "已建档事项", Content: "正式内容", Source: "工作说明", State: "active", ReviewOn: reviewOn}
		return projectMemoryMarkdown(key, name, []projectMemoryEntry{entry})
	}
	post := func(key, body string) {
		f.owner.ok("POST", "/spaces/"+f.shared+"/documents", map[string]any{"sourceId": f.sourceID, "relativePath": projectMemoryPathPrefix + key + ".md", "content": body})
	}
	post("alpha", project("alpha", "同名项目", ""))
	post("beta", project("beta", "同名项目", "2000-01-01"))
	post("legacy", project("legacy", "", ""))
	post("wrong", project("different", "错误标题", ""))
	post("invalid", "# 普通文档")
	other := f.source(t, f.shared, "winning", false, map[string]string{memoryPath: project("alpha", "工作台", "")})
	private := f.source(t, f.personal, "private", true, map[string]string{memoryPath: project("alpha", "私人资料", "")})
	disabled := f.source(t, f.shared, "detached", false, map[string]string{memoryPath: project("alpha", "已解绑来源", "")})
	propose := func(source, key, name, title string) string {
		t.Helper()
		in := f.proposal(newProjectMemoryEntryID())
		in["sourceId"], in["projectId"], in["kind"], in["title"] = source, key, "question", title
		if name != "" {
			in["projectName"] = name
		} else {
			delete(in, "projectName")
		}
		receipt := f.propose(in, "")
		if receipt["status"] != "pending" {
			t.Fatalf("测试前置未进入确认箱，%v", receipt)
		}
		return receipt["id"].(string)
	}
	a1 := propose(f.sourceID, "alpha", "AI 原名", "范围问题一")
	a2 := propose(f.sourceID, "alpha", "AI 伪名", "范围问题二")
	accepted := propose(f.sourceID, "alpha", "AI 伪名", "已处理的问题")
	acceptPath := f.inbox + "/" + accepted
	f.owner.ok("POST", acceptPath+"/review", memoryAcceptanceFor(f.owner.ok("GET", acceptPath, nil)))
	propose(f.sourceID, "beta", "错误建议", "范围问题三")
	propose(f.sourceID, "legacy", "不应覆盖旧项目", "历史文档")
	propose(f.sourceID, "gamma", "旧的建议名", "待建一")
	propose(f.sourceID, "gamma", "待建项目", "待建二")
	propose(f.sourceID, "gamma", "", "待建三")
	ignored := propose(f.sourceID, "history", "仅有历史", "历史问题")
	f.owner.ok("POST", f.inbox+"/"+ignored+"/review", map[string]any{"action": "ignore"})
	winning := other["id"].(string)
	propose(winning, "alpha", "跨源建议", "范围问题四")
	propose(disabled["id"].(string), "alpha", "已禁用", "不可见的问题")
	statusWant(t, f.owner, 204, "DELETE", "/spaces/"+f.shared+"/document-sources/"+disabled["id"].(string)+"?expectedRevision="+disabled["revision"].(string), nil)

	listed := f.owner.ok("GET", scopes, nil)
	rows := listed["items"].([]any)
	names := map[string]string{f.sourceID + "/alpha": "同名项目", f.sourceID + "/beta": "同名项目", f.sourceID + "/legacy": "",
		f.sourceID + "/gamma": "待建项目", f.sourceID + "/history": "仅有历史", winning + "/alpha": "工作台"}
	if len(rows) != len(names) || !reflect.DeepEqual(listed, f.owner.ok("GET", scopes, nil)) {
		t.Fatalf("范围未稳定去重或未过滤不可用项目，%v", listed)
	}
	alphaIndex, betaIndex := -1, -1
	for i, raw := range rows {
		item := integrationObject(t, raw)
		source, key := item["sourceId"].(string), item["projectId"].(string)
		id := source + "/" + key
		name, ok := names[id]
		if !ok {
			t.Fatalf("出现重复或不可见的项目，%v", item)
		}
		delete(names, id)
		expected := map[string]any{"sourceId": source, "sourceName": "notes", "projectId": key}
		if source == winning {
			expected["sourceName"] = "winning"
			if i != len(rows)-1 {
				t.Fatal("来源顺序不稳定")
			}
		} else if key == "alpha" {
			alphaIndex = i
		} else if key == "beta" {
			betaIndex = i
		}
		if name != "" {
			expected["projectName"] = name
		}
		if !reflect.DeepEqual(item, expected) {
			t.Fatalf("范围不应泄露正文、路径或伪名，应为 %v ，实为 %v", expected, item)
		}
	}
	if len(names) != 0 || alphaIndex < 0 || betaIndex != alphaIndex+1 {
		t.Fatal("同名项目必须以键稳定区分")
	}
	if got := f.owner.ok("GET", "/spaces/"+f.personal+"/project-memory/scopes", nil)["items"].([]any); len(got) != 1 || integrationObject(t, got[0])["sourceId"] != private["id"] {
		t.Fatal("跨空间范围未隔离")
	}

	page := func(path, query string, total, pending, count int, next any) []any {
		t.Helper()
		got := f.owner.ok("GET", path+"?"+query, nil)
		items := got["items"].([]any)
		if got["total"] != float64(total) || got["pendingCount"] != float64(pending) || len(items) != count || got["nextOffset"] != next {
			t.Fatalf("%s?%s 范围、计数或分页错误，total=%v pending=%v len=%d next=%v", path, query, got["total"], got["pendingCount"], len(items), got["nextOffset"])
		}
		return items
	}
	personalSource := "sourceId=" + f.sourceID
	alpha := personalSource + "&projectId=alpha"
	otherAlpha := "sourceId=" + winning + "&projectId=alpha"
	page(center, "", 4, 8, 4, nil)
	page(f.inbox, "", 8, 8, 8, nil)
	page(center, personalSource, 3, 7, 3, nil)
	page(f.inbox, personalSource, 7, 7, 7, nil)
	page(center, alpha+"&reviewOnly=true", 0, 2, 0, nil)
	page(center, alpha+"&q=absent", 0, 2, 0, nil)
	page(center, personalSource+"&projectId=gamma", 0, 3, 0, nil)
	page(center, personalSource+"&projectId=beta&reviewOnly=true&q="+url.QueryEscape("同名"), 1, 1, 1, nil)
	page(center, personalSource+"&q="+url.QueryEscape("同名")+"&limit=1", 2, 7, 1, float64(1))
	page(center, personalSource+"&q="+url.QueryEscape("同名")+"&limit=1&offset=1", 2, 7, 1, nil)
	page(f.inbox, alpha+"&status=accepted&resolution=manual", 1, 2, 1, nil)
	page(f.inbox, alpha+"&status=accepted&resolution=automatic", 0, 2, 0, nil)
	page(f.inbox, personalSource+"&projectId=history&status=ignored&resolution=manual", 1, 0, 1, nil)
	page(f.inbox, alpha+"&q=absent", 0, 2, 0, nil)
	page(f.inbox, alpha+"&q="+url.QueryEscape("工作台"), 0, 2, 0, nil)
	for _, path := range []string{center, f.inbox} {
		for _, source := range []string{newID(), private["id"].(string), disabled["id"].(string)} {
			page(path, "sourceId="+source, 0, 0, 0, nil)
		}
		page(path, personalSource+"&projectId=al", 0, 0, 0, nil)
		for _, bad := range []string{"sourceId=", "sourceId=" + strings.Repeat("A", 32), "projectId=alpha", personalSource + "&" + personalSource,
			personalSource + "&projectId=", alpha + "&projectId=alpha", personalSource + "&projectId=Alpha", personalSource + "&projectId=bad%2Fkey"} {
			if got := statusWant(t, f.owner, 400, "GET", path+"?"+bad, nil); got["code"] != "validation_error" {
				t.Fatalf("非法筛选应明确拒绝，%s", bad)
			}
		}
		row := integrationObject(t, page(path, otherAlpha, 1, 1, 1, nil)[0])
		if row["projectName"] != "工作台" || row["sourceId"] != winning {
			t.Fatalf("同键跨源串项，%v", row)
		}
	}
	for i, id := range []string{a2, a1} {
		query := alpha + "&q=" + url.QueryEscape("同名项目") + "&limit=1"
		var next any = float64(1)
		if i == 1 {
			query += "&offset=1"
			next = nil
		}
		row := integrationObject(t, page(f.inbox, query, 2, 2, 1, next)[0])
		if row["id"] != id || row["projectName"] != "同名项目" {
			t.Fatalf("分页或项目正式名错误，%v", row)
		}
	}
	if item := integrationObject(t, page(f.inbox, alpha+"&q="+url.QueryEscape("AI 原名"), 1, 2, 1, nil)[0]); item["projectName"] != "同名项目" || item["id"] != a1 {
		t.Fatal("搜索提议原名应返回按正式名称显示的结果")
	}
	if item := integrationObject(t, page(f.inbox, personalSource+"&projectId=legacy", 1, 1, 1, nil)[0]); item["projectName"] != nil {
		t.Fatal("已建档但没有名称时不应采用候选伪名")
	}
	if item := integrationObject(t, page(f.inbox, personalSource+"&projectId=gamma&q="+url.QueryEscape("待建项目"), 1, 3, 1, nil)[0]); item["projectName"] != "待建项目" {
		t.Fatal("未建档候选应保留建议名称")
	}
	view := f.owner.ok("GET", f.inbox+"/"+a1, nil)
	if integrationObject(t, view["candidate"])["projectName"] != "AI 原名" || view["projectName"] != "同名项目" {
		t.Fatal("候选详情应保留原始提议与当前实际项目名")
	}

	visitor := newCoreBrowser(t, f.server.URL)
	visitor.bootstrap()
	statusWant(t, visitor, 401, "GET", scopes, nil)
	for _, token := range []string{f.reader, f.writer, f.token} {
		f.agent.object("GET", "/api/v1"+scopes, nil, 403, token)
	}
	moduleTestUpdate(t, f.owner, map[string]any{"documents": false})
	moduleTestDisabled(t, statusWant(t, f.owner, 403, "GET", scopes, nil), "documents")
}

func TestProjectMemoryScopeIndexedNames(t *testing.T) {
	key := strings.Repeat("z", 96)
	name := strings.Repeat("名", 74) + " · 名称"
	title := documentTitle(projectMemoryPathPrefix+key+".md", []byte(projectMemoryHeading+name+" · "+key))
	if got, ok := indexedProjectMemoryName(key, title); !ok || got != name {
		t.Fatal("长标题截断不应丢弃完整项目名")
	}
	for _, bad := range []string{"错误前缀 · alpha", "Project memory · Beta · other", "Project memory · <invalid> · alpha"} {
		if _, ok := indexedProjectMemoryName("alpha", bad); ok {
			t.Fatalf("错误接受索引标题 %q", bad)
		}
	}
}
