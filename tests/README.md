# 测试与验收

## 项目记忆（Unreleased）

在 `server` 目录运行专项测试。测试使用临时 SQLite、脱敏文件目录和回环 HTTP 服务。要覆盖 PostgreSQL，请只将 `LINGSHU_TEST_DOCUMENT_POSTGRES_URL` 指向允许创建和清理临时 schema 的专用测试库。未配置时相应分支跳过，单独记录两种数据库的结果。

```bash
go test ./internal/home -run '^TestProjectMemory' -count=1 -v
```

- 核对同空间的跨源同名项目、同源不同项目键、只有候选的项目和无关空间。按文档源、项目筛选后，关键词和处理历史只影响匹配行，待确认数按选定范围计算。有效、待复核、已退役分别计数，同一条目只计一次。
- 核对记忆中心使用最近成功索引，详情重读原件。检查同源依据和回链、到期日 UTC 边界、跨页冲突，以及 `project_memory_list` 默认排除待复核条目、`includeReview:true` 返回检查原因。
- 核对同源原件整篇结构与完整陈述匹配后自动入库、重复忽略，复杂格式、限定语、撤销或同题冲突留待确认。核实自然语言来源仅可复用项目中唯一符合条件的依据，正式来源使用实际文件相对路径。检查原请求重放、同修订换文档、只读或跨空间拒绝、登录和 CSRF、并发处理、原件已写但索引失败时按原件补记。确认补记前的条目不会进入默认记忆检索和回链，普通记忆保存不能绕过补记。迁移用例从 023 升至 024，检查失败回滚、重跑和既有数据保留。
- 单独检查 [AgentOS 运行回执](../docs/INTEGRATIONS.md#agentos-run-receipts)的 Owner 专用授权、全部权限排除证明、额外权限或夹带正文拒绝，以及回执不能替模型结论背书。令牌目录用例见 `TestIntegrationTokenCatalogAllModeAndScope`。

在仓库根目录运行以下前端逻辑测试，核对深链、例外和历史筛选、依据与复核日期、原始建议与草稿隔离、接受时的文档 ID 和修订、异常回执及补记。浏览器交互和真实剪贴板另行验证。

```bash
node --test tests/project_memory_core.test.mjs tests/memory_inbox_core.test.mjs
```

`tests/integrations_smoke.py` 对照完整工具名称集合检查发现结果、总数与去重后的数量。当前开发版预期 104 个工具，其中 67 个为事项工具。接入时还需检查 [Codex 专用连接](../docs/DOCUMENT_LIBRARY.md#connect-codex-through-gate)只开放目录查询、项目读取和投递，不允许直接编辑、人工审核或提交受信运行回执。

### 确认箱加入前的测试记录

以下结果仅覆盖此前的项目记忆读写和复制功能。专项测试在临时 SQLite 及文件目录中通过 11 组。未配置专用 PostgreSQL 测试库时另有 2 组跳过。覆盖项目首次命名、同名项目搜索、旧文档兼容、来源显示名、疑似凭据拒绝、原样重存时列表排序时间保持不变、过期索引和恢复原件的修复、退役仅修改状态、MCP 和 HTTP 共用修订、确认与范围校验、未授权及跨空间拒绝、只读与离线源、并发创建及修改、历史和活动、分页搜索、退役、格式异常、人工编辑、同名异项目、丢失原件、文档大小上限，以及发布快照与工作详情隔离。

`tests/integrations_smoke.py` 原先列出 101 个预期名称，数量断言仍固定为 62。脚本现在从完整预期集合取数量，同时检查实际名称、总数与去重后的数量。已在全新回环 SQLite 实例通过 103 个工具的发现与既有三组 HTTP 冒烟。Go 文档和 MCP 相关回归的 SQLite 分支通过，未设置专用 PostgreSQL 测试库的分支跳过。上述结果仅覆盖后端与接口。

在仓库根目录运行 `node --test tests/project_memory_core.test.mjs`，17 项通过，覆盖项目绑定仅含四个标识、只读目录、跨项目及过期回读拒绝、异常标识拒绝、状态与类型及关键词组合筛选、中英文引用、修订号、项目名称和标识搜索、发布和改名提示、编辑与退役回读。模拟焦点事件，确认回读时新弹窗接管会取消请求，关闭后旧请求仍失效，同一弹窗内切焦不受影响。HTTP 复制测试模拟页面、Admin 弹窗、焦点转移、选区不完整、换行规范化和浏览器拒绝复制，核对未误触复制及临时元素清理，实际剪贴板行为需另行在浏览器验证。在已安装依赖的 `web` 目录运行 `npm --offline run build`，类型检查与生产构建通过。

## 紧凑编号与居中事项弹窗：Unreleased

### ① 用户体验

2026-11-15 在独立 SQLite 实例和真实 Chromium 中验证本次前端，取得 **13 个不同检查组的通过证据**。按受影响范围分批执行，不能写成一次全量 13 组运行：

| 执行 | 通过 | 跳过 | 具体范围 |
| --- | ---: | ---: | --- |
| 事项弹窗首轮 | 1 | 0 | 编号前置、单卡只显示一次、空摘要不占位、项目内隐藏重复项目标签／跨项目保留标签；随后在几何检查处停止 |
| 事项弹窗定向续验 | 8 | 1 | 四尺寸居中、背景宽度与列滚动保持、有效可访问标题、Tab 焦点限制、最大化／还原、关闭草稿保护、两种保存、保存后移列焦点、快捷键、清单／日历入口、409 冲突、未确认写入回读、独立卡片菜单，以及状态／定时草稿的居中与丢弃 |
| 既有短编号回归 | 4 | 0 | 服务端分配编号、复制编号／链接、深链编辑、四尺寸标题与按钮边界、创建已提交但响应丢失的核对、创建未提交时沿用原请求与原内容重试 |

目标尺寸为 **2560×1440、1920×1080、1600×900、2560×1080**。四尺寸断言和真实截图分别留证；人工复核了 2560×1440 与 1600×900 的截图，长标题、正文／属性列、固定保存栏均处于可用区域。没有把“构建成功”作为视觉验收。全部已通过组无未捕获的浏览器异常。

首轮几何检查暴露了两件具体问题：先把目标卡片滚入视口再量测，避免对容器外卡片作错误的同行判断；四类事项弹窗补齐显式 `aria-modal` 声明，并保持原焦点限制与可访问标题。修复后只续验失败及未执行组，未重跑已通过且相关代码未变的编号／项目上下文组。

### ② 开发体验

`npm run build`（TypeScript + Vite）通过。更新的既有浏览器脚本经过语法检查，移除原来的右侧抽屉、520px 宽度和 2200px 切换固定栏预期；其未选中功能组不计入本次执行结果。主分支已有侧栏导航修复被完整保留。

本次只改前端与文档／测试，复用已验证的原后端与一次性测试数据；没有改后端、数据库迁移或 HTTP/MCP 契约，所以不重复运行全仓库、双数据库迁移或性能套件。新截图来自隔离数据，未连接日常使用实例。

从仓库根目录，在已初始化的自有、可丢弃 loopback fixture 上运行；`UI_FIXTURES` 中保留 `url`、`username`、`password`、`shared`，站点名必须为 `Release UI fixture sqlite`：

```bash
UI_PROVIDER=sqlite UI_FIXTURES=/absolute/path/to/fixture.json OUTPUT_DIR=/absolute/path/to/results node tests/browser_work_dialog.cjs
UI_PROVIDER=sqlite UI_FIXTURES=/absolute/path/to/fixture.json OUTPUT_DIR=/absolute/path/to/short-id-results node tests/browser_work_short_ids.cjs
```

浏览器与 Playwright 不在默认路径时沿用现有 `CHROMIUM_PATH`、`PLAYWRIGHT_MODULE` 和运行库配置。新脚本支持 `UI_CHECK_MATCH`／`UI_CHECK_SKIP_MATCH`；报告记录实际通过组和跳过组。本轮续验使用 `UI_CHECK_SKIP_MATCH='^compact_card_id_and_project_context$'`，八组退出码为 0。不得在用户数据上运行造数、冲突或响应丢失用例。

### ③ AI Agent 体验

沿用真实短编号、创建 `requestId`、版本冲突和原请求核对，测试不会把创建请求 ID 当作事项链接。`data-work-save-close` 与 `data-work-maximize` 是稳定操作入口；报告保留失败、跳过与通过记录，凭据不进入输出。浏览器脚本验证的是这些具体 UI 路径，本次没有宣称重新验证所有 MCP 工具、权限场景或外部执行器协议。

## 事项侧栏与测试索引：0.3.2

### ① 用户体验

修复前按“有阻塞 → 待我处理”得到两个高亮项、错误的“全部事项”标题及仅含交集事项的结果。隔离 Chromium 复现保留失败报告和截图；修复后同时核对当前项、标题、URL、真实请求与匹配结果。组合筛选仍可使用，复合范围显示“筛选结果”，保存视图有独立当前项。

本轮有 **18 个不同具名浏览器组的通过证据**，另加英文布局变体。它们分批按风险执行，不能写成一次全量 18 组运行：

| 执行 | 通过 | 未选中/跳过 | 范围 |
| --- | ---: | ---: | --- |
| 导航主轮（中文） | 11 | 0 | 互斥快捷项、重复点击、项目/归档、组合/保存视图、搜索空态、三种布局、定时/其他页面、深链/刷新/历史、晚响应隔离、空间切换、四尺寸/主题/键盘 |
| 导航增补（中文） | 1 | 11 | 仅新增 `blocked=false` 边界；明确保持“未阻塞”查询，不能高亮全部事项 |
| 导航布局变体（英文） | 1 个已有组 | 11 | 仅四尺寸 × 浅深主题及键盘；不重复中文功能组 |
| 既有事项浏览器用例 | 3 | 10 | 创建编辑持久化、409 草稿保护/响应丢失核对、归档恢复/未保存关闭保护 |
| 既有规划浏览器用例 | 1 | 19 | 私有/共享保存视图、字段和精确深链 |
| 既有定时浏览器用例 | 2 | 10 | 业务日期/逾期，以及同日生成幂等/历史定位 |

以上各候选运行退出码均为 0，无未捕获浏览器异常；修复前专门复现退出码为 1。尺寸为 2560×1440、1920×1080、1600×900、2560×1080。布局几何断言和截图留证独立记录，不用截图数量代替功能通过数。

### ② 开发体验

新增 [browser_work_navigation.cjs](browser_work_navigation.cjs)，实际点击页面并检查请求/结果；不复制生产状态推导函数生成同义断言。使用全新 SQLite 回环夹具、独立随机账号和互不混淆的事项数据。脚本核对站点标识及空事项集，拒绝非回环地址；测试结束停止专用进程并删除凭据配置。后端未修改，复用 v0.3.1 候选二进制；最终发行由同一提交的托管构建、双库、HTTP/重启与 Docker 门禁独立验证。

在已有测试环境准备全新、自己管理的 `UI_FIXTURES` 后，从仓库根目录运行：

```sh
UI_FIXTURES=/path/to/fresh-owned-fixtures.json \
OUTPUT_DIR=/path/to/navigation-results \
PLAYWRIGHT_MODULE=/path/to/node_modules/playwright \
CHROMIUM_PATH=/path/to/chromium \
node tests/browser_work_navigation.cjs
```

夹具按既有浏览器脚本提供 `sqlite` 对象，包含 `url, username, password, shared, personal`；初始化站点名称必须为 `Release UI fixture sqlite`。它必须是新建专用实例，不能为通过标识检查而改名日常实例。环境变量 `UI_PROVIDER` 默认 `sqlite`；本轮浏览器结果仅代表 SQLite 夹具，不宣称 PostgreSQL 浏览器分支已执行。

`UI_CHECK_MATCH` 仅选择新导航脚本中的具名组，被排除的组保留在 `skipped` 中。既有 `browser_work_items.cjs` 和 `browser_work_planning.cjs` 支持同名选择；`browser_work_schedules.cjs` 使用 `UI_CHECK_SKIP_MATCH`，不能误把不识别的 MATCH 参数当作已限定范围。所有执行保留实际脚本 SHA、选择条件、源码基线和退出码。

TypeScript 类型检查与生产前端构建通过。本次运行时代码仅修改事项导航与保存视图选中样式，不增加后端查询、轮询、依赖、数据库迁移或兜底重试。发布元数据、打包检查、托管 CI 和正式制品可用性仍按 [发布规范](../docs/RELEASING.md) 分别验收。

### ③ AI Agent 体验

[Home 测试用例索引](../docs/TEST_CASES.md) 包含 **48 个场景组：24 UX、12 DX、12 AG**，每组记录优先级、前置/操作、可观察预期及真实执行入口。它是可复用设计，不表示本轮 48 组全量通过。Home 项目资料中按版本另存执行结果、失败/阻塞与发布证据，既有完成事项保持终态。

当前外部网关可能仍发布旧卡片 schema；应对照运行 Home 的短编号和 `requestId` 契约，使用已有受授权的工具重发现流程。普通搜索/describe 不等于刷新上游目录，工具可见不授予调用权限。文档写入成功也不能证明事项写入可用。本补丁不改变任何 HTTP/MCP schema 或授权范围。

## 事项性能回归：0.3.1

本轮最终对照以固定短编号基线 edbd0e0c15e68f934fc506c868931aaa6656cc84 与冻结优化候选进行；最终 0.3.1 的 147 个后端生产文件与候选逐文件一致。固定 SQL 预算、业务真实性、普通 HTTP 延迟、批量生成和真实进程空闲分别计量。19 个功能组、39 个明确 PASS scope，skip=0；测量来源、测试源码差异与局限见 [性能报告](../docs/PERFORMANCE.md) 和 [0.3.1 机器可读数据](../docs/performance-work-0.3.1.json)。V029 harness 名称保留以便复现，下文历史章节保留当时结果。

### SQL 预算与业务真实性

| 回归入口 | 覆盖范围 |
| --- | --- |
| `TestWorkBoardQueryBudget` | 常规四列 120 卡／五列 150 卡的 SQL 预算分别为 11／12；协作实际开关、返回数量与投影均核对。 |
| `TestWorkCollaborationBatchedSummary` | 批量 claim/session 投影、关闭协作后的已有认领；每批最多 500 项，6400 项集合为 13 批。 |
| `TestWorkMutationPreparedQueryBudget` | 普通状态变化最多 14 次 SQL，仍有事项、历史、周期、看板版本四次必要写入；同值保存最多 9 次且零写入，跨请求目录变化和陈旧 revision 保护继续生效。 |
| `TestWorkMutationPreparedContextReply` | 完成写入最多 22 次 SQL；最终回复包含已释放认领和唯一引用，重放最多 4 次只读查询，事件、历史与真实周期不重复。 |
| `TestWorkEmptyReferenceMutationQueries` | 新空引用不读旧 ID／执行空 DELETE；显式空文档数组仍受模块开关限制，非空引用创建、清空及原请求重放保留。 |

减少查询不能跳过认领、权限、事务回滚或真实统计记录。对应既有终态认领原子性、HTTP/MCP 权限及关系保护组按受影响范围验证；不因优化默认重跑全仓。

从 `server/` 运行，PostgreSQL 需预先配置专用可丢弃库的 `LINGSHU_TEST_STORAGE_POSTGRES_URL`；未配置而跳过不能记为通过：

```sh
go test ./internal/home -run '^(TestWorkBoardQueryBudget|TestWorkCollaborationBatchedSummary|TestWorkMutationPreparedQueryBudget|TestWorkMutationPreparedContextReply|TestWorkEmptyReferenceMutationQueries)$' -count=1 -v
```

### Linux 可选负载与诊断入口

本轮三个 v029 文件中有两个独立测试入口，第三个是共享诊断 helper；不设置启用变量时负载测试跳过。

| 文件（`server/internal/home/`） | 入口与启用变量 | 测量范围与输出 |
| --- | --- | --- |
| `work_capacity_v029_linux_test.go` | `TestWorkCapacityDiagnosticV029`；`LINGSHU_WORK_CAPACITY_DIAGNOSTIC_V029=1` | 10000 项，每种负载 200 次真实 loopback HTTP、并发 8；board/bootstrap/mixed，mixed 为 40 次普通创建加 160 次读取。`LINGSHU_WORK_CAPACITY_DIAGNOSTIC_V029_OUTPUT` 指定 JSON 文件。 |
| `work_status_v029_linux_test.go` | `TestWorkStatusDiagnosticV029`；`LINGSHU_WORK_STATUS_DIAGNOSTIC_V029=1` | 200 个 HTTP 创建事项，分两阶段进行 400 次 todo→doing→done PATCH，每阶段并发 8；核对 200 条完整周期、最终 revision=3 和错误数。`LINGSHU_WORK_STATUS_DIAGNOSTIC_V029_OUTPUT` 指定 JSON 文件。 |
| `work_diagnostic_v029_linux_test.go` | 无独立 Test 或启用变量，由前两者调用 | handler SQL 计数、CPU/RSS、分配、GC 和连接池等待；可通过下述 profile 变量保存诊断文件。 |

`LINGSHU_WORK_DIAGNOSTIC_KIND` 可限定 capacity 为 `board`、`bootstrap` 或 `mixed`，空值执行三种。SQL 探针不含 HTTP 鉴权和事务入口；状态探针回滚，不混入随后 200 个真实 HTTP 周期。原始诊断的 reads/writes 按数据库调用方法计数，`QueryRowContext` 执行的 `RETURNING` 仍属于实际写入，不能把方法计数直接当成 SQL 语义读写数。

以下为不启用 CPU profile 的比较入口，仍从 `server/` 运行；两个数据库使用各自独立 fixture，输出目录由调用者创建：

```sh
mkdir -p ../.runtime/work-performance-029

LINGSHU_WORK_CAPACITY_DIAGNOSTIC_V029=1 \
LINGSHU_WORK_CAPACITY_DIAGNOSTIC_V029_OUTPUT=../.runtime/work-performance-029/capacity.json \
LINGSHU_WORK_DIAGNOSTIC_KIND= \
LINGSHU_WORK_DIAGNOSTIC_PROFILE_DIR= \
go test ./internal/home -run '^TestWorkCapacityDiagnosticV029$' -count=1 -v

LINGSHU_WORK_STATUS_DIAGNOSTIC_V029=1 \
LINGSHU_WORK_STATUS_DIAGNOSTIC_V029_OUTPUT=../.runtime/work-performance-029/status.json \
LINGSHU_WORK_DIAGNOSTIC_PROFILE_DIR= \
go test ./internal/home -run '^TestWorkStatusDiagnosticV029$' -count=1 -v
```

需要定位原因时，另开诊断轮设置 `LINGSHU_WORK_DIAGNOSTIC_PROFILE_DIR`；可用 `LINGSHU_WORK_DIAGNOSTIC_PROFILE_PHASE` 限定阶段，例如 `sqlite-board`、`postgres-doing`，省略则采集本次运行的全部阶段。文件包括 `<阶段>.cpu.pprof` 和前后 `allocs.pprof`；profile 轮包含诊断 GC，不作为普通延迟比较样本。CPU 与分配包含同一 Go 测试进程中的 HTTP 客户端，排除独立 PostgreSQL 服务进程；初始化、迁移、造数与 profile 刷盘不计入报告的请求阶段。压力数据是有界样本，不代表最大容量或延迟承诺。

## 卡片短编号改造（0.3.0）

卡片主键改为五位起步的全实例 36 进制编号；旧长卡片 ID、W-n、旧创建参数 id 不再接受。以下是本次针对性验证入口，不是要求每次运行全仓：

- `server/internal/home/work_short_ids_test.go`：编号进位与规范性、请求键恢复及归档/权限边界、32个并发请求含16个精确重试、分页稳定性和序列不重复消耗。
- `server/internal/home/work_short_ids_mcp_test.go`：已发布工具schema、服务端分配卡片ID、按requestId核对、短号读写/移动/关系、旧号拒绝及其他资源ID边界。
- `server/internal/home/work_short_ids_migration_test.go`：SQLite/PostgreSQL真实023迁移、全部结构化引用、可见排序、视图及执行快照、指定故障后的完整回滚。历史迁移测试明确其目标版本，不用旧“不换号”断言限制023。
- `tests/browser_work_short_ids.cjs`：普通创建/复制/链接/更新、已提交但回包丢失、未提交时原请求安全重试，覆盖2560×1440、1920×1080、1600×900、2560×1080。

浏览器脚本仅用于本轮新建且由测试者拥有的loopback fixture，沿用 `UI_FIXTURES`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH`；成功后停止自建实例。PostgreSQL使用独立临时数据库；未配置环境导致的skip不算通过。并发请求中的延迟日志是本地正确性测试观察值，不是持续压测或生产容量承诺。

脚本针对当前 Go 服务的 `/api/v1`、页面 Schema 2 和独立版本的数据集信封。实际执行记录按数据库类型分别报告，不能把构建通过、未设置 PostgreSQL 环境变量的跳过结果，或旧源码的测试记录当作当前 HTTP 验收通过。

本文记录 HTTP、Go 集成、Docker、开发启动器与发布边界的不同验证范围。正式标签打包、GitHub 托管工作流和浏览器交互的状态单独说明；已经通过的服务测试不替代这些检查。

**当前源码版本以 [VERSION](../VERSION) 为准；动态状态与 MCP 的维护验证入口见下文。** 0.1.1 的首页入口与个人头像、0.1.0 的事项看板验证保留在各自章节。 0.0.11 的首页删除与跨分类拖动记录保留在对应章节。 0.0.10 的首页、资料库、组件与配置验证保留在对应章节。 0.0.9 的 MCP 默认空间、文档目录发现、只写回执和缺失原件验证保留在对应章节。 0.0.8 的首页操作收拢与页眉页脚常驻，以及 0.0.7 的首页分类／链接内容编辑、拖动排序与点击统计原始验收保留在对应章节。0.0.6 的文档活动、登录保持、行内编辑、分类文件夹和存储初始化记录保留在对应章节。导航内容与管理交互的开发验收、0.0.3 发布前复核分别记录于文末。0.0.2 的一次性实例语言、公共表单间距、数据格式说明及导航批量/草稿历史保留其原始验收记录；“0.0.2 发布前部署验收”不计作本次发行产物的验证。

**0.0.4 开发轮次为分类图标、链接删除、内网获取、弹窗、空间偏好和组件内容设置。** 这些变更已整理到 0.0.4 的日期版本记录；开发时的源码与独立浏览器结果见文末“2026-10-24 开发验收：导航内容与管理交互”，不计入 0.0.2 的既有发布记录。

**前一轮为导航批量整理与页面草稿撤销/重做的开发验收。** 其 SQLite、PostgreSQL 完整 Go 套件、纯历史核心检查和中英文浏览器工作流记录保留在“前一轮：导航批量整理与草稿历史”，不与本轮计数混合。

**上一轮为 0.0.1 初始化、首次引导、README 上手说明与发布验收。** 新增 `browser_initialization.cjs` 的运行方式、全新实例矩阵与覆盖边界见下文“上一轮：0.0.1 初始化与发布验收”。本轮通过数、构建标识及正式发布状态按实际报告补记，不从命令、脚本断言或旧结果推算。网络、模板、预置、空闲与 PostgreSQL 取消/关机修正的已有结果保留在上一轮记录中，不代表当前初始化改动已完成全部发布门槛。2026-10-19 UTC 的自动图标验收、上一轮组件的 4,458 个 HTTP 断言与 380 项浏览器检查，以及更早的 **4,450 个旧 HTTP 断言、旧 Docker 镜像检查、146 个导航/书签/布局阶段断言和 63/155 个响应式/交互断言**，均属于各自历史阶段。组数与断言数使用不同口径，各轮结果不混作当前源码的一次全量验收。

`http_smoke.py` 使用 Python 3.10+ 标准库向真实运行的服务发送 HTTP 请求，不导入后端实现。测试会创建随机账号、空间内容、书签和布局，并切换访问模式；**只能对空的、可丢弃的测试数据库执行**。不要使用演示实例或个人正在使用的数据目录。

脚本只接受回环地址（例如 `http://127.0.0.1:5188`），不使用系统代理，也不跟随重定向。首次运行会检查服务尚未初始化，并要求 `--allow-destructive`；已初始化实例会在写入测试数据前拒绝执行。请在运行服务的同一台机器执行。

## 定时事项与日期：0.2.7

v0.2.6 的发布 CI 在 `TestIntegrationHTTPMCPAndTraffic` 的旧 55 工具断言处失败（实际 62），未进入制品发布。修正保持精确总数和七个新增工具名称检查；P0 应用源码、迁移和浏览器样式未因此改变，既有功能、浏览器与性能证据保持原始运行标识。 修正后仅定向运行 `go test -race ./internal/home -run ^TestIntegrationHTTPMCPAndTraffic$ -count=1 -v`，SQLite 4.67 秒、独立 PostgreSQL schema 3.52 秒均通过（总用例 8.18 秒，退出码 0）；两个 provider 均实际执行，无跳过。Go 集成与 Python smoke 的期望名单均为 62 个唯一名称且集合完全一致。

本轮使用隔离 SQLite 回环实例和独立 PostgreSQL schema，未向日常工作库生成测试事项。源码功能、浏览器与性能验证分别记录；正式标签 CI、发行包和镜像核验仍由发布流程完成，不能从本节的候选结果推断线上实例已升级。

### 后端关键路径

| 测试组 | 实际验证范围 |
| --- | --- |
| `TestWorkScheduleCalendar` | 每日／周一至周五／每周／每月、月末跳过／最后一天、日期范围、IANA 时区、生成与截止时间的 DST 缺失分钟、重复分钟同日唯一。 |
| `TestWorkSchedulesHTTPAndMCP` | SQLite/PostgreSQL 的 CRUD、62 工具目录、配置版本、同日编辑后的生成幂等、只读／只写／来源绑定／跨空间权限、令牌撤销后的失败与显式重试。 |
| `TestWorkDatesAndLegacyReplay` | 双库可选日期与清除、旧创建哈希重放、今日／逾期过滤；空日期响应可省略。 |
| `TestWorkOverduePaginationSnapshot` | 双库两页读取跨越截止时间，后页保持首批 cutoff、总数与集合；刷新才纳入新变逾期项。 |
| `TestWorkScheduleRecoveryAndAtomicity` | 双库错过策略、最多七期、上期未完成、暂停／归档恢复、注入事务失败、八并发同日期生成。 |
| `TestWorkScheduleReferencesAndModules` | 双库引用权限、资料库关闭后的隐藏投影与保留、事项模块关闭与恢复。 |
| `TestWorkScheduleRestartRecovery` | SQLite/PostgreSQL 真实 App 关闭重开，规则与发生记录恢复，不重复创建。 |
| `TestWorkScheduleMigrationPreservesAndRollsBack` | 两库 020 保留原事项、活动、会话归属与创建哈希；迁移末尾注入失败时整体回滚。 |

以上必要分支均实际通过。纯日历组不依赖数据库；有 provider 分支的各组均实际运行两库，未将缺少环境变量的跳过结果计作通过。最初补跑修正了测试对跨空间 404 隐藏资源契约和 SQLite fixture 日期编码的预期；正式结果使用正确的隔离环境。最终日期分页修正只重跑受影响的日期组，没有重复其他已通过组。

四组既有回归 `TestWorkBoardHTTPAndMCP`、`TestWorkCreationPlacementReplay`、`TestWorkCollaborationLegacyCompatibilityAndStatusGuard` 和 `TestWorkBoardQueryBudget` 均在两库通过。查询预算仍为四列 18 SQL、五列 21 SQL，不随已存卡片数量形成 N+1。

复现时从 `server/` 使用 Go 1.26，并配置独立测试数据库。一般工作组读取 `LINGSHU_TEST_STORAGE_POSTGRES_URL`；迁移 helper 使用文档迁移测试的独立配置，按现有 provider 隔离说明设置，不能复用正在运行的 Home 数据库。

```sh
go test ./internal/home -run '^(TestWorkScheduleCalendar|TestWorkSchedulesHTTPAndMCP|TestWorkDatesAndLegacyReplay|TestWorkOverduePaginationSnapshot|TestWorkScheduleRecoveryAndAtomicity|TestWorkScheduleReferencesAndModules|TestWorkScheduleRestartRecovery|TestWorkScheduleMigrationPreservesAndRollsBack)$' -count=1 -v
```

### 浏览器与页面

`tests/browser_work_schedules.cjs` 沿用 `UI_FIXTURES`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH`，只操作独立 loopback fixture。按受影响路径续验，覆盖以下 12 类功能（含英文布局变体，共 13 个具名检查有有效 PASS 证据）；英文另外补验七组必要路径，未运行的语言重复组保持 skip，不能相加伪装成一次全量运行。

| 检查 | 覆盖 |
| --- | --- |
| 未使用入口 | 普通看板不加载定时 chunk、不请求规则／预览／记录。 |
| 日期筛选 | 今日／逾期使用服务端业务日期与截止时间，日期新增和清除。 |
| 原事项引用 | 书签取消／重选，资料库关闭保存其他字段，恢复后原文档仍在。 |
| 从事项建规则 | 复制标题、说明、下一步与授权引用，旧结果／执行记录不复制；静态标题与独立日期一致。 |
| 布局与主题 | 2560×1440、2560×1080 内嵌详情；1920×1080、1600×900 抽屉；固定标题／保存栏、内部滚动、浅深色；英文 1600 长标签。 |
| 生成与定位 | 同日重复生成返回同一事项，不覆盖已写结果；记录定位真实卡片。 |
| 编辑恢复 | 草稿离开保护、409 比较保留、丢失响应后读取核对，禁止自动换版本重发。 |
| 日历预览 | 每日／每周／月末规则、截止方式及五次预览。 |
| 历史与归档 | 32 条记录分页，规则归档／恢复。 |
| 模块与草稿 | 模块变化保留正在编辑的内容及隐藏引用，只提交实际变更的引用字段。 |
| 规则列表 | 列表分页、启停、新建入口。 |
| 关闭事项 | 冷开关闭的事项模块时不发 Work 请求；窗口内没有新增后台请求。 |

浏览器没有未捕获错误，原挂载 Markdown fixture 内容保持不变。四尺寸实际截图已人工查看；最后静态标题／日期预览／实际生成页面另行查看。原有页面结构未因新增能力被替换。fixture 的同 hash 导航不会重新读取 bootstrap，模块切换测试因此使用明确 reload 或冷开，并在恢复模块后检查完整引用；隐藏响应不作为删除证据。

TypeScript/Vite 构建、浏览器脚本语法和受影响文件 diff 检查通过。最终定时页 JS 为 34.22 KB（gzip 10.87 KB），CSS 为 6.07 KB（gzip 1.45 KB），均独立懒加载。Work 关闭后的冷开窗口 16,004 ms 内没有 Work API 请求。普通事项与定时模板共用资料引用组件，原引用回归单独验证。

### 性能与证据

[0.2.7 性能记录](../docs/PERFORMANCE.md#recurring-work--027-2026-11-14)给出未使用、暂停、未来规则、模块关闭的真实进程观测，以及旧版／候选的普通请求和集中生成对照。包括两库 2,200 条到期规则、四个独立同周期并发场景、零重复／HTTP 错误和实际查询计划。读线程有 2,000 请求上限，CPU/RSS 口径、共享主机噪声与静态内存成本均单独声明，不能作为公网容量承诺。

可复现的 opt-in 性能脚本随源码提交；原始日志、JSON 和截图保存在维护环境的 `.runtime/work-schedules-026-20261114` 与 `.runtime/work-performance-20261114`，不随发行包携带数据库、凭据或测试数据。正式发布仍须通过仓库规定的托管 CI、实际 Linux bundle 重启与公开制品／镜像核验。

## MCP 可视化配置：0.2.5

本轮补齐 0.2.4 配置只读的使用缺口。验收使用独立 SQLite 回环实例与本轮专用 PostgreSQL 集群，没有操作日常数据。以下为源码与浏览器实际验证，正式 CI、发行包、Docker 发布和用户实例升级另行核对。

| 范围 | 实际通过结果 |
| --- | --- |
| 权限与参数 | `TestMCPSettingsAccessAndValidation` 双库通过：Cookie Owner 可保存、Member 只读、PAT/匿名/CSRF 边界、两个严格布尔字段及配置来源。 |
| 并发与隔离 | `TestMCPSettingsConcurrentAndIndependentWrites` 双库通过：独立 CAS、两项原子保存、旧版本冲突、与站点/模块设置互不覆盖。 |
| 热生效与收尾 | `TestMCPSettingsRuntimeContextAndClaimCleanup` 双库通过：后续 HTTP/MCP 读取实际配置、两个开关独立、关闭后现有认领收尾；配置版本变化不改事项业务时间及业务/协作事件版本。 |
| 持久化与迁移 | `TestMCPSettingsStartupDefaultsAndRestartPersistence`、`TestMCPSettingsMigrationPreservesAndRollsBack` 双库通过：NULL 继承原启动默认值、网页保存优先、真实关闭重开、018→019 保留既有记录及迁移末尾故障整体回滚。 |
| 受影响 MCP 回归 | MCPWorkflowConfiguration、MCPCollaborationConfiguration、MCPWorkflowContextAndGatewayDiscovery、MCPCollaborationDiscoveryAndCapabilities、MCPCollaborationSameTokenWorkflow 通过；有数据库分支的用例实际覆盖 SQLite/PostgreSQL。 |
| 浏览器 | `browser_mcp_settings.cjs` 的 7 个不同检查组通过，覆盖下表；无未处理页面异常。浏览器使用 SQLite。 |
| 构建与静态 | Go 编译、最终 TypeScript/Vite 构建、浏览器脚本语法及 `git diff --check` 通过。Vite 既有包体提示保留，不据此推算全部页面已验收。 |

后端一次定向运行结果为 **50 PASS（包括父项与子项）、0 FAIL、0 SKIP**，不能把该数字当成 50 个独立顶层测试。专用 PostgreSQL 集群在验证后已正常停止；未重复执行已通过且代码未变化的测试。

| 浏览器检查组 | 实际结果 |
| --- | --- |
| `startup_source_unknown_noncommit_and_explicit_persistence` | 通过；启动来源与显式持久化，结果未知时不把相同启动值误认成已保存 |
| `owner_four_sizes_keyboard_busy_and_navigation_guards` | 通过；Owner 开关/保存、四尺寸、键盘、忙碌状态和页签/空间草稿守卫 |
| `conflict_merges_only_locally_changed_fields` | 通过；真实并发冲突，保留并比较草稿，仅合并本地修改字段；取消采用已读到的当前值 |
| `rejected_save_and_lost_success_retain_reconcile_draft` | 通过；明确失败保留输入，实际写入后中断响应并先核对，避免重复保存 |
| `disabled_work_module_keeps_settings_visible_editable` | 通过；事项模块关闭后仍可查看和保存 MCP 配置 |
| `two_pages_hot_collaboration_refresh_preserves_work_draft` | 通过；另一页面保存后自动更新，正文与协作记录草稿保留；关闭后复制/清空、重开恢复，未知提交保留原标识并只核对、不重复 POST |
| `member_sees_actual_readonly_values_and_server_denies_write` | 通过；显示真实只读值，保存入口不可用，直接写请求由服务端拒绝 |

四尺寸为 **2560×1440、1920×1080、1600×900、2560×1080**，均完成几何检查与实际截图目视复核；并发比较、成员只读和协作关闭后草稿/未知提交状态截图也已检查。首次 owner 组发现 Radix 页签自动激活在“继续编辑”弹窗关闭回焦时再次触发导航，草稿本身没有丢失。修复此组页签为手动激活后，只补跑失败组与尚未执行的组，没有重跑已通过的 startup 组。

维护证据位于 `.runtime/mcp-settings-025-20261114/`：后端 `mcp-settings-tests-status.json` 与日志；首次浏览器 `sqlite-950y8j3d` 保留 startup 通过和原焦点失败记录，`sqlite-elso673m` 包含修复后其余 6 组通过；最终前端 `frontend-build-v4-status.json`。运行凭据、数据库、日志和截图不加入源码或发行包。

从 `server/` 运行最小后端入口；`LINGSHU_TEST_STORAGE_POSTGRES_URL` 必须指向专用可丢弃测试库，跳过不能计为通过：

```bash
go test ./internal/home -run '^(TestMCPSettings.*|TestMCPWorkflowConfiguration|TestMCPCollaborationConfiguration|TestMCPWorkflowContextAndGatewayDiscovery|TestMCPCollaborationDiscoveryAndCapabilities|TestMCPCollaborationSameTokenWorkflow)$' -count=1 -v -timeout=240s
```

浏览器脚本使用 `UI_FIXTURES`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH`，以 `UI_CHECK_MATCH` 选择检查组。只接受本轮拥有、站点名为 `Release UI fixture <provider>` 的新建回环夹具；首次来源组需要尚未保存 MCP 设置的干净数据库。脚本会修改实例设置、创建成员和事项，禁止指向日常实例。公开配置说明见 [MCP 集成](../docs/INTEGRATIONS.md) 和 [接口](../docs/API.md)。

## 多 Agent 与多会话协作：0.2.4

本轮从 0.2.3 实施可选协作能力，使用独立 SQLite 回环实例与专用 PostgreSQL 集群；没有操作日常数据。以下为发布前源码验收，不代表用户实例或 Gate 已升级。

| 范围 | 实际通过结果 |
| --- | --- |
| 配置与 MCP | TestMCPCollaborationConfiguration；DiscoveryAndCapabilities、SameTokenWorkflow 的 SQLite/PostgreSQL 分支。覆盖默认关闭、CLI/环境优先级、独立 workflow、55工具/21事项工具、发现摘要、完整 schema、JSON text 与 structuredContent、一令牌多会话、缩权/撤销和 Bearer 禁止人工 resolve。 |
| 认领和事件 | TestWorkCollaborationContentionRecoveryAndOffProtection、EventsSnapshotAndIsolation、TerminalReleaseAtomicAndReplay、LegacyCompatibilityAndStatusGuard 双库。覆盖并发唯一认领、旧代次拒绝、过期核实恢复、关闭后保护、事务故障回滚、签名分页、原创建请求重放及状态配置旁路。 |
| 数据迁移 | TestWorkCollaborationMigrationPreservesAndRollsBack：SQLite/PostgreSQL 的 017→018 保留事项、资料关系、token 与活动；重复启动不重复迁移；末尾注入失败后整体回滚。 |
| 批量读取 | TestWorkCollaborationBatchedSummary 双库验证 120 张 active/released 卡片只做一次摘要 JOIN；TestWorkBoardQueryBudget 双库验证查询上界随状态数、不随卡片数增长。未重跑大样本 P95。 |
| 既有回归 | WorkBoardHTTPAndMCP、MCPWorkflowContextAndGatewayDiscovery 双库，以及 MCPWorkflowConfiguration、MCPTaskBoundaryGuidance 通过。旧 IntegrationHTTPMCPAndTraffic 本地 SQLite 通过；其 PostgreSQL 分支缺少独立环境变量而跳过，不能记为已测，由正式 CI 的独立库门禁覆盖。 |
| 浏览器 | browser_work_collaboration.cjs 的 5 个不同检查组通过：同 token 双会话真实 MCP→UI 交接与旧写阻断；进展刷新保留人工草稿；人工解除和提交响应丢失后的原 ID 核对；四尺寸/长内容/键盘/明暗主题与断点草稿；默认关闭的旧 MCP CRUD。浏览器使用 SQLite。 |
| 静态/构建 | Go 编译、TypeScript、Vite、脚本语法及仓库版本检查通过。Vite 保留既有大包体提示。Git、正式 CI、Docker/发行包及实际部署分别核对。 |

首次正式 main CI 的旧 TestMCPBoundSpace 捕获整体 contextVersion 被升到 2 的兼容性变化。协作只是追加可选字段，已保留整体 contextVersion=1，由 collaboration.version=1 单独标识；原 BoundSpace 断言不修改，另补原空间与能力字段兼容断言。修正后定向复验，再进入正式门禁。

四尺寸为 **2560×1440、1920×1080、1600×900、2560×1080**。验收发现 2200px 侧栏/弹窗切换可能重建协作子组件并丢弃草稿，已将状态和异步请求生命周期提升到稳定 WorkEditor，再验证记录草稿、原因/勾选、展开与分页、原 operationId 和 pending 请求保留。人工核实弹窗、1600深色详情和实际截图已目视检查；无未处理页面异常。

后端初次失败中的跨空间 403/404 预期与 PostgreSQL 复合键比较排序均为测试夹具问题：遵循已有 404 隔离规则、稳定排序后只补测相应失败路径。首次命令退出码仍保留为 1；不能把后续分支通过写成初次整轮全绿。

浏览器脚本要求 UI_FIXTURES、OUTPUT_DIR、PLAYWRIGHT_MODULE、CHROMIUM_PATH，只接受本轮拥有的新建回环 fixture。UI_CHECK_MATCH 可筛选组；协作开启和默认关闭须分别运行。记录响应丢失用实际 route.fetch 完成服务端写入，再中断响应和首次核对，恢复后验证只保留一条人工记录。不要指向已初始化的日常实例。

维护回执：本轮 .runtime/collaboration-024-20261114 下的 backend-tests、backend-tests-v2、backend-migration-pg-final、query-budget-tests；浏览器 sqlite-2a2r1mpp（前两组）、sqlite-mjjdvrrz（修复后人工解除/未知结果）、sqlite-cuek5waa（四尺寸）、sqlite-4ye8edir（默认关闭）。运行日志与截图不进入源码或发行包。

## 默认空间配置入口：2026-11-14

“默认打开空间”从页头迁入**管理中心 → 我的资料 → 浏览偏好**。页头保留快捷空间切换；偏好仍属于此浏览器中的当前账号，立即保存且不写服务端资料，也不清除个人资料、头像或密码草稿。当前标签页已手动选择的空间继续优先。

本轮按受影响范围执行 **5 个不同的浏览器检查组**，使用独立 SQLite 回环夹具：

| 检查组 | 本轮实际结果 |
| --- | --- |
| `default_space_preferences_save_in_profile_without_disrupting_drafts` | 通过；切换默认值时保持当前路由、空间和个人资料草稿，不发送服务端写请求；保存反馈自动清空，同账号另一标签页修改后同步 |
| `default_space_settings_four_sizes_keyboard_and_storage_failure` | 通过；2560×1440、1920×1080、1600×900、2560×1080 四尺寸、原生 radio 焦点与 localStorage 被拒绝时的错误反馈和快捷空间切换 |
| `four_pages_four_sizes_share_header_geometry` | 通过；首页、资料库、事项、管理页四页 × 四尺寸，共 16 个布局组合，空间控件移除偏好按钮后位置保持一致 |
| `space_account_menus_keyboard_and_profile_preserve_session` | 通过；四页空间及账号菜单、键盘、回焦和个人资料入口保持会话，页头不再出现默认空间设置按钮 |
| `long_names_keep_primary_actions_and_global_controls_reachable` | 独立补验通过；四页长账号名、空间名及站点名下主要操作与完整可访问名称可用 |

入口为 `browser_app_header.cjs`，沿用 `UI_CHECK_MATCH` 定向筛选。两项 `default_space_` 检查使用具有私人空间的 `private_multi` 夹具；既有公开访客检查使用其原访问模式。不得对日常实例运行这些写入检查。

首次组合运行中的长名称组失败，是测试通过 API 改名后仅切换 hash、仍读到已挂载的旧 bootstrap。该用例现明确刷新并等待新账号和空间名称，清理后也刷新已恢复名称；只补跑失败组，不重复已通过组。维护回执位于 `.runtime/preferences-audit-20261114/`：`sqlite-gxg87fvq`（2 项偏好）、`sqlite-l8vtcodc`（2 项已通过页头检查及原失败记录）、`sqlite-0pr0c3sp`（长名称独立补验）。

`browser_space_preference.cjs` 的配置入口、空间选择器和退出操作已同步到当前页面；其真实双账号、固定默认／记忆、失败请求和旧记录迁移等既有场景保留。**本轮没有完整重跑这份独立脚本**，不把历史结果计入上述 5 组。以上是受影响前端路径的验证，不代表本次重新验收全部功能、PostgreSQL、正式发布或用户日常部署。

## MCP 已完成事项边界：0.2.3

指南 v2 与事项列表、创建和更新工具的前部说明区分同轮续接和已结束交付。定向执行 `TestMCPTaskBoundaryGuidance`、`TestMCPWorkflowConfiguration`、`TestMCPWorkflowContextAndGatewayDiscovery` 已通过：覆盖开关、模块与读写能力分支、网关 300 字摘要中的引导入口和任务边界，以及关闭工作流时显式创建并纠正重开的原有 CRUD。

本次定向检查使用 SQLite 夹具，未将缺少 PostgreSQL 环境时的跳过计为双数据库通过。后续正式发布必须另行通过已有的托管双数据库、HTTP、Docker 和制品门禁；开发工作区构建、浏览器证据、正式制品和日常实例部署分别记录。

## 四页统一页头：0.2.2

本轮只改变前端页头和对应操作入口，未修改服务端、MCP schema、权限或数据库。浏览器验证使用独立 SQLite 回环夹具；结果不代表用户日常实例已升级，也不代替正式发布 CI 和公开制品验证。

| 入口 | 实际通过范围 |
| --- | --- |
| `browser_app_header.cjs` | 8 组：四页 × 2560×1440、1920×1080、1600×900、2560×1080；高度、品牌、标题、空间边框与入口位置；账号/空间/页面菜单、键盘和回焦；主题持久化且不写页面配置；长名称、访客；后台真实新增/导入/列表编辑入口；资料库说明草稿的账号与空间导航保护。 |
| `browser_home_shell.cjs` | 7 组：上述四尺寸及 390×844，内部滚动、草稿保护、布局预览、iframe 菜单焦点和两次 Escape、显式关闭自定义页眉页尾。 |
| `browser_work_context.cjs` | 仅 2 组定向执行：`module_switches_preserve_data_and_block_disabled_routes`、`module_navigation_and_shutdown_preserve_unsaved_drafts`。模块关闭/重开和草稿保留通过，不将未运行的其他组计入本轮。 |

共 17 个不同检查组通过。首次视觉复核发现旧通用 h1 规则和首页 button 重置分别影响标题字号、空间边框，修正后重跑受影响的 6 个页头检查组；之后补验 2 组实际操作。导入控件定位按真实关联标签“HTML 书签文件”修正，未改变产品行为。最终四页页头和 1600×900 事项页、深色账号菜单已人工目视复核。

`browser_app_header.cjs` 接受与事项夹具相同的 `UI_FIXTURES`、`UI_PROVIDER`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH`，只允许新建、可丢弃的回环 fixture；`UI_CHECK_MATCH` 可定向筛选组名。它会在夹具内改变名称、主题/空间偏好和说明草稿，不能指向日常实例。报告与截图保存在调用方指定的私有目录，不加入源码或发布包。

维护证据位于 nx11 `.runtime/header-unification-20261113/`：`sqlite-2s7y_fjp`（6 组页头）、`sqlite-1tuew5e8`（2 组补验）、`sqlite-w6auuas9`（7 组首页）、`sqlite-d5g5ghpd`（2 组模块）。新增链接/分类/导入弹层本轮覆盖打开、无修改取消和焦点恢复；输入后使用浏览器后退的草稿保护属于既有缺口，未宣称覆盖。

## 动态状态、令牌生命周期与首页预览：0.2.0

2026-11-13 在独立 SQLite 回环夹具和专用 PostgreSQL 测试环境完成受影响路径验证。旧令牌不自动扩权；编辑权限、有效期或名称保留原令牌值，全部权限由用户显式选择。浏览器验证使用新建测试账号和数据，没有操作日常实例。

| 验证 | 实际结果与范围 |
| --- | --- |
| 动态状态与事项回归 | `TestWorkStatusesCatalogAndSemantics`、`TestWorkStatusesRetirementReferencesAndReplay`、`TestWorkStatusesConcurrencyAndScope`、`TestWorkStatusesLateFailureRollsBackBatch`、`TestWorkBoardHTTPAndMCP` 的 SQLite/PostgreSQL 分支通过。覆盖状态语义、默认值、退役迁移、归档关联、原请求重放、并发及整体回滚。 |
| 数据迁移 | `TestWorkStatusesMigrationPreservesAndRollsBack` 与 `TestIntegrationTokenMigrationPreservesLegacyTokens` 的 SQLite/PostgreSQL 分支通过；014 另含注入失败后的事务回滚。保留既有事项、引用、排序及旧令牌绑定与摘要，不把旧令牌改成全部权限或永久有效。 |
| 令牌权限关键路径 | 令牌编辑、有效期与失效、全部权限与范围、创建/编辑共享校验 4 个后端测试组的 SQLite/PostgreSQL 分支通过。验证原 PAT 的即时增减权、Cookie/CSRF/本人边界、未来业务动作展开、只读及来源限定、撤销与删除记录。 |
| MCP 与既有集成 | `TestMCPWorkStatusDiscoveryAndMutation`、`TestIntegrationHTTPMCPAndTraffic` 通过；后者覆盖 SQLite/PostgreSQL，PostgreSQL 使用全新独立 Schema。当前目录为 46 个工具，其中 12 个 work 工具；校验缺少 work 权限仍可发现工具、调用授权、结构化输入、稳定 Schema 及只写信息边界。 |
| 看板浏览器 | `browser_work_items.cjs` 的 7 个检查组通过。覆盖编辑、拖动/键盘移动、冲突草稿、归档恢复、动态状态维护和迁移、列表切换及轻量版本刷新。 |
| 令牌浏览器 | `browser_integration_tokens.cjs` 的 6 个检查组通过。原 PAT 由无 Cookie 的独立上下文验证；覆盖同一令牌编辑、永久/有限有效期、全部/自定义权限切换、冲突读回、撤销后删除，2560×1440 与 1600×900 表单可达。 |
| 首页预览浏览器 | `browser_navigation_preview.cjs` 的 4 个检查组通过：四种桌面尺寸的默认 6 张预览和同行“查看全部”、键盘打开与隐藏记录访问、简约/应用图标布局、目录视图整行入口。首次焦点断言早于弹窗关闭后的焦点恢复；只修正等待条件后定向重测相关组，未改产品代码或重复通过的四尺寸组。 |
| 构建和静态检查 | Go 服务构建、TypeScript/Vite 生产构建、修改脚本的语法检查、版本一致性、仓库结构检查及 `git diff --check` 通过。Vite 既有入口体积警告保留。 |

看板与首页预览覆盖 **2560×1440、1920×1080、1600×900、2560×1080**。浏览器报告没有未处理页面异常；最终目视复核了四尺寸看板、动态状态管理、令牌编辑及修复后的首页预览。浏览器使用 SQLite，不能据此推算 PostgreSQL 浏览器已执行。后端首次执行中的两个夹具问题（旧共享测试库的加密键不匹配、旧令牌迁移夹具引用了错误来源类型）已改用隔离 Schema／正确来源夹具，并只重跑失败用例通过。

本节记录发布前源码验证；正式 CI、发行镜像、Release 资产与用户实际运行实例的升级另行核对，不由这些测试结果推算已发布或已部署。

## 动态状态与 MCP 自描述：维护验证入口

当前契约是每空间 1～64 个动态状态，事项继续引用稳定键；详情、看板和列表返回语义元数据，目录接口额外返回未归档/已归档使用计数。MCP 共 55 个工具，其中 21 个属于事项领域；日常维护状态不改变 MCP Schema。下面记录测试入口和覆盖范围，实际运行结果与发布证据应按对应源码和环境另外记录，不将历史报告换标为本轮结果。

| 用例 | 覆盖范围 |
| --- | --- |
| `TestWorkStatusesCatalogAndSemantics` | 状态目录、默认状态、名称/类型规则及动态查询语义 |
| `TestWorkStatusesRetirementReferencesAndReplay` | 状态退役、包含归档事项的迁移、资料关联和原创建请求重放 |
| `TestWorkStatusesConcurrencyAndScope` | 并发版本、空间和 PAT 权限边界 |
| `TestWorkStatusesLateFailureRollsBackBatch` | 批次后段失败时整体回滚 |
| `TestWorkStatusesMigrationPreservesAndRollsBack` | SQLite/PostgreSQL 的 014 迁移、既有数据保留与失败回滚 |
| `TestMCPWorkStatusDiscoveryAndMutation` | 12 个 work 工具发现、默认空间、结构化批次、动态默认值与元数据、目录变化不改 Schema、HTTP/MCP 错误等值及只写回执/错误信息边界 |
| `TestWorkBoardHTTPAndMCP` | 既有事项/项目、排序、关联、归档与权限回归 |

从 `server/` 运行定向后端入口；PostgreSQL 的 `LINGSHU_TEST_STORAGE_POSTGRES_URL` 必须指向专用可丢弃测试库，跳过分支不能记为通过：

```bash
go test ./internal/home -run '^(TestWorkStatusesCatalogAndSemantics|TestWorkStatusesRetirementReferencesAndReplay|TestWorkStatusesConcurrencyAndScope|TestWorkStatusesLateFailureRollsBackBatch|TestWorkStatusesMigrationPreservesAndRollsBack|TestMCPWorkStatusDiscoveryAndMutation|TestWorkBoardHTTPAndMCP)$' -count=1 -v
```

`integrations_smoke.py` 核对当前 55 个唯一工具名称，`TestIntegrationHTTPMCPAndTraffic` 的目录断言应与其保持一致。`TestMCPWorkStatusDiscoveryAndMutation` 使用缺少 work scope 的有效旧 Token 验证工具仍可发现，实际调用才被拒绝；因此“网关看不到看板工具”和“调用没有权限”应分别诊断。工具说明、字段来源及错误恢复数据直接经 MCP 提供，不要求 Agent 安装额外 Skills。浏览器布局、迁移恢复、发行镜像和实际运行实例仍按各自检查范围记录。

## 访问令牌编辑与生命周期：维护验证入口

`tests/browser_integration_tokens.cjs` 复用事项浏览器套件的独立夹具配置与 Cookie/CSRF 认证方式，默认 `UI_PROVIDER=sqlite`。脚本仅接受回环 HTTP 地址，在任何写入前核对 `Release UI fixture <provider>` 站点名与已初始化状态，并确认测试账号可见所给空间。必须使用新建的可丢弃夹具，不能把日常实例改名后运行。

| 检查组 | 覆盖范围 |
| --- | --- |
| `create_token_and_close_one_time_secret` | 创建仅导航读取的令牌，核对并关闭一次性明文框；原 PAT 读取看板被拒绝 |
| `edit_original_token_scopes_preserves_expiry` | 编辑同一令牌名称并增加事项读写，原 PAT 立即可用；默认编辑保留原到期时间 |
| `permanent_all_permissions_on_same_token` | 将同一令牌改为永久有效和全部权限，核对列表中的 `expiresAt:null`、`permissionMode:all` 及当前有效动作展开，原 PAT 继续可用 |
| `return_to_selected_and_revoke_scopes_immediately` | 改回自定义权限和有限期，再逐次去除事项写入/读取，原 PAT 的后续请求立即被拒绝 |
| `revision_conflict_keeps_draft_and_reads_current` | 真实并发修改造成版本冲突，保留草稿；读回不覆盖草稿，采用最新值不再发送写请求 |
| `revoke_then_delete_only_the_revoked_record` | 有效令牌不提供删除记录；撤销后原 PAT 为 `401`，记录可删除，列表移除后旧 PAT 仍被拒绝 |

运行方式：

```bash
UI_FIXTURES=/absolute/path/to/ui-fixtures.json UI_PROVIDER=sqlite OUTPUT_DIR=/absolute/path/to/token-ui-output PLAYWRIGHT_MODULE=/absolute/path/to/playwright CHROMIUM_PATH=/absolute/path/to/chromium node tests/browser_integration_tokens.cjs
```

夹具 JSON 的 provider 条目需要 `url`、`username`、`password`、`shared`；服务应由测试者独立准备和停止，脚本不启动服务或直接修改数据库。原 PAT 保存在内存，并使用没有 Cookie 的独立浏览器上下文探测权限，避免登录态掩盖授权失败。操作选项从 `/integrations/token-actions` 获取，不硬编码当前中文标签或权限列表。脚本同时检查未处理的页面异常、2560×1440 和 1600×900 表单边界与保存控件可达性，保存两张关闭明文框后的表单截图；不会截图一次性令牌框或把明文令牌、密码、Cookie 写入报告。

`integration-tokens-report.json` 记录各检查组、几何结果、HTTP 状态与截图文件名。结束时仅清理本轮创建的令牌（先撤销再删除记录），探测用事项会归档。断言覆盖范围不代表已执行通过；实际结果须随对应源码、数据库和浏览器环境单独记录，不能由单一 SQLite UI 结果推算双数据库通过。

后端维护入口包含以下 SQLite/PostgreSQL 用例：

| 用例 | 覆盖范围 |
| --- | --- |
| `TestIntegrationTokenEditingAndLivePermissions` | 原 PAT 的 HTTP/MCP 权限立即增减、固定绑定、并发版本、Cookie/CSRF/本人边界、撤销和记录删除 |
| `TestIntegrationTokenExpiryAndInvalidation` | 有限期、永久有效、过期显式续期、失效与撤销不可复活 |
| `TestIntegrationTokenCatalogAllModeAndScope` | 动作元数据、全权展开、自定义模式切换、源限定和只读账户边界 |
| `TestIntegrationTokenCreateAndEditShareValidation` | 创建和编辑的权限依赖、非法动作、固定范围及显式有效期校验 |
| `TestIntegrationTokenMigrationPreservesLegacyTokens` | `015_integration_token_management.sql` 保留已有四种状态的令牌字段，新列默认不扩权 |

从 `server/` 执行；PostgreSQL 必须配置专用可丢弃测试库的 `LINGSHU_TEST_STORAGE_POSTGRES_URL`，跳过结果不能算作通过：

```bash
go test ./internal/home -run '^TestIntegrationToken(EditingAndLivePermissions|ExpiryAndInvalidation|CatalogAllModeAndScope|CreateAndEditShareValidation|MigrationPreservesLegacyTokens)$' -count=1 -v
```

## 首页入口与个人头像：0.1.1

2026-11-13 在独立 SQLite 回环夹具和专用 PostgreSQL 测试库完成受影响路径验证。首页资料库、看板改为直接入口；头像菜单承接统计、布局、管理、视图和账号操作，主题按钮独立显示，移除手动刷新项。个人头像采用当前 Cookie 会话与 CSRF 保护，不增加 PAT 或 MCP 的个人头像写权限。

| 验证 | 实际结果与范围 |
| --- | --- |
| 新头像与页眉浏览器套件 | `browser_header_avatar.cjs` 在独立 SQLite 夹具的 10 个不同检查组全部通过。覆盖直接导航、菜单权限、浏览器主题持久化、选图预览／取消／离开保护、保存后刷新与页眉同步、无效文件、失败后保留旧头像与草稿、冲突读回且不重发、移除及访客边界。 |
| 目视发现与定向修正 | 初次截图检查发现菜单内头像受通用 `span` 的 flex 样式影响而拉宽；修正样式后，以 `UI_CHECK_MATCH=header` 重测 3 个页眉检查组，均通过，并补充头像宽高一致断言。这 3 组是原套件的定向重测，不额外计为 3 个不同检查组。 |
| 既有首页壳层 | `browser_home_shell.cjs` 7 组全部通过，耗时约 22.2 秒。覆盖四种指定桌面尺寸和 390×844、长内容独立滚动、草稿导航保护、统计、布局预览、嵌入 iframe 菜单／焦点和两次 Escape，以及显式关闭页眉／页尾。 |
| 头像 HTTP 与迁移 | `TestAccountAvatarHTTP`、`TestAccountAvatarMigrationPreservesAndRollsBack` 的 SQLite、PostgreSQL 分支均通过。覆盖 Cookie／CSRF／PAT 边界、图片校验、当前用户读取、并发版本冲突、失败保留、013 迁移数据保留及故障回滚。 |
| 既有个人资料与密码 | `TestAccountProfileAndPasswordHTTP` 的 SQLite、PostgreSQL 分支均通过，保留资料、密码与会话的既有行为。 |
| 前端构建 | 最终 0.1.1 TypeScript／Vite 生产构建通过。Vite 既有主入口体积警告仍保留。 |
| 旧浏览器入口同步 | 22 个受影响的既有 `.cjs` 脚本通过 `node --check`。同步头像／访客触发器、独立主题按钮、直接资料库导航和浏览器 reload 语义，保留原数据变更、草稿、焦点和无重复写入断言；没有重跑这 22 个套件的全部浏览器流程。 |

上述三份浏览器报告均无未处理页面异常。四种桌面尺寸为 **2560×1440、1920×1080、1600×900、2560×1080**；初次头像编辑器截图的旧文件名带有 `1600x900`，实际尺寸为 2560×1080，后续脚本已纠正文件名，不能按旧文件名推算尺寸。最终目视复核已覆盖四种桌面尺寸、390px 窄屏、浅／深色菜单、头像表单与放大 iframe；头像比例已修复，没有遗留视觉阻断。仓库 `check_repository.py` 与 `git diff --check` 通过。托管发布仍单独确认，本节不预先声称正式 Release、发行产物或运行中的安装已升级。

维护环境证据位于 `.runtime/header-avatar-0.1.1-20261113/`：`sqlite-pai5ulw3/header-avatar-report.json` 为初次 10 组报告，`sqlite-pu2i3mjf/header-avatar-report.json` 为样式修正后的 3 组定向重测，`sqlite-n8ya_rei/home-shell-report.json` 为既有首页壳层 7 组报告。后端证据为 `.runtime/avatar-0.1.1-20261113/backend-avatar.log`。这些夹具和截图不加入源码或发行包。

后端最小复用入口如下；从 `server/` 运行，`LINGSHU_TEST_STORAGE_POSTGRES_URL` 必须指向专用可丢弃数据库，没有配置时跳过的 PostgreSQL 分支不能记为通过：

```bash
go test ./internal/home -run '^(TestAccountAvatarHTTP|TestAccountAvatarMigrationPreservesAndRollsBack|TestAccountProfileAndPasswordHTTP)$' -count=1 -v
```

`browser_header_avatar.cjs` 使用 `UI_FIXTURES`、`UI_PROVIDER`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH`，仅接受回环地址并核对 `Release UI fixture <provider>` 站点名。它会修改测试账号的显示名与头像，必须使用新建的独立夹具，不能指向日常实例；`UI_CHECK_MATCH=header` 只执行 3 个页眉检查组。报告不记录夹具密码或会话凭据。本轮浏览器只运行 SQLite，不由后端 PostgreSQL 结果推算 PostgreSQL 浏览器通过。

## 事项看板：0.1.0

2026-11-13（Asia/Shanghai）在独立回环实例、专用 PostgreSQL 测试库和可丢弃文档目录完成定向验证。公开源码、构建和正式托管发布分别记录；没有使用日常数据库或修改用户的原件。

| 验证 | 实际结果与范围 |
| --- | --- |
| HTTP/MCP 业务与权限 | `TestWorkBoardHTTPAndMCP` 的 SQLite、PostgreSQL 分支均通过。覆盖稳定 ID 重放、同 ID 不同意图拒绝、事项版本冲突、非法引用原子回滚、筛选隐藏卡片顺序、真实列尾、排序间隔耗尽后的重排、过期游标、项目/事项归档恢复、匿名/个人空间/源限定 PAT、只写回执、CSRF 与原资料保留。 |
| 012 数据迁移 | `TestWorkMigrationPreservesAndRollsBack` 在两种数据库均通过。验证已有业务数据保留，以及迁移故障时事务回滚；注意事项索引修正后重新验证该迁移。 |
| 既有 MCP | `TestMCPBoundSpace`、`TestMCPDefaultFiltersAndBatchErrorDetails` 通过，原有默认空间与工具默认参数行为保持。 |
| 资料库核心 | `library_navigation_core.test.mjs`、`library_links_core.test.mjs` 共 5 项通过，包含链接边界、附件授权路径、原 Markdown 保留与跨空间深链。 |
| 中文浏览器 | **11 个不同检查组**通过：真实创建/编辑/刷新、原生拖动、菜单状态变更、冲突草稿、提交成功但回包丢失、归档恢复、脏表单关闭、项目归档未知响应、资料关联、四尺寸布局、首页加载与大数据量检查。组名见下文；不把同一组在中途失败和补测中的结果重复计数。 |
| 英文浏览器 | 3 个关键检查组通过：项目/事项创建编辑、从文档/书签创建及资料关联、看板/列表和四尺寸几何/关闭点击。 |
| 真实进程重启 | 当前 0.1.0 SQLite 程序停止后重新启动，项目归档、事项全部业务字段及 revision、书签引用均保留；归档项目中的开放事项仍可见，重启后使用已保存 revision 继续写入成功。此项不声称在 PostgreSQL 上重跑了同一浏览器/进程夹具。 |
| 性能 | SQLite/PostgreSQL 各 100、1,000、10,000 条数据的 25 次顺序 HTTP 样本完成；另有实际浏览器三种规模、每组 3 个新上下文和 20 次 HTTP 样本。结果与方法见 [性能报告](../docs/PERFORMANCE.md#work-board--010-2026-11-13)。 |
| 构建 | TypeScript、Vite 生产构建与 Go 服务构建退出 0。Vite 既有主入口体积警告仍保留，没有将其隐藏或误写成不存在。 |

中文检查组为 `home_initial_loading_baseline`、`http_references_versions_and_create_replay`、`ui_create_project_item_edit_and_persistence`、`ui_native_drag_and_keyboard_status`、`ui_conflict_preserves_draft_and_uncertain_response_reads_back`、`ui_archive_restore_and_dirty_close_guard`、`ui_project_archive_unconfirmed_and_recovery`、`ui_resources_and_create_from_originals`、`ui_view_switch_and_four_screen_sizes`、`project_archive_preserves_open_items_and_originals`、`bounded_board_100_1000_10000_performance`。

首次中文浏览器运行的前 5 组通过，四尺寸组在 1920×1080 的详情关闭按钮处失败。实际截图确认抽屉继承了居中位移且被遮罩覆盖；仅修正抽屉位移变量/层级，再对该组和新增异常场景补测。没有把首次整体失败报告写为整轮通过，也没有重跑未受影响的已通过业务组。最终中文补测与英文报告均无未处理页面异常。故障注入的预期失败请求单独由用例核对。

未知项目归档测试在没有落库的 503 后读回原记录，确认弹窗仍保留且未误报成功；用户采用最新版本后才正常归档。恢复已提交但回包丢失时，通过读回实际 `archived` 值确认完成，只有一次 PATCH。事项的回包丢失测试也真实转发成功请求后中断浏览器响应，未盲目重发。

四种尺寸为 **2560×1440、1920×1080、1600×900、2560×1080**。检查文档宽度、详情整体边界、页头/页尾控件，并实际点击关闭；中英文各保留 8 张看板/详情截图，另有 10,000 条数据截图。已目视检查小屏抽屉和大数据量看板，不将截图存在本身作为视觉通过依据。

定向 Go 与核心测试入口：PostgreSQL 使用 `LINGSHU_TEST_STORAGE_POSTGRES_URL` 指定专用数据库；没有配置该变量时，对应分支会跳过，不能记为 PostgreSQL 通过。

```bash
node --test tests/library_navigation_core.test.mjs tests/library_links_core.test.mjs

# 从 server/ 运行；PostgreSQL 必须使用专用可丢弃测试库。
go test ./internal/home -run '^(TestWorkBoardHTTPAndMCP|TestWorkMigrationPreservesAndRollsBack|TestMCPBoundSpace|TestMCPDefaultFiltersAndBatchErrorDetails)$' -count=1 -v

# 可选性能采样；普通 CI 不以耗时阈值代替功能验证。
LINGSHU_WORK_PERFORMANCE=1 go test ./internal/home -run '^TestWorkPerformance$' -count=1 -v
```

`tests/browser_work_items.cjs` 仅接受回环实例，并核对站点名 `Release UI fixture sqlite` 或 `Release UI fixture postgres`。必须提供由测试者新建的独立夹具，不能把已有站点改名后运行。配置 `UI_FIXTURES` 指向 JSON，包含 provider 键和 `url`、`username`、`password`、`shared`、`documentRoot`；`OUTPUT_DIR` 是该夹具自己的目录，`documentRoot` 为它的 `documents` 子目录，其中 `plan.md` 原始内容为 `# Work fixture\n\nOriginal mounted document.\n`。性能种子只允许写该目录下真实、非符号链接的 `data/lingshu-home.db`，并核对目录关系和专用 ID 前缀。

配置 `PLAYWRIGHT_MODULE`、`CHROMIUM_PATH` 及有效中英文字体后，运行 `node tests/browser_work_items.cjs`。`UI_CHECK_MATCH` 可选择某些检查组；脚本会创建必要的最小前置记录，未选中的组不计为通过。`UI_BASELINE=1` 只测首页，不调用工作项 API。报告不写入密码、Cookie、令牌或连接串。夹具必须在运行结束后停止，临时凭据应删除；本轮专用 PostgreSQL 数据库已经确认无活动连接后清理，测试证据保留。

初次主线 [CI 43269357501](https://github.com/zhigege666/Lingshu-Home/actions/runs/43269357501) 在旧 `TestIntegrationHTTPMCPAndTraffic` 的工具总数断言失败：预期 34，实际新增后为 44。该失败发生在打标签前，发布步骤未执行；修正目录契约时同时核对十个新增工具的名称和唯一性，保留旧目录的检查。Go SQLite 定向用例修正后通过；Python HTTP/MCP 验收脚本完成语法检查，并与 Go 核对完整 44 个唯一名称一致。未重复本地全套测试，后续托管运行单独记录。

正式版本以相同提交的托管 CI、标签打包、公开资产校验和、匿名镜像读回及真实发布程序重启检查为准。本节记录的是提交前已完成的候选验证，不预先声称发布成功。

## 首页书签删除与跨分类拖动：0.0.11

2026-11-13（Asia/Shanghai）针对本轮源码的定向记录。验证使用独立 SQLite 数据目录、专用 PostgreSQL 测试库和回环浏览器实例，没有连接旧演示服务、用户数据库或原始文档目录；历史版本的通过数不计入本次。

| 验证 | 实际结果与范围 |
| --- | --- |
| 前端草稿核心 | `home_content_draft_core.test.mjs` 与 `navigation_inline_core.test.mjs` 共 35 项通过，覆盖删除与新增／字段／移动草稿、撤销重做、并发修改选择和读回已删除目标。 |
| 后端定向 | 6 个顶层套件通过。导航批量删除、新增、编辑、移动实际执行 SQLite 与独立 PostgreSQL 分支；只写回执和错误目标套件同时通过。覆盖混合批次、500 次操作限制、重复／冲突 ID、删除锚点、旧修订、跨空间权限、CSRF、事务晚失败回滚与删除关联清理。 |
| 首页浏览器主流程 | 独立 SQLite fixture 的 15 组通过，涵盖原生卡片／手柄跨分类拖动、隐藏顺序、卡片和详情删除、撤销／重做／取消、混合原子保存、空白新增草稿删除、真实冲突、请求／响应丢失、已保存后刷新失败、重新读取后的持久化和只读权限。 |
| 确认浮层定向补测 | `folder_delete_confirm_theme_layer_and_keyboard` 1 组通过，核对分类文件夹中的确认浮层层级、首页浅／深色继承、键盘和焦点行为。 |
| 紧凑布局定向补测 | `compact_edit_controls_do_not_overlap` 1 组通过，覆盖目录／简约文字、卡片／应用图标、卡片／简约文字三种组合的编辑按钮边界与互不遮挡。 |
| 四种桌面尺寸 | 2560×1440、1920×1080、1600×900、2560×1080 的编辑器与删除确认截图、工具栏边界、控件可达性及无横向溢出检查通过；另有深色面板与深色确认浮层截图。 |
| 构建 | TypeScript、Vite 生产构建与 Go 服务构建均退出 0；构建结果与浏览器验证分别记录。 |

浏览器统计为 **15 组主流程＋2 组定向补测，共 17 个不同检查组**，三份最终报告均无未处理的页面异常。主流程通过后，仅对新删除确认浮层的主题／文件夹层级和紧凑样式追加检查，没有重复计算已通过组。共享 `ConfirmPopover` 增加可选样式参数；原有调用的默认行为保持不变。

后端首次定向运行中，新增删除用例有一条返回计数的预期不正确；修正该测试断言后，只重跑新增删除套件并通过，其他 5 个已通过且未受修改影响的套件沿用原证据。保留中途失败记录，不将该次整体退出 1 写为整轮通过。

可复用的最小入口如下；PostgreSQL 通过 `LINGSHU_TEST_STORAGE_POSTGRES_URL` 指定专用测试库，不得指向业务库：

```bash
node --test tests/home_content_draft_core.test.mjs tests/navigation_inline_core.test.mjs

# 从 server/ 运行
go test ./internal/home -run '^(TestNavigationBatchDeleteAtomic|TestNavigationBatchCreateAtomic|TestNavigationBatchEditHTTP|TestNavigationBatchMovesHTTPAndMCP|TestNavigationWriteOnlyReceipts|TestNavigationWriteOnlyErrorTargets)$' -count=1 -v
```

浏览器使用 `tests/browser_home_content_edit.cjs` 与本文“首页内容与点击统计浏览器脚本”的私有 fixture 参数。实际浏览器验证只运行 SQLite；PostgreSQL 的关键事务与权限路径由上述后端测试验证，不声称 PostgreSQL 浏览器也已运行。正式标签的完整双数据库、HTTP、容器、镜像和发行包检查仍由对应托管工作流独立执行；以上开发结果不代表正式 CI／Release 已通过，也不代表用户运行中的容器已经升级。

## 首页与资料库修复：0.0.10

2026-11-04 针对发行候选的定向记录（临时 SQLite、回环服务；未连接用户数据库或文档目录）：

| 验证 | 观察结果 |
| --- | --- |
| 后端导航／文档 | 创建、修订、回滚、空间和写回执权限，以及疑似挂载异常、恢复和合法空目录共 7 个顶层 Go 测试通过；同包中未配置的 PostgreSQL 子项明确跳过。 |
| 首页内容 | 导航草稿及行编辑核心 29 项通过；真实浏览器 11 组通过，包括新增父类及链接的原子保存、取消零写、真实拖动、无关变更不报排序冲突及不确定写入先重读。 |
| 资料库 | 真实浏览器 14 个业务流程、16 项尺寸与可达性检查通过；已核对当前子目录落盘、刷新后保留原版本防止覆盖、草稿保留和主／附加／关联入口各计一次。 |
| 组件与数据 | 27 项来源／预置核心、22 项布局操作及 SQLite MCP 集成通过。两个真实浏览器工作流验证零／一／多来源、取消与保存边界、选择停用来源的限制。 |
| 令牌与存储 | 表单签发的单来源只读令牌实际 GET 成功、推送 403；只写令牌推送成功、读取 403；跨来源均 404。PG 首次配置未单独测试即可提交，不可达目标返回 503 后仍未配置，输入保留。此浏览器场景验证失败保护，不代表连接成功。 |
| 构建与显示 | TypeScript、Vite 和 Go 服务构建通过。首页浏览器覆盖 2560×1440、1920×1080、1600×900、2560×1080；资料库还覆盖 390×844。 |

可复用的入口包括 `tests/home_content_draft_core.test.mjs`、`tests/navigation_inline_core.test.mjs`、`tests/browser_home_content_edit.cjs`、`tests/browser_document_library.cjs`、`tests/browser_dashboard_presets.cjs`。修复前已在临时目录复现“错误挂载仍可创建”。浏览器首次使用旧的不可写临时目录导致 Chromium 在应用首屏前退出；调整该测试进程的临时目录后完成上述正式验收。正式标签工作流独立验证双数据库、HTTP、容器和发行包，生产安装及客户端工具目录需分别核实。

## MCP 空间与文档发现：0.0.9

这轮沿用现有 PAT、空间与动作授权，不新增数据库迁移。定向验证使用临时 SQLite 数据和临时文档目录，不读取用户资料库。从 `server/` 运行：

```bash
go test ./internal/home -run '^(TestMCPBoundSpace|TestMCPDefaultFiltersAndBatchErrorDetails|TestDocumentMCPDestinations|TestDocumentMCPUnavailableOriginal|TestNavigationWriteOnlyReceipts|TestNavigationWriteOnlyErrorTargets|TestIntegrationSourceWriteOnlyReceipts|TestBookmarkContextAndAgentScopes|TestIntegrationHTTPMCPAndTraffic)$' -count=1 -v
```

2026-11-04（Asia/Shanghai）实现提交 `a9c84a4` 的实际定向结果：

| 验证 | 结果与范围 |
| --- | --- |
| Go 定向回归 | 9 个顶层测试通过，包执行 3.783 秒；覆盖新会话首调自动解析空间、显式空间兼容、错误参数、令牌撤销、动作权限和跨空间拒绝 |
| 文档目录与正文 | 包含空目录、只读／禁用目录、默认写入位置与有效写权限；限制共享空间快照读者；区分空文件、原件丢失、来源离线和不可读正文，验证缺失原件的历史恢复 |
| 最小写入回执 | 导航单项／批量和数据源的只写令牌不读回完整记录；错误只披露调用者提交的目标；HTTP 与 MCP 保留结构化错误字段 |
| 前端生产构建 | TypeScript 与 Vite 构建通过；验证文档正文可缺省和恢复状态的类型与构建集成，没有新增依赖 |
| 本地 PostgreSQL 分支 | 未配置独立 PostgreSQL 测试库，书签上下文及集成测试中的两个 PostgreSQL 子项明确跳过，不计作通过 |

首次尝试在依赖下载阶段遇到网络超时，没有执行测试；切换到维护环境已有的依赖缓存后，上述完整定向命令通过。前端构建通过后未重复执行。后续发布准备只修改版本元数据与文档，不改变这些已验证实现。

正式发布仍由对应标签的托管工作流执行完整 SQLite、PostgreSQL、HTTP、存储、Docker 和发行产物检查；本节不提前宣称这些发布门槛通过，也不把本地回归当作生产部署结果。旧浏览器套件的既有记录保持各自版本范围，不合并为本轮浏览器验收。

部署到现有 Home 并让网关重新发现、发布和授权所需工具后，分别实际调用 `space_current({})`、`document_sources_list({})` 和 `documents_list({})`，确认当前授权空间、可用目录与文档查询。目录发现工具的准确名称为 `document_sources_list`；`sources_list` 读取的是外部组件数据源。新镜像发布、运行容器升级与网关工具目录更新是三个独立状态，不能只凭镜像标签或源码工具名认定当前连接已可用。只读令牌返回的 `canWrite:false` 是权限结果，不应为通过检查自动扩权。

## 首页操作收拢与页眉页脚常驻：0.0.8

本轮只调整首页菜单、滚动布局及嵌入预览的菜单焦点和 Escape 处理，不新增数据库迁移或改变点击统计 API/MCP。真实浏览器验证使用独立命名的回环测试实例，不读取用户数据库。

新增 `browser_home_shell.cjs`，使用与下方首页编辑／点击套件相同的 `UI_FIXTURES`、`UI_PROVIDER`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE` 和 `CHROMIUM_PATH`。它创建自己的分类／链接，在结束时按修订号恢复页面、仅删除本轮创建的 ID，并核对既有导航内容没有改变。覆盖短／长页面、四种桌面分辨率及 390×844、菜单键盘／主题／焦点、内容编辑与拖动自动滚动、布局预览、真实后台 iframe 预览和显式关闭页眉页脚。

旧浏览器脚本同步“更多”菜单的入口角色和主内容滚动区；仅语法通过不代表这些旧套件已全部重新执行。

2026-10-29 最终源码的实际验证：

| 验证 | 结果与范围 |
| --- | --- |
| 前端生产构建 | TypeScript 与 Vite 构建通过；沿用既有依赖，没有新增包 |
| 仓库与脚本检查 | `check_repository.py` 和 `git diff --check` 通过；37 个 `browser_*.cjs` 文件语法通过 |
| `browser_home_shell.cjs` | 7 组通过，29.9 秒；短／长页面、2560×1440、1920×1080、1600×900、2560×1080、390×844；页面主体独立滚动、首尾内容可达、菜单、拖动、草稿保护与预览 |
| `browser_home_content_edit.cjs` | 10 组通过，30.8 秒；编辑、排序、冲突、网络不确定响应、保存后刷新失败、离开保护及只读权限 |
| `browser_link_clicks.cjs` | 7 组通过，17.4 秒；普通／回车／Ctrl／中键打开、入口口径、统计故障、编辑预览隔离、日期筛选与匿名边界 |

最终三个浏览器套件串行运行，共 24 组通过，均无未处理的浏览器错误。使用 SQLite、`public_read` 的专用测试实例；匿名真实打开也已执行。没有据此推算 PostgreSQL 浏览器结果或其余旧浏览器套件全部通过。完整双数据库、HTTP、存储、Docker 与发行产物检查由 [v0.0.8 对应提交的托管工作流](https://github.com/zhigege666/Lingshu-Home/actions) 独立验证。

嵌入预览保留 `sandbox="allow-same-origin"`，没有开放脚本执行。实际用例覆盖首次鼠标打开菜单、父页面点击关闭、方向键逐项切换和选择、先关菜单再退出放大预览的两次 Escape，以及关闭菜单后父页面名称输入框保留焦点。预览中的同步 DOM 检查由父测试进程轮询，避免使用受沙箱限制的 iframe 动画帧轮询。

验收迭代中保留过一次 Ctrl 点击等待新标签页超时的失败报告；相同导航代码在独立浏览器诊断及上述最终串行回归中均通过，没有放宽新标签页、计数或数据不变的断言。最终结果与开发中途报告分别保留。

## 首页内容编辑与点击统计：0.0.7

这一轮只针对新内容草稿、原子排序和点击统计的影响范围补充核心、后端与真实浏览器检查。导航修订号、页面修订号和点击统计分别验证；原有历史验收结果继续保留，不合并为一次新的全量通过记录。

### 纯核心与后端定向入口

使用 [README 的源码工具链](../README.md#build-from-source)，从仓库根目录运行两个新增核心脚本：

```bash
node --test tests/home_content_draft_core.test.mjs tests/link_clicks_core.test.mjs
```

`home_content_draft_core.test.mjs` 覆盖完整隐藏序列、1001 条同组链接的单次稳定 ID 移动、跨分类／空分类／未分类目标、同级分类与子树、撤销重做、多个移动的锚点顺序、并发读回与已提交识别、删除冲突，以及同排序值重命名和限量组件投影。`link_clicks_core.test.mjs` 覆盖主按钮／键盘／中键激活识别与 UTC 日期范围，两个脚本均不启动服务或写业务数据。

后端从 `server/` 运行以下定向测试：

```bash
go test ./internal/home -run '^Test(NavigationBatchEditHTTP|NavigationBatchMovesHTTPAndMCP|LinkClicksHTTP|LinkClickStatsInput|LinkClickMigrationPreservesAndRollsBack|SessionMigrationUpgradeChains)$' -count=1
```

其中导航测试检查补丁先于移动、完整同组排序、跨分类与未分类、500 次请求操作边界、归一化返回超过 500 行、无变化保存、HTTP/MCP 权限、旧修订号和晚失败整体回滚。点击测试检查上报与读取权限、重复回执、日期／分类／分页口径、零点击、记录基线、删除和导航修订号隔离；迁移测试检查 011 的原数据保留与失败回滚，并复核旧正式版本及未发布会话迁移的升级链。

SQLite 分支使用测试自行创建的临时数据库；真实 PostgreSQL 分支分别使用以下专用变量，均不得指向业务库或浏览器 fixture 的数据库：

| 环境变量 | 本轮使用的测试 |
| --- | --- |
| `LINGSHU_TEST_STORAGE_POSTGRES_URL` | `TestNavigationBatchEditHTTP`、`TestNavigationBatchMovesHTTPAndMCP`、`TestLinkClicksHTTP` |
| `LINGSHU_TEST_DOCUMENT_POSTGRES_URL` | `TestLinkClickMigrationPreservesAndRollsBack`、`TestSessionMigrationUpgradeChains` |

这些测试在各自专用数据库内创建随机 schema，账号需要创建 schema 的权限，退出时只清理自己创建的 schema。`TestLinkClickStatsInput` 是输入边界检查，不需要数据库。未配置变量时对应 PostgreSQL 分支明确跳过，不能记录为 PostgreSQL 通过。

### 首页内容与点击统计浏览器脚本

`browser_home_content_edit.cjs` 与 `browser_link_clicks.cjs` 只用于专用、可丢弃的 loopback HTTP fixture。`UI_FIXTURES` 指向私有 JSON 对象，其 `sqlite`／`postgres` 项分别提供 `url`、随机 Owner `username`／`password` 和测试共享空间 ID `shared`。URL 使用 `http://127.0.0.1:<port>` 或 `http://localhost:<port>`，不带凭据、查询或片段。实例 `siteName` 必须精确为 `Release UI fixture sqlite` 或 `Release UI fixture postgres`，并使用 `private_multi` 或 `public_read` 模式；不能仅给个人实例改名后复用。先用本轮构建启动、初始化对应独立数据目录／数据库，再执行脚本。

安装 Playwright、Chromium 和中文字体后，从仓库根目录顺序运行：

```bash
export UI_FIXTURES=/absolute/path/to/private-fixtures.json
export PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_PATH=/absolute/path/to/chromium

OUTPUT_DIR=/absolute/path/to/private-results/home-content \
node tests/browser_home_content_edit.cjs

OUTPUT_DIR=/absolute/path/to/private-results/link-clicks \
node tests/browser_link_clicks.cjs
```

`UI_FIXTURES` 和 `OUTPUT_DIR` 必填；`PLAYWRIGHT_MODULE` 默认解析 `playwright`，`CHROMIUM_PATH` 未设置时使用 Playwright 安装的浏览器。默认遍历 fixture 对象中的提供方，也可用 `UI_PROVIDER=sqlite` 或 `UI_PROVIDER=postgres` 限定一次定向运行。**两个脚本必须顺序执行，前一个结束后才启动后一个：它们都会创建自己的导航样例并替换测试共享空间的页面布局，不能并发操作同一个 fixture。** 脚本保留样例和最终页面供复查，不自动恢复或清理；报告、截图、凭据文件均不提交到源码或发行包。

首页内容脚本检查真实编辑入口、分类重命名、链接字段和键盘操作、撤销重做、显式原子保存、拖动手柄、文件夹分页和过滤隐藏项、跨分类及空目标、400／409／响应丢失和已成功提交后的刷新失败、离开保护及独立布局编辑、四种桌面尺寸和深色界面、只读用户拒绝。拖动使用真实鼠标触发原生 draggable 手柄，不通过注入 drag/drop 事件或直接改 DOM 状态代替交互。

点击脚本使用同一测试实例的 `/health` 作为目标，检查真实主按钮、Enter、修饰键、中键和显式备用入口的单次计数，以及悬停／焦点／右键／文件夹／编辑／预览／外部快照不计数。还检查统计失败不阻止打开、不自动重试、日期与分类筛选、零点击和最近点击、未记录／未来日期展示、四种桌面尺寸，以及匿名统计拒绝。匿名公开点击只有 `public_read` fixture 会实际执行；`private_multi` 的拒绝记录不能代替这一分支。

分别查看 `OUTPUT_DIR/home-content-edit-report.json`、`OUTPUT_DIR/link-clicks-report.json` 及真实截图，按报告中的提供方、检查组、条件分支和实际源码记录结果。脚本存在、断言数量或成功构建均不等于浏览器验收完成。

### 2026-10-29 定向开发验证记录（UTC）

以下只记录本轮已经实际完成的检查，后续修正与未完成场景按新证据补记，不外推为 GitHub CI、正式镜像或 Release 已通过。

| 范围 | 已有实际结果与边界 |
| --- | --- |
| 新增纯核心 | 两个脚本共 18 项通过：首页内容草稿 16 项、点击识别与日期 2 项 |
| 构建 | TypeScript 检查、Vite 生产构建和 Go 构建通过 |
| SQLite 定向后端 | 上述导航批量编辑／移动、点击统计输入与 HTTP、011 迁移保留／回滚和旧版本升级链通过 |
| PostgreSQL 定向后端 | 在真实专用 PostgreSQL 中执行相应运行与迁移分支通过，未将缺少变量的跳过计作通过 |
| 首页内容浏览器 | SQLite 独立 fixture 的 10 组全部通过，涵盖原子保存、真实鼠标跨组拖动、子树与隐藏项、键盘与历史、400／409、请求及响应丢失、提交后刷新失败恢复、离开保护、独立布局编辑与只读拒绝；应用未捕获异常为 0 |
| 点击浏览器 | SQLite `public_read` 独立 fixture 的 7 组全部通过，普通点击、Enter、纯 Ctrl 点击、中键及三类备用入口每次真实打开且只计一次；匿名公开点击分支实际执行，统计失败仍能打开，编辑／预览／外部快照不计数 |
| 统计日期与最终样式 | 另做 4 项精准浏览器检查：未来区间为未知、切回已观测的零点击仍为 0、加载既有布局编辑样式后的浅色／深色内容面板文字与摘要边距；累计次数未变且没有业务写请求 |
| 四种桌面尺寸 | 首页编辑和统计页均检查 2560×1440、1920×1080、1600×900、2560×1080；真实截图、无横向溢出及操作区域边界通过，另检查深色内容面板 |
| 点击统计真实进程重启 | 停止并重启自建 SQLite fixture，13 次累计点击及完整统计响应保留；183 条链接的内容、导航修订号、页面配置／修订号与登录会话保留。导航比较排除每次读取都会更新的 `receivedAt`／`lastSuccessAt` 信封元数据 |

浏览器脚本初次运行暴露了懒加载空间选择、后台页焦点与拖动前滚动的自动化准备问题，原失败报告保留。拖动检查最终使用真实鼠标先触发 `dragstart` 再滚动至目标，不合成拖放事件，也不跳过纯 Ctrl／中键开页断言。截图复核另外修正了深色面板文字被全局管理样式覆盖、点击摘要贴边的问题，并只追加对应的精准复核。以上开发证据不代替发布标签工作流、实际产物校验和匿名镜像拉取。

## 文档活动组件：0.0.6

使用 [README 的源码工具链](../README.md#build-from-source)并安装 `web/` 依赖后，从仓库根目录运行已存在的核心测试：

```bash
node --test tests/document_activity_core.test.mjs tests/library_navigation_core.test.mjs
node tests/composer_operations.cjs
```

它们检查日期与时区、设置与查询缓存键、资料库深链可访问空间，以及重复预设、独立复制和原导航布局保留。组合测试使用实际源码和项目的 Rolldown 工具链，不启动服务或修改业务数据。

后端从 `server/` 运行：

```bash
go test ./internal/home -run '^TestDocumentActivity' -count=1
```

范围包括实际变化与无变化保存、外部扫描基线、时区和每日去重、HTTP/MCP 权限、失败回滚、009 迁移，以及页面配置/模板/共享投影。PostgreSQL 分支使用专用 `LINGSHU_TEST_DOCUMENT_POSTGRES_URL`，活动运行和迁移测试在其中创建独立随机 schema；未配置时的跳过不能作为 PostgreSQL 通过记录。不要将测试变量指向业务库。

### 活动组件浏览器脚本

`browser_document_activity.cjs` 仅接受 `http://127.0.0.1:5192` 或同端口 `localhost` 的独立 SQLite fixture，以及显式 `--allow-fixture-write`。先用当前构建启动测试服务：数据目录为仓库下 `.runtime/document-activity/data`，唯一允许的文档根为同级 `mounts`；实例语言为 `zh-CN`。同级 `fixture.guard` 必须精确包含 `Document activity fixture zh-CN` 加换行。脚本拒绝目录符号链接和硬链接数据库，并核对 HTTP 站名与该数据库的初始化状态。

安装 Playwright、Chromium 及中文字体后，从仓库根目录运行；缺字截图不能作为文字排版的通过证据：

```bash
BASE_URL=http://127.0.0.1:5192 \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
node tests/browser_document_activity.cjs --allow-fixture-write
```

脚本会初始化或登录专用 Owner，通过真实 API 创建本轮文档与事件，再在严格限定的测试 SQLite 事务中调整本轮已有事件的日期及目录记录起点，以获得可检查的跨日热力图；不插入虚构事件，不修改作者、动作或来源归属。通过实际 UI 添加、复制、配置和保存组件，保留测试文件与保存后的页面供复查，不自动恢复或清理 fixture。运行期间不要复用个人导航或原件目录。

失败后可追加 `--resume-run=<原 run ID>` 复用同一份文档、事件和保存检查点，不重复创建或调整日期；跨午夜继续保留原样例日期，并单独判断实际今天与未来日期。若原报告已证明添加、独立操作和显式联动三阶段通过，且当前保存页面摘要一致，还可追加 `--continue-from=calendar`，只执行日历及后续检查。若日历、明细、四种尺寸和权限检查也已有通过证据，可使用 `--continue-from=preview` 只补主题预览与取消恢复。新报告将沿用的阶段标为 `skipped` 并引用原证据，不能把跳过计为重新通过。响应证据读取有超时，关闭浏览器后再汇总报告，避免失败清理挂起。

预期检查包括三种预设、8/12/24 列、内容/固定高度、独立与显式日期联动、日期网格行列语义、键盘明细、真实色阶、文档深链、未登录和仅发布文档读者的拒绝，以及 2560×1440、1920×1080、1600×900、2560×1080 的真实截图与几何测量。iOS 浅色/深色预览只临时切换，取消后核对原页面不变。执行后查看 `.runtime/document-activity/browser-<run>/report.json` 与截图；只有实际报告通过才记录验收完成。此处列的是运行方法和写入范围，不宣称浏览器写入、恢复、Docker 镜像或发布验证已经通过。

### 2026-10-27 活动组件整合前定向验收记录（Asia/Shanghai）

以下是活动组件提交 `b45bd711` 的整合前证据，没有运行完整发布流水线；后续登录、存储和批量编辑整合的结果须另行记录，不复用这些通过数。

| 范围 | 实际结果 |
| --- | --- |
| 活动记录与权限 | SQLite 定向测试通过，覆盖真实写入、扫描基线与去重、时间边界、HTTP/MCP 权限和失败恢复 |
| PostgreSQL | 在独立 PostgreSQL 16 实例实际执行活动测试及迁移保留/回滚测试，均通过；不是未配置环境后的跳过 |
| 组件配置与导航 | 页面/模板/共享投影及匿名 open-edit 兼容检查、组合操作、日历核心与资料库深链核心测试通过 |
| 构建与目标环境 | 前端生产构建和目标主机原生 Go 构建通过；目标独立实例的首次扫描、真实 API 写入/归属、匿名拒绝和前端 HTML 服务验证通过 |
| 既有文档行为 | 目标主机的 SQLite 文档库、发布与附件、文件/索引部分失败、外部重命名/缺失、write-only scope 五项受影响回归通过 |
| 发布前观察缺口 | 终审修复外部修改在扫描前发布导致的漏记；仅追加执行 `TestDocumentActivityPublicationObservesExternalChange` 与 `TestDocumentPublicationAndAttachments`，均通过，验证 external 归属和重复发布/扫描去重 |
| 实际浏览器 | 三预设添加/复制/配置/保存/重读、实例独立与显式联动、日期键盘与焦点恢复、分页和文档深链、四种桌面尺寸、窄/固定高度、匿名/只读成员拒绝、浅/深色主题预览和取消恢复均有通过记录；应用 pageerror 与 console error 均为 0 |

浏览器验证由保存检查点连续补齐：前一阶段已通过的步骤在续跑中明确标为 `skipped` 并引用原报告，不把多次运行重复累加，也不把早期失败报告改成通过。过程中修复了实际组件的日期网格行语义、浅色月历文字对比度、跨年范围标签与图例文案；另行修正了验收脚本对懒加载空间选择、跨午夜、延迟 tooltip、预览放弃确认和退出清理的处理。中文字体属于测试环境准备。此次记录不代表 Docker 镜像、完整 HTTP 套件、生产数据升级或新版本发布已经完成。

## 登录、行内编辑与存储初始化：0.0.6

纯前端状态回归从仓库根目录运行，不启动服务：

```bash
node tests/navigation_folder_core.test.mjs
node tests/navigation_inline_core.test.mjs
node tests/session_requests_core.test.mjs
```

它们分别覆盖分类预览与搜索分页、跨列表草稿与字段冲突合并、Cookie 变更请求的顺序与身份切换。服务端的会话策略、续期、个人资料、500 条原子批量编辑、存储选择与迁移兼容由相应 Go 测试覆盖；SQLite 和 PostgreSQL 的执行结果分别记录。

### 存储与旧版本真实进程升级

`validate_storage.py` 为每个场景启动自己的短时回环服务，使用新建私有结果目录。PostgreSQL 必须通过 `LINGSHU_STORAGE_ACCEPTANCE_POSTGRES_URL` 指向单独的空测试库，不能复用 Go、HTTP 或容器套件的数据库：

```bash
python3 scripts/validate_storage.py --binary dist/lingshu-home --postgres
```

该入口检查首次明确选择、CSRF、只读连接测试、配置权限、密钥与业务数据在进程重启后保留、显式配置优先级、数据库故障时拒绝重建，以及恢复后仍连接原数据库。错误密码、空白／损坏／外来 SQLite 文件和孤立密钥也包含在拒绝场景中。`--tls-fixture` 仅用于已准备好证书只匹配 `localhost` 的独立 PostgreSQL 实例，并要求 `SSL_CERT_FILE`；它实际验证主机名不匹配、正确证书与显式内网明文选项。

使用经过发行版校验和核对的旧 Linux 二进制可增加真实替换升级：

```bash
python3 scripts/validate_storage.py \
  --binary dist/lingshu-home \
  --legacy-binary /absolute/path/to/verified-old-release/lingshu-home \
  --postgres --output-dir .runtime/storage-upgrade-new-run
```

旧二进制先创建未完成初始化和已初始化的两份 SQLite fixture，新二进制继续使用同一数据目录，核对识别、语言、导航、账号／会话与密钥。发布前还需要 `check_document_container.py` 的真实旧镜像升级：分别覆盖 0.0.4 与 0.0.5，后者保留资料库、发布快照和附件，并检查活动首次扫描只建立基线、升级后真实修改才产生事件。Go 迁移测试另外覆盖 010 及旧未发布 `008_session_retention` 的精确桥接、篡改拒绝和事务失败回滚。这些是互补入口，不能用其中一项替代全部升级验证。

### 会话、账号和行内编辑浏览器验收

`browser_session_inline_folder.cjs`、`browser_session_recovery.cjs` 使用 `UI_FIXTURES` 指向私有 JSON，其中 `sqlite`／`postgres` 各自提供独立回环 `url`、`folder`、随机 `username`／`password` 及测试共享空间 `shared`。数据目录必须属于这一份专用 fixture；这些脚本会改变测试会话策略、草稿和导航，并创建、撤销测试登录。恢复脚本还会在严格限定的测试数据库内调整自己的会话时间，不得指向现有业务实例。

```bash
UI_FIXTURES=/absolute/path/to/private-fixtures.json \
OUTPUT_DIR=/absolute/path/to/private-results \
PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_PATH=/absolute/path/to/chromium \
node tests/browser_session_inline_folder.cjs
```

恢复脚本使用同一组变量；PostgreSQL 时间调整还需要私有 `PGHOST`／`PGPORT`／`PGUSER`／`PGPASSWORD`、`LINGSHU_PSQL` 和符合 `home_ui_<随机十六进制>` 的 `UI_BROWSER_PG_DATABASE`。`browser_admin_account.cjs` 另行覆盖账号菜单、资料冲突、密码轮换与后续写入，其运行凭据与结果同样保存在测试目录。当前进程和页面草稿保留、真实交互续期、登录失效后的恢复、网络响应丢失读回、跨页保存、冲突处理以及四种桌面尺寸都必须以实际报告核对；截图前需要安装中文字体。

`browser_storage_setup.cjs` 使用 `BASE_SQLITE`、`BASE_PG` 和 `BASE_ERROR` 三个专属回环实例，前两个必须尚未选择存储，第三个配置为测试数据库不可达；`PG_URL` 指向另一个空库，`OUTPUT_DIR` 指定私有结果目录。它检查中英文、只读测试、错误密码、编辑后重新测试、四种尺寸、保存与刷新，以及错误页禁止更换为 SQLite。所有报告和截图只用于本次验收，不提交到源码或发行包。

### 2026-10-27 整合后的发布前自测（Asia/Shanghai）

本轮同时整合活动组件与此前未发布的登录、个人资料、批量编辑、文件夹预览及存储初始化。以下均为整合后的实际执行记录，和上文 `b45bd711` 的活动组件单独验收分开；正式镜像、旧镜像升级和最终下载产物由发布工作流继续验证。

| 范围 | 实际结果与边界 |
| --- | --- |
| 迁移与关键后端 | SQLite 及真实 PostgreSQL 16 的定向范围通过，168 个测试／子测试，PostgreSQL 分支没有跳过；另补旧会话 Cookie、原策略版本 CAS、额外约束及字符串默认值不匹配的定向回归 |
| 旧正式 Linux 版本升级 | 下载并核对 0.0.5 官方 Linux 包的 SHA-256，再实际创建未完成／已完成初始化的两个实例并替换候选；原会话、账号、每个空间完整导航及页面配置／版本、语言与密钥保留 |
| 存储进程与 PostgreSQL TLS | 14 个场景全部通过，报告确认 `legacyExecuted`、`postgresExecuted`、`tlsFixtureExecuted` 均为 `true`；真实验证证书主机名错误拒绝、`verify-full` 成功及故障后恢复到同一个数据库 |
| Linux 包默认入口 | 使用候选二进制、实际前端与默认相对路径运行发布包校验器，首次存储选择、只读连接测试、私密配置、初始化、真实进程重启、原密钥与逐字静态资源检查通过；最终从镜像提取的发行包还要再次经过同一校验器 |
| Python 发布边界 | 完整 89 项通过；随后精确私有文件排除与 Linux 包存储验证变更后，13 项打包回归再次通过 |
| 前端构建与核心 | TypeScript 与 Vite 生产构建通过；11 个既有组合／草稿／路由／布局／资料库／活动／行内编辑核心脚本通过，另有会话排队与旧读结果隔离的 4 项定向检查通过 |
| 双数据库浏览器 | SQLite／PostgreSQL 登录与行内编辑 18 项、会话恢复 10 项、账号维护 24 项、首页编辑 36 项通过；包含真实输入、Cookie、跨页草稿、密码首尾空格、冲突及四种桌面尺寸，应用异常为 0 |
| 双页面身份切换 | 两库追加 6 项通过：共享 Cookie 的两个真实页面换账号后清除旧首页草稿／私有活动，同账号保留表单，延迟旧 bootstrap 不覆盖已完成退出及后续登录的 CSRF；headless Chrome 的窗口焦点通过显式 `focus` 事件刺激，不计作操作系统窗口焦点验证 |
| 活动组件完整浏览器 | 全新数据库完整 13 项通过、无跳过，16 张截图和 9 次几何检查；覆盖三预设、独立复制／显式联动、日历／键盘／抽屉、分页和深链、四种桌面尺寸、权限拒绝及浅深主题预览取消 |
| 存储设置浏览器 | 3 个独立 SQLite／PostgreSQL／数据库错误实例，17 项通过；中英文、错误密码、修改后重测、四尺寸、保存刷新及原目标重试均实际执行，应用未捕获异常为 0 |
| 完整 HTTP 与真实重启 | SQLite／PostgreSQL 各 18 组、2,241 个断言通过，合计 36 组、4,482 个断言；每个提供方分别执行有账号和免账号初始化，再停止／重启原实例复核数据持久化 |

完整 SQLite `-race` 的首次运行发现旧 MCP 工具数量断言未包含新活动查询：其余 1,013 个测试／子测试通过，60 个 PostgreSQL 专用分支因该回合未配置而跳过，没有报告数据竞态。工具目录已改为包含 `documents_activity_list` 的精确 29 个名称集合，失败用例的定向 `-race` 复验通过；这段记录不把首次全量失败改写为全绿。完整 HTTP 预检也发现活动来源、组件和数据集能力列表的旧精确断言遗漏新项，已补齐后另用空数据库完整通过。活动浏览器首次遇到前一焦点残留影响 hover 断言，仅同步普通控件焦点与鼠标位置，保留原断言，随后从空数据库全跑通过。正式整套 CI 与发行产物仍以主分支／标签工作流的实际结果为准。

## 自动启动、完整验收和进程重启

先按项目 README 构建 `dist/lingshu-home`。使用包装脚本可以自动启动两个全新的回环实例，分别执行完整模式和免账号初始化场景，再各自停止并重启真实进程，复验同一份数据：

```bash
python3 scripts/validate_http.py --provider sqlite
```

包装脚本在 `.runtime/acceptance-sqlite-<时间>/` 下保存私有数据目录、日志和 `summary.json`，不复用现有实例。也可以用 `--binary` 指定二进制，或用 `--output-dir` 指定一个尚不存在的结果目录。每个阶段的摘要记录退出状态、耗时、实际场景组数和断言数；只有四个阶段全部通过才报告整体成功。

随机测试凭据状态单独存放于系统临时目录下新建的 `0700` 目录，文件为 `0600`。重启复验完成或执行退出时自动清理该临时状态；报告目录不保存凭据状态。包装脚本只停止它自己创建的子进程，保留测试数据和日志供排查。

PostgreSQL 验收使用两个不同的全新专用数据库。在私有环境中配置 `LINGSHU_HTTP_POSTGRES_URL`（完整场景）和 `LINGSHU_OWNERLESS_POSTGRES_URL`（免账号场景），然后执行：

```bash
python3 scripts/validate_http.py --provider postgres
```

这些变量与 Go 单元/集成测试使用的九个 PostgreSQL 变量是不同入口，完整对应关系见下文“Go 集成、Docker 与发布工具”。不要重复使用已完成其他套件的数据库，也不要指向个人实例。

## 对已启动的独立测试实例执行

启动使用独立数据目录和测试端口的 Home 实例后执行：

```bash
python3 tests/http_smoke.py \
  --base-url http://127.0.0.1:5188 \
  --allow-destructive
```

覆盖初始化竞争与 CSRF、导航 CRUD/分类层级/URL 校验、五个分类位置、独立显示方式/配色/密度、14 类非法页面配置、并发保存的版本冲突、书签文件夹和去重、并发导入、导出转义、四种访问模式、Owner/Member 的空间隔离、注册角色限制、停用和重置密码后的会话撤销、单用户模式的成员暂停与恢复，以及免登录模式下已有 Owner 的接管防护。

页面场景使用 `expectedRevision`，检查冲突返回 `page_version_conflict` 和当前版本；非法请求不能改变已存页面。筛选绑定、重命名绑定、清空全部视图与绑定都不能修改本地导航。后台数据从独立 `/spaces/{spaceId}/navigation` 读取，真实 dashboard 响应不得回到旧顶层 categories/links。元数据检查区分源修改时间与每次读取时间。

书签场景同时验证 preview/import 的 2 MiB 和 10,000 个链接上限；超过上限的文件不能留下部分导入或推进数据版本。链接创建和更新响应必须与立即读取的全部已存字段完全一致，包括 `updatedAt`；保存重启状态前再次核对这一点。重启场景核对账号、模式、链接全部字段、页面 ID/name/revision/config、本地数据版本和源修改时间，再次验证匿名权限。时间戳不会被测试舍入或忽略。

测试保留服务默认的认证限流。初始化、登录和注册遇到带数值 `Retry-After` 的 `429 rate_limited` 时，会显示等待并遵守该窗口，单次请求最多尝试三次。因此完整执行可能需要两至三分钟；它不会放宽生产策略，不重试业务 CRUD 写入或结果不明的网络请求。

测试使用 `.invalid` 域名，不访问任何被导入的目标 URL，也不使用真实业务书签。浏览器视觉交互、Docker 构建、内存占用和平台安装包不属于此脚本的覆盖范围。PAT、MCP、外部推送和 GitHub Traffic 的协议与权限由 Go 集成测试另行验证；本脚本的能力检查不替代那些功能的执行记录。

## 免账号初始化路径

在**另一个全新数据库**启动实例，执行：

```bash
python3 tests/http_smoke.py \
  --base-url http://127.0.0.1:5189 \
  --allow-destructive \
  --scenario ownerless
```

该场景从 `open_edit` 且不创建账号开始，验证匿名维护、初始化只能一次、进入登录模式必须创建首个 Owner，以及模式转换后已有导航保留且匿名读取被拒绝。

## 跨服务重启验证持久化

单独的 `http_smoke.py` 不停止或重启服务；`scripts/validate_http.py` 会管理它创建的子进程。也可以将成功验收时的随机账号和数据标记写入临时状态文件，再由维护者重启**同一个测试实例、保留它的数据目录**，执行复验：

```bash
test_state_dir=$(mktemp -d /tmp/lingshu-http-state.XXXXXX)
python3 tests/http_smoke.py \
  --base-url http://127.0.0.1:5188 \
  --allow-destructive \
  --state-file "$test_state_dir/state.json"

# 在这里停止并重新启动测试服务，继续使用相同测试数据目录。

python3 tests/http_smoke.py \
  --base-url http://127.0.0.1:5188 \
  --phase verify-persistence \
  --state-file "$test_state_dir/state.json"
```

状态目录必须位于系统临时目录下、权限为 `0700`，状态文件以 `0600` 创建，且不覆盖已有文件。文件包含随机测试凭据，不应提交、分享或放入产品数据目录。复验会核对已保存的账号、访问模式、导航条目和布局，并再次检查匿名访问权限；它不会创建新业务内容。验收结束后可清理相应测试实例及其临时状态目录。

失败会返回退出码 `1`，输出失败的操作和 HTTP 状态，不打印密码、Cookie、CSRF token 或完整响应体。数据库可能保留已完成的测试数据；修复问题后，应换用新的空数据库重新执行整套验收。

## 历史执行记录：本次界面改版前

2026-10-18，开发版本 `0.1.0-dev.1`，在本次后台、首页与分类导航界面改版之前，恢复后的 Go 实现与 Schema 2 HTTP 用例分别完成了 SQLite 和独立 PostgreSQL 实例的完整验收。两个存储提供方均实际执行了四个阶段，包含统一新写入时间戳精度后的严格完整字段比较；PostgreSQL 结果不是从 SQLite 推断，也不是环境变量未配置时的跳过结果。这是当时源码及镜像的记录，不代表本轮已再次执行双数据库 HTTP 全套。

| 场景与阶段 | SQLite：通过组数 / 断言 | PostgreSQL：通过组数 / 断言 |
| --- | ---: | ---: |
| 完整功能 exercise | 14 / 2,029 | 14 / 2,029 |
| 完整功能真实重启后 verify-persistence | 1 / 55 | 1 / 55 |
| 免账号初始化 exercise | 2 / 86 | 2 / 86 |
| 免账号初始化真实重启后 verify-persistence | 1 / 55 | 1 / 55 |
| 每个提供方合计 | **18 / 2,225** | **18 / 2,225** |

两种存储合计 **36 组、4,450 个 HTTP 断言**。两个包装脚本均成功完成并生成通过摘要；各场景重启继续使用原数据库、数据目录和实例密钥。临时凭据状态在包装脚本退出时清理，保留的报告和测试数据用于排查。这些计数不包含 Go 集成测试、Python 工具回归或浏览器交互断言。

同一开发阶段的其他实际验证结果：

| 检查 | 已确认结果与边界 |
| --- | --- |
| 启用 PostgreSQL 的完整 Go 套件 | 通过；包括核心权限、数据持久化及 PAT、MCP、外部推送、GitHub Traffic 夹具 |
| Docker | 实际构建成功；`scripts/check_container.py` 的健康、初始化、静态前端、UID/GID `10001:10001` 和真实重启持久化检查通过 |
| 容器实际文件 | 已检查当次构建镜像中的 **242 个文件**，其中 **203 个许可文件**；未发现被排除的私有路径。这是实际镜像内容核验，不代表正式标签发布包已完成 |
| Go 原始许可收集 | nx11 上 **24/24 个模块**通过；发行版缺少 Go 根 LICENSE 时使用版本、官方来源和摘要匹配的原始文件回退 |
| 发布边界 Python 回归 | **11 项通过**；校验路径、排除规则、版本、镜像平台和产物完整性 |
| Linux 开发启动器 Python 回归 | nx11 上 **1 项通过**；包含运行中替换可执行文件后的身份识别与停止，以及 uutils 多调用程序兼容性 |

**正式 clean-tag 应用打包与 GitHub Actions 尚未执行。** 当前源码仍是未提交、未发布的开发工作，已通过的 Docker 检查不等于正式发布包已生成。浏览器导航维护、书签、页面配置、六种分辨率以及真实鼠标拖拽与缩放的已执行结果见下文；原生 Windows/macOS 客户端仍未完成平台验收。GitHub Traffic 使用受控响应夹具验证，未配置用户真实仓库凭证，也未生成真实仓库流量基线。

## Go 集成、Docker 与发布工具

从 `server/` 运行 `go test ./...` 可执行 Go 套件。PostgreSQL 分支需要以下 **九个不同的、全新且可丢弃的测试数据库**；每个变量只供对应套件使用，不能与 HTTP 验收、运行实例或其他套件共用数据库。未设置时对应测试明确跳过，不能把跳过报告为该提供方验证通过。

| 环境变量 | 对应覆盖 | CI 专用数据库 |
| --- | --- | --- |
| `LINGSHU_TEST_POSTGRES_URL` | 核心权限、页面并发及存储提供方行为 | `lingshu_core` |
| `LINGSHU_TEST_INTEGRATIONS_POSTGRES_URL` | PAT、MCP、外部推送及 GitHub Traffic 持久化 | `lingshu_integrations` |
| `LINGSHU_TEST_ICONS_POSTGRES_URL` | 图标存储、授权、引用保护、自动任务生命周期，005／006／007 迁移，以及登录策略 010 迁移保留与回滚 | `lingshu_icons` |
| `LINGSHU_TEST_COMPONENTS_POSTGRES_URL` | 新组件数据源的 HTTP 生命周期、快照、凭据与删除保护 | `lingshu_components` |
| `LINGSHU_TEST_COMPONENT_MIGRATION_POSTGRES_URL` | `004_component_sources.sql` 升级的数据保留与失败原子性 | `lingshu_component_migration` |
| `LINGSHU_TEST_NAVIGATION_POSTGRES_URL` | 导航批量变更、无变化、权限、版本冲突、事务回滚及持久化 | `lingshu_navigation` |
| `LINGSHU_TEST_DOCUMENT_POSTGRES_URL` | 原文件文档库、活动与权限，008／009 迁移，以及正式 007／008／009 升级链和旧会话 008 精确桥接、数据保留与失败回滚 | `lingshu_documents` |
| `LINGSHU_TEST_BOOKMARK_CONTEXT_POSTGRES_URL` | 书签使用说明的兼容更新、并发冲突、文档令牌作用域和 MCP 文件 CRUD | `lingshu_bookmark_context` |
| `LINGSHU_TEST_STORAGE_POSTGRES_URL` | 存储初始化与目标识别、恢复和相关账号行为 | `lingshu_storage` |

组件 HTTP 套件覆盖推送幂等回执、过期请求的版本保护、每源最多 256 条回执的保留、凭据加密与投影隐藏、跨源 URL 变更时禁止隐式转发旧 Bearer 凭据、一次性 ICS 导入重试、更新失败保留旧快照、禁用源后丢弃已开始任务的结果，以及活动组件引用和闲置页面绑定的删除边界。测试停止自己创建的后台 worker，并使用受控 HTTP 响应，不请求真实日历、天气服务或其他公网源。

组件迁移套件分别对 SQLite 和 PostgreSQL 执行成功升级与注入失败两种场景，逐字段比较六张既有集成表的原始数据，检查新回执时间回填、扩展的源类型约束和失败回滚；SQLite 还检查外键始终启用且无违例。PostgreSQL 迁移套件会在其专用数据库内创建随机 schema，测试账号需要相应的 schema 创建权限；退出时只清理自己创建的 schema。不要因此将该变量指向已有业务库。

自动图标生命周期及 `005_auto_icons.sql` 迁移套件复用图标专用数据库，在其中为每个 case 创建随机 schema，也要求创建 schema 的权限，退出时仅清理自己的 schema。这些图标测试自身不增加独立的 Go 测试库，不改变原图标存储套件需要空库的前提；网络使用应用启动前注入的受控传输。

服务端代理设置和 `006_network_routing.sql` 迁移沿用这一随机 schema 夹具，仍使用 `LINGSHU_TEST_ICONS_POSTGRES_URL`，不增加新的 Go 测试数据库变量。006 检查 001–005 旧记录保留、默认选路开启、默认直连且无代理凭据，以及注入失败后的原子回滚。代理传输测试使用受控拨号或自己创建的短时 loopback 服务，不访问真实代理或公网目标；真实 Owner 保存配置后，经默认应用客户端和本地 CONNECT 夹具写入图标缓存的链路由独立测试覆盖。

其余组件纯 Go 测试覆盖四种规范化 schema、日历的 90 个本地自然日窗口及全天事件日界、规范化编码后的 1 MiB 上限、DNS/IP/重定向与响应限额，以及天气提供方在夏令时切换期间的每日日期分桶。日历解析器另有重复规则、时区、取消与资源限额夹具。数据源、MCP、外部推送与 Traffic 夹具的具体范围见 [集成说明](../docs/INTEGRATIONS.md#verification)。

认证回归验证启动时复用的公开 dummy hash 是合法 Argon2id 编码，且工作参数与当前真实密码哈希一致；已知的 dummy 输入仍不能为不存在的账号或使用其他真实密码的账号登录，也不能创建会话，正确真实密码则可以正常登录。测试不使用脆弱的耗时比较，也不降低密码验证参数。HTTP 预检精确核对六种数据源、九种面板、六种数据 schema、两种页面主题，以及仅 push/poll 的交付能力、关闭的 WebSocket 和不可执行的声明式组件导入。

为执行所有 PostgreSQL 分支，先在私有环境配置上述八个变量并准备八个空库，然后从 `server/` 运行。以下检查只验证变量已设置，不打印连接串：

```bash
: "${LINGSHU_TEST_POSTGRES_URL:?set a fresh core test database}"
: "${LINGSHU_TEST_INTEGRATIONS_POSTGRES_URL:?set a fresh integrations test database}"
: "${LINGSHU_TEST_ICONS_POSTGRES_URL:?set a fresh icons test database}"
: "${LINGSHU_TEST_COMPONENTS_POSTGRES_URL:?set a fresh components test database}"
: "${LINGSHU_TEST_COMPONENT_MIGRATION_POSTGRES_URL:?set a fresh component migration test database}"
: "${LINGSHU_TEST_NAVIGATION_POSTGRES_URL:?set a fresh navigation batch test database}"
: "${LINGSHU_TEST_DOCUMENT_POSTGRES_URL:?set a fresh document library test database}"
: "${LINGSHU_TEST_BOOKMARK_CONTEXT_POSTGRES_URL:?set a fresh bookmark context test database}"
: "${LINGSHU_TEST_STORAGE_POSTGRES_URL:?set a fresh storage bootstrap test database}"
go test -count=1 -v ./...
```

每次完整重跑应重新准备专用空库，不能用清除已有实例的方式满足测试前提。应用 CI 为九个 Go 套件分别建库并传入九个变量；HTTP 验收仍使用另外两个数据库，存储进程验收再使用一个独立库。CI 定义覆盖这些入口，不表示修改后的工作流已经在 GitHub 托管环境执行通过。

在具备 Docker 的 Linux 环境中，使用新的测试镜像和专用测试卷执行：

```bash
docker build --network=host -t lingshu-home:ci .
python3 scripts/check_container.py --image lingshu-home:ci
```

容器检查创建并清理自己的随机命名容器和卷，默认占用回环端口 `5190`，可用 `--port` 选择空闲端口。它检查实际服务及重启后状态，不操作 Compose 中已有的应用卷，也不执行页面视觉或鼠标交互验收。CI 另外运行 `scripts/validate_storage_container.py`，用 `LINGSHU_CONTAINER_POSTGRES_URL` 和 `LINGSHU_CONTAINER_ENV_POSTGRES_URL` 指向两个不同的空库，分别检查容器内保存 PostgreSQL 选择和显式环境配置，不允许故障时静默回退到 SQLite。

Python 发布边界、`latest` 推广与 Linux 启动器统一入口为：

```bash
python3 -m unittest discover -s tests -p 'test_*.py' -v
```

CI 使用这一入口纳入三类回归；完整应用 CI 另外包含 Go 许可证回退、双数据库和 Docker 检查。工作流定义与实际托管执行结果分别记录，不能仅凭配置宣称通过。正式打包条件、平台范围与产物校验见 [版本和发布说明](../docs/RELEASING.md)。

## latest 镜像推广回归

```bash
python3 -m unittest discover -s tests -p 'test_promote_latest.py' -v
```

此套件使用离线发行数据与 registry fixture，不需要凭据，也不执行真实镜像写入。覆盖首次补发、幂等重试、只读检查、数字 SemVer 排序、预发布/草稿排除、build metadata 平级歧义、未知现有标签拒绝、metadata/镜像身份校验、404 与认证/服务器错误区分、跨域认证头移除、写前源变化以及写入失败和写后摘要复核。只有 `latest` 可以成为写入目标，固定版本与 Release 不会被测试或推广脚本修改。

真实发布另行核对推广 Actions 的执行状态、GHCR 匿名 manifest/config 读取，以及匿名 Docker 拉取的摘要；离线测试不能代替这些可用性验证。推广既有 `0.0.2` 时复用其经过验证的镜像，不重新构建应用，也不将此轮发布脚本回归记作应用或数据库测试重跑。

## Linux 开发启动器回归

```bash
python3 -m unittest discover -s tests -p 'test_dev_launcher.py' -v
```

此测试只创建自己的短时本地进程、临时可执行文件与系统分配的回环端口。启动器通过 PID、进程启动时间、可执行文件设备和 inode 识别原进程，因此运行期间替换文件后仍可查询和正常停止它；不匹配的身份不能被发送停止信号。测试同时覆盖旧版启动状态的读取兼容性、TCP TIME_WAIT 后立即重启的端口探测，以及仍有活跃监听时拒绝启动；不接触已有开发服务或业务数据。端口测试需要允许绑定临时 loopback 端口的 Linux 环境。

测试会有界等待子进程的可执行文件身份就绪。如果执行沙箱禁止读取自己子进程的 `/proc/PID/exe`，会明确报出权限限制；应在允许这项本机进程检查的 Linux 环境执行。此类限制不会被计为测试通过，也不会静默跳过身份断言。

## 浏览器交互与实际截图

### 文件资料库与 HTTPS（0.0.5 引入，0.0.6 继续覆盖）

文档资料库的后端回归使用临时原文件目录与真实 HTTP/MCP 请求。`TestDocumentLibrarySQLite` 和 `TestDocumentLibraryPostgres` 分别覆盖多个来源聚合、同名文件隔离、读取原文件、外部修改冲突、外部修改后立即保存元数据、正文写回、历史、重命名、删除、恢复、离线保留和解绑。`TestDocumentMigrationPreservesAndRollsBack` 对两种数据库分别验证 001–007 数据保留、008 升级和注入失败后的完整回滚。

专项测试还覆盖发布正文与附件快照隔离、路径穿越与符号链接、特殊文件不阻塞读取、缺少读取权限的令牌不能先写后报错、未明确确认的空挂载保留索引、外部重命名保留 ID 和标签、默认子目录规则、CommonMark 附件路径，以及文件操作等待时导航读写仍可用。通过注入数据库写入失败，验证 `document_index_pending`、原文件和历史保留，以及重新扫描后的索引恢复。书签/MCP 套件验证旧客户端省略使用说明时不会清空已有内容、独立的说明更新、令牌作用域、文档 CRUD 与默认目录创建。

```bash
# 从 server/ 运行；PostgreSQL 分支仍需前述独立空库。
go test -count=1 -v ./internal/home -run 'TestDocument|TestBookmarkContext'
go test -count=1 -v ./cmd/lingshu-home -run 'Test.*TLS'
```

TLS 回归使用临时证书和本机监听，验证 TLS 1.2/1.3 成功、旧协议被拒绝、错误证书不初始化业务数据库、不可信 CA/错误主机名拒绝，以及明文 HTTP 无法到达 TLS 应用 handler。启动器的 HTTPS 健康检查与失败清理另见 Python 回归；这些测试不代表某个生产域名、反向代理或 NAS 已配置加密。

`browser_document_library.cjs` 只允许 `http://127.0.0.1:5188` 或相应 localhost 地址、固定专用 fixture 名称、显式 `--allow-fixture-write`，并核对根目录是仓库的 `.runtime/document-library/mounts`。脚本使用随机测试账号及合成 Markdown、附件和书签，不接入真实文档。输出报告和截图写入 `.runtime/document-library/browser-<随机标识>/`，测试凭据单独以 `0600` 保存，均不得提交到 Git 或打包。

先为这一专用实例配置 `LINGSHU_DOCUMENT_ROOTS`，指向上述 mounts 的绝对路径；数据目录使用 `.runtime/document-library/data`，语言为 `zh-CN`。在 Playwright 和 Chromium 已安装的环境运行：

```bash
BASE_URL=http://127.0.0.1:5188 \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
node tests/browser_document_library.cjs --allow-fixture-write
```

该脚本操作真实目录表单、资料库列表和编辑器，检查写回磁盘、冲突草稿、元数据、书签说明、只读源元数据、发布隔离、历史恢复和解绑。几何检查与实际截图覆盖 2560×1440、1920×1080、1600×900、2560×1080 和 390px 窄屏；浏览器验证与下面历史导航改版的结果分别记录。

如果执行环境会同步或快照工作区，原件与数据库应使用独立临时目录，避免干扰正在运行的服务。测试可设置 `LINGSHU_DOCUMENT_FIXTURE_MOUNTS=/tmp/lingshu-document-library-fixture-<8位小写十六进制>/mounts`；脚本严格校验该格式、真实路径不经过符号链接，并要求父目录存在内容恰为 `Document library fixture zh-CN` 加换行的 `fixture.guard`。服务的允许根必须包含同一个临时 mounts，数据目录放在其同级 `data`，不能把 mounts 本身当数据目录。站名、端口、显式写入开关和所有权限校验保持不变；报告仍写入 `.runtime`。测试服务与浏览器应由同一测试父进程管理，退出时停止该服务。

2026-10-25，未发布实现的实际验证记录：

| 验证 | 本次结果 |
| --- | --- |
| 完整 Go 套件，八个独立 PostgreSQL 数据库全部启用 | 955 个测试/子测试通过，0 失败，0 跳过；包含 SQLite 与 PostgreSQL 的 008 迁移成功/失败回滚 |
| Go race，SQLite 与通用测试 | 880 个测试/子测试通过，无数据竞争；32 个需要 PostgreSQL 的分支在这次 race 运行中明确跳过，其普通执行结果见上一行 |
| Python 工具与 TLS 启动器回归 | 59 项通过 |
| 前端核心逻辑 | 6 个 Node 测试文件通过，包含 Markdown 路径与附件 URL |
| 前端构建 | TypeScript 与 Vite 构建通过 |
| 真实 Chromium 资料库回归 | 独立 `/tmp` fixture 完成 27 项流程/几何检查和 18 张截图；页面脚本错误 0；唯一控制台错误为刻意模拟的 409 冲突，匿名访问个人文档的 404 也明确列为预期拒绝 |
| 文件生命周期持续性 | 恢复确认前原文件不存在；确认后恢复所选版本；重命名旧路径到整套测试结束仍不存在，新路径仍存在 |

曾在工作区 fixture 中观察到测试文件重新出现，串行与请求诊断未发现重复浏览器写请求。同一产品代码改用独立 `/tmp` 原件和数据库后，加入持续性断言的完整测试通过；因此这里记录的是隔离临时目录下的结果，不以较早缺少持续性检查的绿灯报告代替最终验证。本次没有 Docker/NAS 实机或 nx11 部署验收，也没有正式镜像发布；GitHub CI 配置已覆盖新增数据库和逻辑测试，但本地通过不能代替托管运行结果。


浏览器脚本使用新的独立 Chromium 上下文和专用演示实例，记录实际 UI 操作与截图。不同阶段的断言口径和运行状态分别列出，不与 Python HTTP 断言合并。下面两个小节中的计数和耗时均为历史执行记录；其命令、定位器及预检条件对应当时界面，重新执行前须确认与目标版本匹配。当前组件编辑器的已确认状态与专用入口见文末独立小节。

### 导航、书签与页面配置

`browser_smoke.cjs` 使用 Playwright 和 Chromium，视口为 **2560 × 1440**。这是独立的 UI 验收入口，不属于上述 Python HTTP 断言计数。

2026-10-18，本次界面改版前，在独立 Chromium 中，以下三个阶段分别实际执行并通过：

| 独立阶段 | 阶段断言数，不含重复预检 | 已验证内容 |
| --- | ---: | --- |
| CRUD | 22 | 通过页面新增、编辑、删除合成链接，以及保存和编辑两个额外 URL |
| bookmarks | 54 | 43 条公共 fixture 中新增 34 条、已有重复 9 条；最终保留 43 个链接、8 个分类；再次导入新增 0，导航 revision 不变 |
| layout | 70 | 页面名称保存、顶部/右侧/底部/隐藏/左侧分类位置、目录/卡片展示；配置变化后权威导航记录不变 |

三个阶段共 **146 个阶段断言**，分别运行时的重复预检不计入此合计；书签阶段含预检的输出总数为 77，布局阶段为 93。各阶段均记录 `pageErrors: 0`、`consoleErrors: []`。这些 UI 断言不并入 **4,450 个 Python HTTP 断言**，也不代表一次包含所有阶段的连续 `--phase all` 运行已经通过。

这三个阶段修正了两个测试定位器，应用代码无需为这些定位器调整。多分辨率与实际鼠标操作由下面的独立脚本验证；原生桌面安装测试仍不在浏览器覆盖范围内。

准备已初始化的专用演示实例：`open_edit`、不创建账号、默认共享空间已发布且允许维护。页面需要导航面板和一个可修改的分类导航面板。脚本不会执行首次初始化，拒绝普通应用端口 `5180`，并要求显式传入演示实例地址及 `--allow-demo-write`。请使用独立数据目录；不要指向个人正在维护的面板。

在已具备 Playwright 模块和 Chromium 的验收环境中执行，例如：

```bash
BASE_URL=http://127.0.0.1:5182 \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
node tests/browser_smoke.cjs --allow-demo-write --phase all
```

`LINGSHU_PLAYWRIGHT_MODULE` 与 `CHROMIUM_EXECUTABLE` 可按验收环境指定；未指定时分别使用可解析的 `playwright` 模块及其浏览器安装。它们是验收依赖，不要求安装进产品运行镜像。`SCREENSHOT_DIR` 可指定真实截图输出目录。

可以分别执行 `--phase crud`、`--phase bookmarks` 或 `--phase layout`：

- **CRUD**：通过管理页面创建、编辑和删除本轮唯一的合成链接，检查多个 URL、收藏和保存后的列表；不访问链接目标。
- **书签**：通过 UI 预览并导入 `fixtures/demo-bookmarks.html` 的 43 个公共网址、5 个文件夹，再次导入检查去重及数据版本。导入的公共演示内容会保留，用于展示与截图。
- **布局**：通过 UI 修改页面名称和分类位置、保存并检查首页，切换目录与卡片展示；核对布局变更不改写导航数据。结束时恢复原页面名称，保留左侧分类、卡片、浅色作为演示状态。

所有写入通过页面控件完成，直接 HTTP 仅用于读取和核对；浏览器中的其他来源请求被阻止。每个阶段输出独立状态、断言与耗时，失败会返回非零退出码，并尝试清理本轮合成链接。失败时的书签导入或布局变更可能保留在专用演示实例中，应依据实际摘要检查后续状态。截图只能来自真实运行页面，不能用设计稿代替验收记录。

### 六种分辨率与鼠标布局交互

`browser_layout.cjs` 补充响应式几何、搜索、临时显示方式与配色、收藏切换，以及真正通过鼠标拖拽和缩放后保存的验收。2026-10-18，本次界面改版前，独立 Chromium 实际完成以下两次运行；交互阶段使用当时 Tabs 样式修正后已部署的前端构建。后续的固定后台、分类模式、共享表单与按需加载不在这两次历史运行的覆盖范围内。

| 独立运行 | 通过断言数，包含本次预检 | 实际耗时 | 已验证内容 |
| --- | ---: | ---: | --- |
| `--phase viewport` | **63** | **7.723 秒** | 六个视口均无 document/body 横向溢出，无网格面板和可见书签卡片重叠；页面 DTO 与 revision 保持不变，`writes: []` |
| `--phase interactions` | **155** | **17.975 秒** | 搜索与临时外观零写入；收藏往返恢复；实际鼠标缩放、右移、保存、重新载入和后台完整配置恢复；合计恰好 4 次 PUT |

六个实际视口为 **2560 × 1440、1920 × 1080、1600 × 900、2560 × 1080、768 × 1024、390 × 844**。每个视口均渲染 **46 张卡片：43 个链接加上收藏区域重复展示的 3 个收藏**，不是新增了 46 条业务链接。重叠检查按实际滚动区域裁剪后的可见卡片矩形计算，允许固定高度面板内部正常滚动。两次运行均记录 `pageErrors: []`、`consoleErrors: []`。

**63 和 155 都包含各自预检及读取响应检查，不能与前面排除重复预检的 146 直接相加并称作独立业务断言，也不并入 4,450 个 Python HTTP 断言。** 以上是两次独立阶段通过记录，不代表一次连续的 `--phase all` 已执行通过。

交互阶段分别验证了这些行为：

- **搜索与临时外观**：`/` 聚焦搜索且不插入斜杠，已有 URL 能筛选目标链接，无结果状态正确，清除按钮和 `Escape` 恢复列表；临时切换目录/卡片和深浅色后恢复原外观。这些操作没有 API 写入，完整页面 DTO、页面 revision 和已存导航数据保持不变，重新载入按保存的配置显示。
- **收藏往返**：通过同一页面控件取消一个原有收藏，再恢复它，恰好产生 **2 次链接 PUT**。其余链接与分类的所有业务字段严格相等；只有本轮被切换链接的 `updatedAt` 允许前进。真实收藏写入会推进导航 revision，页面配置及页面 revision 保持不变，不要求把导航版本回退到测试前。
- **鼠标布局往返**：收藏面板从 `x=0, w=24, h=4, heightMode=content`，通过真实鼠标缩小并拖至右侧，实际保存为 `x=12, w=12, h=8, heightMode=fixed`。保存前只是草稿、没有 API 写入；保存响应与持久化读取完全一致，重新载入保留尺寸与位置且无重叠。随后通过后台字段恢复 **2 个网格面板的全部 placement**，最终完整 `config` 与原始配置相等，包括视图、绑定、主题、覆盖配置与所有位置；页面名称也保持原值。保存和恢复恰好产生 **2 次页面 PUT**，页面 revision 正常递增，导航数据不变。
- **后台 Tabs 几何**：截图检查发现的方向样式问题已在 [Tabs 组件](../web/src/components/ui/tabs.tsx) 中通过显式方向和状态样式修正。已部署构建通过几何断言：tablist 位于当前 tabpanel 上方，内容宽度至少占表单宽度的 **80%**。这项是实际组件修复，与上文两个测试定位器修正分别记录。

导航数据“不变”的比较没有普遍忽略时间字段。搜索、临时外观、鼠标布局和布局恢复使用完整导航信封比较，**只排除本地导航每次读取重新生成的 `meta.receivedAt` 与 `meta.lastSuccessAt`**；业务记录的 `updatedAt`、`meta.sourceUpdatedAt`、数据 `revision` 以及其他字段都严格比较。收藏往返是显式业务写入，单独按上一条的限定例外比较被操作链接，其余业务字段不会被排除。

执行前复用上文的专用、已初始化、免账号 `open_edit` 演示环境，并先准备公共书签。页面应包含一个未筛选的本地导航面板和一个未锁定的本地收藏网格面板；收藏面板宽度至少为 8 列，且有一个 URL 唯一的已收藏链接用于往返操作。脚本不会初始化实例，仍拒绝普通端口 `5180`，即使只运行零写入的 `viewport` 阶段也要求显式 `--allow-demo-write`。

```bash
export BASE_URL=http://127.0.0.1:5182
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_EXECUTABLE=/absolute/path/to/chromium

node tests/browser_layout.cjs --allow-demo-write --phase viewport
node tests/browser_layout.cjs --allow-demo-write --phase interactions
```

Playwright 与 Chromium 的环境变量可省略以使用默认模块及其浏览器安装。`--phase` 支持 `viewport`、`interactions` 和 `all`，默认为 `viewport`；`interactions` 默认依次运行搜索、收藏和网格操作，也可只执行一个交互场景：

```bash
node tests/browser_layout.cjs --allow-demo-write --phase interactions --interaction search
node tests/browser_layout.cjs --allow-demo-write --phase interactions --interaction favorite
node tests/browser_layout.cjs --allow-demo-write --phase interactions --interaction grid
```

脚本只通过 UI 写入，直接 HTTP 只读取，同源以外的浏览器请求会被阻止；每次浏览器操作和请求等待上限为 10 秒。`SCREENSHOT_DIR` 可指定实际截图目录，默认写入 `.runtime/browser-layout/`。每个阶段输出 JSON 事件、实际断言数、耗时、错误和 API 写入列表。收藏与网格场景会尝试通过 UI 恢复原收藏状态和完整页面配置；失败或恢复失败会返回非零退出码并记录截图，需要检查专用实例的实际状态。测试不会回退已经产生的业务时间戳或版本。

## 上一轮执行记录：后台、首页与分类导航

这一轮覆盖固定视口的管理区、局部表格滚动、25/50/100 条分页、单个积木检查器、共享表单控件、紧凑首页工具栏，以及分类的图标加文字/纯图标/纯文字、树形/平铺和展开收起。以下计数、镜像和性能结论保留为该轮记录；随后加入的首页编辑器、页眉页脚、真实预览和中英文界面另见文末。分页基于已读取的完整本地导航快照，只渲染当前页；它不改变 `/navigation` 为服务端分页接口。分类设置写入已有 Schema 2 的视图 `settings`，没有新增数据库迁移。

2026-10-18，当前已确认的复验结果如下。各浏览器阶段分别运行；“阶段断言”不包含重复预检，“总断言”包含当次预检和读回检查，两种口径分别列出，不表示已连续执行任一脚本的 `--phase all`：

| 本轮项目 | 已确认结果 | 覆盖和边界 |
| --- | --- | --- |
| 完整 Go 套件，SQLite | 通过 | 当前源码的 Go 单元/集成套件；本轮未重跑 PostgreSQL，不能复用上文历史 PG 结果作为本轮通过 |
| Linux 开发启动器 | **3 项回归通过，0.057 秒** | 替换运行中的可执行文件仍可识别并停止、TIME_WAIT 后端口探测允许继续、活跃监听仍报端口占用；nx11 上使用隔离进程和临时端口 |
| `browser_refinement.cjs --phase shell` | **101 个阶段断言通过** | 1600 × 900 下可用管理分区、页面无 document 滚动、表格行数与分页边界、局部滚动时标题/分页位置、空结果、单个积木检查器、无导航数据写入 |
| `browser_refinement.cjs --phase forms` | **40 个阶段断言通过** | 下拉键盘操作与焦点返回、Portal 可见/可点击、空分类 FormData、复选框空格切换、内联校验替代系统气泡、仅有效提交写入、文件选择、临时链接清理 |
| `browser_refinement.cjs --phase categories` | **106 个阶段断言通过** | 三种模式、图标提示、纯图标不显示无意义的整栏收起按钮、树分支/平铺、当前子分类可达、会话内收起保持、独立新标签使用已保存默认、配置和临时分类恢复 |
| `browser_smoke.cjs --phase layout` | **103 个阶段断言 / 127 个总断言通过** | 新界面的五种分类位置、卡片/目录两种展示、保存与首页实际呈现；原导航数据不变 |
| `browser_smoke.cjs --phase bookmarks` | **58 个阶段断言 / 82 个总断言通过** | 43 个网址的 HTML 预览；因演示内容已存在，全部识别为重复，两次导入均新增 0 条，内容及导航 revision 保持不变 |
| `browser_layout.cjs --phase viewport` | **65 个总断言通过** | 2560 × 1440、1920 × 1080、1600 × 900、2560 × 1080、768 × 1024、390 × 844 均无面板/可见卡片交叠；固定高度导航在自身区域滚动，不改写页面配置 |
| `browser_layout.cjs --phase interactions` | **156 个总断言通过，17.3 秒** | 最终 HomeGrid 引用复用调整后复跑；搜索/临时外观、收藏往返、真实鼠标缩放与拖动、保存后重新载入、通过新检查器恢复原完整配置 |
| `browser_refinement.cjs --phase viewport` | **194 个阶段断言 / 215 个总断言通过** | 六视口的紧凑首页、固定后台、分页与检查器；768/390 宽度实际点击分类横向按钮，内层列表向后移动、向前归零，document/body 无横向溢出、零 API 写入 |
| 本轮最终 Docker 构建与运行 | **重建 7.71 秒、运行检查 1.9 秒，通过** | 最终 HomeGrid 调整后的镜像；健康、初始化、前端、gzip 解压字节一致、静态/API 缓存边界、非 root `10001:10001`、真实重启持久化；镜像仅在本地构建，未发布 |
| 本轮容器实际文件 | **`/app` 256 个文件，其中 203 个许可文件** | 未发现 `design/`、`.git/`、`.runtime/` 或应用源码目录；该计数只描述当次检查的实际镜像 |
| 受控性能实验 | **12 次只读页面加载完成，无运行错误、零 API 写入** | 两种 CPU/网络条件 × 首页/链接管理两个页面 × 每项三次；方法、全部指标和剩余成本见 [性能说明](../docs/PERFORMANCE.md) |

最终本地测试镜像 ID 为 `sha256:1fea5ca61caf90bdb11b6d3c28d2c530f495a244aff590ac96c0ee56d77a3bd0`，只保留私有本地标签。上述 7.71 秒是本轮最终重建的实际耗时，不是无缓存构建的性能承诺；镜像内容检查也不等于正式标签发布包已发布。

性能实验使用相同脚本、相同数据量和同样的三次重复方法。结果中静态传输量、页面可操作时间和首页布局偏移下降，但首页输入前长任务阻塞及搜索响应观测仍有上升，不能据此声称所有指标都改善。绘制前容器测宽与 HomeGrid 引用复用后的正式结果完整记录于性能说明；定位阶段的单次样本不替代这份记录。这是受控环境测量，**不是 Lighthouse 评分、真实用户 INP 或容量保证**。

本轮网格交互使用实际鼠标完成缩放、拖动和保存，重新读取后通过后台恢复完整原配置；不是直接 HTTP 写入模拟 UI。收藏往返会正常推进被修改链接的时间戳和导航 revision。分类和布局显示检查不改写业务归属；书签复验使用已有公开示例，只验证两次重复导入不产生新记录，不把首次导入的历史 34 条新增计入本轮结果。

两个视口脚本同时区分页面溢出与分类栏自身的水平滚动：768/390 宽度下实际报告 `horizontalCategoryScroll: true`，允许分类内容超出内层可视宽度，页面本身的宽度仍受视口约束。增强阶段真正点击“向后滚动分类”和“向前滚动分类”，检查 `.lh-category-list` 的 `scrollLeft` 增加及归零；不能仅凭按钮存在或 CSS 的 `overflow` 声明认定操作有效。

### 界面回归的运行条件和命令

`browser_refinement.cjs` 只接受显式指定的 **5182** 端口，以及已初始化、无 Owner 的 `open_edit` 专用演示实例。默认空间必须是已发布且允许维护的共享空间，包含已有测试书签、一个可编辑的分类导航积木和 Schema 2 页面。脚本不会初始化实例，不修改账号，不用于日常面板数据。缺少树形样例时，分类阶段只通过页面创建本轮随机命名的父/子分类，完成后删除。

在具备 Playwright 与 Chromium 的验收环境执行：

```bash
export BASE_URL=http://127.0.0.1:5182
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_EXECUTABLE=/absolute/path/to/chromium
export SCREENSHOT_DIR=/absolute/path/to/private-test-output

node tests/browser_refinement.cjs --allow-demo-write --phase shell
node tests/browser_refinement.cjs --allow-demo-write --phase forms
node tests/browser_refinement.cjs --allow-demo-write --phase categories
node tests/browser_refinement.cjs --allow-demo-write --phase viewport

node tests/browser_smoke.cjs --allow-demo-write --phase layout
node tests/browser_smoke.cjs --allow-demo-write --phase bookmarks
node tests/browser_layout.cjs --allow-demo-write --phase viewport
node tests/browser_layout.cjs --allow-demo-write --phase interactions
```

`browser_refinement.cjs` 的 `--phase` 可用 `shell`、`forms`、`categories`、`viewport` 或 `all`，默认 `shell`。模块与浏览器路径可省略以使用环境中已安装的默认依赖；只有设置 `SCREENSHOT_DIR` 才写入该脚本的截图。另两个脚本的阶段和恢复语义见上文各自说明。这些依赖和测试输出不需要进入产品运行镜像。

进入后台后，测试等待对应页面的可操作控件，再测量几何位置。链接/分类页等待分页与搜索框，布局页等待保存条；标题、字体加载或两帧渲染完成并不表示 `/navigation` 已读取完成。分页检查同时要求分页节点存在、具有尺寸并位于视口内，不能在加载中因节点不存在而跳过判断。连续多视口检查曾暴露这一测试就绪竞态，修正等待条件并增加横向翻动按钮操作后的完整阶段已通过。不为这项等待竞态修改产品 CSS。

写入验证通过实际 UI 操作执行，直接 HTTP 用于读回比较。唯一的清理例外是页面原配置恢复：脚本先确认当前 revision 仍属于本轮最后一次保存，再发带 `expectedRevision` 的 PUT，并在 JSON 事件中标为 `validationAction: false` 的清理操作；出现其他写入者时拒绝覆盖。临时链接/分类通过管理界面按确切 ID 和名称删除。最终核对原页面名称、完整配置及原有业务记录；真实写入产生的 revision 和时间戳不回退。

已完成的表单/分类/网格阶段已核对原业务记录及页面配置恢复，合成内容已清理；最终首页引用复用调整后的鼠标持久化和对应 Docker 镜像也已复验。运行日志仍是判断每次执行和清理状态的依据；阶段断言、预检、清理和总计分别记录，不混成一个覆盖数。完整性能记录与测试结果各自保留环境和覆盖边界。

### 操作文档与本轮范围

已补齐 [英文操作手册](../docs/USER_GUIDE.md) 和 [中文操作手册](../docs/USER_GUIDE.zh-CN.md)，README 提供对应入口。手册覆盖首次配置、四种模式和可选 Owner、导航维护、Chrome HTML 预览/导入/去重、分页、预设/单积木配置/高级布局、分类的显示与收起、冲突处理、备份重启及排错，并连接现有 API、数据源/PAT/MCP/Traffic 和存储说明。手册中的当前能力与后续目标分开；说明文字不代替未执行的功能或平台验收。

正式标签打包、GitHub Actions/GHCR 发布、用户真实 GitHub Traffic 凭证接入，以及 Windows/macOS/arm64 的平台验收仍未完成。本轮维护工作文件和运行证据，不提交、不推送、不创建发布标签。

<a id="本轮界面改版验收"></a>

## 历史界面改版验收：页眉页脚、预览与实例语言

本节记录可视化组件编辑器引入之前的界面版本；以下“本轮”和“最终构建”均指这一历史阶段。旧编辑器的定位器和操作顺序不作为当前组件编辑器的已执行结果，原计数、实例和修订记录保留供追溯。

本轮覆盖由实例启动参数决定的中英文界面、共享表单的焦点与输入保留、正常动画下的分类收起和网格几何、后台真实首页预览、明确保存或取消的首页编辑，以及页眉页脚六个内容位置。2026-10-18 的实际执行结果如下。表中的总断言包括对应运行的预检、读回和清理；阶段断言只属于该阶段。独立的中文运行和连续的英文 `all` 保留各自计数，不相加成新的覆盖数。

| 本轮检查 | 实际结果 | 覆盖和边界 |
| --- | --- | --- |
| 前端与后端构建 | 通过 | React/TypeScript/Vite 构建及 Go 服务构建；构建结果不替代下列浏览器行为检查 |
| 显式 Tailwind 来源与构建一致性 | **两种输出目录的 51 / 51 个文件逐字节一致** | 扫描范围限定为 `web/src`；包括 gzip 文件。nx11 再构建得到相同 CSS 摘要及相同输出文件，产物不再随此次检查的输出目录位置变化 |
| 完整 Go 套件 | 通过，**9.175 秒** | 本轮执行 `go test ./...`；上文双数据库 HTTP 全套仍是历史记录 |
| Linux 开发启动器回归 | **3 项通过，0.208 秒** | 进程身份、快速重启时的 TIME_WAIT、实际监听端口的占用拒绝；独立进程和临时回环端口 |
| 发布边界回归 | **11 项通过，0.023 秒** | 发布路径、排除规则及打包约束；没有执行正式标签发布 |
| `browser_chrome_refinement.cjs`，中文 | **最终构建复验 118 个总断言通过，12.82 秒** | 真实控件焦点、输入值和失焦后的保留、内联必填/URL 错误、下拉键盘操作、复选框/单选框/文件选择；零 API 写入 |
| `browser_chrome_refinement.cjs`，英文 | **最终构建复验 119 个总断言通过，13.06 秒** | 在英文实例执行相同表单与焦点检查；不是把中文结果推断为英文通过；零 API 写入 |
| `browser_composition.cjs --phase fold`，中文 | **108 个阶段断言 / 135 个总断言通过** | 正常动画下 14 次实际收起/展开，记录 157 帧；测量网格项、内部滚动区域和 document 几何，无横向页面溢出，零 API 写入 |
| `browser_composition.cjs --phase preview`，中文 | **52 个阶段断言 / 79 个总断言通过** | 四种真实 iframe 分辨率、草稿名称和配色即时反映、放大与返回；预览和取消不发写请求 |
| `browser_composition.cjs --phase all`，英文 | **四阶段连续执行，291 个总断言通过** | `fold` 108、`preview` 52、`editor` 32、`chrome` 60 个阶段断言；两次真实 UI 页面保存、一次明确模拟的 HTTP 409，以及独立的原配置恢复 |
| `browser_layout.cjs --phase viewport` | **65 个总断言通过** | 六种现有目标视口复验，无页面水平溢出、网格面板或可见卡片交叠；零 API 写入 |
| `browser_edit_boundaries.cjs --phase validation` | **67 个总断言通过，8.94 秒** | 跨槽和关闭区域的错误项聚焦、修正后输入保留、取消与首页 Restore；全程零 PUT、零页面/console 错误，完整页面及 revision `37` 不变 |
| `browser_edit_boundaries.cjs --phase grid` | **75 个总断言通过，6.61 秒** | 新首页编辑器中的真实鼠标缩放/拖动、一次 UI 保存 `37 → 38`、独立清理 `38 → 39`；原名称及完整旧配置恢复，全部业务字段相等，零页面/console 错误 |
| 最终页面与预览截图检查 | **5 张真实 PNG 及对应检查通过** | 空导航首页的页脚位于页面底部、项目品牌靠右；长内容预览的页脚位于内容之后；零 PUT，原页面与业务字段不变 |
| 最终 Docker 构建、运行及实际内容检查 | **构建 6.47 秒、运行检查 1.86 秒，均通过** | 包含最终聚焦与显式来源修复；实际镜像 **258 个文件、其中 203 个许可文件**，私有路径排除检查通过；这是本地测试镜像，未发布 |

已通过的表单和组合流程没有未处理的页面错误或非预期 console 错误。英文组合流程的 409 由测试仅对一次页面请求返回，用来检查拒绝保存时保留草稿；没有创建真实并发编辑者。真实服务器对旧版本和 CSRF 的拒绝属于独立 HTTP/Go 验证范围，不冒充本轮新浏览器场景。

最终实际验证的本地镜像 ID 为 `sha256:88f9bbdaee6d0c744db86811aefd6a6858694f7c3c82d9ba19abeba2d87d1d77`。上述耗时是本次执行的观测值，不能当作无缓存构建或其他机器的耗时保证。

本轮表单回归曾发现：有错误提示时，在捕获阶段重算错误会让受控输入回到旧值。修复后，测试同时验证 `.fill()`、逐字键盘输入以及失焦后值仍保留。焦点样式读取等待控件现存 CSS 过渡结束，再严格检查单一可见焦点框；正常动画和滚动几何由独立 `fold` 阶段验证。

新增边界用例首次实际发现另一项产品问题：跨槽校验已打开正确的错误项并显示提示，焦点却仍停在保存按钮。原实现更新槽位状态时只安排一次 rAF，可能在新控件提交前读取旧的空检查器。修复改为两阶段 layout effect，先定位区域、槽位与条目，再在目标选择已提交、控件实际可见后聚焦；成功后消费这次聚焦请求，避免后续手动切槽被旧错误拉回。原可见焦点断言没有放宽，也没有加入长时间等待。修复后的 `validation` 通过上述 **67** 个断言，包括 Header 关闭时保留该开关、回到可编辑错误字段、纠正值保留与全程零写入。

最终构建还收紧了 Tailwind 的自动来源发现：`web/src/admin.css` 使用 `@import "tailwindcss" source(none);` 和 `@source "./";`，避免将已有构建文件中的字串识别为额外 utility。实际扫描覆盖 `src` 的 **39 / 39 个文件**、没有目录外来源；当前动态状态类由项目 CSS 提供，CVA utility 则以完整字符串保存在源码中。两个不同层级的输出目录构建结果完全一致，随后以这份最终 CSS 再次通过上表的中文和英文表单检查。

普通服务 `5180` 升级后做只读 API 与页面核对，原业务数据和页面配置一致。本节的变更场景使用独立演示数据目录；`5183` 是以英文运行的演示数据副本。最终截图检查后，普通服务页面 revision **1**、中文演示页 **34**、英文演示页 **39** 各自保持不变，链接和分类的全部字段也保持不变。2560 × 1440 的空导航首页页脚下缘为 **1440 px**；长内容预览 document 高 **1576 px**、页脚下缘 **1575.5 px**，没有覆盖前面的内容。性能由独立的只读实验记录于 [性能说明](../docs/PERFORMANCE.md)，这里的断言数、构建耗时和动画采样帧数不作为性能评分。

### 专用实例限制

三个新脚本都会在实际操作前读取 bootstrap、设置及默认空间：实例必须已初始化、处于 `open_edit`、没有 Owner、没有登录用户；默认空间必须是已发布且允许维护的共享空间。测试不会执行 setup、创建账号、切换权限、导入书签或访问书签目标。需要使用已准备好的演示链接；网格阶段另要求一个可编辑的本地收藏网格面板，初始宽度至少 8 列。

| 脚本或阶段 | 地址限制 | 写入权限 |
| --- | --- | --- |
| `browser_chrome_refinement.cjs` | 显式 `BASE_URL`，仅接受端口 `5182` 或 `5183`；本轮使用下列指定演示主机 | 全程只读；所有非 GET/HEAD/OPTIONS 的浏览器请求被阻止，没有保存或清理 PUT |
| `browser_composition.cjs --phase fold` / `preview` | 主机必须为 `10.233.233.61`，端口仅 `5182` 或 `5183` | 全程零写入；普通浏览和预览不保存草稿 |
| `browser_composition.cjs --phase editor` / `chrome` / `all` | 同上 | 必须显式 `--allow-demo-write`；仅在指定的 UI 保存操作期间放行默认演示空间的页面 PUT |
| `browser_edit_boundaries.cjs --phase validation` | 仅 `10.233.233.61:5183`，还要求实例语言为 `en` | 只读草稿；错误提交、修正、Restore 与 Cancel 均不得发出 PUT |
| `browser_edit_boundaries.cjs --phase grid` | 同上 | 必须显式 `--allow-demo-write`；仅允许一次真实 UI 页面保存，最后单独记录恢复请求 |

地址须为不含凭据、路径、查询参数或片段的 HTTP(S) 实例根地址。这些脚本均拒绝日常服务端口 `5180`；组合和边界脚本还在代码中固定限制上述专用主机。同源以外的浏览器请求被阻止。不要同时对同一演示空间运行会保存布局的测试或手动编辑它；清理过程遇到不是本次运行确认的最新 revision 时会拒绝覆盖，并将恢复失败写入报告。

### 运行命令

在已安装 Playwright 与 Chromium、可以访问上述专用实例的验收环境执行。模块和浏览器路径可按环境配置；这些依赖不加入产品运行镜像。

```bash
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_EXECUTABLE=/absolute/path/to/chromium
export SCREENSHOT_DIR=/absolute/path/to/private-test-output

# 两种实例语言分别进行只读表单检查。
BASE_URL=http://10.233.233.61:5182 node tests/browser_chrome_refinement.cjs
BASE_URL=http://10.233.233.61:5183 node tests/browser_chrome_refinement.cjs

# 正常动画下的分类折叠，以及四种尺寸的真实 iframe 预览。
BASE_URL=http://10.233.233.61:5182 node tests/browser_composition.cjs --phase fold
BASE_URL=http://10.233.233.61:5182 node tests/browser_composition.cjs --phase preview

# 连续运行 fold、preview、editor、chrome；两个真正保存的场景仅限专用演示实例。
BASE_URL=http://10.233.233.61:5183 node tests/browser_composition.cjs --phase all --allow-demo-write

# 剩余编辑边界单独执行，不改变 composition 的四阶段 all 含义。
BASE_URL=http://10.233.233.61:5183 node tests/browser_edit_boundaries.cjs --phase validation
BASE_URL=http://10.233.233.61:5183 node tests/browser_edit_boundaries.cjs --phase grid --allow-demo-write
```

`browser_composition.cjs` 默认 `--phase preview`，也可以独立选择 `fold`、`editor` 或 `chrome`；`all` 始终只包含原有四个组合阶段。`browser_edit_boundaries.cjs` 默认 `--phase validation`，仅支持 `validation` 与 `grid`，没有 `all`。后者独立覆盖实际鼠标编辑和错误字段可达性，旧 `browser_layout.cjs` 的鼠标交互记录不替代新编辑器的这两项检查。

所有脚本输出 JSON 事件和最终状态；失败返回非零退出码。组合和边界脚本默认在系统临时目录写带唯一运行标识的 JSON 报告，也可用 `REPORT_PATH` 指定路径；表单脚本的完整报告由标准输出提供。`SCREENSHOT_DIR` 为可选项，截图来自真实页面，失败也会尝试保留截图和焦点诊断。日志与截图留在私有验收目录，不进入 Git、前端资源、Docker 或发布包。

### 场景、写入与恢复的含义

**表单与焦点。** `browser_chrome_refinement.cjs` 使用独立上下文，在浏览器语言 `en-US` 下分别读取中文、英文实例的界面，验证语言由实例决定。覆盖首页搜索的单一圆角焦点、管理区各类控件、Radix 选择器的键盘/空值/焦点返回、对话框裁剪、内联约束错误、修正后错误状态清除、字符输入保留，以及隐藏文件选择器的真实选择与取消。所有草稿退出，最后严格比较完整页面 DTO（包括 revision）和全部原有链接/分类字段。

**正常折叠与真实预览。** 组合脚本使用 `reducedMotion: no-preference`，并移除 Playwright 默认的 `--hide-scrollbars` 参数，让真实滚动条参与几何检查。折叠阶段按帧读取 `.react-grid-item`、`.lh-grid-scroll`、document 宽高和横向溢出，兼顾完整展开/收起与快速连续点击。预览阶段读取实际 iframe 内的 HomeView、书签与草稿内容；四种内部尺寸为 **2560 × 1440、1920 × 1080、1600 × 900、2560 × 1080**，另测试放大、返回和取消。它保留产品 iframe 的 sandbox，仅从测试进程有界轮询同步 DOM 读取，不为测试启用 iframe 脚本。

**保存与拒绝。** `editor` 验证首页取消不写入、有效保存恰好产生一次页面 PUT、一次明确模拟的 409 后草稿仍在，以及取消后回到已保存配置。`chrome` 通过后台实际控件向页眉和页脚的左/中/右六个位置添加有效文本、链接或项目品牌，保留原内容，保存一次，再检查服务读回和首页实际呈现。两个阶段都没有链接或分类写入权限。

**额外边界。** `validation` 在草稿中填入非法 URL，先切到其他槽，再从关闭的区域切到另一位置；两次保存都必须被前端拒绝，自动回到错误项并聚焦可见 URL 控件，同时保留区域开关和输入值。纠正与取消不写入。随后修改首页外观并使用 Restore，要求控件值和实际外观回到编辑开始时、保存按钮禁用、页面及 revision 原封不动。`grid` 则用真实鼠标缩小收藏面板并移到右侧，经首页编辑器保存一次，检查读回的宽度、位置和高度行为，重新载入后无重叠或页面水平溢出。

**恢复单独计为清理。** 组合流程和网格流程的有效变更必须来自实际 UI 请求；测试只转发其原请求并记录真实响应。结束或失败时，脚本先读最新页面，确认 revision 仍等于本次最后一次成功保存的版本，再用该 `expectedRevision` 发清理 PUT，原样恢复开始时的 `name` 和完整 `config`，包括旧配置中原本缺失的 `chrome` 等字段。恢复不是一次后台 UI 保存测试，也不回退版本号。英文四阶段实际运行中，revision 从 **34** 经两次 UI 保存和一次恢复正常推进到 **37**，原名称和完整旧配置恢复一致。随后验证阶段保持 **37** 不变；独立网格阶段一次 UI 保存推进到 **38**，用该版本恢复后为 **39**，仍完整保留原名称、全部配置以及原本缺失的 `chrome` 字段。

如果出现其他写入者、保存结果不明或清理失败，脚本不会猜测版本、通用删除或重建演示空间；失败状态和差异保留在报告中供检查。最终比较全部原有链接与分类对象，包括其时间字段；仅为比较排序对象，不删除或忽略业务字段。只读阶段不通过清理请求来掩盖意外写入。

本轮新增的表单、组合、预览和两个编辑边界入口均已有上述实际浏览器结果，最终构建的中英文表单、只读页面截图以及 Docker 镜像也已完成复核。正式发布、GitHub 托管流水线执行、真实仓库 Traffic 基线和桌面平台验收仍不在这些通过记录内。

## 历史验收：项目标识与首页空间利用

本节记录组件编辑器与 iOS 主题引入之前的 Logo 和首页空间调整。包括“六个编辑控件填满一行”在内的旧界面检查、截图和 Docker 镜像均对应该阶段，不能推断为当前工作台已再次通过同一套测试。

`browser_brand_layout.cjs` 验证真实页面中的项目 Logo、favicon 和此次首页空间调整。它只接受 `10.233.233.61:5182` / `5183` 的指定演示实例，并要求已初始化、`open_edit`、无管理员、未登录、默认共享空间可编辑，以及已知的 43 条书签 / 8 个分类数据。日常服务 `5180` 永远不在允许范围内。

```bash
# 中文实例：所有草稿、截图和检查只读。
BASE_URL=http://10.233.233.61:5182 node tests/browser_brand_layout.cjs

# 英文副本：先进行同样的只读检查，再允许一次 Fit content UI 保存。
BASE_URL=http://10.233.233.61:5183 node tests/browser_brand_layout.cjs --phase fit --allow-demo-write
```

脚本复用上文的 `LINGSHU_PLAYWRIGHT_MODULE`、`CHROMIUM_EXECUTABLE`、`SCREENSHOT_DIR` 和 `REPORT_PATH` 配置。默认阶段为 `readonly`；只有 `--phase fit --allow-demo-write` 且端口为 `5183` 才允许写入。截图取自真实浏览器，保持正常动画与滚动条。前 9 张拍于只读检查阶段；英文 `fit` 阶段另外拍摄 `home-fit-saved`，时点为真实保存并通过 `page.reload()` 完整重载文档后、恢复原配置前。

检查覆盖 2K 首页三个各含三条链接的小分类同排、保持原顺序且不重叠、九张卡片共用一行并保持正常比例，组合后填满导航区域左右边界；同时检查五条和七条链接的大分类行左右贴齐、三条收藏的有限宽度背景与卡片比例、六个编辑控件填满一行、浅深色 Logo 的真实加载与尺寸、页脚品牌位于文末右侧、后台/About/登录/页眉页脚检查器和实际预览 iframe 的 Logo，以及 390px 首页/编辑器横向溢出。favicon 按 HTML 实际 URL 读取，验证 HTTP 状态、MIME、SVG 内容、PNG 文件签名和 32×32 / 180×180 像素尺寸。预览保留原有无脚本 sandbox，没有为了测试放开权限。

**适应内容 / Fit content** 在草稿中选择内容高度，检查没有内部滚动、页面 API 未收到 PUT，随后 Cancel 必须完整保留原页面 DTO 和 revision。只读阶段允许导航起点为固定或内容高度；已经是 `h:3` / `heightMode:content` 的页面应继续显示未修改，Cancel 后按原配置检查高度模式。可选英文保存阶段必须从真正的固定高度导航开始，只在完整请求配置等于原配置、且仅选中导航积木的 `h:3` / `heightMode:content` 改变时，才转发一个真实 UI PUT。读回与重新载入必须保留该行为；结束时再单独用本次确认的最新 revision 发 API 清理请求，原样恢复原页面名称与完整配置，包括原本缺失的字段。清理不是 UI 保存，也不会回退 revision。链接、分类、账号、设置和其他实例均没有写入权限。

锁定积木的原有碰撞约束继续适用；本脚本不修改锁定状态，不将无脚本预览没有编辑按钮冒充锁定场景验收，也不执行初始化、注册或登录提交。这些边界不包含在下列新增通过记录内。

### 实际结果（2026-10-18）

| 独立运行 | 断言 | 真实 UI 页面 PUT | API 恢复 PUT | 页面 revision | 结果 |
| --- | ---: | ---: | ---: | --- | --- |
| 中文 `5182`，`readonly`（最终构建） | 192 | 0 | 0 | `35` 保持不变 | 通过；完整页面 DTO 与原配置保持一致 |
| 英文 `5183`，`fit --allow-demo-write`（最终构建） | 218 | 1 | 1 | `43 → 44 → 45` | 通过；`44` 为实际 Fit content 保存，`45` 为原配置恢复 |

中文验收前，维护者按本轮页面优化要求单独保存了演示导航的内容高度：仅将 `h:27` 改为 `h:3`、`heightMode:fixed` 改为 `heightMode:content`，使演示页面从 `34` 推进至 `35`。这次演示布局修正不属于测试保存；`x/y/w`、其余配置及全部 43 条书签 / 8 个分类字段保持一致。随后最终中文只读流程通过 192 个断言，没有 UI PUT 或 API 恢复，完整页面 DTO 和 revision `35` 精确保留。已保存内容高度下再次点击 Fit content，编辑状态仍为“未修改”；Cancel 同样保留原页面。2K 中文页面的页脚底边和文档底边均为 1440px，右侧品牌右边界为 2461.984px。

最终英文流程的 218 个断言已经包含其保存前的只读检查、小分类并排场景，以及完整文档重载的 HTTP 成功断言。英文真实保存仅改变所选导航积木的 `h:3` 与 `heightMode:content`，完整配置的其余内容以及页面名称均相同，`x/y/w` 保留。保存响应、API 读回和显式 `page.reload()` 后的页面一致，内容高度保留，导航内容不再需要原先的内部滚动。这里验证的是重新请求完整文档的真实页面重载；跳转到相同 hash URL 不作为这项重载证据。随后以 `44` 为期望版本恢复，原名称与完整原配置——包括原本缺失的 `chrome` 字段——恢复一致，revision 正常推进至 `45`。该最终记录对应报告 `final-fit-en-reload.json`。

每次流程的前 9 张真实截图为浅色首页、深色首页、适应内容的编辑画面、后台实时预览、页眉页脚品牌检查器、About、登录页面、390px 首页及 390px 编辑器，都在可选保存阶段之前拍摄，拍摄阶段没有 PUT。中文共 9 张，其中编辑图是在已保存内容高度下的“未修改”状态；英文对应编辑图是保存前草稿。最终英文流程还有第 10 张 `home-fit-saved`：真实 UI 保存并完整重载文档后的 revision `44` 页面，用作英文 README 主图；拍照之后才恢复至 `45`。该图展示已保存的内容高度布局，不能标为保存前草稿；1 次 UI 保存与 1 次 API 恢复仍单独计数，截图操作本身不发送写入。

两次最终运行的所有原有链接和分类字段均保持一致，报告的越界/未批准请求、转发错误、未捕获 JavaScript 错误、控制台错误和原生弹窗列表均为空。最终中英文构建的小分类并排、2K 行宽、收藏背景范围、控件铺满、Logo/图标资源、真实预览和 390px 无横向溢出的检查均通过；这不是新增账号、初始化流程或锁定障碍变更的测试结果。

最终 Docker 核验另有实际记录：构建用时 8.23 秒，运行检查用时 1.91 秒，镜像 ID 为 `sha256:449b58b46ee6243e8c7e8209479ac78ed4be8a9f6edb5cc7966136920a505716`。检查到 261 个应用文件及 203 个许可证文件，私有设计/运行资料混入清单为空，5 个入口/Logo 资源与部署内容一致。该记录不表示镜像已推送或正式版本已发布。

## 历史轮次：可视化组件编辑器、iOS 主题与图标

2026-10-18，开发版本 `0.1.0-dev.1`，新增的纯操作测试和真实 Chromium 流程已分别执行。浏览器使用新复制的中文 `5184`、英文 `5185` 演示实例；原有 `5182` / `5183` 演示实例及日常服务 `5180` 不在这些脚本的写入范围内。两个副本都从 **43 条链接、8 个分类、其中 3 条收藏**开始。每条链接和分类对象按 ID 排序后完整比较，不删除 `updatedAt` 等字段来消除差异。

### 实际结果与计数口径

| 独立检查 | 已执行结果 | 实际保存、清理及边界 |
| --- | --- | --- |
| `composer_operations.cjs` | **15 组不变量通过** | 调用真实 TypeScript 纯函数；无 HTTP 请求或应用数据写入 |
| `browser_visual_composer.cjs --allow-demo-write`，中文 `5184` | **8 组工作流通过** | 页面 `35 → 36 → 37`：一次真实 UI 保存至 `36`，一次独立 API 恢复至 `37` |
| 同一编辑器脚本，英文 `5185` | **8 组工作流通过** | 页面 `45 → 46 → 47`：一次真实 UI 保存至 `46`，一次独立 API 恢复至 `47` |
| 图标首轮历史：`browser_icons.cjs --allow-demo-write --fetch-website`，中文 `5184` | **119 个断言通过，约 30 秒** | 图标导入、实际链接保存、重载和清理通过；GitHub 请求为 `422 favicon_unavailable`，该轮没有验证到外网获取成功或缓存命中 |
| 图标首轮历史：同一脚本，不带 `--fetch-website`，英文 `5185` | **117 个断言通过，约 19 秒** | 同一图标核心流程独立通过；该轮没有请求外网图标 |
| 图标第二轮：带 `--fetch-website`，中文 `5184` | **123 个断言通过，约 20 秒** | GitHub 负缓存返回 `422`，实际提示已按中文显示；完整核心流程、重载及清理通过 |
| 图标第二轮：带 `--fetch-website`，英文 `5185` | **123 个断言通过，约 26 秒** | build3 上首次请求 GitHub 仍为 `422`；完整核心流程、英文提示、重载及清理通过 |
| 图标额外真实获取：`WEBSITE_ICON_URL=https://www.typescriptlang.org/`，带 `--fetch-website`，英文 `5185` | **129 个断言通过，约 24 秒** | 实际获取 `favicon.ico` 并转为 48 × 48 PNG；首次 `cached:false`，重复请求 `cached:true` 且资产 SHA 相同；完整核心流程和清理仍通过 |

编辑器的 **15 组纯操作不变量**与**每种语言各 8 组浏览器工作流**按场景组报告，不把每次循环、元素遍历或读回断言累加成业务覆盖数。图标脚本的 **119 / 117、123 / 123、129** 是各次运行包含预检、读取及清理的断言计数；后续脚本增加了目标根地址和提示语言检查，成功获取分支还检查缓存及实际图片。各次计数不能与工作流组数相加，也不与历史浏览器或 HTTP 断言合并。

两个编辑器流程均无未捕获页面错误、console 错误、越界或非预期写请求，且原页面名称及**完整原配置**已恢复，包括原先缺失的可选 `chrome` 字段。所有 43 条原链接、8 个分类及 3 条收藏的记录字段保持一致。恢复正常推进 revision，不将版本号回退。随后每次图标流程都保留页面 DTO 的所有字段和 revision，中文仍为 `37`、英文仍为 `47`。首轮两端导航 revision 各为 `18 → 20`，第二轮各为 `20 → 22`；TypeScript 额外运行只将英文导航推进为 `22 → 24`。每次前进均来自本轮唯一测试链接的创建及删除，没有回退源修改时间。

所有图标运行均无未捕获页面错误或非预期写入；console 仅包含测试有意触发的资源错误：引用冲突 `409`、非法 SVG 导入 `400`，GitHub 获取分支另有预期的 `422`。TypeScript 成功运行只有预期的 `409` / `400`。因此不能将图标报告描述为“console 完全为空”；真实网站获取成功及缓存命中的证据来自 TypeScript 这次独立运行，GitHub 仍保留未成功的实际结果。

### build3 构建与后端回归

以下是本轮最终源码的实际执行记录，不沿用上文旧镜像的结果：

| 检查 | 结果 |
| --- | --- |
| 前端构建 | **PASS，3.11 秒** |
| 后端构建 | **PASS，3.71 秒** |
| SQLite 全套 `go test ./...` | **PASS，命令共 15.22 秒**；其中 `internal/home` 为 **10.515 秒** |
| Docker build3 | **PASS，71.55 秒** |
| build3 镜像运行检查 | **PASS，2.1 秒**；包含 271 个应用文件、203 个许可证文件，私有设计及运行文件为 0；入口和 Logo 资源哈希与 `web-3` 构建一致 |

镜像 ID 为 `sha256:2a1c058037ff4d64f23b2e56106c9538617c60410aeaee7a68ff44afef498239`。这些耗时属于本次构建及检查记录，不是请求延迟、吞吐量或性能承诺。版本仍为 `0.1.0-dev.1`，没有提交、推送、标签或发布。

### 三个既有实例更新

隔离验收完成后，日常服务和原有中英文演示实例均已实际更新。部署报告为 **`status:passed`、`phase:complete`、`errors:[]`**；部署日志和报告核对了全部原有 SQLite 表指纹、原有 schema 及迁移记录，三端均为 `dataPreserved:true`、`keysPreserved:true`、`iconsAPIAvailable:true`。

| 既有实例 | 更新后保留的数据 | 页面 revision |
| --- | --- | --- |
| 日常服务 `5180` | 原有 0 条链接、0 个分类 | `1` |
| 原中文演示 `5182` | 原有 43 条链接、8 个分类、3 条收藏 | `35` |
| 原英文演示 `5183` | 原有 43 条链接、8 个分类、3 条收藏 | `45` |

三端的页面配置及布局、原有数据和密钥均保留，Git HEAD 与 index 也保持原样。

**部署后的浏览器只读检查已在 2026-10-18 16:30 UTC 实际通过。** 三端分别使用独立的 2560 × 1440 Chromium 上下文，依次检查健康首页、编辑工作区与五种内置组件条目、分类属性面板、iOS 草稿切换后取消，以及后台链接管理页。首页与编辑器的 document 宽度均为 2560 px，无横向溢出；报告中的 `pageErrors`、`consoleErrors`、原生弹窗和被拦截请求均为空。浏览器仅放行同源 GET/HEAD，检查未触发保存、导入、图标获取或任何外部请求。最后再次完整比较页面 DTO、revision 及稳定导航字段，三端均为 `dataUnchanged:true`。这一部署后记录独立于上文 `5184` / `5185` 的可写验收。

### 网站图标页头修复

build3 包含网站图标页头读取修复。[图标后端测试](../server/internal/home/icons_test.go)用受控 HTTP 响应和流式 Body 验证以下边界，不依赖真实网站可用性：

| 测试 | 已通过的边界 |
| --- | --- |
| `TestIconHTMLHeadStopsBeforeSlowBody` | HTML / XHTML、已知大长度及未知长度均可在 `</head>` 或 `<body>` 处停止，不继续等慢正文；关闭响应体，忽略页头之后的图标声明 |
| `TestIconHTMLPrefixAndBinaryLimits` | 大 HTML 最多读取 512 KiB 前缀，保留已完整读取的图标声明；PNG、SVG、二进制及普通文本不能获得截断前缀例外；超限和声明长度不完整的图片仍拒绝 |
| `TestIconSlowHeadLeavesFallbackTime` | 初始页头最多使用 3 秒子预算；慢页头结束后仍可在未取消的请求上下文内获取 `/favicon.ico` |
| `TestIconFallbackAndGlobalBudgets` | 图标候选不会用尽为 fallback 保留的时间、请求和字节预算；全流程仍最多 10 秒、6 次请求、实际读取 1 MiB。只剩 17 字节时不多读第 18 字节，不把被截断的未知长度图片当作完整图片，也不在预算耗尽后继续请求 |

HTML 的前缀读取只用于提取图标地址；图片仍须完整读取并通过格式规范化。候选请求为 `/favicon.ico` 留出 2 秒、1 次请求和最多 256 KiB 图片空间；没有放宽原有公共地址、DNS、重定向或格式检查。该修复的受控测试通过，与 TypeScript 的真实成功记录分别提供实现边界和外网流程证据，不能据此宣称所有网站均可获取。

### 纯操作不变量

从仓库根目录执行，前提是已安装 `web/` 的构建依赖：

```bash
node tests/composer_operations.cjs
```

脚本使用项目已有的 Vite / Rolldown 工具链，将实际组合函数、主题切换和页眉页脚校验函数打入系统临时目录后执行；结束清理自己的临时文件，不增加测试框架依赖，也不启动或请求服务。

15 组检查覆盖：新增四种导航类组件及兼容的 Traffic 数据源绑定；带筛选的绑定别名不会被当作未筛选数据复用；移除保留原绑定和页眉页脚；复制保持输入与设置、生成独立位置；基础布局或窄屏覆盖中的锁定均限制结构操作；分类位置和设置保留；不同尺寸组件排序互换且无重叠；调整尺寸避开锁定障碍并拒绝非法数值；隐藏与显示保持引用；主题往返仅切换主题 ID，保留显式链接外观并正确继承默认外观；视图和绑定数量上限；隐藏区域的页眉页脚仍校验；重复条目、数量上限与带凭据 URL 的拒绝；多操作草稿不改动原配置。Traffic 在此仅验证兼容的数据格式和绑定规则，不表示真实仓库流量已接入。

### 组件编辑器的八组真实流程

浏览器上下文使用 **2560 × 1440**、DPR `1`、正常动画和真实滚动条，并在同一流程检查 **390 × 844** 的抽屉编辑。浏览器语言设为 `en-US`；控件名称根据 `/bootstrap` 返回的实例语言选择，中文与英文各自真实执行。

| 工作流组 | 实际验证的行为 |
| --- | --- |
| 2K 工作台 | 编辑时普通首页头部消失，左右工具面板出现；画布滚动时保存工具栏保持可见；初始保存按钮禁用，document 不出现额外横向或纵向滚动 |
| 分类组件 | 从真实画布选中分类，移至右侧，切换纯图标和图标加文字、默认收起；全部为草稿 |
| 新增与复制 | 从组件库新增书签导航并复制，两个组件均显示真实数据源的 43 条链接，标题保留 |
| 排序与结构操作 | 上移、下移往返；锁定后移动、复制、删除等控件禁用；解锁、隐藏、显示、删除只影响选中草稿组件 |
| 页脚可视化编辑 | 直接选择左槽并添加链接；非法 URL 保存被前端阻止，自动回到对应槽并聚焦错误字段；修正、隐藏页脚及 Restore 保留或恢复相应草稿，始终零 PUT |
| 主题、预览与取消 | 切换 iOS 后显示真实链接数据；预览移除左右工具面板、扩展画布并显示普通头部；预览链接无 `href` 且 `aria-disabled=true`，真实鼠标点击不跳转、不打开新页；返回继续编辑再取消，页面及业务记录不变 |
| 390px 抽屉 | 图层与属性使用抽屉；自定义 Select 弹层可见且位于抽屉上方，没有可见系统原生 Select；返回画布、再次点击同一组件会重新打开属性；取消零写入且无横向溢出 |
| 一次真实保存与重载 | UI 同时保存 iOS 主题、浅色、页脚左侧文字及一个“快速访问 / Quick access”收藏组件；新增组件显示原有 3 条收藏。独立构造完整期望配置，严格核对请求、响应、GET 和 `page.reload()` 后持久化结果；临时切换深色和再次进入编辑后取消均不再写入 |

保存场景保留原页面名称、全部旧视图与绑定、其他页眉页脚内容以及原网格配置。中文导航原为 `h:3` / `heightMode:content`，英文原为 `h:27` / `heightMode:fixed`，两者都不会因主题切换或新增组件被自动改高。最终恢复只在最新页面仍为本轮确认的保存版本、名称和完整配置时执行；出现其他写入者、请求结果不明或配置不符，会报告失败并拒绝覆盖。没有成功保存时必须证明完整页面 DTO 和 revision 未变，不发恢复 PUT 掩盖意外写入。

首轮两端都在前五组后遇到测试驱动问题：Playwright 的 `locator.click()` 会等待有意禁用的预览链接变成 enabled。该轮零写入，原页面修订仍为 `35` / `45`。修正仅在脚本中先核对无 `href` 和 `aria-disabled`，再定位实际鼠标落点并点击，继续严格验证 URL 与页面数不变；产品的禁用状态没有为测试放开。上表记录的是修正后的两次完整八组运行。

### 截图对应的真实状态

设置 `SCREENSHOT_DIR` 后，编辑器截图使用 `visual-composer-zh-CN-*.png` / `visual-composer-en-*.png` 命名：

| 文件名后缀 | 拍摄状态 |
| --- | --- |
| `editor-classic-2k`、`editor-components-2k`、`editor-ios-draft-2k` | 保存前的实际编辑工作台；新增组件及 iOS 切换尚为草稿 |
| `mobile-properties-390`、`mobile-canvas-390` | 保存前的实际 390px 属性抽屉及返回画布；该段取消零写入 |
| `ios-saved-light-2k`、`ios-saved-dark-2k`、`editor-saved-ios-2k` | **真实 UI 保存并完整页面重载之后**，中文 revision **36**、英文 **46**；第三张为重新进入已保存页面的编辑器 |

已保存 iOS 的三张截图拍完后才恢复到中文 **37**、英文 **47**。深色图来自同一已保存页面的临时查看配色，存储的 `colorMode` 仍为 `light`；拍照、临时换色和再次进入编辑没有额外 PUT。这些已保存截图不能标为“保存前草稿”，也不能因最终恢复了原配置而将保存流程称为全程零写入。

### 图标导入、显示、删除与失败处理

`browser_icons.cjs` 通过实际后台控件完成以下操作，并在整页重载后读取首页与后台的真实 `<img>`：

- 内置服务器图标显示为选中草稿，取消表单零写入，原页面、导航和图标库保持一致。
- 上传本次生成的原始 64 × 64 几何 SVG，填写明确的权属说明后导入。单图自动成为当前链接草稿图标；库与图片资源此时已持久化，而链接仍未保存。该步骤不能描述为“所有操作都等到保存链接才落库”。
- 创建本次唯一的测试链接，保存 `asset:` 引用，再通过 `page.reload()` 整页重载。后台与首页图片均由实例同源 API 提供，实际解码为 64 × 64，`filter: none`，原始颜色没有被反转；浏览器不访问书签目标或第三方图标服务。
- 已保存链接仍引用图库时，通过 UI 删除图库返回 `409`，提示原因且保留完整图库。随后只删除本轮新增链接，再删除本轮图库；原有图标库完整保留，本次图片 API 返回 `404`。
- JSON 图标包先含有效 SVG，再含带 `onclick` 的非法 SVG，服务器返回 `400`；完整图标包未落库，前一个有效图片也为 `404`，验证事务回滚无资源残留。测试只上传这些原始文件字节，不将非法 SVG 插入 DOM 执行。

成功路径的删除来自实际 UI。`finally` 中的 API 删除仅为异常清理后备，要求当前对象与本轮创建回执完全一致、ID 不属于原有链接或图库；发生其他修改则拒绝删除，并单独报告清理失败。测试不会批量清库、回写旧时间戳或重建导航。

可选 `--fetch-website` 通过显式“获取网站图标”操作请求服务端，不让浏览器访问外部网站。首轮中文默认 GitHub 目标返回 **HTTP 422、`favicon_unavailable`**，首轮英文未启用该分支。第二轮中文命中先前负缓存，仍为 `422`，界面显示“最近未找到支持的网站图标，请在缓存过期后重试，或直接导入图片。”；英文在 build3 上首次获取 GitHub 仍为 `422`。负缓存返回不表示重新进行了外网请求；GitHub 这几次结果均未进入成功资产或第二次正缓存校验。

额外的英文运行将 `WEBSITE_ICON_URL` 明确设为 `https://www.typescriptlang.org/`。服务端实际取得 `https://www.typescriptlang.org/favicon.ico`，规范化为 **48 × 48、`image/png`**，浏览器中的同源图片也真实加载成功。首次响应为 **`cached:false` / `stale:false`**，第二次为 **`cached:true` / `stale:false`**；二者资产 SHA 均为 `e7bcd79184133ab7ff275b29da19e3b0deef3bf746b53016bc96022d347a16a6`。该次运行完成了真实获取、显示及缓存复用，随后仍完成导入、保存、整页重载、引用冲突与原子回滚检查，并清理临时链接及图库。原 43 条链接、8 个分类、3 条收藏的全部字段和页面 revision `47` 保持不变。

成功或失败缓存只留在这两个独立验收副本；取消链接草稿不撤销这种缓存写入。TypeScript 正缓存按产品规则保留，未修改已有链接的图标，也没有为清理而直接改库。重复运行时第一次请求可能已经为 `cached:true`，应按报告的真实值记录，不能继续声称每次都是首次网络获取。上述成功不覆盖 GitHub 仍未获取成功的边界。

### 本轮脚本的实例与写入约束

两个新浏览器脚本只接受 HTTP(S) 根地址 `10.233.233.61:5184` / `5185`，禁止凭据、附加路径、查询参数或片段。预检要求已初始化、`open_edit`、无 Owner、未登录、默认共享空间已发布且允许维护，以及上述 43 / 8 / 3 数据基线。它们不会首次初始化、创建账号、切换权限、修改已有书签或分类。

| 入口 | 额外前提 | 放行的写入 |
| --- | --- | --- |
| 编辑器，不带 `--allow-demo-write` | 已确认的页面 revision、Dashboard 主题、未筛选的本地导航绑定；中文内容高度 `h:3`，英文固定高度 `h:27` | 仅前七组草稿与取消；禁止全部写请求，没有 API 恢复 |
| 编辑器，带 `--allow-demo-write` | 同上；至少留出新增及复制组件的空间 | 第八组只放行一次配置和期望版本严格匹配的 UI 页面 PUT；最后单独核对版本并恢复原名称及完整配置 |
| 图标脚本，必须带 `--allow-demo-write` | 图标库未满，原始记录及图标库完整快照已读取 | 按步骤只放行请求体、路径和方法完全匹配的本次图库导入、唯一链接创建及删除、图库删除；原页面、原链接、分类、账号、设置和原图库均不可写 |
| 图标脚本再加 `--fetch-website` | 显式选择可选的真实网站获取分支 | 额外放行服务端图标获取请求，缓存可能保留；不放行浏览器跨源访问 |

图标脚本新增 `WEBSITE_ICON_URL`，默认值为 `https://github.com`。它只接受下列 **3 个 HTTPS 根地址**，可带末尾 `/`：`https://github.com`、`https://www.typescriptlang.org`、`https://developer.mozilla.org`。禁止凭据、非根路径、查询参数、片段及显式端口，包括 `:443`。这是验收脚本的目标白名单，产品的公共地址获取规则不限制为这三个网站。该变量同时指定唯一测试链接的 URL；只设置变量而不带 `--fetch-website` 时，不执行网站图标获取。MDN 当前仅作为脚本允许的可选目标，未记录本轮实际获取结果。

所有浏览器跨源请求和未在对应步骤明确放行的写请求均被阻止；直接 API 主要用于严格读回，清理操作按上述范围单独记录。同一副本不得与手工编辑或另一写入套件并行运行。不要通过放宽主机、端口、版本、请求体或记录比较约束让测试运行在普通实例上。

### 运行命令与报告

在可访问指定独立副本的验收环境、仓库根目录执行。Playwright 和 Chromium 是测试依赖，不加入产品运行镜像。报告及截图保留在本地 `.runtime/`，不提交、不进入前端资源、Docker 或发布包。

```bash
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_EXECUTABLE=/absolute/path/to/chromium

composer_report_dir=".runtime/visual-composer-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$composer_report_dir"

# 下列 37 / 47 对应上述完整运行恢复后、图标检查后均未变化的页面修订。
# 重跑前先只读确认页面名、完整配置和 revision；不要自动采用未知的新版本。
BASE_URL=http://10.233.233.61:5184 EXPECTED_PAGE_REVISION=37 \
REPORT_PATH="$composer_report_dir/cn.json" SCREENSHOT_DIR="$composer_report_dir/cn" \
node tests/browser_visual_composer.cjs --allow-demo-write

BASE_URL=http://10.233.233.61:5185 EXPECTED_PAGE_REVISION=47 \
REPORT_PATH="$composer_report_dir/en.json" SCREENSHOT_DIR="$composer_report_dir/en" \
node tests/browser_visual_composer.cjs --allow-demo-write
```

移除 `--allow-demo-write` 只执行七组草稿、预览与取消，零写入。脚本默认期望最初复制时的中文 `35`、英文 `45`；`EXPECTED_PAGE_REVISION` 只用于经过确认的后续重跑基线，不改变任何配置或数据断言。每次完整成功运行包含一次真实保存与一次恢复，页面 revision 会再前进 `2`，所以下次运行不能盲目复用上述数字。

```bash
icons_report_dir=".runtime/icons-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$icons_report_dir"

# 默认 GitHub 目标；中文第二轮实际走负缓存 422，并检查中文提示。
BASE_URL=http://10.233.233.61:5184 \
REPORT_PATH="$icons_report_dir/cn-github.json" SCREENSHOT_DIR="$icons_report_dir/cn-github" \
node tests/browser_icons.cjs --allow-demo-write --fetch-website

# 英文核心流程不请求外网图标；首轮 117 断言来自这类运行。
# 当前脚本增加了预检，重跑断言数按新报告记录，不套用首轮数字。
BASE_URL=http://10.233.233.61:5185 \
REPORT_PATH="$icons_report_dir/en-core.json" SCREENSHOT_DIR="$icons_report_dir/en-core" \
node tests/browser_icons.cjs --allow-demo-write

# 英文默认 GitHub 获取分支；第二轮实际为 422，不能预期必定成功。
BASE_URL=http://10.233.233.61:5185 \
REPORT_PATH="$icons_report_dir/en-github.json" SCREENSHOT_DIR="$icons_report_dir/en-github" \
node tests/browser_icons.cjs --allow-demo-write --fetch-website

# 指定另一允许的目标；本轮此分支真实获取 TypeScript 图标并验证正缓存。
WEBSITE_ICON_URL=https://www.typescriptlang.org/ BASE_URL=http://10.233.233.61:5185 \
REPORT_PATH="$icons_report_dir/en-typescript.json" SCREENSHOT_DIR="$icons_report_dir/en-typescript" \
node tests/browser_icons.cjs --allow-demo-write --fetch-website
```

这些图标命令是可单独选用的运行示例，在同一副本上应依次执行。每次完整核心流程正常推进导航 revision `2`，页面 revision 不变；命令并不清除先前网站缓存。脚本将网站获取的已知不可用响应单独记为 `details.favicon.status:unavailable`，因此整体断言通过可能只证明失败处理；实际成功应同时核对 `details.favicon.first`、`repeated` 与真实图片记录。

两个脚本均输出 JSON 事件，失败返回非零退出码；`REPORT_PATH` 指定完整报告，`SCREENSHOT_DIR` 可选。未设置报告路径时脚本使用系统临时目录。图标截图为 `icons-zh-CN-*.png` / `icons-en-*.png`，对应实际内置选择器、导入后的选择器以及被拒绝的 SVG 导入，不将这些管理截图当作 iOS 首页保存证据。

这些结果不替代尚未重跑的双数据库完整 HTTP 套件、正式标签打包、GitHub 托管工作流、真实仓库 Traffic 基线或原生 Windows/macOS 安装验收。build3 Docker 的实际构建、运行检查、三个既有实例的实际更新与部署后只读浏览器结果见本节；旧镜像与旧编辑器测试仍按各自历史版本解释。本轮未进行版本发布。

## 上一轮：组件与数据来源

本轮 VERSION 保持 `0.1.0-dev.1`，没有提交、推送、标签或发布。主服务及原中英文演示数据未参与写入测试；浏览器使用本轮新建的两个空实例，数据库验证使用独立数据目录和七个独立 PostgreSQL 测试库。具体数据、权限和网络边界见 [COMPONENTS.md](../docs/COMPONENTS.md)，测量口径见 [PERFORMANCE.md](../docs/PERFORMANCE.md)。

### 最终实际结果

| 验证入口 | 本轮结果 | 范围 |
| --- | --- | --- |
| 完整 Go：`go test -count=1 -v ./...` | PASS；20.43 秒，`internal/home` 15.235 秒；无 FAIL/SKIP | SQLite、五个已配置 PostgreSQL 套件、导航/权限、图标、推送/轮询、ICS、组件、004 迁移及认证回归 |
| Go 独立二进制构建 | PASS；1.27 秒 | Linux 开发二进制，未覆盖旧实例正在使用的运行产物 |
| 前端 `npm run build` | PASS；最终时区修正后 3.86 秒 | TypeScript 与生产资源构建；新四面板、Traffic、模板导入保持延迟分包 |
| `node tests/composer_operations.cjs` | 18 项 PASS | 新面板输入/schema 兼容性、12 列配对放置、窄布局和既有草稿/锁定/元数据约束 |
| 中文 `browser_components.cjs` | 190 项 PASS；29.18 秒 | 初始化、真实 API 快照、四面板、两主题、四桌面尺寸、模板草稿与保存、离开确认、ICS 文件导入 |
| 英文 `browser_components.cjs` | 190 项 PASS；29.10 秒 | 与中文同范围；最终两种语言均无 console/pageerror |
| SQLite 真实 HTTP + 两次进程重启 | 18 组 / 2,229 断言 PASS | 完整模式和免账号模式，各自 exercise 与 verify-persistence |
| PostgreSQL 真实 HTTP + 两次进程重启 | 18 组 / 2,229 断言 PASS | 两个独立空数据库，不复用 Go 测试库 |
| 依赖原始许可收集 | Go 26/26；npm 133/135，收集器成功 | 两个无独立 notice 的 npm 包是可选构建期 Rolldown 原生绑定；运行期依赖检查通过，完整状态保留于 manifest |
| 仓库元数据/文档检查 | PASS | 结构检查；不替代语义评审、托管 CI 或发布 |

每种数据库的四阶段断言分别为完整 exercise **2,031**、完整重启 **55**、免账号 exercise **88**、免账号重启 **55**。合计 **4,458** 个 HTTP 断言；中文/英文浏览器的 380 项检查另计。HTTP 仍遵守真实认证限流的 Retry-After，没有为测试放宽生产策略。

后端二进制 SHA-256 为 `eebf96e0a78fb2c4def713f6c90aca04c1f8062a73c6d8e319c356ba9776749d`；最后前端入口为 `index-B0fG8zm7.js` 和 `index-DnX6M1YH.css`。这些标识对应本地开发构建，不是 Git 提交标识。

### 浏览器验收方法

`tests/browser_components.cjs` 只接受显式 `--disposable-instance` 以及回环或既定测试主机的 5184–5197 测试端口，首次读取 Bootstrap 必须尚未初始化。它不会清空已有实例。每种语言都从真实界面初始化，预览并验证本语言的 12 个预制网站，随后通过鉴权 API 创建合成数据源。网页冷载后通过实际空间控件选择共享夹具空间。

```bash
BASE_URL=http://127.0.0.1:5184 \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
REPORT_PATH=/private/verification/components-zh-CN.json \
SCREENSHOT_DIR=/private/verification/screenshots \
node tests/browser_components.cjs --disposable-instance
```

英文使用另一个以 `--language en` 启动的新空实例。不要把已初始化的原实例或此前历史测试端口数字当作授权重置数据的依据。

具体检查保留了以下边界：

- 只有导航的首页不加载 DataPanels、TrafficPanel 或 WidgetImportDialog，不显示外部组件的刷新动作；多组件共用一次 dashboard GET，首页刷新不调用上游同步接口。
- 四种真实快照可重试且幂等，未知指标为 null 与真实 0 可区分，推送天气不会伪造 Open-Meteo 归属。
- Classic/iOS 各检查 2560×1440、1920×1080、1600×900、2560×1080。设置视口、组件就绪后等待两个绘制帧，再检查页面/卡片宽度；调整前的 ResizeObserver 旧宽度不冒充已绘制布局。失败时也保存几何记录与现场截图。
- 模板预览/加入草稿不保存页面；继续编辑、恢复、真实保存与完整文档重载后，版本、内容 hash、设置及授权的本地 binding 保持正确。
- Hash 导航、取消/放弃守卫保留未保存配置；日/周切换不写页面。
- 通过真实 file input 导入 ICS，验证事件快照；停用来源保留旧数据并显示已停用，所有组件操作后本地导航数据不变。
- 最后时区修正后重跑了完整两种语言流程；日程/天气底部采集时间与数据源时区一致，指标/状态仍按浏览器本地时区显示。

模板 URL/HTML-head 发现的成功和错误路径由有界网络夹具测试覆盖；未将未提交模板发布到外网。ICS、天气与统计使用合成数据/受控上游响应，不能据此声称用户的实际日历账号、商业天气授权或任意第三方服务已经完成联调。

### 二次评审修正与剩余门槛

本轮独立复核并修正了跨 origin 继承 Bearer、规范化后体积膨胀、失败刷新丢失安全错误状态、过期配置/权限结果落库、孤立 binding 阻塞删除、日程点事件/全天/DST 边界、初次示例空间落点、浏览器用户名 pattern 和时区表达。固定 dummy hash 仅移除启动派生，真实账号校验参数保持不变；未知账号即使输入公开匹配值也仍返回 401、不产生会话。

新增 PostgreSQL CI 配置已静态验证五个 Go 测试库与两个 HTTP 测试库隔离、变量必填、YAML/脚本语法正确。**本轮没有执行 GitHub 托管工作流、当前源码的 Docker 构建/运行检查或 Go race**（本轮运行使用 CGO_ENABLED=0）；既有旧镜像成功不算本轮结果。当前 CI 的 race、HTTP、Docker 门槛均保留。正式可复现发布还需把完整应用纳入已验证版本，按同一源码完成发布构建、升级/恢复与产物校验；本次按要求不提交或发布。

WS/SSE/MQTT、可执行第三方插件、CalDAV/OAuth/双向日历和命名监控连接器仍是明确的后续范围；本轮没有相应端点或能力宣告。普通组件使用共享规范化快照，发布状态与功能边界分别记录。

## 上一轮：自动网页图标

2026-10-19 UTC，VERSION 仍为 `0.1.0-dev.1`。本轮增加默认开启的 `autoFetchIcons`、每条链接的 `iconMode`、提交后持久化待办，以及先鉴权再处理 ETag 的图片读取。完整行为见 [ICONS.md](../docs/ICONS.md)，测量范围见 [PERFORMANCE.md](../docs/PERFORMANCE.md)。没有提交、推送、标签、发布或更新日常服务；中文和英文使用新建的 5194/5195 隔离实例。

### 最终实际结果

| 验证入口 | 结果 | 已覆盖边界 |
| --- | --- | --- |
| `go test -count=1 -v ./...` | PASS；29.540 秒，`internal/home` 23.783 秒；70 个顶层测试，无 FAIL/SKIP | 五个 PostgreSQL 变量均启用；SQLite/PostgreSQL 的权限、持久化、自动图标、005 迁移及既有组件/集成回归 |
| `go build ./cmd/lingshu-home` | PASS；4.929 秒 | 最终 Linux 开发二进制；未替换原实例产物 |
| `npm run build` | PASS；3.085 秒 | 完整 TypeScript 检查与生产静态构建 |
| 中文 `browser_auto_icons.cjs` | 80 项 PASS | 默认值、设置保存/重载、auto/manual、草稿取消、URL 修改、真实书签文件导入、显式刷新、同源图片及条件 GET |
| 英文 `browser_auto_icons.cjs` | 80 项 PASS | 与中文相同范围；两种语言均无 console/pageerror 或外部浏览器请求 |
| 两种语言可见导航页空闲 | 各 65 秒，均 0 个新增请求、0 个 WebSocket | 每个实例 5 条书签、1 张本地图片、无外部数据源；不代表启用来源或正在抓取时的流量 |
| 响应式与截图复核 | PASS | 2560×1440 / 390×844 无文档横向溢出；另以只读操作滚动到窄屏图标模式控件，确认完整可见且无写入 |

二进制 SHA-256 为 `3bffc8161829602fe2e2773e0c8d50cf5eaed52969e3b80d145432c8fcf36cac`，前端入口为 `index-CfyvMXdD.js` / `index-DnX6M1YH.css`，管理页面为 `AdminView-BQ-_eEvG.js`。这些标识对应本次工作区构建，不是 Git 提交。

Go 新增断言覆盖同 origin 在途去重及一次 revision 更新、成功/失败缓存、刷新失败保留旧图片、关闭取消、重开不扫描、普通重启恢复、手选/改 URL/删除后的迟到结果，以及 actor version、PAT 撤销和 epoch 变化。容量测试验证每空间 512 个 origin 并集、全实例 2,048 待办和获取前的 256 KiB 预留。005 迁移从真实 001–004 升级，逐字段比较旧设置、链接、页面、会话、图片字节和来源，验证旧记录保持 manual、无 backfill、外键及失败完整回滚。

条件 GET 另覆盖 17 种 ETag 语法和当前权限：图片查找及授权在 304 判断之前，304 无正文，失败响应不保留图片缓存头。浏览器套件通过显式 `If-None-Match` 验证 304，并实际渲染重载后的同源 `<img>`；其请求拦截会关闭浏览器常规 HTTP 缓存，因此不能把这项检查描述为 Chromium 自动缓存命中的实测。

### 浏览器运行方式与数据范围

```bash
BASE_URL=http://127.0.0.1:5194 \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
REPORT_PATH=/private/verification/auto-icons-zh-CN.json \
SCREENSHOT_DIR=/private/verification/screenshots \
IDLE_MS=65000 \
node tests/browser_auto_icons.cjs --disposable-instance
```

英文在另一个以 `--language en` 启动的全新空实例执行。脚本要求 `--disposable-instance`，只允许回环或既定测试主机，拒绝 5180/5182/5183/5184/5185，并在任何写入之前确认实例未初始化。它以免账号模式初始化自己的夹具，使用 `.invalid` 链接和原始 SVG，保留数据供复查，不清空已有实例。

模式选择、取消和书签预览不会触发后台抓取；列表/首页刷新只读本地数据。`IDLE_MS` 允许 1,000–70,000 毫秒，默认 15 秒，本次明确使用 65 秒。完整工作流中的多次重载不计为空闲请求。最初的移动端截图停在表单上部；已补充只读控件截图，脚本也调整为截图前滚动到图标模式区域，业务检查内容和断言数不变。

本轮受控抓取测试不证明任意公网网站都能提取图标，也未使用用户的私有书签或外部账号。没有重跑完整进程级 HTTP 包装套件、Go race、Docker 或 GitHub 托管 CI；这些旧轮次结果不计为本轮通过。005 的旧数据保留/失败回滚及任务重启已在双库 Go 测试实际执行，浏览器及构建使用最终生产代码。正式发布门槛继续遵守 [RELEASING.md](../docs/RELEASING.md)。

## 上一轮：网络、模板、预置与空闲验收

该轮延续第一阶段的独立导航面板和可选接入边界。服务端出站代理只影响 Home 已有的服务器抓取；浏览器选路只读取显式标记的候选地址；组件模板仍是声明式数据；三套仪表板复用现有 renderer 和 version-1 数据 schema。预置不创建连接、不启用采集、不添加时序存储、图表引擎或常驻进程。功能契约见 [NETWORK.md](../docs/NETWORK.md)、[COMPONENTS.md](../docs/COMPONENTS.md) 和 [DASHBOARDS.md](../docs/DASHBOARDS.md)。

本节保留该轮测试源码的入口、要求与实际记录。浏览器报告必须分别注明中文/英文、目标实例、构建标识、实际断言数、受控与真实请求的区别，以及错误分类。部分流程完成、脚本语法通过、历史结果或期望断言数都不能填写为整套浏览器验收成功。

### 纯核心、样例与后端回归

以下命令从仓库根目录运行，使用 Node 24 自带的 TypeScript 类型剥离，不启动应用或浏览器，不发送网络请求：

```bash
node tests/endpoint_routing_core.test.mjs
node tests/dashboard_presets_core.test.mjs
```

选路核心覆盖只在点击时解析、独立只读探测路径、CORS 可读响应、800 毫秒总预算、最多两个并发、取消、内存缓存、回退以及原生修饰键点击边界。预置核心覆盖三套静态目录、兼容来源筛选、缺少绑定、明确省略、行压缩、同源指标警告、合法 PageConfig、导航 query/interactionScope 保留和服务端 HTML 转义口径的大小限制。两项已纳入应用 CI；本地执行结果不代替修改后的 GitHub 托管工作流记录。

从 `server/` 可执行以下针对性入口；完整回归仍使用前述五个独立 PostgreSQL 变量和 `go test -count=1 -v ./...`：

```bash
go test ./internal/home -run '^TestDashboardDataExamplesMatchContracts$' -count=1
go test ./internal/home -run '^(TestNetworkProxy|TestNetworkRoutingMigration|TestComponentTemplate)' -count=1 -v
```

`TestDashboardDataExamplesMatchContracts` 读取 [examples/dashboard-data](../examples/dashboard-data/README.md) 的索引和全部八个 push JSON，使用真实来源配置、信封和规范化校验器验证字段与限额。它不连接数据库、不创建来源、不访问网络；文件缺失或结构不符会失败。固定的 2024-01-15 时间、未知指标/状态及虚构日程/天气只是协议样例，不是实际采集结果，也不是可以直接保存的页面配置。

代理后端回归包含 Owner 会话权限、CSRF、写入而不回显的加密凭据、版本冲突、地址/认证规则、缺失密钥保护、HTTP/HTTPS CONNECT 和 SOCKS5 固定 IP 目标、TLS 主机名、环境变量不继承、目标限制及代理代际取消。`TestNetworkProxyOwnerToDefaultClientAndIconCache` 使用临时回环 CONNECT 服务核对真实设置挂载和默认客户端，证明请求不携带 Home Cookie/鉴权并检查失败不改走直连；这不证明某个用户代理或供应商网络已经联通。

模板后端回归包含真实 JSON 校验、已安装 renderer/输入白名单、当前空间权限、HTML-head 多模板发现与直接 JSON、DNS/重定向/大小限额，以及预览不保存页面。浏览器中的受控 publisher 响应不能代替这些服务端网络检查。

### 四个浏览器入口及隔离要求

| 脚本 | 实例前提与本轮端口分配 | 数据和网络范围 |
| --- | --- | --- |
| `browser_network_routing.cjs` | `--disposable-instance`；中文/英文分别使用全新 5196/5197 实例 | 真实初始化、Owner 代理保存和版本冲突、导航端点保存；受控探测和临时只读回环 HTTP 页面，另有显式可选的真实网络夹具 |
| `browser_template_import.cjs` | `--disposable-instance`；中文/英文分别使用全新 5198/5199 实例 | 真实 JSON 检查、下载、显式 push 来源、快照和页面保存；网页/JSON URL 发现响应有明确的浏览器 mock 标记，不发给公网发布者 |
| `browser_dashboard_presets.cjs` | `--disposable-instance`；必须显式 `BASE_URL`，严格只允许全新 5202/5203 实例 | 真实来源/快照与页面草稿、取消、保存、重载；只创建 `external-push` 合成夹具，浏览器阻止并记录外部请求 |
| `browser_lightweight_idle.cjs` | 已初始化、允许匿名读取、仅本地导航的独立实例；本轮使用 5200 | 全程只读，不初始化、不登录、不读来源清单、不操作界面；65 秒前台可见空闲与冷载资源检查 |

前三个脚本在任何初始化写入前要求 Bootstrap 的 `initialized:false`，不会重置已用实例。后一个脚本恰好相反：要求已有发布的共享首页、匿名上下文、全部配置和投影均为本地导航。不能在预置已经保存外部组件的实例上运行该本地导航基线检查。

所有入口限制为回环或已约定的 `10.233.233.61` 测试主机，并保留各自的端口检查。网络脚本拒绝 5180/5182/5183/5184/5185/5194/5195；模板脚本还拒绝 5196/5197；预置脚本只允许 5202/5203，因此也保护 5198–5200；只读 idle 脚本拒绝日常、演示、旧组件及图标端口。端口符合检查不表示可以清空数据库；每次重跑前三套均需另行准备全新、可丢弃的独立数据，不能通过删除原数据来复用一个已初始化的实例。

### 浏览器命令

在已安装 Playwright 和 Chromium 的验收环境中，先设置公共工具路径。这些工具属于验收环境，不加入产品运行镜像：

```bash
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright
export CHROMIUM_EXECUTABLE=/absolute/path/to/chromium
```

三个写入套件使用不同实例。以下为中文命令；英文必须换成对应的独立新实例、`LINGSHU_EXPECT_LANGUAGE=en`、另一组报告/截图路径，服务启动时也应选择英文：

```bash
BASE_URL=http://127.0.0.1:5196 \
LINGSHU_EXPECT_LANGUAGE=zh-CN \
REPORT_PATH=/private/verification/network-zh-CN.json \
SCREENSHOT_DIR=/private/verification/network-zh-CN \
IDLE_MS=65000 \
node tests/browser_network_routing.cjs --disposable-instance

BASE_URL=http://127.0.0.1:5198 \
LINGSHU_EXPECT_LANGUAGE=zh-CN \
REPORT_PATH=/private/verification/templates-zh-CN.json \
SCREENSHOT_DIR=/private/verification/templates-zh-CN \
node tests/browser_template_import.cjs --disposable-instance

BASE_URL=http://127.0.0.1:5202 \
LINGSHU_EXPECT_LANGUAGE=zh-CN \
LINGSHU_DASHBOARD_EXAMPLES_DIR=/absolute/path/to/Lingshu-Home/examples/dashboard-data \
REPORT_PATH=/private/verification/presets-zh-CN.json \
SCREENSHOT_DIR=/private/verification/presets-zh-CN \
IDLE_MS=65000 \
node tests/browser_dashboard_presets.cjs --disposable-instance
```

`LINGSHU_EXPECT_LANGUAGE` 是结果核对，不修改服务器语言。报告不应公开随机凭据、数据库或包含私有配置的截图。预置脚本默认从自身路径的 `../examples/dashboard-data` 读取全部索引样例；脚本复制到临时目录后必须设置有效的 `LINGSHU_DASHBOARD_EXAMPLES_DIR`，不能把找不到样例记为跳过。它只在内存中把虚构日程/天气平移到测试当周，并保留合成数据说明；不回写公开样例或冒充实际观测。

网络套件默认不访问真实 LAN/公网候选。大部分探测由受控响应驱动，额外的回环 HTTP 检查真实 CORS、拒绝重定向及普通/Ctrl/中键跳转、opener/referrer。只有同时显式提供 `LINGSHU_ROUTE_INTERNAL_URL` 与 `LINGSHU_ROUTE_EXTERNAL_URL` 才运行额外的真实网络夹具；可配对应 `LINGSHU_ROUTE_INTERNAL_PROBE_PATH`、`LINGSHU_ROUTE_EXTERNAL_PROBE_PATH` 和 `LINGSHU_ROUTE_EXPECT=internal|external|either`。这些地址必须是维护者控制的只读测试页面；不得把业务操作路径作为探测路径。脚本不扫描网段，也不关闭浏览器 CORS、混合内容、证书或本地网络访问策略。未运行该可选分支就不能声称真实 LAN、DNS/TLS 或浏览器 LNA 已完成验收。

800 毫秒截止时间和预算内取消分别用局部浏览器 Clock 验证：799 毫秒仍等待、800 毫秒回退；可信原生点击发生时必须仍为 pending，手选或离开页面必须关闭原等待页。生产超时值不变，Clock 在真实网络和 65 秒空闲分支前恢复，空闲同时记录墙钟与浏览器经过时间。Chrome 若把拒绝重定向的错误归到 Location，只有精确阶段/URL/文案、真实原 probe 的 302/Location 与 fetch 失败、浏览器及真实目标服务器均零访问的完整证据才单独分类。

切换空间后必须等待对应 dashboard 的真实完整响应和已渲染的卡片、图片、字体。HTTP 就绪检查以本次完整 reload 之后、切换空间之前为范围起点，跨两帧核对该范围没有未完成请求或新增请求。被旧文档导航废弃且没有终止事件的历史请求仍保留在完整记录中，不能冒充当前 Home 的待加载请求；空闲开始后的所有新请求仍严格要求为零，并保留 URL、方法、类型、开始/结束时间、状态或失败原因。

### 仪表板预置与模板的真实 UI 边界

预置入口为首页“编辑页面 → 组件与页面结构 → 预置仪表板”，由 `DashboardPresetDialog` 与纯编译器生成完整草稿；它不是后台布局页上的另一个来源导入 API。浏览器测试分别保存个人概览、服务运行和数据统计，在 2560×1440、1920×1080、1600×900、2560×1080 检查真实几何与截图，要求三套布局各有四张对应截图。该数量是脚本要求，实际产物和结论由执行报告确认。

预置检查包括勾选但缺来源时禁止 Apply、省略后没有无效 view/binding/placement、仅剩一个卡片时扩展、可选 GitHub 不生成来源、同源 metrics 的完整组重复警告、Apply 只改草稿、取消不写以及 Save 后真实读取和文档重载。它先保留本地导航，再保留明确创建的外部导航；夹具带 `tags:["ops"]`、`limit:5` 和自定义 interactionScope，实际搜索/分类点击核对过滤和联动，保存后的主题、chrome、appearance、search/category 设置也逐字段比较。

模板入口使用七类可下载 JSON 示例，真实服务端审核未知 renderer 与非法 JSON 的纠正、声明字段、现有本地绑定、显式创建 push 来源及模板溯源保存。网页多模板发现、直接 JSON URL 与取消迟到响应是有标记的 UI 夹具；报告分别列出真实请求与模拟响应，不能合并描述为真实外网发现。

两套脚本还检查真实启用但没有首个快照的 metrics 来源：精确的 snapshot `404/not_found` 后，编辑器单次读取来源元数据，确认同一个 id/dataset、`revision:"0"`、无成功时间和无来源错误，才显示“等待数据 / Awaiting data”。没有假指标，也不能一直显示 loading。预置的该场景只应用后取消草稿，不发布快照或保存页面。错误记录保留原始 console；仅具有真实响应、精确阶段/URL/状态证据的预期错误单独归类，其余错误仍导致失败。

### 轻量化只读入口和测量口径

对已有匿名可读的独立本地导航实例运行：

```bash
BASE_URL=http://127.0.0.1:5200 \
LINGSHU_EXPECT_LANGUAGE=zh-CN \
REPORT_PATH=/private/verification/lightweight-idle-zh-CN.json \
SCREENSHOT_DIR=/private/verification/lightweight-idle-zh-CN \
node tests/browser_lightweight_idle.cjs
```

此入口固定观察至少 65 秒，核对页面在整个窗口保持可见、没有新增 HTTP 或 WebSocket 尝试、没有来源读取、没有挂载数据/Traffic/编辑组件，并检查 DataPanels、TrafficPanel、WidgetImportDialog、DashboardPresetDialog、HomeEditor 的可识别延迟包没有被请求。它只放行同源 GET/HEAD，违规写入/跨源请求被阻止且计为失败；WebSocket 尝试在连接上游前关闭并计为失败。请求不使用 mock 响应，全部 console 与网络结果保留。缺少 `context.routeWebSocket` 的 Playwright 环境会明确失败。

该只读脚本的时长不由 `IDLE_MS` 缩短。网络套件的 `IDLE_MS` 默认 15 秒，预置套件默认 65 秒，两者允许 1,000–70,000 毫秒；上面的命令显式选 65 秒。模板套件检查整个流程的请求/脚本/WS，但没有独立的定时空闲窗口，设置 `IDLE_MS` 不会为它增加此测量。

浏览器无新请求不代表服务器没有启用的采集源；只读 idle 脚本不请求全站来源清单。可识别延迟包未请求也不证明同类代码没有合入入口包。请求拦截会影响浏览器常规 HTTP 缓存，因此这些记录不作为缓存命中率、RSS、CPU、启动峰值或长期资源基线；后者需要独立的进程测量，按 [PERFORMANCE.md](../docs/PERFORMANCE.md) 记录。

不启动浏览器的目标保护检查只由预置与只读 idle 两个脚本提供：

```bash
BASE_URL=http://127.0.0.1:5202 node tests/browser_dashboard_presets.cjs --disposable-instance --guard-only
BASE_URL=http://127.0.0.1:5200 node tests/browser_lightweight_idle.cjs --guard-only
```

`--guard-only` 不加载 Playwright、不请求服务，也不检验实例是否已初始化或界面是否正确，输出不能计为浏览器验收成功。

### 最终执行记录

| 当前入口 | 最终记录 |
| --- | --- |
| 网络与选路：中文 / 英文 | 最终 attempt 7 各 495 项通过、各 12 张截图、`errors:[]`；中文真实空闲 65.018 秒、英文 65.014 秒，无新增 HTTP 或 WebSocket |
| 模板导入：中文 / 英文 | 各 556 项通过；真实 JSON、来源、快照和页面写入；publisher 发现保持受控 UI 夹具口径 |
| 仪表板预置：中文 / 英文 | 各 899 项通过；各有三套保存布局 × 四种桌面尺寸的 12 张截图；各 65 秒无新增 HTTP 或 WebSocket |
| 本地导航冷载 / 前台空闲 | 41 项通过；开始/结束均为 15 张真实书签卡片；可见页面 65.007 秒无新增 HTTP/WS、无违规请求、无 console/page error；五类延迟组件包均未请求 |

以上完成项使用 `index-DULkGFQe.js`、`index-BVg0b9Zj.css` 和二进制 SHA-256 `e696cc5b2996f2e15bfbf05cc99cdb6fa02f1b9a94922e84359071207bf07a04`，浏览器为 Chromium `155.0.8059.12`。预置和模板测试保留了具有真实响应证据的预期 400/404 等错误，没有把所有 console errors 一律忽略。根复核实际查看了三种布局、预置选择和模板来源界面的截图；截图中的天气/日程为明确标注的合成夹具，指标和状态为未知值。

网络最终运行完成了真实 Owner 配置/冲突、导航保存、原生点击、真实回环 CORS/重定向拒绝、显式授权的 LAN 夹具，以及局部 Clock 的 799/800 毫秒截止和取消检查。Clock 在 LAN 和空闲分支前恢复，空闲按当前文档的完整就绪范围和真实经过时间观察。`errors:[]` 表示没有未匹配错误；预期的配置 409、探测失败和被拒绝重定向仍保留原 console、精确关联证据与分类。

中文 idle 的 wall/page 经过时间分别为 65.018/65.020 秒，英文为 65.014/65.014 秒；两者均 `clockPaused:false`、`controlledClock.resumed:true`。两次 idle 的新增请求、结束时未完成请求、probe、WebSocket 和回环服务器新增访问均为空或零。显式真实网络分支均 `executed:true`、`simulated:false`，预期和实际选择均为 internal；这只验证指定的只读 LAN 夹具。两种语言各保留六条有证据关联的预期网络错误，`unexpectedNetwork:[]`，没有把这些原始 console 错误删除或写为零。

此前失败记录仍保留：attempt 5 中文记录到两个 idle HTTP 请求，但当时未记录 URL，不能事后将其归因为某个旧请求或产品轮询；英文存在被拒绝 302 的错误归到 Location 而未识别的情况。attempt 6 的全局 in-flight 跟踪又把旧 document 已废弃且没有终止事件的请求留在当前就绪检查中。最终 attempt 7 使用明确的当前文档范围，历史请求不伪造完成，所有新请求完整留证并严格要求 idle 为零。旧失败没有改写为通过，也不计入最终成功的断言数。

后端完整回归记录为 86 个顶层测试通过，五类 PostgreSQL 环境都实际启用、无测试跳过；SQLite 和 PostgreSQL 的新增 006/代理检查复用已有测试隔离。另行执行的默认客户端 CONNECT/图标缓存端到端、仪表板全部八个公开样例规范化检查均通过。Node 核心分别为选路 22/22、预置 27/27；前后端构建通过。完整回归与随后新增的独立测试按各自命令保留记录，不把它们的断言数加成一个发布套件数字。

独立性能采样包含首页和管理页各三次冷载，全部六次无浏览器错误、写入或跨源请求。首页初始 JS/CSS 实际压缩响应体中位数为 177,964 B；进程 10.0007 秒采样的 RSS 为 22,012→22,048 KiB，CPU 增加一个 100 Hz tick。详细测量和限制见 [PERFORMANCE.md](../docs/PERFORMANCE.md#network-routing-template-discovery-and-dashboard-presets--2026-10-19)。这些样本不充当 race、容器或正式产物证据。

### 发布前补充验收：PostgreSQL 取消与关机修正

2026-10-19 后续补充验证发现：把已取消的请求 context 传给 PostgreSQL 专用持锁连接的 Ping，会让 pgx 丢弃该连接，导致后续正常请求锁存为 503。首次完整 race 的 PostgreSQL 集成 bootstrap 失败保留为失败记录，不能因为没有 DATA RACE 就记为通过。独立真实 PG 诊断确认了预取消调用之后连接关闭的生产风险；20 次 worker 取消夹具没有复现同样时序，因此不把该夹具推测写成首次失败的确定原因。

修正后，PG 检查先可取消地等待串行通道，取得检查权后才启动独立的三秒 Ping 预算；健康成功仍尊重调用方取消，真实失锁仍返回并锁存 503，不自动重获。关闭先标失效并与检查串行。可执行程序还会等待正常 HTTP Shutdown drain，再关闭 App；超时强制关闭连接会明确失败，不冒称不合作的 handler 已退出。五个新的 lease 顶层回归使用真实 `database/sql` 路径与受控 Pinger，四个 cmd 回归包含真实回环 HTTP、强制关闭边界和监听失败后的 SQLite 实例锁释放；现有 core PG 回归另检查真实取消后的 bootstrap 及真断开后的持续 503。

最终运行输入是 307 个公开源码文件，快照 manifest 为 `9c79159536bb9a7d8be572a5c570a265a79a51a6f8f371f239d1992d6e9e7be6`。公开 `examples/` 已纳入源码归档，并以八份真实 producer 样例及索引做 tar/zip 回读；直接位于 `web/dist.*` 的旧生成备份从源码归档和 Docker 上下文排除。实际排除 51 个未变的旧构建文件，没有删除工作区中的备份。

| 修正后执行入口 | 实际结果 |
| --- | --- |
| 完整 `go test -race -count=1 -json ./...` | 97 个顶层测试通过，零失败、零跳过、无 DATA RACE；五类独立新 PostgreSQL 测试库全部启用；99.275 秒 |
| 仓库质量与完整 Python discovery | 17 项通过，其中发布打包回归 12 项；Python 测试本身 0.241 秒 |
| Docker 当前源码构建 | Linux amd64，208.134 秒；三张基础镜像摘要与 Dockerfile 固定值相同，镜像运行用户 `10001:10001` |
| 同 ID 容器验收 | 1.423 秒通过；健康、初始化、静态页面、gzip 字节及缓存边界、非 root、命名卷与真实重启持久化 |
| 同 ID 提取的 Linux 候选 | 原 `verify_linux_bundle()` 0.418 秒通过；真实默认 VERSION/web 路径、ELF amd64、静态字节、初始化和进程重启；随后归档逐文件回读、权限及 SHA 校验通过 |

对应最终镜像 ID 为 `sha256:5883a15d7df39f95cc898deb0f8816684a3a957fcc33ba3d90df9a6dfe449103`，实际二进制 SHA-256 为 `0fb10a2c076d87787fd05cbc2ed02d2265c112874656a4759ae7ea9da6abf774`。新镜像的全部 93 个前端文件与前述浏览器验收构建逐字节一致，index SHA 为 `8da945d92ead5263d7876625f0e5b0631cbc095060236a98cfb18bf81cee0572`。本节后端与产物验证是新运行；此前四尺寸浏览器与性能记录继续保留其原后端指纹，没有重复记为新二进制的浏览器运行。

候选归档为 `Lingshu-Home-0.1.0-dev.1-candidate-41c4f402b3ce-linux-amd64.tar.gz`，8,169,366 B，SHA-256 `4b89d83ac07229c1741de002381a1cf9b89fa00206a2ee6c4099dc1b82e297a0`。实际 Go 原始 notices 为 26/26；npm 为 133/135，两个 `@rolldown/binding-linux-x64-{gnu,musl}@1.2.14` 构建依赖没有上游 notice 文件，manifest 明确保留缺失记录。所有已有 notice 文件的 hash 均核对通过，运行依赖/Go 缺失失败的 collector 规则保持原样，不声称全部依赖 notice 覆盖。

同一镜像提取的实际二进制和前端随后完成新的双库进程级 HTTP 包装套件。七个全新的专用 PG 数据库中，五个供 Go、另两个分别供 HTTP full/ownerless 使用，互不共享实例锁；所有 SQLite 数据目录也独立新建。每种存储均运行完整四阶段，没有使用已初始化的旧数据库。

| 最终 HTTP 阶段 | SQLite 断言 | PostgreSQL 断言 |
| --- | ---: | ---: |
| `full / exercise` | 2,031 | 2,031 |
| `full / verify-persistence`，真实重启 | 55 | 55 |
| `ownerless / exercise` | 88 | 88 |
| `ownerless / verify-persistence`，真实重启 | 55 | 55 |
| 每种 provider 合计 | **2,229** | **2,229** |
| 完整 HTTP 包装器耗时 | **68.34 秒** | **69.23 秒** |

两个包装器分别完成于 `2026-10-19T12:42:22.663902Z` 和 `2026-10-19T12:42:23.565872Z`，合计 4,458 个 HTTP 断言全部通过。这是修正后镜像二进制的新运行，不复用此前相同断言数的成功记录。运行后仅写回本节与发布/内部验收记录，生产代码、实际二进制和前端输入保持冻结；HTTP 为运行夹具单独附带的静态文件不属于 307 文件源码 manifest。

### 与首个 Linux / Docker 正式交付的差异

上述功能、Go、纯核心与浏览器验证属于开发阶段验收。新增纯核心命令已接入 CI，代理/006 复用现有 PostgreSQL 测试库；当前工作区的完整 Go 记录、针对性代理端到端和样例合同记录，不自动等于同一发布版本完成了所有 gates。

在本轮列明的独立导航和可选接入范围内，功能、真实保存/重载、权限和轻量化观察已有闭环证据，可以作为第一阶段收口与小范围试用的依据。该结论限定于实际验证的构建、数据和浏览器场景，不等于正式 Linux/Docker 发行已经完成。

本轮已补齐修正源码的完整 race、SQLite/PostgreSQL 进程级 HTTP 与真实重启、Docker 构建及同 ID 容器检查、同 ID Linux 候选的默认路径运行和归档校验。以上是未提交工作区的独立候选验收；GitHub 托管应用 CI 与完整 clean-tag 正式交付尚未执行。

正式交付还需按 [RELEASING.md](../docs/RELEASING.md) 对同一个经评审的公开源码版本完成 VERSION/dated CHANGELOG/匹配标签与干净 checkout，生成并验证同一镜像导出的 Linux amd64 包、源码包、镜像归档、原始依赖许可、发布元数据及完整 SHA-256 集合；独立 Linux 包应以默认相对路径运行并验证静态字节和真实重启持久化。权限允许的发布动作再统一执行，开发验收不隐含提交、推送或发布授权。Windows/macOS 原生客户端、更多架构、真实第三方账号和第二阶段的历史/实时协议仍在该首个 Linux/Docker 交付范围之外。

## 上一轮：0.0.1 初始化与发布验收

本轮对应 0.0.1 的首次初始化、可选 Owner、空白首页引导、界面语言与示例内容包、共享空间落点、同标签刷新恢复，以及中英文 README 的正式镜像/发行包启动说明。`tests/browser_initialization.cjs` 验证实际浏览器流程；README、Compose、正式镜像、Linux 发行包及发布状态需分别核验。本节先列方法和边界，文末单独记录本轮实际执行结果。

### 九类场景与中英文独立实例

完整矩阵为 **9 个场景 × `zh-CN` / `en`，共 18 个独立全新实例**。每个实例预先使用对应启动语言、相同待验版本和独立可丢弃的数据目录/数据库。脚本不会启动服务器或清理数据库；同一实例不能承担第二个初始化场景。命令行可以选取矩阵子集，子集结果只能说明实际执行的场景，不能报告为完整矩阵通过。

| `scenario` | 主要覆盖 |
| --- | --- |
| `seed` | 公开浏览初始化；中英文内容包的实际预览与独立选择；已存示例与预览一致；共享落点、自然重载、手选个人空间与身份隔离 |
| `blank` | 无示例的公开浏览进入共享空间；空态导入入口打开真实导入流程且取消不写入；添加入口通过真实表单保存链接，并在自然重载后实际展示 |
| `private_single` | 私人导航创建 Owner、进入个人空间；匿名访问与退出后的真实登录流程 |
| `private_multi` | 多人空间创建初始 Owner、默认关闭注册；个人空间落点、匿名访问与真实登录流程 |
| `open_ownerless` | 完全开放且不创建账号；随后在访问与账号中可选创建首个 Owner，保持开放模式与共享内容、验证匿名访问边界 |
| `open_owner` | 初始化时勾选可选 Owner；同一次初始化建立账号，保留完全开放下的匿名共享维护 |
| `recover_uncommitted` | 请求送达服务器前受控中止；确认实例仍未初始化、输入保留、状态检查不重试 POST，用户再次明确提交才创建 |
| `recover_committed` | 转发真实设置请求一次并确认 HTTP 201，随后中止浏览器响应并清除该上下文 Cookie；根据真实未登录状态恢复到登录页，不重放设置或用旧密码自动登录 |
| `conflict` | 两个独立上下文均在空实例填表；先提交者成功，后提交者得到真实 409；检查状态后以原 Owner 登录，确认只有一个账号且站点未被覆盖 |

将实际准备好的实例写入 JSON 数组，每项包含 `name`、`url`、`language`、`scenario`。以下端口只是输入示例，必须先确认未占用并启动专用新实例，或替换成实际分配的地址；该文件不会创建服务：

```json
[
  {"name":"zh-seed","url":"http://127.0.0.1:5300","language":"zh-CN","scenario":"seed"},
  {"name":"zh-blank","url":"http://127.0.0.1:5301","language":"zh-CN","scenario":"blank"},
  {"name":"zh-private-single","url":"http://127.0.0.1:5302","language":"zh-CN","scenario":"private_single"},
  {"name":"zh-private-multi","url":"http://127.0.0.1:5303","language":"zh-CN","scenario":"private_multi"},
  {"name":"zh-open-ownerless","url":"http://127.0.0.1:5304","language":"zh-CN","scenario":"open_ownerless"},
  {"name":"zh-open-owner","url":"http://127.0.0.1:5305","language":"zh-CN","scenario":"open_owner"},
  {"name":"zh-recover-uncommitted","url":"http://127.0.0.1:5306","language":"zh-CN","scenario":"recover_uncommitted"},
  {"name":"zh-recover-committed","url":"http://127.0.0.1:5307","language":"zh-CN","scenario":"recover_committed"},
  {"name":"zh-conflict","url":"http://127.0.0.1:5308","language":"zh-CN","scenario":"conflict"},
  {"name":"en-seed","url":"http://127.0.0.1:5310","language":"en","scenario":"seed"},
  {"name":"en-blank","url":"http://127.0.0.1:5311","language":"en","scenario":"blank"},
  {"name":"en-private-single","url":"http://127.0.0.1:5312","language":"en","scenario":"private_single"},
  {"name":"en-private-multi","url":"http://127.0.0.1:5313","language":"en","scenario":"private_multi"},
  {"name":"en-open-ownerless","url":"http://127.0.0.1:5314","language":"en","scenario":"open_ownerless"},
  {"name":"en-open-owner","url":"http://127.0.0.1:5315","language":"en","scenario":"open_owner"},
  {"name":"en-recover-uncommitted","url":"http://127.0.0.1:5316","language":"en","scenario":"recover_uncommitted"},
  {"name":"en-recover-committed","url":"http://127.0.0.1:5317","language":"en","scenario":"recover_committed"},
  {"name":"en-conflict","url":"http://127.0.0.1:5318","language":"en","scenario":"conflict"}
]
```

脚本要求唯一的实例名称和 origin。仅接受回环地址或约定测试主机 `10.233.233.61`，必须显式写端口，拒绝 **5180、5182、5183、5184、5185、5194、5195**。URL 不能含凭据、其他路径、查询或片段。端口不在拒绝清单中仍不代表可以使用旧实例：**整批实例在首个 UI 写入前均须通过 `initialized:false`、无已登录账号、版本和语言一致的只读预检**；任一预检失败即中止整批，不授权设置写入。重跑使用另一批全新数据，不能删除已有数据以绕过预检。

### 运行方式与报告

需要可用的 Node.js、Playwright 和 Chromium；Playwright 必须提供 `context.routeWebSocket`。将上面的实际实例列表保存为 `/tmp/home-init-fixtures.json`，从仓库根目录运行：

```bash
node tests/browser_initialization.cjs \
  --fixtures /tmp/home-init-fixtures.json \
  --output-dir /tmp/home-initialization-001-run1 \
  --expected-version 0.0.1 \
  --allow-write
```

`--fixtures` 也接受 JSON 数组字符串；文件方式更便于复核。完整矩阵使用 18 项，脚本输入上限为 36 项。若 Playwright 不在 Node 默认模块路径，设置 `LINGSHU_PLAYWRIGHT_MODULE` 为其模块入口/安装目录；自定义 Chromium 用 `CHROMIUM_EXECUTABLE`。服务语言由启动配置决定，不会被浏览器 locale 或 fixtures 文件修改。运行前可用 `node tests/browser_initialization.cjs --help` 查看参数；帮助输出不请求服务，也不是浏览器验收。

必须显式提供 `--allow-write`。每次使用新的输出位置，已有 `initialization-report.json` 会被拒绝覆盖。报告记录实际浏览器版本、期望产品版本、每个实例/场景的阶段、断言、请求和错误、故障注入证据、截图及重载观察。输出目录按私有权限创建，报告文件为 `0600`；不保存请求体、认证头、Cookie、密码、存储内容转储或数据库连接串。运行结束仅关闭它创建的浏览器上下文和浏览器，保留测试服务及数据，方便排查。

### 真实 UI、受控故障与刷新边界

初始化、可选账号、登录/退出、访问设置和链接保存由真实 UI 控件驱动；只读 API GET 辅助核对服务端实际存储。浏览器出站限制为当前夹具 origin，每个非 GET/HEAD 请求必须匹配当前界面动作的一次性许可；跨源浏览器请求和 WebSocket 尝试会被阻止并记录，不会访问示例网站或创建外部采集源。

只有两个恢复场景注入设置请求故障。`recover_uncommitted` 不向服务器转发请求；`recover_committed` 使用 `route.fetch` 转发同一个真实 UI 请求一次，必须取得真实 201 后才模拟响应丢失，并主动清除该上下文 Cookie。它验证的是受控网络/会话交付失败，不是服务崩溃、断电或磁盘损坏。竞争场景的 409 来自真实第二个上下文提交，不用伪造成功或冲突响应替代后端事务。预期错误保留原始诊断并按明确证据关联；其他 console、页面错误、HTTP 或失败请求不能一律忽略。

共享/个人落点验证使用 `page.reload` 的真实整页加载，核对重载后的**第一个 dashboard 响应**及实际卡片；验收助手不会在重载后帮应用选择正确空间。空间偏好只验证同一标签的 `sessionStorage`、不同身份隔离与当前权限，不承诺跨设备或新标签同步。布局在 2560×1440、1920×1080、1600×900、2560×1080 四种桌面尺寸下检查，并在两帧后采样；截图属于实际执行到的场景，不能从预期截图清单推算通过数量。

本脚本**不重启服务进程**，因此整页刷新不是进程重启持久化证据。进程重启、双数据库、Go race、容器运行、长时间空闲和性能检查继续使用对应入口，分别记录其源码/产物身份与实际结果。浏览器的跨源限制也不等于检查了 Home 服务端的全部出站网络行为。

### README 与正式发布的独立核验

中英文 README 的正式镜像、Linux 解压目录、固定数据目录、默认语言、首次管理员和示例说明，需与当轮实际镜像/发行包及初始化 UI 对照。Compose 的 `stop_grace_period: 30s` 和 README 镜像命令的 `--stop-timeout 30` 是配置检查；本浏览器脚本不会执行 Docker 停止或检验其关机预算。

本脚本也不会执行 README 的 `docker run` / `tar` 命令、拉取 GHCR 镜像、构建 clean-tag 产物或创建 GitHub Release。正式发布状态依照 [RELEASING.md](../docs/RELEASING.md) 的同源码验证、产物与发布门槛另记。后续实际结果应写明覆盖的矩阵、版本/构建与脚本身份、真实统计、失败记录和限制；局部通过、脚本静态检查、上一轮容器或候选产物不能充作本轮完整发布成功。

### 2026-10-20 实际初始化与重启结果

0.0.1 独立源码构建通过，运行二进制 SHA-256 为 `0fb10a2c076d87787fd05cbc2ed02d2265c112874656a4759ae7ea9da6abf774`，首页脚本为 `index-CSTpZMXN.js`，浏览器 Chromium `155.0.8059.12`。完整构建、composer、选路、预置和新增空间选择核心检查均通过；空间选择为 7 项，Python discovery 为 17 项。原有日常前端 86 个文件逐项 SHA 保持一致。

首轮对 18 个独立新实例执行完整中英文矩阵，187.398 秒，原报告为 **17 通过、1 失败、1,955 个已执行断言**。失败发生在英文 `seed` 最后的请求审计：管理页尚未读完导航便被脚本切到登录，正常卸载取消的 GET 被严格审计记为 `net::ERR_ABORTED`。初始化、示例内容、空间选择、自然重载和重新登录均已通过；该原报告仍保留失败状态。

脚本只在进入管理页后增加既有的网络空闲与两帧等待，再点击管理员登录；未改产品代码、错误分类或断言。最终脚本 SHA-256 为 `54c38784505c69e2815b6c39916d1bab144e54e1d3e8e4a5850d3a99e7f09c56`。在第 19 个全新实例单独复测英文 `seed`，21.824 秒、**172 项通过**，无未匹配请求或控制台错误。九类场景的两种语言均有对应的成功报告；这是首轮 17 项场景与一次定向复测的组合，不是把首轮报告改成单批 18/18。

四种桌面尺寸均完成初始化、空白首页、示例首页与新增链接表单的几何/可达性检查。首轮记录 32 次尺寸采样，英文 seed 复测另有 8 次；根复核实际查看了 2560×1440 空态、1600×900 表单、1920×1080 与 2560×1080 示例首页以及英文初始化截图。正常纵向滚动保留，无文档水平溢出；不由这些检查宣称完整 WCAG 合规。

随后由独立、按 PID/启动时刻/可执行文件身份保护的维护步骤，对上述 **19 个 SQLite 夹具逐一 SIGTERM 并以原数据目录重启**，全部通过。每个实例 20 张表的内容摘要、两个密钥文件及匿名 bootstrap 配置均与重启前一致，账号、模式、注册开关、空间、导航与页面未重建。该真实进程重启记录独立于浏览器脚本，不计入其断言数，也不冒称本轮重新跑了 PostgreSQL 全套或正式 Docker 下载。

中英文 README 的 26 个 Bash 块已做语法检查，Compose 两份均验证 30 秒停止预算、回环映射和原持久卷；相对链接/锚点和公开历史资产存在性已复核。正式镜像匿名拉取、已发布 Linux 包的下载启动和 tagged Actions 必须另以实际发布产物验证，以上本地验收不代表它们已经完成。


## 前一轮：导航批量整理与草稿历史

本轮基于 0.0.1 已发布源码开发，属于 **Unreleased**；未修改 VERSION，未提交、推送或发布。2026-10-20 UTC（北京时间 2026-10-21）实际完成下表。历史阶段的 HTTP、Docker、平台安装包结果不计入本轮。

| 检查 | 实际结果 | 覆盖与边界 |
| --- | --- | --- |
| TypeScript / Vite / Go 构建 | 通过 | 前端构建输出到本轮独立目录，未替换既有服务的静态资源 |
| 草稿历史纯核心 | 5 项通过 | 完整快照、不可变性、无变化、输入合并与失焦、撤销重做分支、60 步上限与基线清空 |
| 既有组件操作不变量 | 18 项通过 | 组件与页面操作的已有核心回归 |
| SQLite 完整 Go 套件 | 通过 | 含新增批量导航 HTTP 集成及既有权限、图标、数据源等套件 |
| PostgreSQL 完整 Go 套件 | 通过 | 六个独立空库实际执行；新增导航分支未跳过 |
| 中文浏览器工作流 | 25 项检查通过 | 13 组流程 + 12 个视口几何检查，18 张实际截图 |
| 英文浏览器工作流 | 25 项检查通过 | 13 组流程 + 12 个视口几何检查，18 张实际截图 |

中英文合计 **50 项检查、36 张截图**。这里的检查数不是底层断言数，也不与旧轮次结果相加。最终浏览器运行时间为 2026-10-20 18:59:32–19:00:21 UTC，两个报告均为 `status: passed`、`pageErrors: []`。每种语言各出现 5 条预期的 HTTP 控制台错误，对应显式制造的 409 冲突和 503 故障；没有未预期控制台错误。不能将故障注入记录写成 `consoleErrors: []`。

### 双数据库与纯核心入口

新增 `server/internal/home/navigation_batch_test.go` 通过真实 HTTP handler 验证：

- 移动分类/移至未分类、增加/移除标签、设为/取消收藏；只有变化的链接更新，整批仅推进一次导航版本，无变化请求保持版本和时间戳。
- 空选择、超过 500 条、重复或非法 ID、缺失或跨空间链接、错误分类、字段组合、标签长度/控制字符/最终 32 个上限。
- 先完整校验后写入；在第二次 UPDATE 注入数据库错误，确认前一条更新及触发器变更也回滚。SQLite 和 PostgreSQL 分别执行此断言。
- 两个同版本并发写入只有一个成功；匿名、只读、跨空间 PAT、CSRF 等拒绝路径，以及合法写令牌和免账号编辑路径。
- URL、图标意图、备用入口等无关字段保持；关闭并重新打开 Store/App 后读回已保存结果。

本套件使用独立的 `LINGSHU_TEST_NAVIGATION_POSTGRES_URL`。运行完整 PostgreSQL 套件仍应按上文准备全部六个空库，不复用其他测试已初始化的库。

从仓库根目录执行：

```bash
node tests/draft_history_core.test.mjs
node tests/composer_operations.cjs
```

从 `server/` 执行 `go test -count=1 ./...`；若只定位新增功能，可执行 `go test -count=1 -run '^TestNavigationBatch' ./internal/home`。PostgreSQL 变量缺失时该分支会跳过，跳过不算通过。

本机 `go test -race` 因缺少可用 C 编译器而未执行测试，不能计为通过。应用 CI 保留 Ubuntu 的 race 检查，并已加入纯历史入口及导航 PostgreSQL 专用库；修改后的 GitHub 托管工作流尚未运行。

### 浏览器入口与隔离

新增 `tests/browser_navigation_workflow.cjs` 要求 `--allow-fixture-write`，只接受脚本白名单内的测试主机和 5206/5207 端口。已初始化实例必须使用精确的 `Navigation workflow fixture zh-CN` 或 `Navigation workflow fixture en` 站点名；不符合条件会在业务写入前退出。每种语言使用独立数据目录。

```bash
BASE_URL=http://127.0.0.1:5206 \
OUTPUT_DIR=/absolute/path/to/navigation-zh \
LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright \
CHROMIUM_EXECUTABLE=/absolute/path/to/chromium \
node tests/browser_navigation_workflow.cjs --allow-fixture-write
```

首次初始化、合成分类准备、基线恢复及模拟另一窗口写入使用测试 API；导入、批量整理和编辑器操作通过真实 UI 完成。基线保存在指定输出目录，重跑时只在匹配 origin/space 的专用夹具中按当前版本恢复；每轮书签使用唯一前缀并保留在测试实例中。脚本会修改测试数据，不能指向个人使用的实例。

导航流程覆盖 HTML 文件夹与重复 URL 的预览/导入、当前页及跨页选择、明确选择全部筛选结果、筛选变化清空、批量分类/标签/收藏，以及旧快照 409 后显式重新读取。每次操作读取服务端结果，核对实际影响范围与无关字段。

草稿流程覆盖首页和后台撤销/重做、修改后清空重做分支、文本框原生撤销、草稿操作不写服务器、添加组件与真实鼠标缩放的一步撤回、预览限制、保存、整页刷新。故障流程额外验证：

- 写入前返回 503 或另一个窗口推进页面版本时，保留未保存草稿及历史。
- 取消后故意暂停 dashboard 回读，确认编辑入口禁用；回读完成才允许新建草稿，避免沿用旧版本。
- PUT 成功而随后的 dashboard GET 返回 503 时，保留服务器返回的已保存配置与新 revision，清空历史并显示“已保存，但重新加载失败”；恢复读取后再次修改与保存成功。首页、后台分别执行。

链接列表、首页编辑器、后台编辑器分别检查 **2560 × 1440、1920 × 1080、1600 × 900、2560 × 1080**。检查 document/body 横向溢出及可见操作按钮的视口可达性，并保存真实截图。这四个桌面视口不代表本轮完成移动端或原生桌面客户端验收。

输出包含 `report.json`、基线文件和截图。浏览器请求限制在测试来源内；书签采用 `.invalid` 合成 URL，不访问目标网站。最终报告依据实际请求、DOM、几何信息和服务端回读判定；失败返回非零退出码。

## 2026-10-24 开发验收：一次性语言与表单间距

2026-10-24 UTC，基于保留前轮未提交工作的开发源码，在 nx11 独立候选目录构建并执行。该次开发验收时为 **Unreleased**，构建使用的 `VERSION` 仍为 `0.0.1`；这份历史记录不是已发布同版本镜像或安装包的更新，也不代表当时已经提交、推送或发布。随后 0.0.2 的最终构建和部署结果单独记在文末。

| 检查 | 实际结果 | 本轮覆盖 |
| --- | --- | --- |
| TypeScript 类型检查、Vite 生产构建、Go 构建 | 通过 | 独立候选二进制和静态资源，未替换原运行服务 |
| `go test ./... -count=1 -json` | 通过，0 失败、0 跳过 | SQLite 与六个全新 PostgreSQL 专用库；日志共 518 条测试/子测试 pass 记录，不等同于独立断言数 |
| Python discovery | 17 项通过 | 启动器未指定/空语言保留、明确环境与参数优先级，以及既有发布边界 |
| 中英文初始化浏览器矩阵 | 20/20 场景，2,554 项断言通过 | 每种语言九个既有场景与一个新首次语言选择场景，四个桌面尺寸 |
| 语言确认网络故障 | 2/2 场景，116 项断言通过 | 请求未转发，以及真实提交成功后丢失浏览器响应 |
| 后台间距与数据格式示例 | 208 项检查通过，21 张实际截图 | 四种桌面尺寸；源表单、数据源登录提示、访问设置与网络权限提示 |
| 真实服务进程重启 | 3/3 实例通过 | 选后未初始化、选后已初始化与显式启动语言；20 张表和两个密钥逐例保持 |

测试二进制 SHA-256 为 `c8ea1654bcfb0811a8af1266b29bec240d6ea3999ae9df48cda1ea83756008b3`，前端入口为 `index-ukYVJI9q.js`，浏览器为 Chromium `153.0.8010.12`。主初始化矩阵实际运行于 `2026-10-24T06:10:08.987Z` 至 `06:12:48.677Z`。当前文档只记实际执行结果；历史 Docker、Python 完整 HTTP 场景、Go race、GitHub Actions 和正式发布产物检查未在本轮重跑。

### 语言、迁移与重启

新增 `instance_language_test.go` 覆盖未配置语言、CSRF、非法语言、同值幂等、不同值锁定、与初始化竞争、事务失败不发布运行时语言、选择后跨 App 重开、启动配置冲突、预制包同语、旧实例升级与 007 迁移失败回滚。迁移及持久化关键分支在 SQLite 和 PostgreSQL 分别执行；PostgreSQL 使用现有图标测试变量下的随机 schema，不增加第七个 Go 测试数据库变量。

数据库与导航字段按原始值严格比较。导航响应中的 `meta.receivedAt` 与 `lastSuccessAt` 本来就由每次读取生成，单独核对两者一致、合法 RFC3339Nano 且不倒退，其余信封字段、数据、revision 与源修改时间完整相等。重启还直接逐字段比较 settings、spaces、pages、categories 和 links，不能用忽略时间戳代替持久化检查。

真实进程重启由维护步骤独立执行，发送 SIGTERM 前核对本轮 PID、启动时刻、可执行文件和完整命令。三个实例分别以不指定语言、与已保存值冲突的语言重启；bootstrap 语言与 Content-Language 保持一致，20 张表及 `csrf.key`、`integrations.key` 的摘要均不变。该记录不是 `page.reload()`，也不计入浏览器断言数。

### 更新后的初始化浏览器入口

`browser_initialization.cjs` 保留已有九类场景，并新增 `language_choice`。完整矩阵为中英文各十个独立空实例；非选择场景以明确 `--language` 启动，`language_choice` 必须同时省略参数和 `LINGSHU_LANGUAGE`。示例夹具条目如下，各条目需独立端口、数据库与数据目录：

```json
[
  {"name":"zh-fixed-seed","url":"http://127.0.0.1:15320","language":"zh-CN","scenario":"seed"},
  {"name":"en-first-choice","url":"http://127.0.0.1:15321","language":"en","scenario":"language_choice"}
]
```

```bash
node tests/browser_initialization.cjs \
  --fixtures /absolute/path/to/fresh-fixtures.json \
  --output-dir /absolute/path/to/new-initialization-report \
  --allow-write --expected-version 0.0.1
```

显式语言实例不出现选择步骤；选择实例通过真实单选项与确认按钮产生恰好一次语言 POST，成功后自然刷新仍进入固定语言的初始化表单。所有实例预制内容默认不勾选，只有匹配语言的一个内容包且没有语言下拉框；预览条目与最后保存数据核对。原有账号、四种访问方式、共享/个人落点、冲突和初始化网络故障场景保留。

初始化提示框与提交按钮的实际间距为 **14±1 px**，并检查水平对齐、按钮可达及文档无横向溢出。尺寸包括 **2560×1440、1920×1080、1600×900、2560×1080**；低高度下保留纵向滚动，并额外滚到操作区截图。根复核查看了实际语言页、多人模式提示、预制预览与底部操作截图，不由 DOM 计数替代视觉检查。

### 语言确认失败后的恢复入口

`browser_language_recovery.cjs` 使用另外两个未指定语言、尚未初始化的独立英语目标夹具：

```json
[
  {"name":"language-uncommitted","url":"http://127.0.0.1:15340","language":"en","scenario":"uncommitted"},
  {"name":"language-committed-loss","url":"http://127.0.0.1:15341","language":"en","scenario":"committed_response_lost"}
]
```

```bash
node tests/browser_language_recovery.cjs \
  --fixtures /absolute/path/to/language-recovery-fixtures.json \
  --output-dir /absolute/path/to/new-language-recovery-report \
  --allow-write --expected-version 0.0.1
```

两种故障均验证禁用语言选项和提交、保留“重新检查”。未转发场景通过 GET 确认仍待选择后才恢复明确重试，总共两次语言 POST；提交成功但响应丢失时，先真实转发并核对 200，再丢弃浏览器响应，重新检查后直接进入英语初始化，总共一次语言 POST。最后自然刷新再次验证锁定；不执行站点 setup 或创建账号。

所有浏览器检查只使用可丢弃夹具；批量只读预检、逐次 UI 写许可、真实 CSRF、保护端口、外部请求及 WebSocket 拦截仍保留。报告不写密码、Cookie、请求体、令牌或连接串。故障注入产生的预期错误明确分类，未将其伪装成没有控制台错误。

### 后台间距与数据格式示例

`browser_spacing_sources.cjs` 在一个显式 `zh-CN` 的新 loopback 实例运行。仅通过 UI 执行一次免账号 setup、一次保持 open_edit 的首个 Owner 创建；随后只打开来源表单，不保存来源、不配置代理、不生成令牌，不启动外部采集。

```bash
node tests/browser_spacing_sources.cjs \
  --url http://127.0.0.1:15342 \
  --output-dir /absolute/path/to/new-spacing-sources-report \
  --allow-write --expected-version 0.0.1
```

实际核对外部推送五种内置格式、外部 JSON 四种格式（不包含 navigation.collection）、样例随格式更新、JSON 结构、展开控件键盘操作与代码区聚焦。在四个桌面尺寸下测量来源日程提示，以及独立匿名上下文中的数据源、访问与网络提示：上下 margin 为14px，提示内文字后操作区为12px，绿色背景与文字保持，没有文档或对话框水平溢出。

本次执行为 **208 项检查、21 张实际截图**，报告 `spacing-sources-report.json` 为 passed；来源库存前后均为零。日程文件导入需要已保存来源，本轮没有为截图创建额外来源，因此其提示框只做公共样式与调用点代码审查，不声称逐项运行了日程导入、令牌源授权或预制对话框的完整交互。

## 0.0.2 发布前部署验收

2026-10-24，版本和文档整理为 **0.0.2** 后，在 nx11 重新构建实际 Docker 镜像，再从该镜像提取 Linux 程序和前端进行部署验收。公开 Unraid `templates/`、`ca_profile.xml` 已纳入源码归档白名单；私密路径、密钥、数据库、生成目录和符号链接仍拒绝进入产物。

候选镜像为 `sha256:a2cb369dfaace9a607ba338bde1606cae1a104a5519bcc6fa9f2af1ca9c3df2c`，构建与容器/提取程序验证实际运行于 `2026-10-24T10:38:04.899827Z` 至 `10:41:45.687344Z`。Linux 程序 SHA-256 为 `c8ea1654bcfb0811a8af1266b29bec240d6ea3999ae9df48cda1ea83756008b3`；程序从 VERSION 读取产品版本，因此该二进制与开发候选相同不代表前端版本相同。新构建 `web/dist/index.html` 的 SHA-256 为 `51334909df6d9b147b75498023aec72e3a724d6a205a4b6fae515c5c980361ff`。

| 检查 | 实际结果 | 范围 |
| --- | --- | --- |
| 实现源码对应 | 232 个文件一致，0 差异 | web/src、server、assets、Dockerfile、Vite/TypeScript 配置与依赖清单对应上节已通过的开发候选；VERSION 和发布文档单列 |
| 0.0.2 Docker 构建 | 通过 | 使用 Dockerfile 固定摘要的相同 Node/Go/runtime 镜像；本机镜像代理只改变 registry 主机，不改变三个 SHA-256 摘要 |
| 容器运行 | 通过 | 真实健康检查、初始化、静态资源及 gzip 字节/cache 契约、UID/GID 10001:10001、独立卷和容器重启 |
| 提取的 Linux 程序 | 通过 | 默认相对路径、VERSION、实际前端字节、初始化、真实进程重启；程序与前端来自上面同一个镜像 |
| Python discovery | 18 项通过 | 包含新增实际 Unraid XML 经提取/tar.gz/zip 后字节保持与私密子路径拒绝 |
| 纯核心回归 | 全部通过 | composer 18 项、草稿历史 5 项、入口选路 22 项、仪表板预置 27 项、初始化空间选择 7 项 |
| 最终版本 Docker 浏览器 | 4/4 场景、732 项断言通过 | 中文/英文分别验证显式语言 seed 与未指定语言的 language_choice，全部运行同一镜像 ID |
| 前后端版本一致性 | 中英文均通过 | 使用真实“关于 Home”页核对“版本”和“前端构建”均为0.0.2，并保存实际页面截图 |

四个浏览器场景使用四个全新卷和不同 loopback 端口，没有复用已初始化实例。实际运行时间为 `2026-10-24T10:43:28.860Z` 至 `10:44:18.289Z`，Chromium `153.0.8010.12`。同一次运行覆盖 2560×1440、1920×1080、1600×900、2560×1080，核对语言选择/跳过、同语预制、初始化后自然重载、共享/个人空间与身份边界，以及14±1px操作区间距。此前完整20场景、两种语言网络故障和后台208项结果保留其原始版本/构建身份，不伪称全部在0.0.2镜像上重跑。

本节记录提交前的部署验证，不是正式 Release/GHCR 的发布成功声明。正式产物必须由同一授权标签的应用 CI、干净标签打包和发布任务完成，并核对实际下载文件、SHA256SUMS、发布提交及镜像身份；七个资产的最终身份以该次 `release-metadata.json` 和托管工作流结果为准。候选镜像不能替代正式版本镜像。

## 2026-10-24 开发验收：导航内容与管理交互

本轮基于 0.0.2 源码，在独立数据目录和端口构建、验证，`VERSION` 保持 `0.0.2`，行为变更列入 `Unreleased`。没有重新发布镜像、安装包或版本标签，也没有将测试夹具部署到日常实例。以下均为实际执行结果；脚本中的断言数量与浏览器场景组数分别报告，不和历史轮次累加。

### 后端、核心与构建

| 检查 | 实际结果 | 覆盖范围 |
| --- | --- | --- |
| `go test ./... -count=1` | 通过 | 当前全部 Go 包；默认 SQLite 回归，新增页面内容设置的类型/边界/所属组件、保存读取与重启保留；本命令未配置的 PostgreSQL 套件不算通过 |
| 导航批量 SQLite | 通过 | 1–500 条删除、重复/缺失/跨空间 ID、严格字段、revision、授权、事务回滚、自动图标任务清理及持久化 |
| 导航批量 PostgreSQL | 独立专用数据库通过 | 同一批量行为及失败回滚；未借用日常数据或其他测试数据库 |
| 图标与模板网络回归 | 通过 | 初始主机的 RFC1918/ULA、DNS/重定向/候选/代理固定目的地、自定义端口、禁止地址与格式限制 |
| 真实内网 HTTP | 通过 | 两个独立自定义端口、去除书签路径/查询、缓存命中与端口隔离；另对用户给定的内网自定义端口目标实际取回 256×256 PNG，私有地址不写入公开记录 |
| `node --test tests/*core.test.mjs` | 73 项通过，0 失败、0 跳过 | 包含空间选择 16 项与组件内容解析 3 项，以及该命令匹配的既有纯核心回归 |
| TypeScript + Vite | 通过 | `tsc --noEmit` 与完整生产前端构建；构建仍会报告入口 chunk 超过 500 kB 的体积提示，不把该提示当作失败或隐藏它 |
| Go 可执行文件 | 构建通过 | 测试服务使用实际编译的程序，未替换日常实例程序 |

完整 Go 首次复跑指出一条旧测试将收藏组件的 `showCounts` 视为非法；该键现已是明确支持的内容属性。测试改用仍为分类专属的 `collapsible` 验证跨组件拒绝，新增测试继续覆盖 `showCounts` 的合法布尔值与非法类型；随后完整命令通过。图标来源清单、服务端允许列表及前端资产保持一致，原有 30 个 ID 和 SVG 不变。

### 中英文实际浏览器结果

使用 Chromium `153.0.8010.12`、全新上下文与独立夹具，保留真实截图、请求、几何和清理结果。中文与英文分别运行，下面的数量是每种语言的场景组数。

| 入口 | 中文 / 英文 | 主要证据 |
| --- | --- | --- |
| `browser_category_icons.cjs` | 14 / 14 组通过 | 120 个内置资源可解码、中英文及技术别名搜索、分组/翻页、旧图标保留、链接与分类实际保存并整页刷新；已保存图标按真实 CSS mask 验证 |
| `browser_bulk_delete.cjs` | 12 / 12 组通过 | 本页 25 条与全部筛选剩余 26 条真实删除、取消/外点/Escape、单请求锁、真实 revision 冲突整批拒绝、成功后模拟 503 刷新失败；通过界面 Reload 恢复，未再次删除 |
| `browser_modal_layout.cjs --layout-only` | 13 / 13 组通过 | 链接与分类在六种窗口尺寸下的标题/X/按钮、滚动两端、圆角裁剪、无横向溢出；长标题、长描述、长 URL、12 个入口，以及忙时保留可见但禁用的 X |
| `browser_modal_layout.cjs --popover-only` | 5 / 5 组通过 | 单条链接/分类删除的按钮锚定、四角避让、安全初始焦点、取消和忙状态、真实删除及完成后的工具栏焦点 |
| `browser_space_preference.cjs` | 9 / 9 组通过 | 真实 Owner/Member 登录退出、独立新页记忆、固定默认和手选优先、503 不污染偏好、受控 403/404 回退、权限库存校验、旧 session 迁移、拒绝存储与窄屏浮层 |
| `browser_navigation_appearance.cjs` | 7 / 7 组通过 | 首页与后台 8 项内容属性、即时草稿零写入、撤销/重做、显式保存/刷新；列数 1/3/8、稀疏分类总行上限、目录单列、标签和密度的主题覆盖；原布局、绑定和导航保留 |
| `browser_integration_confirm.cjs` | 5 / 5 组通过 | 来源删除与令牌撤销的锚定浮层、取消/忙状态/单请求/回焦；被保存组件使用的来源真实返回 409；来源删除 204，令牌撤销 200 且 `{success:true}`，再读取已撤销状态 |

弹窗的六种尺寸为 **2560×1440、1920×1080、1600×900、2560×1080、1280×720、390×844**。组件矩阵覆盖前四个桌面尺寸和 390×844，分别运行 Classic/iOS 与卡片/目录的四种配置；另以 550px 检查 560px 断点。iOS 应用图标场景实际测量“页面紧凑、组件宽松”时的卡片 padding/min-height、62px 图标容器与 31px 图像，并确认显式标签显示生效。空间浮层另检查 3440×1440。

实跑曾发现单条删除在 `inert` 解除前回焦，以及浮层关闭恢复晚到后覆盖工具栏焦点；修复为 React 提交解除忙状态后回焦，并让关闭恢复使用同一有效目标，随后对应双语场景通过。来源和令牌采用相同处理。测试定位器的修正单独记录：同 hash URL 导航必须实际刷新 API 创建后的夹具；内置图标使用 CSS mask；刷新失败页面的焦点目标是主内容区，且提供真实 Reload；令牌撤销成功状态按既有接口的 200 校验。

### 可复现入口与隔离

| 测试脚本 | 中文 / 英文端口 | 初始化约束 |
| --- | --- | --- |
| `browser_category_icons.cjs` | 5210 / 5211 | 独立 ownerless `open_edit`，精确站点名 `Category icon fixture zh-CN/en` |
| `browser_bulk_delete.cjs` | 5212 / 5213 | 独立 ownerless `open_edit`，精确站点名 `Bulk delete fixture zh-CN/en` |
| `browser_modal_layout.cjs` | 5214 / 5215 | 独立 ownerless `open_edit`，精确站点名 `Modal layout fixture zh-CN/en` |
| `browser_space_preference.cjs` | 5216 / 5217 | 必须未初始化的全新目录；测试创建自己的 `private_multi` Owner/Member |
| `browser_navigation_appearance.cjs` | 5218 / 5219 | 独立 ownerless `open_edit`，精确站点名 `Navigation content fixture zh-CN/en` |
| `browser_integration_confirm.cjs` | 5222 / 5223 | 必须未初始化的全新目录；测试创建自己的 `private_single` Owner、来源与 PAT |

各服务以明确的 `-language zh-CN` 或 `-language en` 启动。脚本拒绝约定外的地址/端口及不符的已有站点，必须显式提供 `--allow-fixture-write`。不要为了重跑将已有实例清空；空间和集成脚本每轮使用新的数据目录。夹具导航与页面会按本轮 ID 和已知最新 revision 清理或恢复，已有内容逐字段保留；报告不会写出密码或 PAT 原文。

配置现有 Playwright 与 Chromium 的绝对路径后执行，例如：

```bash
export LINGSHU_PLAYWRIGHT_MODULE=/absolute/path/to/playwright/index.js
export CHROMIUM_EXECUTABLE=/absolute/path/to/chrome
BASE_URL=http://127.0.0.1:5210 node tests/browser_category_icons.cjs --allow-fixture-write
BASE_URL=http://127.0.0.1:5212 node tests/browser_bulk_delete.cjs --allow-fixture-write
BASE_URL=http://127.0.0.1:5214 node tests/browser_modal_layout.cjs --allow-fixture-write
BASE_URL=http://127.0.0.1:5216 node tests/browser_space_preference.cjs --allow-fixture-write
BASE_URL=http://127.0.0.1:5218 node tests/browser_navigation_appearance.cjs --allow-fixture-write
BASE_URL=http://127.0.0.1:5222 node tests/browser_integration_confirm.cjs --allow-fixture-write
```

`OUTPUT_DIR` 可以指定独立的绝对报告目录。精简容器如果没有系统字体，需通过 `FONTCONFIG_FILE`/`FONTCONFIG_PATH` 指向包含中英文字体的有效字体配置，再运行可读性和几何检查；不能使用零宽文本的截图作为界面通过证据。本次已配置字体，并目视检查 2K 编辑器、手机属性抽屉、长表单底部和图标选择器的实际截图。

本轮报告与构建保留于独立 `.runtime/category-icons-20261024-f7y5t8rz/`。故障响应中，空间的 403/404/503 和删除后导航刷新 503 为受控模拟；成功的登录、保存、删除、冲突及持久化均使用真实后端。本轮未执行 Firefox/Safari、不同设备像素比或所有浏览器缩放比例的矩阵，也未重新执行 Docker 打包或公开发布；所列尺寸与场景不代表所有可能的边界条件。


## 0.0.3 发布前复核（2026-10-25）

本次发布候选基于远端主线已合并的稳定 `latest` 修复，保留上一节的导航内容与管理交互实现。已核对 132 个本轮发生变更的 server、web/src 与 assets 文件：与上述实际浏览器验收时的源码逐字节一致，0 差异。版本、发布文档、文档校验器和 CI 入口单列为本次发布准备变更；不将旧构建版本号重新记为 0.0.3 浏览器结果。

| 检查 | 实际结果 | 范围 |
| --- | --- | --- |
| Python discovery | 55 项通过 | 发布归档/排除、Linux 启动器、latest 推广，以及 17 项新增发布文档约束；没有通过认证或 fixture 进行真实 registry 写入 |
| Node core tests | 73 项通过，0 失败、0 跳过 | 路由、页面预设、草稿历史、空间选择和组件内容 |
| Go `go test ./... -count=1` | 通过 | 默认 SQLite 完整套件；未把未启用的 PostgreSQL 可选测试记作通过 |
| TypeScript + Vite | 通过 | 0.0.3 前端构建；主入口约 501 kB 的体积提示仍存在，不隐藏该提示 |
| 发布文档 | 双语 README、CHANGELOG、VERSION、API/图标/组件/用户/Unraid/发布说明同步 | 保留 0.0.2 的历史迁移说明，新增 0.0.3 无新迁移及旧校验器的回退边界 |

发布文档门禁运行 `python3 scripts/check_repository.py --tag v0.0.3`。每次发布要求中英文 README 都含精确当前版本，并与 CHANGELOG 一起在上一祖先发行标签之后更新、提交；普通开发仍允许更新相关 docs。回归使用真实的临时 Git 仓库，覆盖缺失或未更新文档、首发、预发布、数值 SemVer、build metadata、无关/未合并 tag、浅克隆、脏文档、linked worktree 及无 .git 的源码归档。源码归档复查正文一致性，原始 Git checkout 负责提交与历史门禁。

上述记录是发布提交前的实际复核。正式 GitHub Actions、全套 PostgreSQL/race、同镜像打包、公开下载校验、匿名镜像拉取与 `latest` 读回属于后续标签发布证据，最终身份以对应成功工作流、发布提交和 `release-metadata.json` 为准。


## 0.0.3 标签失败记录与 0.0.4 修复

提交 `e377d76ab8d68fc7968192d840d52dd53caf9aaf` 与 `v0.0.3` 推送后，托管 Application CI 和 Application release 的仓库/Python/前端门禁通过，但 `go test -race` 均在 `TestIconPrivateProxyTargetBoundary` 失败。模拟代理写入 CONNECT 200 后立即关闭 `net.Pipe`，会抢在客户端清除握手 deadline 之前关闭端点；这不是 race detector 输出的共享内存数据竞争报告。

修正将测试代理的存活期延长至客户端关闭：响应后读取并等待 EOF，仍保留 2 秒 deadline。失败的 [主线 CI](https://github.com/zhigege666/Lingshu-Home/actions/runs/40161957722) 与[标签工作流](https://github.com/zhigege666/Lingshu-Home/actions/runs/40161957812)保留，打包/镜像推送/GitHub Release 均未执行。遵守已公开标签不重定向的规则，修复版本使用 `v0.0.4`；0.0.3 不声称有公开发行产物。

修正后使用固定 Go 1.26.8 官方镜像摘要的独立 Linux amd64 容器执行，开启 `CGO_ENABLED=1` 与 `-race`：`TestIconPrivateProxyTargetBoundary` 连续 **100 次通过**，随后 `go test -race -count=1 ./...` **完整通过**。完整套件用时 84.91 秒；目标用例首次执行含 race 工具链编译用时 91.90 秒，Go 报告测试阶段 1.161 秒。默认 SQLite 路径实际执行，可选 PostgreSQL 套件仍由新的标签 CI 单独验证。没有放宽断言、改动生产代理逻辑或忽略失败。

0.0.4 在这次修正上同步 VERSION、双语 README、下载/镜像坐标和相关使用/API/发布文档；上一节 0.0.3 发布前的 55 项 Python、73 项核心测试与前端构建保留其真实运行身份。正式 0.0.4 的产物身份及发布结果以新标签的托管工作流和公开产物验证为准。


## 0.0.5 Docker 升级与可选文档／HTTPS 验收

本次发布准备保留上一轮文件资料库的实际浏览器、SQLite/PostgreSQL、TLS 和 race 记录；版本升级本身不把旧报告重标为正式镜像验收。正式镜像身份、产物校验和及运行结果以对应标签的 GitHub Actions 为准。

`python3 scripts/check_container.py --image <候选镜像>` 在原有新实例、静态资产和重启检查后，继续调用 `scripts/check_document_container.py`。应用 CI 与正式发行打包均通过同一入口检查各自构建的实际镜像；正式打包随后保存该受验镜像并从中提取 Linux 程序与前端。

新增验收使用公开 0.0.4 镜像生成独立的旧数据，再以候选镜像复用同一 `/data`，核对账号、导航、旧会话／PAT、实例密钥和 008 迁移。文档／HTTPS 场景挂载独立可写与只读目录、临时证书，正常验证证书链和名称，检查 Secure Cookie、原件读写／恢复历史、只读挂载和目录缺失保护。所有容器和数据均属于本次独立夹具；不连接日常实例或真实 NAS。

容器回归需要 Docker、可拉取的公开 0.0.4 镜像和用于临时证书的 OpenSSL；语法检查、单元测试或仅阅读 workflow 都不构成这些实际容器步骤已通过的证明。完成后核对托管运行中具体的 Docker 步骤，再记录成功结果。Unraid 模板的 XML/default/打包检查与 Unraid WebUI 实际安装也分开记录。

连续两组容器验收复用同一 loopback 端口。预检采用与 Go 监听器一致的地址复用设置，允许上一组已关闭连接的 TCP `TIME_WAIT`，仍拒绝真正监听的进程。`test_document_container.py` 用实际套接字覆盖空闲、活动监听器和 Linux `TIME_WAIT` 三种情形；不能用忽略端口错误替代检查。
