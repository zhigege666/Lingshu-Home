<img src="https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.4.0/web/src/assets/lingshu-home-logo.svg" alt="Lingshu-Home 标识" width="80" height="80">

# Lingshu-Home

[English](README.md) | **简体中文**

**以导航为核心的独立个人面板。**

在 Home 中维护链接、导入浏览器书签，并用数据源、组件、布局与主题拼装首页。项目提供自己的后台、账号、数据库、HTTP API 与 MCP 接口，其他服务通过可选集成接入。

Web 界面统一使用玉绿色折带房屋 Logo。[品牌资产、用法与来源](docs/BRANDING.md)记录原生 SVG、浏览器图标和触屏图标。

## 0.4.0 新变化

**[项目记忆](docs/DOCUMENT_LIBRARY.md#project-memory)**。在**资料库 → 记忆中心**或 **AI 记忆确认箱**中，先选文档源，再选项目。空间、文档源和项目键共同确定一份记忆。多个本机工作目录可通过明确的[项目绑定](docs/DOCUMENT_LIBRARY.md#choose-a-project)共享记忆，跨源同名项目相互独立。Home 对照同一文档源中结构简单的 Markdown 原件逐字核对。完全匹配的事实和明确标注的决策可自动入库，重复内容自动忽略，例外进入“待确认”。已有条目的来源和冲突可在“待复核”中核查。

**[接入 Codex](docs/DOCUMENT_LIBRARY.md#connect-codex-through-gate)**。为 Codex 单独创建 Home 令牌，只选 `documents:read` 和 `documents:propose`。更新 Home 后刷新 Gate，仅向该客户端开放 `document_sources_list`、`project_memory_list` 和 `project_memory_propose`。不要向 AI 提供可直接写入、拥有全部权限或能证明运行回执的令牌。Home 0.4.0 共 **104 个 MCP 工具，其中 67 个为事项工具**。新增的三个工具分别用于读取项目记忆、投递建议和直接保存。

**事项卡片与弹窗**

- **① 用户体验。** 事项编号与标题共用一行，项目看板省略重复项目标签。详情统一使用居中弹窗，标题与操作栏固定，正文和属性分列，支持最大化／还原、“保存事项”（`Ctrl/⌘+S`）和“保存并关闭”（`Ctrl/⌘+Enter`）。关闭时保护草稿，并恢复事项焦点。
- **② 开发体验。** 事项、定时事项、状态及自动化／执行详情在各桌面尺寸复用既有弹窗组件。专项浏览器回归覆盖四种桌面尺寸、键盘操作、保存冲突与结果未知的处理。
- **③ AI Agent 体验。** 短编号、深链、`requestId`、版本检查和认领保护沿用既有契约。操作选择器与回归说明对应同一套人工编辑流程，便于复现与交接。

详见[事项交互契约](docs/WORK_ITEMS.md)、[实测记录](tests/README.md)和 [0.4.0 更新记录](CHANGELOG.md#040---2026-12-28)。升级前请一并备份数据库和挂载的原件，按[升级与回退步骤](#保留数据与正常停止)处理 [SQLite 和 PostgreSQL 迁移 024](docs/STORAGE.md#project-memory-migration-024)。

### 包含 0.3.2 的更新

- **① 用户体验。** 事项侧栏每次只选中一个视图。从“有阻塞”切换到“待我处理”会清除上一入口的条件，标题、高亮、URL 和结果保持一致；项目、归档、定时事项与保存视图使用同一套当前项语义。需要组合条件时仍可在“筛选与字段”中设置，标题显示“筛选结果”。
- **② 开发体验。** 从实际筛选条件推导当前入口，不增加重复导航状态、轮询或兜底层。新增浏览器回归，核对真实请求和不同匹配条件的事项；整理覆盖用户、开发者和 Agent 的 [48 组测试用例索引](docs/TEST_CASES.md)，测试设计与每版本实测结果分别记录。
- **③ AI Agent 体验。** 通过稳定的 UX/DX/AG 编号和版本证据发现、执行与交接测试。短编号、requestId、权限和并发契约保持不变；升级后使用新契约前仍应核对网关定义与实际服务。

详见[侧栏导航与组合筛选](docs/WORK_PLANNING.md#侧栏导航与组合筛选)、[实测结果与运行方法](tests/README.md)和[0.3.2 更新记录](CHANGELOG.md#032---2026-11-15)。0.3.2 补丁未新增数据库迁移、依赖或 HTTP/MCP schema。从 0.2.8 或更早版本升级仍包含 0.3.0 的短编号迁移和接口变化。

### 包含 0.3.1 的更新

- **① 用户体验。** 看板与日历减少重复协作查询和事项摘要复制；真实状态变更、集中自动创建减少数据库工作，保留 0.3.0 的短编号界面与操作方式。
- **② 开发体验。** 四／五列看板 SQL 预算从 18／21 次降至 11／12 次；普通状态更新从 24 次降至 14 次，四次真实写入全部保留。复用显式事务上下文，由原写入返回看板版本，跳过空关联的重复读写；本次优化不新增迁移、依赖、跨请求缓存或兜底重试层。
- **③ AI Agent 使用体验。** 保留 0.3.0 的短编号、`requestId`、工作流 v4、权限、版本冲突和原操作回执。终态更新先释放认领，再生成一次最终响应；重放只读，当前请求的状态校验和未收尾认领保护继续生效。

详见[0.3.1 性能记录](docs/PERFORMANCE.md)、[集成测量数据](docs/performance-work-0.3.1.json)、[测试入口](tests/README.md)及[0.3.1 更新记录](CHANGELOG.md#031---2026-11-15)。测量注明实际源码、存储条件和尾延迟限制；分别观察未使用、全部暂停、启用但无任务，有限窗口内零 CPU tick 不代表启动、内存或执行没有成本。

### 包含 0.3.0 的更新

- **① 用户体验。** 卡片统一使用 `00001`、`0000a` 这类五位起步的短编号，支持复制、搜索、链接和详情定位；已有卡片同步换号，保留内容、关联、历史和实际排序。
- **② 开发体验。** SQLite／PostgreSQL 迁移 **023** 将卡片真实主键改为全实例唯一的 36 进制编号，创建使用独立 `requestId` 保证幂等；删除旧编号映射与 `number/key`，不保留长编码或 `W-n` 兼容入口。
- **③ AI Agent 使用体验。** MCP 卡片读写只使用短编号，服务端分配新号，工作流指南升级为 **v4**。创建响应未知时按原 `requestId` 核对；汇报使用“短编号＋标题”。

0.3.0 更改卡片标识、链接和创建 API，旧卡片链接及携带 `id` 的创建请求将被拒绝。升级需协调客户端／Agent，保留完整升级前备份，并在升级后刷新 Gate 的工具定义；回退到 0.2.8 或更早版本须恢复对应备份。详见[0.3.0 更新记录](CHANGELOG.md#030---2026-11-15)、[卡片契约](docs/WORK_ITEMS.md)及[迁移与恢复](docs/STORAGE.md#short-card-id-migration-023)。

### 沿用 0.2.8 能力

- **① 用户体验。** 保留优先级、标签、负责人、目标版本、父子／阻塞／前序事项关系，以及私有／共享视图、日历、WIP 提醒和真实活动统计。通知与事件自动化默认关闭；可选页面和执行记录按需加载，保留普通事项草稿与认领保护。
- **② 开发体验。** SQLite／PostgreSQL 迁移 **021–022** 仍属于规划、事件规则、执行器及历史的升级链，随后由 023 更新卡片标识。事件／规则回执与生成事项原子提交；固定 HTTP 执行协议先持久化派发，再在事务外请求，按资源键串行，未知结果继续占用资源，不盲目重复 POST。空闲／关闭的自动化没有周期扫描；真实状态变化的统计写入成本单独实测。
- **③ AI Agent 使用体验。** 0.2.8 新增 20 个规划工具、19 个自动化／执行工具，合计 **101 个工具，其中 67 个事项工具**。0.4.0 新增三个项目记忆工具，总数增至 104 个。卡片引用和创建遵循上方 0.3.0 契约。`work:execute` 显式依赖读写权限，配置执行器与人工处理还要求 Owner。`space_current` 返回实际执行能力，HTTP／MCP 共用稳定 ID、真实认领和未知结果核验规则。

详见[规划契约](docs/WORK_PLANNING.md)、[自动化协议](docs/WORK_AUTOMATION.md)、[参考 HTTP 执行器](examples/work-executor/README.md)、[性能记录](docs/PERFORMANCE.md)及[0.2.8 更新记录](CHANGELOG.md#028---2026-11-14)。升级不会创建执行器或打开事件自动化。执行器成功不自动完成事项或解除认领；选择式令牌须显式添加执行权，原先明确选择“全部当前和未来动作”的令牌继续遵守原 all-mode 契约。

### 沿用 0.2.7 能力

定时事项支持每天、周一至周五、每周或每月生成独立事项，保存明确时区，提供日期预览、暂停／恢复和生成回执。今日／逾期使用真实业务日期与截止时间。已有规则保留原配置；升级不补造日期或用户生产同步命令。见[定时事项](docs/WORK_SCHEDULES.md)。

### 沿用 0.2.5 能力

- **① 用户体验。** 在**管理中心 → 数据源与 MCP → MCP 与访问令牌**直接配置工作流指导和多 Agent 协作。Owner 可分别保存两个全站开关，成员可查看；后续请求立即生效、重启保留，日常调整无需修改 Docker 参数。保存失败、冲突或响应未知时保留草稿；已打开看板自动更新协作状态，不覆盖事项编辑内容。
- **② 开发体验。** 复用 settings 单行、请求事务和独立 MCP 配置版本。SQLite／PostgreSQL 迁移 **019** 保留原数据；页面保存值优先于启动默认值，未保存时保持原 CLI／环境变量行为。写入要求 Cookie Owner、CSRF 和原子版本校验。
- **③ AI Agent 使用体验。** 既有令牌授权保留。0.2.5 的 55 个工具现已扩充，当前卡片输入遵循上方 0.3.0 契约；`space_current` 与协作读取在后续调用中反映已保存配置。工作流指导与认领机制独立；关闭协作仍保留未收尾认领的保护及收尾能力。

日常配置直接使用页面。启动参数只作为首次网页保存前的默认值；保存后的页面设置也优先于 Compose 注入的默认 `false`。详见[MCP 设置与接口行为](docs/INTEGRATIONS.md#optional-workflow-guidance-and-module-state)、[0.2.5 更新记录](CHANGELOG.md#025---2026-11-14)和[升级恢复说明](#保留数据与正常停止)。

### 沿用 0.2.4 能力

- **① 用户体验。** 事项显示当前执行者、声明的 Agent／会话、最近联系、实际进展与结构化交接。用户可以直接补充记录；核实外部操作后再解除认领。协作信息刷新时保留正在编辑的草稿，兼容四种指定桌面尺寸。
- **② 开发体验。** 新增事务内的工作会话、带有效期和递增代次的认领、只追加的协作事件与操作回执。HTTP／MCP 同时检查事项版本与认领；心跳不改变业务版本和更新时间。SQLite／PostgreSQL 迁移 **018** 保留既有事项与令牌。
- **③ AI Agent 使用体验。** 同一个有效令牌可以登记多个独立会话，通过 9 个自描述 MCP 工具完成登记、读取、认领、进展、续租、交接和续接。稳定操作标识支持未知结果核对；冲突和迟到的事项写入由服务端拒绝。不需要额外 Skill，也不要求每个 Agent 新建令牌；本版不自动调度或唤醒 Agent。

既有 `space_current.contextVersion=1` 契约保持不变，协作字段单独版本化。

在 **MCP 与访问令牌** 页面开启协作，默认关闭，与工作流指导独立。首次网页保存前，`LINGSHU_MCP_COLLABORATION_ENABLED`／`--mcp-collaboration-enabled` 提供启动默认值。开启后，MCP／Bearer 客户端须为事项修改提供会话与认领上下文；关闭后停止新登记／认领，保留未收尾认领的保护和收尾入口。既有令牌保留授权；0.4.0 的 MCP 共 **104 个工具，其中 67 个事项工具**。从旧版本升级 Home 后刷新 Gate 已发布的工具定义；Home 会话 ID 放在原工具参数内，不放在 Gate 路由的 `session_id` 中。单纯修改网页开关不改变工具 schema，无需因此重新发布定义。详见[协作契约](docs/WORK_COLLABORATION.md)与[0.2.4 更新记录](CHANGELOG.md#024---2026-11-14)。

### 沿用 0.2.3 能力

默认打开空间位于**管理中心 → 我的资料 → 浏览偏好**，页头保留快捷空间切换；偏好独立于个人资料草稿保存。工作流指南区分未结束的同轮工作与新交付：已完成／取消事项保留关闭，新版本或新验收范围创建新事项，并关联真实前序 ID；只有明确纠正同一次交付时才重开。详见[0.2.3 更新记录](CHANGELOG.md#023---2026-11-14)。

### 保留 0.2.2 的功能

首页、资料库、事项和管理页面继续采用统一页头：左侧为主导航与当前范围，右侧为搜索和页面操作，末尾固定空间选择与头像菜单；批量编辑与表单保存保留在对应内容区域。首页通过**页面设置（更多）→ 调整布局／点击统计**进入功能；登录后在首页或事项页通过**头像菜单 → 深色外观**切换颜色，访客和布局预览仍使用**页面设置**。资料库与管理页面保持浅色。详见[0.2.2 更新记录](CHANGELOG.md#022---2026-11-13)。

### 保留 0.2.1 的功能

- **主导航统一放在左侧。** 首页、资料库、事项和管理页面的“导航／资料库／事项”保持相同位置，事项搜索与视图切换、操作一起放入页眉。
- **功能模块可以按需开启。** 已登录 Owner 可在**站点设置 → 功能模块**关闭资料库或事项，两者默认开启。关闭会阻止对应 HTTP／MCP 操作，保留记录、文件和关联；重新开启沿用原数据和令牌。另一会话关闭模块时，已打开编辑器中的草稿继续保留。
- **可以看到事项何时变化。** 卡片和列表显示更新时间；详情显示创建／更新时间，以及带操作人、来源和简洁变更摘要的分页时间轴。既有事项保留原时间，不补造更早的活动。
- **新建和编辑反馈更明确。** 新事项继承选中的项目和状态，保存后立即可见；切换范围保护未保存草稿，成功提示自动消失，管理状态抽屉的标题和保存栏保持可见，长列表在抽屉内滚动。
- **MCP 工作流引导可选开启。** 在 MCP 设置页开启登记与交接引导；默认关闭，与模块是否可用及权限独立。启动参数 `LINGSHU_MCP_WORKFLOW_ENABLED`／`--mcp-workflow-enabled` 只提供网页保存前的默认值。Agent 从 `space_current` 获取当前能力和指南，不需要额外 Skills 或更换令牌。替换 Home 后核对运行实例与网关已发布定义，存在差异时刷新缓存元数据；0.2.3 更新工作流说明，令牌授权与工具输入参数不变。

0.2.5 起在 **MCP 与访问令牌** 页面保存工作流指导配置即可生效并重启保留。仅首次网页保存前的启动默认值变化需要重启二进制／重建容器；页面保存后由数据库值控制，改变环境变量不会覆盖它。详见 [MCP 工作流契约](docs/INTEGRATIONS.md#optional-workflow-guidance-and-module-state)。

详见[0.2.1 更新记录](CHANGELOG.md#021---2026-11-13)、[事项看板指南](docs/WORK_ITEMS.md)和[升级与回退步骤](#保留数据与正常停止)。0.2.1 引入 SQLite／PostgreSQL 迁移 **016–017**；升级前保留一致的完整备份，回退 0.2.0 或更早版本时需要恢复匹配备份。

### 保留 0.2.0 的功能

动态状态继续支持稳定 ID、语义类型、说明、排序及默认状态；删除有事项的状态时，普通及归档事项原子迁移到指定目标。访问令牌可编辑并保留原密钥，支持**永久有效**和**全部权限**（包含当前空间／数据源及账号能力范围内的后续新增业务操作，不含需单独授权的运行回执证明），撤销后可删除记录；旧令牌保留原权限和有效期。

0.2.0 的 MCP 目录原有 46 个工具、其中 12 个为事项工具；当前版本另加入协作工具。首页“查看全部”继续与书签预览同排，占一个卡片位置。0.2.0 引入的动态状态与令牌管理迁移 **014–015** 仍属于升级链，详见[0.2.0 更新记录](CHANGELOG.md#020---2026-11-13)和[令牌指南](docs/INTEGRATIONS.md)。

### 保留 0.1.1 的功能

资料库／事项入口、头像菜单、浏览器深浅色偏好和账号私有头像继续保留；头像维护仍有版本校验且仅当前账号可访问。详见[个人资料指南](docs/USER_GUIDE.zh-CN.md#我的资料与登录设备)与[0.1.1 更新记录](CHANGELOG.md#011---2026-11-13)。

### 保留 0.1.0 的功能

事项看板、项目归类、资料关联、归档／恢复、版本校验保存与 10 个按权限开放的 HTTP／MCP 工作接口继续保留。从左侧主导航的**事项**进入。看板仍属于工作资料，仅对已登录且可编辑空间的用户开放；旧 Token 不自动扩权。详见[事项看板指南](docs/WORK_ITEMS.md)与[0.1.0 更新记录](CHANGELOG.md#010---2026-11-13)。

### 保留 0.0.11 的功能

首页删除书签、卡片跨分类拖动、原子导航批量编辑及原有草稿保存／取消继续保留。删除书签时文档原件保留。详见 [0.0.11 更新记录](CHANGELOG.md#0011---2026-11-13)。

### 保留 0.0.10 的功能

首页新增分类／书签、文档目录写入检查、资料库点击计数、组件来源选择与 PostgreSQL 直接配置继续保留。已有书签使用说明、来源权限和已保存页面绑定的行为不变。详见 [0.0.10 更新记录](CHANGELOG.md#0010---2026-11-04)。

### 保留 0.0.9 的 MCP 能力

涉及空间的 MCP 调用可使用本次认证的 PAT 绑定空间。需要空间信息时调用 `space_current`，使用 `document_sources_list` 查询已授权文档来源、`documents_list` 查询文档。写入仍检查权限与修订。详见 [0.0.9 更新记录](CHANGELOG.md#009---2026-11-04)和[MCP 接入说明](docs/INTEGRATIONS.md#mcp-transport)。

### 0.0.8 能力继续保留

常驻页眉页脚继续保留，主体在已启用的自定义页眉页脚之间滚动；空间选择统一位于页头右侧工具区。编辑继续提供显式保存、撤销／重做与未保存草稿保护，原有显示开关仍然生效。详见 [0.0.8 更新记录](CHANGELOG.md#008---2026-10-29)。

### 0.0.7 能力继续保留

首页分类／链接编辑、稳定 ID 拖动排序、原子 `navigation_get` / `navigation_batch_edit` 维护和 UTC 链接点击统计继续可用。通过**页面设置（更多）→ 点击统计**分析使用情况，通过**页面设置（更多）→ 调整布局**进入页面编辑器。只读 `navigation_click_stats` MCP 工具保留原权限及记录起点口径；本次更新不会清空或补造点击次数。详见 [0.0.7 更新记录](CHANGELOG.md#007---2026-10-29)与[点击统计接口](docs/API.md#link-click-statistics)。

### 保留 0.0.6 的功能

可拼装文档热力图／月历、登录保持与我的资料、后台列表草稿、可搜索分类文件夹和首次 SQLite／PostgreSQL 选择继续保留；已有页面和登录策略不变。原始发行范围及迁移 009／010 见 [0.0.6 更新记录](CHANGELOG.md#006---2026-10-27)。

### 保留 0.0.5 的资料库与 HTTPS

0.0.5 引入了文件型文档资料库和可选 HTTPS，保留原有导航首页与部署默认值：

- **统一书签与 Markdown 资料库**：按来源和文件夹筛选、全文搜索、安全预览、原文件编辑、标签及关联书签。
- **原目录无搬迁接入**：一个个人或共享空间可接入多个互不重叠的 Docker／宿主机目录；每个目录只有一个管理空间，默认只读，可明确允许原件写入及设置默认新文档目录。
- **冲突检查与恢复**：外部编辑冲突时保留草稿，覆盖／删除前保留历史正文，目录掉线时保留元数据；共享文档明确发布后才生成固定的正文和附件快照。
- **Agent 使用说明**：书签增加可选 `contextMarkdown`、版本校验更新接口，以及带独立读写权限的文档 HTTP／MCP 操作；旧 Token 不会自动扩权。
- **原生 HTTPS 或反向代理 TLS**：配置匹配的证书和私钥，正常验证证书；NAS 链路与落盘加密独立配置。
- **兼容 Docker／Unraid 升级**：沿用原 appdata 和 HTTP 配置，需要时才添加文档目录、挂载及 TLS；模板补充可选高级字段和多目录操作说明。

Docker／Unraid 的 `latest` 跟随已验证的最高稳定版，也可用精确版本标签固定安装。详见 [0.0.5 更新记录](CHANGELOG.md#005---2026-10-25)、[文档资料库指南](docs/DOCUMENT_LIBRARY.md)、[传输加密说明](docs/TRANSPORT_SECURITY.md)与下方[升级说明](#保留数据与正常停止)。

原有 120 个离线图标、导航批量操作、内网／自定义端口获取、空间偏好和组件内容设置继续保留。页面草稿最多保留 60 步历史，明确保存后生效。

### 一次性初始化语言

新实例只确定一次语言：启动参数 `--language en|zh-CN` 或环境变量 `LINGSHU_LANGUAGE` 已明确指定时，直接保存并进入初始化；未指定时，存储就绪后先选择简体中文或 English，确认保存后才进入初始化表单。初始化、登录、首页、后台与可选示例导航统一使用该语言，示例内容保留预览，不再提供独立语言下拉框。

语言保存后跨重启沿用；后续有效启动配置与保存值冲突时，记录警告并保留原语言，服务继续运行。已初始化的旧实例升级时保留当次启动明确配置的语言，未指定则保留旧默认 `zh-CN`，不会重新弹出选择页。**`007_instance_language.sql`** 从 0.0.2 引入；从 0.0.1 直接升级仍需先备份数据库与密钥，并保留原启动语言。详见[语言操作](docs/USER_GUIDE.zh-CN.md#选择实例语言)与[存储说明](docs/STORAGE.md)。

0.0.2 修复公共表单提示框的间距，并在数据源编辑页说明五种内置组件数据格式和数据示例。数据源只能选择已安装的格式，增加新格式需要应用开发。

## 快速开始

以下安装说明对应 **[0.4.0](VERSION)**，程序和 Docker 镜像面向 **Linux amd64（x86-64）**。Linux 程序、Docker 镜像归档、源码与校验和入口为 **[v0.4.0 发布页](https://github.com/zhigege666/Lingshu-Home/releases/tag/v0.4.0)**。选择下面一种安装方式即可；均可使用内置 SQLite，无需另装数据库或其他 Home 服务；未配置的新实例先在浏览器确认存储选择。

### Docker 镜像

使用 Docker 运行最新正式稳定版镜像：

```bash
docker run -d --name lingshu-home \
  --restart unless-stopped \
  --stop-timeout 30 \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  -p 127.0.0.1:5180:8080 \
  -e LINGSHU_LANGUAGE=zh-CN \
  -v lingshu-home-data:/data \
  ghcr.io/zhigege666/lingshu-home:latest
```

`latest` 跟随已经验证并发布的最高稳定版本，不包含预发布版。需要固定在本版本时，改用 `ghcr.io/zhigege666/lingshu-home:0.4.0`。标签更新不会直接升级运行中的容器：先阅读发行说明、备份数据，再拉取镜像并重建容器。

在 Docker 宿主机打开 **http://127.0.0.1:5180**。数据库、保存的存储选择、实例密钥和图片持久化在命名卷 `lingshu-home-data`，替换容器时继续使用这个卷。镜像以 UID/GID `10001:10001` 运行；自定义挂载到 `/data` 的目录需允许该身份写入。可以用 `docker logs --tail=100 lingshu-home` 查看启动日志。

### Linux amd64 发行包

从发布页下载 `Lingshu-Home-0.4.0-linux-amd64.tar.gz`，解压后在该目录运行，无需安装 Go 或 Node.js：

```bash
tar -xzf Lingshu-Home-0.4.0-linux-amd64.tar.gz
cd Lingshu-Home-0.4.0-linux-amd64
./lingshu-home --language zh-CN --data-dir "$HOME/.local/share/lingshu-home"
```

在运行 Home 的机器上打开 **http://127.0.0.1:5180**，使用期间保持终端运行。上面的命令把数据放在版本目录之外，升级后继续使用同一路径。保留发行包中的 `web/dist` 和 `VERSION`，在解压目录启动，或显式配置它们的路径。服务参数可用 `./lingshu-home -help` 查看。

以上示例都只在宿主机回环地址开放访问。其他设备需使用配置后的发布地址或 HTTPS 反向代理地址。由反向代理提供 TLS 时，为该部署设置 `LINGSHU_SECURE_COOKIES=true`；也可同时配置 TLS 证书和私钥路径，由 Home 原生提供 HTTPS，此时自动使用 Secure Cookie。Cookie 变量本身不会开启 TLS 监听。详见[传输加密说明](docs/TRANSPORT_SECURITY.md)。

### Unraid

使用 [Unraid 模板和安装说明](docs/UNRAID.zh-CN.md)，通过 Docker Manager 或 Community Applications 安装。模板将宿主机 `5180` 映射到容器 `8080`，数据保存在 `/mnt/user/appdata/lingshu-home`，并明确以 `99:100` 访问该数据目录。模板使用 `latest` 跟随正式稳定版。已有安装如果固定在某个精确版本，需手动修改一次 Repository 才会跟随 `latest`；商店模板更新不会修改已安装容器。需要文档目录或原生 HTTPS 时，再在编辑页面补充可选配置。文档包含语言配置、初始化、备份、更新、固定版本和手动安装模板的方法。

### 首次初始化

没有显式配置或保存存储选择的新实例，先选择 **SQLite** 或 **PostgreSQL**。SQLite 无需另装数据库；PostgreSQL 填写连接信息和 TLS 模式，然后验证并保存。单独测试连接是可选诊断，不保存凭据或写入业务表；保存时始终校验选定目标再初始化。已有有效 SQLite 实例、显式配置或保存的目标会直接沿用。详见[存储选择与恢复](docs/STORAGE.md#first-run-storage-setup)。

上面的命令明确选择简体中文，存储就绪后按此语言初始化；没有指定语言时，先选择简体中文或 English 并确认。成功保存后才进入账号表单，已有保存语言时跳过选择。

1. 填写站点名称并选择访问方式。默认是**公开浏览**（公开只读，`public_read`）：访客可以读取已发布的共享内容，维护需要 Owner；个人空间仍然私有。
2. 需要账号的模式会要求创建 Owner。Home 没有默认管理员账号或密码。用户名为 3–40 位英文字母、数字或 `. _ -`，密码为 10–128 个字符，显示名称选填。**完全开放**可以免账号运行；勾选**同时创建管理员（可选）**即可在初始化时创建 Owner。
3. 需要示例时勾选**填充示例导航**，也可以展开**预览将添加的网站**。内容包自动匹配已保存的实例语言，不再提供独立语言选择。示例默认关闭，只填入共享空间。
4. 点击**创建我的 Home**。创建 Owner 后会自动登录；完全开放和公开浏览初始化后进入共享空间，不受是否勾选示例影响。
5. 有维护权限的空白首页提供**添加第一个链接**和**导入浏览器书签**，直接进入相应的后台流程；也可从**管理中心**进入链接/分类管理、导入导出和首页设置。

初始化、登录、首页、后台和可选示例导航统一使用已保存语言，跨重启保留，页面中不能再切换。Home 不会自动读取个人浏览器数据。最近成功打开的空间按账号和浏览器保留；也可在**管理中心 → 我的资料 → 浏览偏好 → 默认打开空间**指定固定空间。当前标签内成功手动切换的选择优先，偏好不会跨设备同步。

### 保留数据与正常停止

上述 Docker 实例使用 `docker stop lingshu-home` 和 `docker start lingshu-home` 停止、启动，停止等待时间为 30 秒。Linux 前台进程按 `Ctrl+C` 后等待退出。正常停止不需要删除数据。

**从 0.3.2 升级到 0.4.0**

1. **备份。** 暂停 Agent、客户端和外部文件编辑，停止 Home，保留 0.3.2 镜像或程序。在同一时间点备份完整数据库（含使用中的外置 PostgreSQL）、数据目录、已保存的存储配置、实例密钥、文档历史、部署配置、挂载的 Markdown 原件及附件。
2. **升级并核验。** 沿用原配置和挂载启动 0.4.0。SQLite 和 PostgreSQL 会在启动时执行[迁移 024](docs/STORAGE.md#project-memory-migration-024)，新增确认箱所用的数据表和索引，不改写挂载文件。数据库记录建议和处理结果，正式条目保存在项目 Markdown 原件中。核对运行版本、既有资料库和事项数据，以及经鉴权的 Home `tools/list`（104 个工具）。随后刷新 Gate 和客户端工具定义，核对调用方权限。
3. **回退到 0.3.2。** 先停止 Home，另行保留升级后的数据和文件。恢复完整的迁移 024 前备份，包括对应的挂载原件，再启动 0.3.2。旧程序会拒绝包含迁移 024 的数据库。只改镜像标签无法恢复数据，切勿修改迁移记录。

**从 0.2.8 或更早版本升级**还会执行 0.3.0 引入的 SQLite／PostgreSQL 迁移 023，将卡片真实 ID 改为全实例短编号。 迁移同步更新结构化引用，保留卡片内容、关系、历史与实际排序；旧长编码／`W-n` 卡片链接和旧创建参数退役，新建事项使用 `requestId`。升级后重新加载客户端并刷新 Gate 工具定义。已发送的执行快照保留为历史证据，未知操作须核对，不能改写旧请求后盲目重放。其他资源标识、定时规则、会话、认领和令牌授权保留；迁移不重新派发执行，也不解除认领。更早缺失的迁移仍依次执行，包括 019–022。升级耗时及临时磁盘占用随旧数据量增长。沿用原数据、密钥、数据库、挂载、运行身份、语言和 HTTP／TLS 配置，不新增服务或挂载，也不转换数据库 provider。

运行过未发布 `008_session_retention.sql` 的实例，使用严格识别的[兼容桥接](docs/STORAGE.md#compatibility-with-an-unpublished-session-migration)进入正式 008/009/010 顺序，仅接受已知且精确匹配的迁移记录与表结构。保留该构建自己的匹配备份，不要手工重编号迁移。

拉取目标镜像后，使用原配置重建容器；单纯重启不会换成新镜像。Unraid 使用已安装容器的更新操作，并保留已有映射；新可选字段可能不会出现在已保存配置中，启用功能时核对并补充对应变量。需要接入文档或原生 HTTPS 时，再添加文档 Path／根目录白名单或证书挂载／TLS 成对配置。下方源码 Compose 部署使用该项目自己的 `home-data` 卷；更换安装方式不会自动移动数据。

从 0.4.0 回退到 0.2.8 或更早版本，须恢复匹配的完整 023 迁移前数据库／数据、密钥及部署配置：先停止 Home，另行保留升级后数据的备份，恢复匹配备份，再启动旧镜像。旧程序不认识迁移 023 和新卡片标识，不能只改镜像标签、删除迁移记录、删列或补造旧编号映射代替恢复。关闭协作只是功能设置，不是数据库降级；未收尾认领仍受保护，须正常收尾。恢复 Home 不会停止外部 Agent 命令，也不会撤销外挂 Markdown 原件的改动，须分别核对操作与文件备份。详见[存储与恢复说明](docs/STORAGE.md)。

日常操作见 **[中文使用手册](docs/USER_GUIDE.zh-CN.md)** 或 **[English user guide](docs/USER_GUIDE.md)**，包括账号、链接维护、书签与图标导入、可视化编辑、主题、分类联动、页面内容、语言、外部接入与恢复。

## 功能

### 可拼装的文档活动

在**页面设置（更多）→ 调整布局 → 添加组件 → 文档活动**中添加文档热力图、热力图与记录或文档月历，三个预设都能重复使用。后台页面编辑器提供相同配置；宽度、内容／固定高度、位置和锁定继续使用 24 列布局，主题与导航数据保持独立。“我的编辑”显示当前账号可归属的活动，“文档库变更”还包含有权读取的外部观察。点击日期可查看记录，再打开对应空间的资料库文档。详见[计数、权限、组件设置与 Agent 访问](docs/DOCUMENT_ACTIVITY.md)。

### 文件型文档资料库与 HTTPS

0.0.5 在 Home 旁增加了**资料库**：统一查看书签和原始 Markdown 文件，支持书签“使用说明”、目录/文件夹筛选、全文搜索、阅读与原件编辑、标签、关联书签、冲突检查和历史恢复。**管理 → 文档目录**可以把多个目录绑定到同一个空间；一个目录只有一个管理空间。接入默认只读，新文件不会自动公开。

通过 `LINGSHU_DOCUMENT_ROOTS='["/documents/notes","/documents/projects"]'` 配置允许接入的容器目录，已有宿主机目录分别挂载，原有 `/data` 卷继续保留。[compose.documents.yaml](compose.documents.yaml) 提供了两个外挂目录的示例，并在路径不存在时拒绝创建空目录。Docker/Unraid 接入、文件权限、API/MCP、备份和迁移 **008** 见[文档资料库指南](docs/DOCUMENT_LIBRARY.md)。**0.4.0** 镜像与 Linux 发行包继续包含这些资料库和 HTTPS 功能。仓库中的 Compose 文件用于构建对应版本源码；使用正式镜像时，可将相同的挂载和环境变量加入原部署配置。

原生 HTTPS 可通过 `LINGSHU_TLS_CERT_FILE` 与 `LINGSHU_TLS_KEY_FILE` 启用，两项必须同时配置。证书错误会阻止启动，不会退回明文 HTTP。[compose.tls.yaml](compose.tls.yaml) 和[传输加密说明](docs/TRANSPORT_SECURITY.md) 分别说明了原生 TLS 与反向代理部署。`LINGSHU_SECURE_COOKIES` 仍只控制 Cookie 的传输要求，本身不会开启 HTTPS。NAS 网络挂载需要单独配置加密链路；原始 Markdown 继续保持现有编辑器可用的文件格式。

同时包含以下已有能力：

| 模块 | 能力 |
| --- | --- |
| 前端 | React + TypeScript + Vite；管理界面采用 REUI 公开的 MIT 组件 |
| 后端 | Go HTTP 服务；同一服务提供前端静态页面、API 与 MCP |
| 存储 | 首次选择 SQLite／外置 PostgreSQL，支持显式部署配置与目标恢复；两者分别维护版本迁移 |
| 导航 | 分类与嵌套文件夹、链接、标签、收藏、项目多个 URL、排序、搜索和 JSON/HTML 导出 |
| 后台 | 全局空间／账号控件、独立空间设置、25/50/100 条分页，以及带冲突恢复的分类／链接原子草稿 |
| 账号 | 持久化私有头像与显示名称、验证旧密码后改密、可配置登录保持与登录设备撤销 |
| 书签 | Chrome/Netscape HTML 预览与导入、文件夹层级、去重方式和数量/大小限制 |
| 首页 | 分类书签预览与可搜索文件夹；紧凑工具栏；卡片/目录；浅色/深色/系统；密度；分类置顶/左/右/底部/隐藏，支持图文/纯图标/纯文字及树形/平铺 |
| 拼装 | 专用首页编辑器，包含组件库/页面结构、可选中画布与属性面板；固定区域或 24 列网格内添加、复制、隐藏、删除、移动、缩放和锁定组件 |
| 文档活动 | 热力图、热力图与记录、月历可重复添加；独立筛选、明确日期联动与授权 HTTP/MCP 历史 |
| 主题 | 经典导航与 iOS 风格两款整页主题；导航/收藏组件分别选择图文、简约文字或应用图标样式 |
| 页面内容 | 页眉页脚六个槽位直接在画布选中；文字、链接与可移除品牌共用页面草稿，统一保存/取消/恢复 |
| 图标 | 120 个离线 Lucide 图标与 8 组分类、当前空间图标库或图片导入、默认开启自动获取网页图标并缓存到服务端；每条链接可手动选图 |
| 品牌 | 统一玉绿色折带房屋 SVG；SVG/PNG 浏览器标签图标与 180 px 触屏图标 |
| 语言 | 整站英文或简体中文，初始化前确定一次并跨重启保留，示例导航同步匹配 |
| 访问 | 四种模式；Owner/Member、可选注册、个人私有空间和共享空间 |
| 集成 | 类型化外部推送与 HTTP JSON 查询、ICS 日程、Open-Meteo 天气、统计/状态组件、GitHub Traffic、范围令牌和 MCP |
| 组件导入 | HTTP/HTTPS URL 或 JSON 模板预览，支持可达内网与自定义端口；绑定本机兼容来源、随页面草稿保存；使用已安装的内置渲染器 |
| 分发 | Linux amd64 程序与 Docker 镜像；Windows 与 macOS 原生客户端仍在规划中 |

链接区域是首页主体。宽屏以 2560 × 1440 为主要目标，搜索框保持紧凑，小屏使用响应式排列。初始化时可选择示例导航；Home 不会自动读取个人浏览器数据。

## 运行截图

以下为 `0.1.0-dev.1` 开发版在 2560 × 1440 浏览器中的历史运行截图，使用[公开示例书签](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/tests/fixtures/demo-bookmarks.html)。桌面图片拍于验收中实际保存并整页重载之后，测试结束已恢复原演示配置。英文画面中的中文分类/书签是保留的用户内容。各图的拍摄状态和手机端示例见[截图记录](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/README.md)。

### iOS 风格首页

![Lingshu-Home 内置 iOS 风格主题，展示应用图标导航、分类和自定义页脚](https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.0.1/assets/screenshots/home-ios-zh-CN-2k.png)

### 首页可视化编辑器

![Lingshu-Home 可视化编辑器，展示页面结构、可选中画布与主题属性](https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.0.1/assets/screenshots/home-editor-ios-zh-CN-2k.png)

同轮其他实拍：[英文 iOS 首页](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/home-ios-en-2k.png) · [390 px 手机编辑画布](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/home-editor-mobile-zh-CN-390.png)。

更早的经典首页、后台与预览截图作为历史示例保留，统一见[截图记录](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/README.md)。

## 从源码构建

本节命令需要完整源码，不能直接在 Linux 程序发行包中执行。使用 Git 获取对应版本源码：

```bash
git clone --branch v0.4.0 --depth 1 https://github.com/zhigege666/Lingshu-Home.git
cd Lingshu-Home
```

上面的检出固定为 **0.4.0**，包含项目记忆、AI 记忆确认箱、紧凑事项卡片、居中弹窗、一致的事项导航、可复用测试用例索引、看板查询与修改性能优化、卡片短编号、按请求键恢复创建、规划与执行工具、定时事项、日期筛选、可选多 Agent 会话／认领／交接、个人资料中的浏览偏好、按迭代区分事项的 MCP 指引、统一页头、资料库／事项开关与事项变更历史；同时保留动态状态、可编辑令牌、资料关联、账号、资料库与 HTTPS 功能。

### 从源码构建 Docker 镜像

安装 Docker 与 Compose 插件后，构建并启动，随后在浏览器选择存储：

```bash
LINGSHU_LANGUAGE=zh-CN docker compose up -d --build
```

在 Docker 宿主机打开 **http://127.0.0.1:5180**。这个 Compose 文件构建 `lingshu-home:local`，将容器 `8080` 端口发布到宿主机回环 `5180`，并将属于该 Compose 项目的 `home-data` 卷挂载到 `/data`。两份 Compose 的停止等待时间都是 30 秒。后续启动保留同一个项目身份和数据卷。

使用已有的外置 PostgreSQL 时，先建立 Home 专属数据库，允许应用执行迁移，并提供从容器可达的连接地址：

```bash
export LINGSHU_DATABASE_URL='postgres://home_user:replace_me@db.example:5432/lingshu_home?sslmode=require'
LINGSHU_LANGUAGE=zh-CN docker compose -f compose.postgres.yaml up -d --build
```

单独使用 PostgreSQL 文件，并在后续命令中保留私有数据库环境配置。该文件不会创建 PostgreSQL 服务，实例密钥仍需保存在数据卷中；切换 provider 不会迁移已有数据。详见[存储与备份说明](docs/STORAGE.md)。

导入图标和网页缓存保存在所选数据库内，不需要额外上传卷。迁移 **`005_auto_icons.sql`** 保存自动图标设置、链接选择模式和有界待办；**`006_network_routing.sql`** 保存默认开启的浏览器选路和服务端代理配置。旧图标、普通附加入口及之前迁移的校验和保持不变。回退到不认识已应用迁移的旧程序，需要恢复对应的数据库和密钥备份，仅替换程序或镜像不能完成回退。

0.0.2 为两个 provider 应用 **`007_instance_language.sql`**，保存固定实例语言。其 Compose 文件与开发脚本不再为未指定的语言暗补中文，新实例可以在首次页面选择。

构建使用固定依赖与基础镜像摘要。可用 `NODE_IMAGE`、`GO_IMAGE`、`RUNTIME_IMAGE` 和 `GOPROXY` 构建参数选择可达镜像源，同时保留经过核对的镜像摘要。

### 本地构建与启动

构建需要 **Go 1.26.8**、**Node.js 24.19.0 与 npm**、**Python 3.10+**。

```bash
python3 scripts/dev.py build
python3 scripts/dev.py start --language zh-CN
python3 scripts/dev.py status
```

打开 **http://127.0.0.1:5180**。构建内容包括前端、Go 服务程序与依赖原始许可证。开发脚本默认将持久化数据保存在源码目录的 `data/`。

```bash
python3 scripts/dev.py stop
# 也可以前台运行：
python3 scripts/dev.py run --listen 127.0.0.1:5180 --language zh-CN
```

后台启动脚本面向 Linux 开发环境，停止前会核对自己启动的进程身份，不安装系统服务。可以通过 `LINGSHU_GO`、`LINGSHU_NODE`、`LINGSHU_NPM` 指定便携工具链。开发前端时，让 API 运行在 `127.0.0.1:5180`，再在 `web/` 中执行 `npm run dev`；Vite 会代理应用 API 请求。

### 运行配置与语言

下表适用于 **0.4.0**。新实例可通过启动配置或首次页面确定一次语言；已有保存语言时始终沿用。

| 环境变量 | 默认值 / 含义 |
| --- | --- |
| `LINGSHU_LISTEN` | 独立程序 `127.0.0.1:5180`；正式镜像内 `0.0.0.0:8080` |
| `LINGSHU_DATA_DIR` | 数据库配置、SQLite 与实例密钥；默认 `data/`，镜像内为 `/data` |
| `LINGSHU_STORAGE_PROVIDER` | 显式指定 `sqlite` 或 `postgres`；否则沿用保存／旧实例存储，或进入首次选择 |
| `LINGSHU_DATABASE_URL` | PostgreSQL 连接串；选择 `postgres` 时必填 |
| `LINGSHU_WEB_DIR` | 前端构建目录；独立程序 `web/dist`，镜像 `/app/wwwroot` |
| `LINGSHU_VERSION_FILE` | 产品 `VERSION` 文件；镜像内为 `/app/VERSION` |
| `LINGSHU_LANGUAGE` | 尚未保存语言时可指定 `zh-CN` 或 `en`；未指定/空值进入首次选择；已保存语言优先 |
| `LINGSHU_SECURE_COOKIES` | Cookie 是否仅允许 HTTPS；本地 HTTP 默认 `false` |
| `LINGSHU_DOCUMENT_ROOTS` | 允许接入的绝对文档路径 JSON 数组；默认 `[]`，不开放文件访问 |
| `LINGSHU_MCP_WORKFLOW_ENABLED` | 网页首次保存前的工作流指导默认值，默认 `false`；CLI 优先于环境变量，已保存页面配置优先于两者 |
| `LINGSHU_MCP_COLLABORATION_ENABLED` | 网页首次保存前的协作默认值，默认 `false`；CLI 优先于环境变量，已保存页面配置优先于两者。关闭后已有未收尾认领仍受保护 |
| `LINGSHU_TLS_CERT_FILE` | PEM 证书链路径；默认空，与私钥路径同时配置 |
| `LINGSHU_TLS_KEY_FILE` | 匹配的 PEM 私钥路径；默认空，原生 TLS 需要两项同时配置 |

快速开始的 Docker 命令通过 `-e LINGSHU_LANGUAGE=zh-CN` 选择语言。发行包支持 `./lingshu-home --language zh-CN`，源码构建后的程序支持 `./dist/lingshu-home --language zh-CN`；尚未保存语言时，显式参数优先于环境变量。非空值只接受 `zh-CN` 与 `en`，未指定或空值由新实例的首次页面选择。

一旦保存，语言随该数据库固定。修改启动参数或容器环境不会覆盖它；有效配置与保存值冲突时，Home 记录警告并继续使用原语言。之后没有页面内切换，也不自动跟随浏览器。已有名称和自定义文字保持原文，新建默认空间/页面和可选示例导航跟随已保存语言。升级已初始化的 0.0.1 实例前，应保留原语言启动配置，英文实例尤其要保留 `en`。首次启动 0.0.2 会保存这一值；未指定时采用旧默认 `zh-CN`。[语言设置操作](docs/USER_GUIDE.zh-CN.md#选择实例语言)。

## 四种访问模式

| 模式 | 浏览 | 维护 |
| --- | --- | --- |
| `open_edit` | 免登录浏览已发布共享内容 | 匿名维护这些内容；可以不创建 Owner |
| `public_read` | 免登录浏览已发布共享内容 | Owner 登录后维护共享内容和自己的个人空间 |
| `private_single` | 需要 Owner 登录 | 单个 Owner 维护实例 |
| `private_multi` | 需要账号登录 | Member 维护各自个人空间；Owner 管理账号与共享内容 |

文档原件写入始终需要登录及对应的空间、目录权限；`open_edit` 不开放匿名服务器文件写入。

首次设置默认选择 `public_read`。自助注册独立配置，默认关闭，只能在多用户模式开启。Owner 不能访问其他人的个人空间。切换模式时，个人空间仍为私有，旧会话与旧令牌授权会撤销。

浏览器写入使用与会话绑定的 CSRF 校验。即使导航允许匿名维护，管理集成凭据和个人访问令牌仍需要账号。免账号初始化不会开放一个不受限制的匿名 MCP 或凭据管理接口。

## 数据源、组件与主题

产品模型为 **数据源 + 展示组件 + 布局与主题**。本地导航是权威业务数据；移除面板、切换预设或改变分类位置会保留已有链接与分类。

内置 **经典导航**（`builtin/dashboard`）和 **iOS 风格**（`builtin/ios`）两款整页主题。切换主题只替换主题 ID，保留页面的数据源、组件、位置、自定义内容和外观设置；应用布局预设则会明确替换草稿中的组件排列。每个导航与收藏组件可分别选择**卡片/目录**，再独立选择**跟随主题/图标与文字/简约文字/应用图标**。未填写 `linkAppearance` 时跟随主题，明确选择的样式在换主题后保持不变。

具有维护权限时，在首页通过**页面设置（更多）→ 调整布局**进入专用工作区。普通头部替换为编辑工具栏；左侧是**页面结构**与**添加组件**，中间是实时画布，右侧编辑所选页面、组件或页眉页脚槽位。编辑窗口较窄时侧栏改为抽屉。可以添加搜索、分类、收藏、导航、文档活动、GitHub Traffic、日程、天气、统计指标和服务状态。文档活动直接使用本地内置活动绑定；外部数据组件先绑定兼容来源。组件支持复制、隐藏、删除、调序和更换适用的来源。组件使用固定区域或 24 列网格；拖动、尺寸、适应内容和锁定只调整展示，不改变链接归属，缩窄浏览器也不会覆盖桌面坐标。

分类导航本身就是可编辑组件，可置顶、居左、居右、置底或隐藏，支持图文、纯图标、纯文字、树形/平铺、数量与折叠。搜索、分类和链接通过友好联动组关联。普通浏览中的折叠属于当前页面/组件的标签页偏好，编辑时整栏折叠只修改草稿默认值。

页眉页脚全部六个槽位，包括空槽位，都能直接在画布选中并在同一个属性面板编辑。文字、HTTP/HTTPS 链接与品牌可在左右居中之间移动。保存前会检查所有槽位，包括关闭区域，并定位到有问题的内容。**保存页面**通过版本校验统一提交完整草稿；**预览**、**恢复**与**取消**不会保存。预览恢复正常头部展示，账号与管理控件仍由 Home 维护。默认品牌位于页脚右侧，可以移动或移除。

后台仍保留表单式页面编辑，可填写精确位置，并在 2560 × 1440、1920 × 1080、1600 × 900、2560 × 1080 下**预览首页**。两种预览均使用已授权来源投影，不触发上游同步，也不伪造缺失数据。[首页编辑、预览与页面内容操作](docs/USER_GUIDE.zh-CN.md#5-配置首页)。

链接、分类分页限制实际挂载行数，但浏览器仍持有当前授权快照，不属于后端分页。首页浏览工具按钮是临时状态，星标与明确的页面保存分别持久化对应数据。[保存范围说明](docs/USER_GUIDE.zh-CN.md#哪些操作会保存)。

组件与来源迭代增加了[模板导入、日程/天气与外部数据契约](docs/COMPONENTS.md)。模板配置已安装的渲染器；不会执行外部网页或安装远程 JavaScript。日程、天气、指标和状态只保留有界的最新快照，没有启用定时来源时调度器不周期唤醒。中英文初始化内容分别维护网站清单，初始化按已保存实例语言自动匹配内容包。

**页面设置（更多）→ 调整布局 → 添加组件 → 预置仪表板**提供个人概览、服务运行、数据统计三套布局。为需要的组件选择兼容来源，也可以明确跳过组件。应用预置会替换尚未保存的组件布局，保留当前主题、页眉页脚和有效的导航来源，再由**保存页面**持久化。预置本身不启动采集，也不填入演示数值。[预置布局与接入说明](docs/DASHBOARDS.md) · [版本化数据样例](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/examples/dashboard-data/README.md)。

扩展契约区分两类：接收指定数据格式的面板渲染器、组合多种数据的整页主题。第三方主题包安装、知识库连接器和通用实时适配器属于后续工作。后台与登录页由宿主提供。

### 图标库与网页图标

链接和分类共用可搜索图标选择器，提供 120 个内置 Lucide 图标，按常用、AI、开发、服务器、办公学习、影音设计、生活服务和资讯社区 8 组浏览；支持中文、英文以及 NAS、Docker、AI 等别名搜索，显示图标名称，每页 24 个。也可导入带版本的 JSON 图标库，或导入单张 PNG、JPEG、受支持的静态 SVG。图标库属于当前空间，保留来源和许可信息；如果删除会移除已保存内容所用图标的最后一份副本，服务端会拒绝删除。

**站点设置 → 自动获取网页图标**默认开启。新建链接和导入浏览器书签默认使用自动模式，先保存书签，再由有界后台队列获取网站图标。手动选图会切换为手动模式；升级前的旧图标和离线预置图标保留原样。关闭开关会停止自动任务并保留已保存图片，链接表单仍可点击**获取网站图标**主动获取。

访问者读取 Home 自己提供、经过空间权限校验的图片；浏览器通过 ETag 重新验证后复用图片内容。打开首页不会触发网站请求或第三方 favicon 代理，空队列没有定时扫描。Home 支持获取服务端可达的内网和自定义 HTTP/HTTPS 端口图标；需要登录或格式不受支持时仍可导入本地图标。导入/删除图标库、主动获取网站图标会立即写入空间图标库/缓存；链接或分类的手动选图随表单保存。[图标操作与限制](docs/USER_GUIDE.zh-CN.md#选择或导入图标) · [图标存储、接口与抓取规则](docs/ICONS.md)。

### 网络设置与内外网入口

后台“网络设置”提供默认开启的浏览器自动选路，以及默认直连的服务端代理。书签可明确配置内网／外网入口；点击时优先选择预算内有响应的内网地址，浏览器无法检测时回退到外网或主入口。普通附加链接不参与探测，首页闲置时不扫描。

Owner 可指定 HTTP、HTTPS 或 SOCKS5 服务端代理，凭证加密保存且不回显。代理用于图标、组件模板、日程、天气和外部数据获取；书签打开仍遵循访问者的网络。网页组件导入支持发现并选择多个兼容模板、预览和绑定数据源。[网络配置、协议与限制](docs/NETWORK.md)。

### 外部写入与 MCP

从 0.0.9 起，MCP 在省略 `spaceId` 时使用每次调用重新认证的 PAT 所绑定的空间。例如用 `{}` 调用 `documents_list`；只读筛选可省略 `input`，必需 ID 和写入参数仍需提供。没有默认写入目录时，用 `document_sources_list {}` 查找 `canWrite:true` 的授权目标；需要空间名称或 ID 时用 `space_current {}`。文档读取仍要求 `documents:read`，写入还要求 `documents:write`。

更新正在运行的 Home 后，在 Gate 或所用 MCP 网关重新发现工具定义，将新增工具发布给预期调用方，再刷新客户端定义。工具缺失时，比较已认证 Home 的 `tools/list` 与同一连接的网关目录，按[升级与发现检查](docs/INTEGRATIONS.md#mcp-transport)定位；网关发布本身不会更新 Home 服务。

外部客户端使用限制范围的个人访问令牌。`external-push` 数据源接收经过校验的导航、日程、天气、指标或状态完整快照，同时要求请求 ID，以及预期版本或递增序号。同一请求可幂等重放；冲突或过期更新会被拒绝。外部快照不会覆盖本地导航。

MCP 位于 **`/mcp`**，采用 Streamable HTTP，复用 HTTP API 的业务逻辑与授权。工具覆盖已授权的导航、书签、页面、数据源与同步。令牌范围、请求格式和客户端示例见 [API 说明](docs/API.md)与[集成指南](docs/INTEGRATIONS.md)。

### GitHub Traffic

GitHub Traffic 数据源支持定时采集和排队执行的手动刷新。首次完整成功采集会建立不可覆盖的仓库基线；本地持续保存 UTC 每日观测，超出 GitHub 滚动窗口后仍保留历史。缺失日期保持缺失，独立访客数量使用 GitHub 的统计口径。

在后台配置仓库与具有相应权限的 GitHub 令牌。Git 仓库 SSH 授权不等于 Traffic REST API 授权。Home 不自带真实仓库基线。令牌在服务端加密保存，不会发送给首页组件。上游失败时仍可读取已缓存数据，并分别显示新鲜度与错误状态。

## 验证与维护

以下命令在源码仓库中执行；发行包的运行检查见使用手册。

```bash
python3 scripts/check_repository.py
cd server
go test ./...
```

HTTP 验收使用新建的可丢弃实例，并执行真实进程重启，脚本会拒绝已初始化数据库与非回环目标。Go provider 测试通过 `LINGSHU_TEST_POSTGRES_URL`、`LINGSHU_TEST_INTEGRATIONS_POSTGRES_URL`、`LINGSHU_TEST_ICONS_POSTGRES_URL`、`LINGSHU_TEST_COMPONENTS_POSTGRES_URL`、`LINGSHU_TEST_COMPONENT_MIGRATION_POSTGRES_URL`、`LINGSHU_TEST_NAVIGATION_POSTGRES_URL`、`LINGSHU_TEST_DOCUMENT_POSTGRES_URL`、`LINGSHU_TEST_BOOKMARK_CONTEXT_POSTGRES_URL` 和 `LINGSHU_TEST_STORAGE_POSTGRES_URL` 使用九个不同的全新 PostgreSQL 数据库；分别隔离组件、导航、文档、书签说明和存储／资料等测试组，008／009 迁移的保留与失败回滚，以及 010 会话迁移用例分别覆盖两种数据库。语言与 007 迁移用例使用图标测试库中的隔离 schema。HTTP 验收另用自己的数据库。变量未设置而跳过测试不代表对应 provider 已验证。详见[测试步骤与覆盖范围](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/tests/README.md)和[数据库隔离要求](docs/STORAGE.md#provider-validation)。

每个变更集维护 CHANGELOG 与相关公开文档。**每次发布必须同时更新 `README.md`、`README.zh-CN.md` 和对应版本的 `CHANGELOG.md`**，核对当前版本、下载与源码链接、镜像固定标签、用户可见变化和升级要求。发布检查核对两份 README 与版本说明相对上一发行版的更新，GitHub Release 使用同一版本记录生成说明。`VERSION` 是唯一手工维护的产品版本来源，构建产物和发布标签均从它派生。更新说明来自对应日期版本节，自动发布需要先通过应用验证。创建或推送标签是独立的发布动作。

内部设计文档与视觉探索资料排除在 Git、Docker 上下文、前端资源和发布包之外。公开接口与部署说明维护在 `docs/` 中。

Tailwind 类名扫描明确限制在 `web/src`，构建输出目录、public 资源和私有文档不会影响生成样式。源码文件数量、产物一致性与浏览器耗时只适用于 [tests/README.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/tests/README.md) 和 [PERFORMANCE.md](docs/PERFORMANCE.md) 记录的那次运行，不作为持续性能承诺。

### 历史验证记录

以下段落描述前一轮编辑器和图标开发迭代。0.4.0 的实际验证范围以该版本的验收记录为准。

前一轮可视化编辑器已通过中英文各八组真实浏览器流程，包括主动保存、整页重载与修订校验后的恢复；图标导入、持久化、引用保护和非法图标包回滚也已在两种语言下验证。TypeScript 官网图标已实测获取成功并在再次请求时命中缓存；GitHub 获取在验收环境中仍出现超时。SQLite、独立 PostgreSQL 测试库和 Docker 运行检查均有该轮记录，实际范围见[验收记录](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/tests/README.md)。[性能报告](docs/PERFORMANCE.md)记录该开发版与其上一版的十二个独立桌面浏览器上下文对比。更早的界面检查作为历史证据保留。

## 文档

| 内容 | 入口 |
| --- | --- |
| English README | [README.md](README.md) |
| 中文使用手册 | [docs/USER_GUIDE.zh-CN.md](docs/USER_GUIDE.zh-CN.md) |
| English user guide | [docs/USER_GUIDE.md](docs/USER_GUIDE.md) |
| 性能方法与结果 | [docs/PERFORMANCE.md](docs/PERFORMANCE.md) |
| API 与页面配置 | [docs/API.md](docs/API.md) |
| Unraid 安装与升级 | [docs/UNRAID.zh-CN.md](docs/UNRAID.zh-CN.md) · [English](docs/UNRAID.md) |
| 存储、迁移与备份恢复 | [docs/STORAGE.md](docs/STORAGE.md) |
| 文档资料库与 Agent 使用说明 | [docs/DOCUMENT_LIBRARY.md](docs/DOCUMENT_LIBRARY.md) |
| 文档活动组件与 Agent 查询 | [docs/DOCUMENT_ACTIVITY.md](docs/DOCUMENT_ACTIVITY.md) |
| HTTPS 与存储传输边界 | [docs/TRANSPORT_SECURITY.md](docs/TRANSPORT_SECURITY.md) |
| 网络代理与书签内外网选路 | [docs/NETWORK.md](docs/NETWORK.md) |
| 预置仪表板与数据接入交接 | [docs/DASHBOARDS.md](docs/DASHBOARDS.md) |
| 数据源、推送、MCP、GitHub Traffic | [docs/INTEGRATIONS.md](docs/INTEGRATIONS.md) |
| 组件、日程/天气、模板导入与数据契约 | [docs/COMPONENTS.md](docs/COMPONENTS.md) |
| 图标库、格式与网页图标缓存 | [docs/ICONS.md](docs/ICONS.md) |
| 测试说明 | [tests/README.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/tests/README.md) |
| 变更记录 | [CHANGELOG.md](CHANGELOG.md) |
| 协作约束 | [AGENTS.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/AGENTS.md) |
| 内置图标来源 | [assets/icons/manifest.json](https://github.com/zhigege666/Lingshu-Home/blob/v0.4.0/assets/icons/manifest.json) |
| 版本与发布 | [docs/RELEASING.md](docs/RELEASING.md) |
| 第三方许可 | [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) |

## 许可证

Copyright 2026 zhigege666 and Lingshu-Home contributors.

原创代码与文档采用 [Apache License 2.0](LICENSE)，第三方组件与资产保留原始许可。代码许可证不授予项目名称或品牌标识的商标使用权。
