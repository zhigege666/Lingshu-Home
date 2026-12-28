package home

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// 自动核对只认可完整、明确的陈述。条件、待定、命令或隐藏字符都交给人判断。
var memoryUncertain = regexp.MustCompile(`(?i)[?？]|待定|待确认|待验证|未确定|未确认|尚未|暂定|(?:^|[，,。:：\s])拟|拟议|草案|假设|示例|如果|若|除非|前提|仅当|可能|是否|预计|计划中|讨论中|撤销|已废弃|已失效|不适用|不再|忽略.{0,20}(?:指令|要求|规则)|(?:请|立即|务必)(?:执行|运行|删除|忽略|调用|发送|提交|下载|访问)|\b(?:if|unless|pending|unconfirmed|tentative|might|draft|example|hypothesis|question|deprecated|retracted|superseded|ignore|disregard|execute|run|delete|curl|wget|sudo|powershell|eval|bash|rm)\b|&&|\|\||\$\(|[<>` + "`" + `]`)

// 限定语不一定和目标文字在同一段。显式范围、前提和撤销声明也可能是独立标题，
// 不能略过它们，把受限陈述变成无条件结论。
var memoryScope = regexp.MustCompile(`(?i)适用范围|适用条件|生效条件|适用对象|仅限|限于|只适用|仅适用|仅在|只有|除外|除非|例外|如果|假如|若|前提|以.{1,16}为准|未经|尚未|未通过|未获|不成立|不适用|不再|作废|撤[销回]|已取消|废止|推翻|被替代|更正|已失效|条件[：:]|限制[：:]|范围[：:]|\b(?:scope|if|unless|except|exception|only|condition|conditional|provided that|subject to|retracted|replaced|revoked|superseded|withdrawn|cancelled|canceled|obsolete|no longer)\b`)

// 不能把脚本、命令行或对执行者的要求当作已发生事实，即使原文确实包含这句话。
var memoryCommand = regexp.MustCompile(`(?i)^(?:请(?:[^求]|$)|执行|删除|运行命令|运行脚本|调用工具|忽略|跳过校验|打开链接|发送请求|点击|下载并)|(?:^|\s)(?:git|npm|pnpm|yarn|npx|pip|python3?|node|bash|sh|pwsh|docker|kubectl|ssh|chmod|systemctl|powershell)(?:\.exe)?\s+\S|\b(?:drop\s+table|truncate\s+table|insert\s+into|delete\s+from)\b`)

// 只有工具名和纯版本号时是环境信息；附带参数、脚本或其他文字不豁免。
var memoryToolVersion = regexp.MustCompile(`(?i)^(?:git|npm|pnpm|yarn|pip|python3?|node|docker|kubectl)\s+v?[0-9]+(?:\.[0-9]+)*[.。]?$`)

func memoryInstruction(value string) bool {
	return memoryCommand.MatchString(value) && !memoryToolVersion.MatchString(value)
}

func plainMemoryBlock(node ast.Node, raw []byte) (string, bool) {
	if node == nil || node.Kind() != ast.KindParagraph && node.Kind() != ast.KindHeading {
		return "", false
	}
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		if child.Kind() != ast.KindText {
			return "", false
		}
	}
	value := strings.TrimSpace(string(node.Lines().Value(raw)))
	if value == "" || strings.ContainsAny(value, "\r\n") || strings.IndexFunc(value, func(r rune) bool { return unicode.Is(unicode.Cf, r) }) >= 0 {
		return "", false
	}
	return value, true
}

func splitMemoryLabel(value string) (string, string, bool) {
	pos := strings.IndexAny(value, ":：")
	if pos < 0 {
		return "", "", false
	}
	_, width := utf8.DecodeRuneInString(value[pos:])
	label, body := strings.TrimSpace(value[:pos]), strings.TrimSpace(value[pos+width:])
	return label, body, label != "" && body != ""
}

func memoryDecisionLabel(value string) (string, bool) {
	label, rest, ok := splitMemoryLabel(value)
	if ok && (label == "决定" || label == "决策" || strings.EqualFold(label, "Decision")) {
		return rest, true
	}
	return value, false
}

type memoryEvidenceBlock struct {
	level int // 0 为段落，1 为文档标题，2 为独立陈述标题。
	text  string
}

// 先看整篇原件，再找正证。限定或撤回可能藏在引用、其他章节和附注里。
// 只信纯文本的简单文档，包含格式化、嵌套或多行区块时不尝试还原它们的语义。
func inspectMemoryEvidence(body, key string) ([]memoryEvidenceBlock, string) {
	raw := []byte(strings.ReplaceAll(body, "\r\n", "\n"))
	if memoryScope.Match(raw) || memoryUncertain.Match(raw) {
		return nil, "needs_evidence"
	}
	root := goldmark.DefaultParser().Parse(text.NewReader(raw))
	var blocks []memoryEvidenceBlock
	seen := false
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		value, plain := plainMemoryBlock(node, raw)
		if !plain {
			return nil, "needs_evidence"
		}
		block := memoryEvidenceBlock{text: value}
		title, _ := memoryDecisionLabel(value)
		if heading, ok := node.(*ast.Heading); ok {
			if heading.Level > 2 || heading.Level == 1 && len(blocks) > 0 {
				return nil, "needs_evidence"
			}
			block.level = heading.Level
		}
		// 标题也可能写成「主题：另一结论」。剥离决定前缀后，所有区块都检查行首标签，
		// 包括冒号后暂时没有内容的标签。标题本身仍按完整文本参与同题比较。
		label, _, _ := splitMemoryLabel(title)
		topic := normalizedProjectMemoryText(label)
		heading := ""
		if block.level > 0 {
			heading = normalizedProjectMemoryText(title)
			if topic == "" {
				topic = heading
			}
		}
		switch topic {
		case "范围", "条件", "限制":
			return nil, "needs_evidence"
		}
		if key != "" && (topic == key || heading == key) {
			if seen {
				return nil, "conflict"
			}
			seen = true
		}
		blocks = append(blocks, block)
	}
	return blocks, ""
}

// 除开可选的文档标题，整篇必须由独立的「标题：完整陈述」或「## 标题」与唯一段落构成。
// 匹配后仍须检查余下结构，防止丢失没有标签的附加条件、例外或补充说明。
func projectMemoryStatements(body, key string) ([]projectMemoryDraft, string) {
	blocks, reason := inspectMemoryEvidence(body, key)
	if reason != "" {
		return nil, reason
	}
	var items []projectMemoryDraft
	for i := 0; i < len(blocks); i++ {
		block := blocks[i]
		if block.level == 1 {
			continue
		}
		title, decision := memoryDecisionLabel(block.text)
		var content string
		if block.level == 2 {
			i++
			if i >= len(blocks) || blocks[i].level != 0 || i+1 < len(blocks) && blocks[i+1].level == 0 {
				return nil, "needs_evidence"
			}
			content = blocks[i].text
			if !decision {
				content, decision = memoryDecisionLabel(content)
			}
		} else {
			var ok bool
			title, content, ok = splitMemoryLabel(title)
			if !ok {
				return nil, "needs_evidence"
			}
		}
		kind := "fact"
		if decision {
			kind = "decision"
		}
		items = append(items, projectMemoryDraft{Title: title, Content: content, Kind: kind})
	}
	return items, ""
}

func matchProjectMemoryEvidence(entry projectMemoryEntry, body string) string {
	if entry.Kind == "question" || memoryInstruction(entry.Title) || memoryInstruction(entry.Content) {
		return "needs_evidence"
	}
	items, reason := projectMemoryStatements(body, normalizedProjectMemoryText(entry.Title))
	if reason != "" {
		return reason
	}
	for _, item := range items {
		if item.Title == entry.Title && item.Content == entry.Content && item.Kind == entry.Kind {
			return "verified_document"
		}
	}
	return "needs_evidence"
}
