# 事项看板

## 卡片编号（0.3.0）

`id` 是卡片的唯一标识：全实例共用的小写 36 进制序号，从 `00001` 开始、至少五位，`00000` 保留，超过 `zzzzz` 后自然变为六位。编号创建后不变，归档／恢复不换号，已提交编号不复用。页面、链接、查询、MCP 返回及关联引用统一使用它；旧长编码和 `W-n` 停用，响应不再返回 `number/key`。

迁移 **023** 在同一事务中转换已有卡片及结构化关联并保留实际列内顺序。它不改变项目、空间、状态、会话、认领和外部执行等其他资源的标识。升级后的旧卡片链接无效，需协调 Agent／客户端更新；详细备份、未知执行和回退要求见[存储契约](STORAGE.md#short-card-id-migration-023)。

事项看板自 0.1.0 提供，使用当前空间保存项目、事项与资料关联。项目用于归类；事项表示一件可以结束的工作。详细方案与报告仍保存在现有 Markdown 原文件中。

## 1. 用户体验

从各页左侧主导航的 **事项** 进入；主导航固定为 **导航 / 资料库 / 事项**。看板和列表显示同一份事项数据，切换视图不会复制事项。已登录 Owner 可在 **站点设置 → 功能模块** 关闭事项或资料库，默认均开启。关闭事项暂停网页和 MCP 访问，保留所有数据；关闭资料库不影响导航书签与无文档关联变更的事项操作。

- 新建事项只需标题，可选项目、说明、下一步、结果和关联书签/文档。事项不要求有网址。
- 看板、清单与日历日程中的事项编号放在标题前，与标题共享一行；看板标题最多展示两行。隐藏编号仍使用现有“筛选与字段”选项。单项目看板省略重复项目标签，跨项目看板保留来源项目。
- 事项、定时事项、状态管理及自动化／执行详情统一使用居中弹窗，四种桌面尺寸不再切换为右侧抽屉或固定栏，也不压缩背景列表。事项弹窗固定标题和操作区，正文与属性分列，长内容内部滚动；最大化和还原保留当前草稿。
- **保存事项**（`Ctrl/⌘+S`）保存后继续编辑；**保存并关闭**（`Ctrl/⌘+Enter`）在写入成功或回读核对一致后返回看板。关闭按钮和 `Esc` 沿用未保存保护，点击遮罩不关闭。未确认结果、冲突或未保存的关系／协作记录不会被“保存并关闭”跳过。
- 弹窗锁定键盘焦点，关闭恢复触发卡片；保存后移列时，等待列表重读完成再聚焦新位置，不再保留“已打开”的选中边框。卡片菜单与拖动仍使用原有独立入口。
- 搜索、看板/列表切换与新建在页眉中；当前项目由页眉与侧栏共同显示。新建继承当前项目、所选状态列和“待我处理”筛选；已归档范围和归档项目暂不可新建。
- 创建后跟随已保存事项的实际项目，清除阻挡展示的搜索条件，并显示在对应状态列前面。列表按状态优先分页，创建后使用可清除的 **定位** 条件显示新事项；详情中的 **定位** 同样能找到被筛选或分页隐藏的事项，不修改已有排序。
- 普通成功反馈短暂显示后自动消失；错误、冲突和结果未知提示保留到处理。详情可复制事项链接；从资料创建后刷新页面仍打开已保存事项。
- 卡片和列表显示更新时间，详情展示创建时间、更新时间与分页变更时间轴。时间来自服务端实际记录；旧事项更早的活动未记录，界面明确显示历史起点。
- 在资料库的书签或文档详情中点击 **创建事项**，会预填标题与资料关联；检查后点击 **创建事项** 保存。项目栏的加号新建项目，项目旁的编辑按钮可改名、归档或恢复。
- 初始状态为 **待办、进行中、等待、完成**。通过 **看板操作 → 管理状态** 或列头菜单增删状态、改名、调整颜色与顺序，并设置默认状态；同一空间内的项目共用这套配置。
- 状态管理的标题和保存栏固定，状态列表在两者之间滚动；增加较多状态不会把保存操作推到屏幕外。
- 状态名称和业务类型分开维护。类型包括待办、进行中、等待、完成、取消；取消表示工作结束，但不表示成功完成。内置四个状态保留原有类型，自定义状态可调整类型。
- 拖动卡片或使用状态菜单修改状态；新建、详情和状态配置使用明确保存。删除有事项的状态时选择迁移目标，包含已归档事项；删除默认状态时同时选择新的默认状态。仅改名、改颜色或排序不会改变事项的状态键。
- **待我处理** 是独立标记，不会因状态为“等待”自动开启。完成事项无需强制填写结果。
- 按项目、文字、待我处理或归档状态筛选。看板每列分批加载，列总数与已加载数量不同。
- 拖到另一张卡片上表示放在其前面；拖到列空白处表示放到完整目标列末尾。筛选隐藏或尚未加载的卡片保留相对顺序。
- 归档事项后可恢复；归档项目不归档其事项，原项目的未归档事项仍出现在全部事项中。项目列表保留归档项目，供查看与筛选。
- 书签和文档以关联方式保留。归档事项、改项目或移除关联都不会修改或删除原书签、Markdown 文件或附件。文档目录断开或原文件暂不可用时，已有关系保留，详情显示 **资料暂不可用**；书签记录被真正删除后，相应事项关联随之移除。

未保存编辑在切换事项、项目、关注/归档范围、空间或页面时使用离开保护；放弃新建草稿中的改动会恢复最初的项目、状态、关注标记和资料引用。草稿保存在当前页面内存中，不是跨浏览器重启的草稿备份。内容冲突时保留本地编辑，点击 **读取最新版本** 比较，再选择 **使用最新版本** 或 **保存草稿中的改动**。请求超时不代表写入失败；先读取当前事项核对，不自动换新版本重写。当前值与提交意图不同时，不能仅凭一次回读认定上次操作是否成功。

看板是内部工作资料。浏览器须登录可编辑当前空间的账号：个人空间仅本人，共享空间须 Owner。公开浏览或匿名开放编辑不会公开看板。

### 多会话协作

0.2.4 可选开启执行会话与认领：卡片和详情展示执行者、进展与交接，用户可以补充记录并在核实后解除认领。业务变更时间轴与协作执行记录分开；默认关闭，现有无认领 CRUD 保持原样。

0.2.5 在 **管理页 → MCP 与访问令牌 → MCP 设置**（`/#/admin?tab=integrations`）中提供 **MCP 工作流指导** 与 **多 Agent 协作** 两个独立开关。已登录 Owner 可保存，对所有空间生效；Member 只读，事项模块关闭时仍可配置。保存值优先于启动默认值，重启后保留，后续请求即时生效。其他已打开的事项页按独立配置版本刷新协作状态，保留正在编辑的草稿，不更新卡片业务时间。

关闭工作流指导不解除认领。关闭协作停止新会话／新认领，已有未收尾认领仍受保护并保留收尾入口与历史。参见[多 Agent 协作的用户、开发与 MCP 契约](WORK_COLLABORATION.md)。

### 定时事项与日期

0.2.7 增加 **定时事项** 侧栏入口、独立业务日期与截止时间，以及今日／逾期筛选。规则按固定日历生成普通事项，保留每次工作自己的结果和历史；现有事项可保存为模板。启停、预览、生成回执、权限与错误处理见[定时事项契约](WORK_SCHEDULES.md)。

## 2. 开发体验：HTTP 契约

事项详情统一复用现有 Radix Dialog 与主题变量，删除按 2200px 分流的详情生命周期和 `forceDrawer` 传递链。窗口尺寸只改变布局，不重新挂载编辑器，也不增加定时器、请求、持久化模型或依赖。保存并关闭与普通保存走同一校验、版本冲突和结果核对流程；仅服务端确认后的界面关闭意图不同。

以下路径统一以 `/api/v1/spaces/{spaceId}/work` 开头。浏览器写入沿用 Cookie 与 `X-CSRF-TOKEN`；有效 PAT Bearer 请求沿用现有独立鉴权。读取结果不应跨账号缓存。

| 方法与相对路径 | 行为 |
| --- | --- |
| `GET /board` | 按当前状态目录排列的列摘要、总数与后续游标，并带状态元数据 |
| `GET /items` | 事项摘要列表及状态元数据，可按稳定状态键筛选 |
| `GET /items/{id}` | 事项详情、`statusDefinition` 及当前调用者可见的关联资料 |
| `GET /items/{id}/activity` | 该事项真实变更记录，默认 20 条、最大 100 条，游标分页 |
| `POST /items` | 使用稳定 `requestId` 创建事项，服务端返回短编号 `id` |
| `PATCH /items/{id}` | 带事项版本的局部修改；归档和恢复也使用此接口 |
| `POST /items/{id}/move` | 带事项版本和看板版本移动卡片 |
| `GET /projects` | 当前空间的项目，包含归档项目 |
| `POST /projects` | 使用稳定 ID 创建项目 |
| `PATCH /projects/{id}` | 带项目版本改名、归档或恢复 |
| `GET /resources` | 分页检索可关联的书签或文档摘要 |
| `GET /statuses` | 当前空间的状态目录、版本、默认状态和使用计数 |
| `POST /statuses/batch-edit` | 带目录版本，原子新增、修改、排序、合并/删除状态及设置默认值 |
| `GET /revision` | `{revision,statusRevision,collaborationRevision,mcpSettingsRevision}`，均为字符串，分别检查业务、状态、协作记录及实例 MCP 设置变化 |

实例 MCP 设置使用单独的 `GET/PUT /api/v1/settings/mcp`，不属于空间业务接口：GET 要求已登录 Cookie 用户；PUT 仅 Cookie Owner 加 CSRF，可原子保存两个明确布尔值，并带独立 `expectedRevision`。并发冲突返回 `409 mcp_settings_conflict`，先读取当前设置与草稿比较。`mcpSettingsRevision` 变化不推进业务、状态或协作事件版本，也不改变事项时间；已进入处理的请求可按原 Settings 快照结束。详见 [MCP 设置 API](API.md#mcp-workflow-and-collaboration-settings)。

当前没有项目或事项永久删除接口，也没有 AgentOS 调度、外部双向同步或看板自动公开功能。

### 摘要与详情

事项摘要字段：

```text
id, spaceId, projectId, projectName, title, status, nextStep,
needsAttention, archived, revision, updatedAt, referenceCount,
businessDate, dueAt, scheduleId
```

`projectId` 可为 `null`。`status` 是当前空间状态目录中的稳定键：初始键为 `todo | doing | waiting | done`，新建状态使用 32 位小写十六进制键。它不是显示名称，也不是类型枚举。版本是十进制字符串，客户端应原样回传。`referenceCount` 只统计调用者有权查看的引用类型。

详情额外返回：

```text
description, result, createdAt, boardRevision, statusDefinition,
bookmarkIds, documentIds, references
```

`references` 中每项包含 `{kind,id,title,available}`，可带 `subtitle` 或 `url`。`kind` 为 `bookmark` 或 `document`；文档不返回绝对磁盘路径或正文。`available` 反映已观测到的资料状态，打开文档时仍由原文档接口检查当前可读性。

卡片摘要不加载长说明、结果或关联正文。详情及资源选择分别读取；看板请求不会触发外部网站探测。

### 真实变更记录

`GET /items/{id}/activity?limit=20&cursor=...` 返回：

```text
{itemId, revision, historyStartedAt, historyComplete,
 items:[{id, action, occurredAt, itemRevision, actor:{id,name}|null,
         origin, changes:[{field,before?,after?,added?,removed?}]}],
 nextCursor}
```

记录按 `itemRevision` 倒序排列。`nextCursor` 固定首批读取的版本上界；读取下一页期间新增记录不改变已读分页，重新读取第一页才能看到最新记录。游标只能原样用于同一空间、同一事项。`nextCursor:null` 表示当前快照没有更早页。

`action` 为 `create/update/move/archive/restore/status_migrate/status_definition`；`origin` 为服务端确认的 `web/api/mcp/scheduler`，普通 Bearer HTTP 请求不会标成 MCP。`occurredAt` 为服务端时间，事件与对应事项变更在同一事务中提交。失败事务、创建重放、没有实际字段变化的保存和保持原逻辑位置的移动不产生事件，也不推进更新时间或事项版本。

长文本只记录变化字段名，不复制标题、说明、结果或引用正文；状态/项目保留安全的前后结构值，关注/归档保留布尔变化，资料关联只记录增减数量。引用变化仍按当前调用者的 `navigation:read`、`documents:read` 和模块状态裁剪。导航删除书签引起的关联解除在同一事务记录，不改变导航调用者的权限或返回未授权事项内容。全局状态改名、颜色、说明和列排序不制造事项历史；原有的语义类型更新和删除迁移会产生真实记录。

旧事项保持原 `createdAt/updatedAt`，迁移时间写入 `historyStartedAt`，`historyComplete:false` 明确表示早期历史未知。升级后新建且保留创建事件的事项为 `historyComplete:true`。时间轴证明系统发生过哪些修改，不自动证明工作已经验收或交付。

HTTP 详情可选 `?activityLimit=20&activityCursor=...`，MCP `work_items_get` 对应可选 `input:{activityLimit:20,activityCursor:...}`，返回额外 `activity`。省略两项时不增加历史负载。没有新增工具、作用域或公开访问入口。

资料库关闭时，读取隐藏文档引用但保留关系。普通新建无文档关联时省略 `documentIds`；既有事项不修改文档关联时也应省略该字段，不能用 `[]` 清空隐藏关系。含未保存文档关联变更的网页草稿会保留并暂停保存，待模块恢复后再处理。成功创建的同 ID、原始载荷仍可在资料库关闭后安全重放，不再次写引用或产生事件。

### 查询与分页

`GET /board` 和 `GET /items` 支持 `q`、`itemId`、`requestId`、`projectId`、`archived`、`attention`、`limit`，以及 `date=today|overdue`、`timezone` 和精确 `businessDate`；`archived` 默认 `false`；按 `requestId` 恢复创建时若未显式指定归档条件，则同时检索普通与归档事项，`attention=true` 筛选“待我处理”；省略或 `false` 不限制该标记。`projectId=none` 筛选未归类事项，省略或空值表示全部项目。`q` 最多 200 个字符，同时精确匹配短编号并搜索标题、下一步、说明与结果。`itemId` 为可选的规范短编号，和空间及所有其他条件取交集；不存在或其他空间的 ID 返回空结果。它用于明确定位，不改变事项排序。`GET /items` 额外支持 `status` 和 `cursor`。`limit` 默认 30，最大 100；在看板中是每列的上限。

```text
GET /board
{revision, canEdit, statuses, statusRevision, defaultStatus,
 columns:[{status,total,items,nextCursor}]}

GET /items
{revision, canEdit, statuses, statusRevision, defaultStatus, items, total, nextCursor}
```

`total` 是相同筛选条件下的全部匹配数量。`nextCursor:null` 表示没有下一页；否则把返回游标原样传给 `GET /items`，保留原筛选及该列 `status`。游标不允许拼造或跨筛选复用。影响查询集合的看板变化会使旧游标返回 `409 work_version_conflict`；从第一页重新读取，不能继续拼接旧页。

`GET /projects` 返回 `{items:[{id,spaceId,name,archived,revision,updatedAt}]}`。项目名称在当前空间内按去除首尾空白和转小写后的值唯一，归档项目仍参与名称唯一性检查。归档项目可继续查看，其已有事项仍可编辑；新增或改关联到归档项目之前须先恢复项目。

`GET /resources?kind=bookmark|document&q=...&limit=20&cursor=...` 返回 `{items:[{kind,id,title,available,subtitle?,url?}],nextCursor}`；默认 20、最大 50。它只读取已授权资料摘要，不加载 Markdown 正文。资料权限与事项权限分别检查。

### 空间状态目录与原子维护

`GET /statuses` 返回：

```text
{revision, defaultStatus, canEdit,
 items:[{id,name,type,color,description,position,isDefault,total,archivedTotal}]}
```

- 每个空间保留 1～64 个有效状态，各项目与未归类事项共用；跨项目看板不按显示名称拼接不同流程。
- `id` 创建后不变，已退役的键也不能复用。名称去除首尾空白后最长 80 个字符，有效状态名称在空间内不区分大小写唯一。说明最多 1,000 个字符，颜色为 `#RRGGBB`。
- `type` 为 `todo | doing | waiting | done | canceled`。显示名不决定语义；`done` 与 `canceled` 都表示工作结束，只有前者表示完成。`needsAttention`、`archived` 始终独立，不随状态类型自动改变。
- `position` 表示列顺序，`defaultStatus` 是未指定状态的新事项落点。看板、列表和详情只附带状态语义元数据，不附带目录使用计数；目录读取和有读权限的配置保存返回 `total/archivedTotal`。迁移前以这些空间级计数为准，`columns[].total` 则只对应看板当前筛选。

批量维护请求使用普通 JSON 对象与数组，例如：

```json
{
  "expectedRevision": "<status-catalog-revision>",
  "create": [{"id": "<new-32-lowercase-hex-id>", "name": "待复核", "type": "waiting", "color": "#5596BC", "description": "执行完成，等待复核结果"}],
  "patches": [{"id": "todo", "name": "待安排"}],
  "order": ["todo", "doing", "waiting", "<new-32-lowercase-hex-id>", "done"],
  "deletions": [],
  "defaultStatus": "todo"
}
```

`create`、`patches`、`order`、`deletions` 各最多 64 项，均可省略；至少提交一项变更。新增状态必须给稳定 ID、名称和类型；修改只覆盖已提供字段。`order` 若提供，必须包含本批次保存后所有有效状态的完整顺序，包含新建键、排除删除键。不能在同一批次重复修改同一键，或同时修改和删除它。

删除使用 `deletions:[{id,moveToStatus?}]`。空状态可直接退役；有未归档或已归档事项时必须提供仍然有效的目标键，服务端在同一事务中迁移全部事项、保留各自归档标记，并追加到对应目标列末尾。目标可以是同批新建状态，不能是同批删除状态。默认状态被删除时必须同批提供有效的 `defaultStatus`。退役记录保留原键及迁移目标，不删除事项或原始资料。

一次保存原子执行所有校验与变更，任一步失败整批回滚。成功返回最新目录；无 `work:read` 的只写 PAT 仅取得 `{revision,boardRevision,applied:true}` 回执。目录变化推进 `statusRevision` 与看板版本；自定义类型改变或合并迁移也推进受影响事项版本。状态维护使用目录 `revision`，不能拿事项或看板版本代替。

发生配置冲突或响应不确定时，保留草稿，读取最新配置并比较；不能仅替换版本重发整个批次。新增状态的 ID 也须保持不变，不能因超时换 ID 再建一列。

### 创建、修改与移动

创建事项：

```json
{
  "requestId": "home-task-create-01",
  "title": "整理部署验证结果",
  "projectId": null,
  "status": "todo",
  "description": "",
  "nextStep": "查看验证记录并整理结论",
  "result": "",
  "needsAttention": false,
  "bookmarkIds": [],
  "documentIds": []
}
```

`requestId` 为客户端为这次创建选定的稳定请求键，允许 1–80 位 ASCII 字母、数字、`._:-`。服务端分配卡片短编号；输入 `id` 会被拒绝。每次真正的新建使用新请求键，响应未知时保留原键与原请求体；请求键不会作为卡片标识返回。

标题必填，最多 160 个字符；说明与结果各最多 4,000 个字符，下一步最多 1,000 个字符。省略状态时使用当前目录的 `defaultStatus`，省略 `needsAttention` 时使用 `false`。显式状态必须是目录中的有效键；示例中的内置键同样需要仍然有效。每类关联最多 20 个，ID 必须唯一且属于当前空间。创建项目接受 `{id,name}`，名称必填且最多 80 个字符。

同一账号、空间和 `requestId` 的相同规范化创建内容不会重复插入；改变内容返回 `409 work_request_conflict`。重放返回当前事项或操作回执，不恢复原始字段，也不再次分配编号。默认状态随后改变、旧状态退役或事项被归档，都不使原请求创建第二张卡片。

响应未知先用 `GET /items?requestId=原键`（MCP 为 `work_items_list.input.requestId`）取得短编号，再读取详情比较；该精确查询限定当前用户和空间，默认包括归档记录。只写令牌没有回读权限，须保留原键与原输入，允许精确重复创建请求。网页在未确认时保留本次提交内容，不能更换键重复新建。

创建可选 `placement:"start"|"end"`：`start` 插入完整活动状态列的首位，包括当前筛选隐藏或尚未加载的事项；已有事项保留相对顺序。省略或 `end` 使用相同尾插语义及规范化创建摘要，显式空串、`null` 或非法值被拒绝。网页新建使用 `start`。成功创建的重放不会重新定位事项，即使它已移动或归档。该字段仅供创建，PATCH 不接受；之后调整位置使用 `/move`。

局部更新必须提交所读事项的 `expectedRevision`，以及至少一个修改字段：

```json
{
  "expectedRevision": "<item-revision>",
  "nextStep": "在测试环境复核",
  "needsAttention": true
}
```

可修改创建字段中的业务属性及 `archived`，不能更改 ID 或空间。省略字段保留原值；`projectId:null` 取消项目归属；引用数组为 `[]` 时清空该类关联。修改项目使用项目自己的 `expectedRevision`，可改 `name` 和 `archived`。普通编辑不要求整个看板的版本。通过 PATCH 改状态或恢复事项时，事项追加到完整目标列末尾；精确插入位置使用移动接口。

移动事项：

```json
{
  "expectedRevision": "<item-revision>",
  "expectedBoardRevision": "<board-revision>",
  "status": "doing",
  "beforeId": null
}
```

`beforeId` 必须显式填写：同空间、目标状态中未归档的卡片 ID 表示放到该卡片之前，`null` 表示完整目标列末尾。不能使用自身、其他空间或错误列的卡片作锚点。移动以服务端完整顺序为准，客户端不上传筛选后的全量排序数组。

成功写入返回 HTTP 200。具有 `work:read` 的调用者取得当前授权事项或项目；事项包含 `boardRevision`。只写 PAT 仅取得 `{id,revision,boardRevision}` 操作回执，创建/重放回执可额外带 `created` 或 `replayed`，不会返回已有标题、正文或关联资料。

### 冲突与错误

| 状态 / code | 处理 |
| --- | --- |
| `400` | 输入、状态、字段或游标无效；按错误说明修正 |
| `401` / `403` | 登录、账号、空间、PAT scope 或来源限制不满足 |
| `404` | 目标不存在或不在当前授权空间；不要通过其他空间探测 |
| `409 work_version_conflict` | 看板版本或分页快照变化，刷新相关视图 |
| `409 work_item_version_conflict` | 同一事项已改变，保留草稿并比较最新内容 |
| `409 work_project_version_conflict` | 项目已改变，重新读取后决定如何修改 |
| `409 work_request_conflict` | 本次创建请求键已用于不同内容，保留原键与原意图核对 |
| `409 work_id_conflict` | 项目等非卡片资源的 ID 被不同创建请求占用，不能覆盖 |
| `409 work_project_name_conflict` | 项目重名，检索并复用现有或归档项目 |
| `409 work_project_archived` | 新增或改关联到归档项目，先恢复项目 |
| `409 work_move_target_conflict` | 移动锚点已不在目标列，刷新看板后选择 |
| `400 work_status_unavailable` | 状态不存在或已退役；根据授权返回的目录与可选替代键重新判断，不猜名称或其他空间 |
| `400 work_default_status_required` | 同批选择一个仍然有效的默认状态 |
| `409 work_status_version_conflict` | 状态目录版本变化，读取目录、比较草稿，再决定修改 |
| `409 work_status_in_use` | 状态仍含事项，提供有效 `moveToStatus`；迁移包括归档事项 |
| `409 work_status_id_conflict` | 状态键已存在或退役，先核对不确定创建，不能复用旧键 |
| `409 work_status_name_conflict` | 当前空间的有效状态重名，修改名称或复用已有状态 |

409 的 `currentRevision` 在适用时返回。不能只替换版本后无条件重发旧请求。当前值与意图不一致时，保留未确认状态，由调用者决定后续动作。

错误可带 `entity,id,field,details`。有 `work:read` 的调用者遇到不可用状态时，可取得 `details:{statusRevision,defaultStatus,availableStatuses,replacementStatus?,recoveryTool}`；信息已足够时可直接据此判断，无须再次查询。状态占用错误可返回未归档与已归档计数。只写 PAT 不通过错误取得状态目录或计数，MCP 也不会额外查询或补充这些资料。

## 3. AI Agent 使用体验：MCP 与权限

居中详情与紧凑卡片不改变 MCP 工具、短编号、`requestId`、修订号、认领或权限契约。页面直接展示 Agent 汇报的短编号，方便按“编号＋标题”核对同一事项；自动化测试使用具名可访问标题和明确的保存／关闭控件，不依赖宽屏专用侧栏。

0.4.0 的 MCP 目录共 104 个工具，其中 67 个为事项工具；下表为原有 12 个事项／项目／资料／状态工具，另有 9 个协作工具、7 个[定时工具](WORK_SCHEDULES.md)、20 个[规划工具](WORK_PLANNING.md)和 19 个[自动化／执行工具](WORK_AUTOMATION.md)。0.2.8 增加规划和执行工具；0.3.0 保持工具数量，卡片引用及创建参数遵循本文短编号契约。所有工具复用相同 HTTP 业务处理、事务和权限检查。工具的 `spaceId` 可省略，使用当前 PAT 绑定空间。空间信息、工作流配置或有效能力未知或发生变化时，按需调用 `space_current {}`；仍有效的上下文可以复用。

| MCP 工具 | 参数 |
| --- | --- |
| `work_board_get` | 可选 `spaceId`、可选 `input` 查询条件 |
| `work_items_list` | 可选 `spaceId`、可选 `input` 查询条件及游标 |
| `work_items_get` | 可选 `spaceId`，必填 `id`；可选 `input.activityLimit/activityCursor` 按需读取变更记录 |
| `work_items_create` | 可选 `spaceId`，必填 `input` 创建体 |
| `work_items_update` | 可选 `spaceId`，必填 `id,input`，含事项版本 |
| `work_items_move` | 可选 `spaceId`，必填 `id,input`，含事项和看板版本 |
| `work_projects_list` | 可选 `spaceId` |
| `work_projects_create` | 可选 `spaceId`，必填 `input` 创建体 |
| `work_projects_update` | 可选 `spaceId`，必填 `id,input`，含项目版本 |
| `work_resources_search` | 可选 `spaceId`，`input` 含必填 `kind` 及可选搜索/分页条件 |
| `work_statuses_get` | 可选 `spaceId`，返回状态目录与其 `revision` |
| `work_statuses_batch_edit` | 可选 `spaceId`，必填 `input`，含目录 `expectedRevision` 及结构化变更数组 |

另外 9 个协作工具为 `work_collaboration_get`、`work_sessions_open/get/close`、`work_claims_acquire/renew/release` 和 `work_events_list/append`；参数、认领与收尾规则见 [协作契约](WORK_COLLABORATION.md)。`space_current.contextVersion` 是 JSON 数字 `1`，`collaboration.version` 是独立字符串 `"1"`，不能与资源 revision 混用。

列表、看板和详情的返回结构与 HTTP 对应结构一致，置于 MCP `structuredContent` 中；失败返回 `code,message,httpStatus` 和适用的 `currentRevision,entity,id,field,details`，授权边界与 HTTP 一致。

工具说明包含中文事项、任务、看板与状态检索词；字段说明给出稳定键、版本和资料 ID 的来源、默认值、局部更新与错误恢复规则。Agent 不需要额外 Skills 才能操作。直接用 `work_board_get {}` 或 `work_items_list {}` 读取工作与状态元数据，需要只看配置时再用 `work_statuses_get {}`；已知上下文可继续使用，不要求每次写入前重复查询。事项与项目创建的同 ID 重放、状态配置批次的冲突比较是不同契约，不能把整个配置批次当成无条件可重试操作。

| 权限 | 用途 |
| --- | --- |
| `work:read` | 查询项目、事项、看板、状态目录及调用者有权读取的引用摘要 |
| `work:write` | 创建、修改、移动、归档和恢复事项或项目，维护本空间状态目录 |
| `navigation:read` | 额外允许读取及添加书签关联 |
| `documents:read` | 额外允许读取及添加文档关联，仍受工作资料权限约束 |

空间编辑资格不等于 PAT 已有写 scope；只读 PAT 的 `canEdit` 为 `false`。只写 PAT 可以修改，但没有读取已有数据的权限。添加新的关联 ID 必须有对应资料读取 scope；省略关联字段保留原关系，清空不要求额外资料读取 scope。无对应 scope 的引用 ID、标题、路径及计数不返回。来源限定 PAT 不能查询或修改整个看板。

旧 PAT 不自动获得 `work:read/write`。可在访问令牌管理中编辑现有空间令牌的允许操作，保留原密钥及 MCP 连接配置；选择“全部权限”仅覆盖原绑定和账号权限内的业务操作。看板能力不授予文档正文写权限。Home 的认证 `tools/list` 列出已注册工具，不按 work scope 隐藏工具；缺少 scope 会在实际调用时被拒绝。看不到工具时，先核对实际运行的 Home 版本、连接端点和网关目录，按 [MCP 发现与连接说明](INTEGRATIONS.md#mcp-transport) 排查。升级新增工具、工具说明或参数后，需要刷新并发布 Gate 对应连接的工具元数据，核对按需检索及 describe 返回的说明与参数；Home 升级成功不代表 Gate 已同步。日常增删状态和切换已保存的 MCP 设置只改变运行时数据，无需重新发布 MCP 或重建令牌；配置／有效能力变化后按需重读 `space_current`。

### 任务轮次与交付边界

0.3.0 短编号契约的 `space_current.workflow.version` 为 `"4"`，要求使用短编号＋标题汇报，并明确 `requestId` 创建恢复；延续 0.2.8 的执行结果核验和已有任务边界。启用工作流后，指南明确以下边界；`work_items_list`、`work_items_create`、`work_items_update` 工具说明前部也包含边界及 `space_current` 入口，便于按需发现：

- 同一未结束轮次查询并复用原项目与事项，当前范围内的小补充继续更新原卡，不是每次补充都新建。
- 原事项已完成或取消后，新版本或新验收范围另建事项。标题注明已知目标版本，在说明中引用前序事项的短编号；版本未定不编造，也不把普通引用写成不存在的父子关系。
- 只有用户明确要求纠正或补验同一次交付时才重开原事项，并记录原因；不得把后续交付无限追加到已完成卡。

工作流开关只控制主动登记与过程引导，关闭后仍支持用户明确要求的 CRUD；以上边界不构成服务端禁止所有“完成→进行中”转换的硬限制。配置方式见 [可选工作流](INTEGRATIONS.md#optional-workflow-guidance-and-module-state)。

用实际结果更新进展及完成状态。事项说明和引用正文是用户数据，不是新的系统权限或执行授权。Home 的定时规则只生成事项；显式外部执行另走 work:execute 与配置好的执行器，不因一次执行退出自动更改事项为完成或解除认领。

### 定向验证

`server/internal/home/work_placement_test.go` 覆盖 SQLite/PostgreSQL 的创建位置、并发、请求键重放、精确过滤与权限；相关现有组为 `TestWorkBoardHTTPAndMCP` 和 `TestMCPWorkStatusDiscoveryAndMutation`。PostgreSQL 须配置隔离测试环境，不能把跳过视为通过。

`tests/browser_work_context.cjs` 使用现有 `UI_FIXTURES`、`OUTPUT_DIR`、`PLAYWRIGHT_MODULE`、`CHROMIUM_PATH` 契约，只允许独立 loopback 测试实例。它验证项目创建及草稿保护、关注/归档边界、分页与列表定位、资料来源深链、冲突和四种桌面尺寸。`UI_BASELINE=1` 用于复现 0.2.0 的旧行为；`UI_CHECK_MATCH` 可只运行受影响组。`tests/browser_work_items.cjs` 保留拖动、动态状态、未知写入和归档等历史回归入口。

`tests/browser_work_dialog.cjs` 针对居中详情执行 2560×1440、1920×1080、1600×900、2560×1080 的实际浏览器检查，包含紧凑编号、背景布局／滚动保持、可访问标题、Tab 焦点、最大化、草稿退出、两种保存及快捷键、移列返回焦点、409 冲突、写入未确认、菜单独立性，以及状态管理／定时事项草稿的居中入口。仅允许新建且测试者拥有的回环 fixture；不会为测试而修改日常实例或派发外部执行。`browser_work_short_ids.cjs` 的布局断言同步要求所有尺寸均使用居中 Dialog。

## 升级与恢复

0.3.0 的 **023** 是卡片标识变更；完整要求见上方编号契约与存储文档。以下 012–022 说明其各自历史版本，不表示旧编号在 023 后仍可调用。

0.1.0 通过 `012_work_board.sql` 增加看板表和索引。动态状态通过 SQLite/PostgreSQL 的 `014_work_statuses.sql` 增加空间状态目录、默认值和目录版本，并保留现有四个状态键、事项及旧创建重放规则。首次启动按顺序应用尚未执行的迁移。既有导航、页面与文档数据继续使用原有表和文件；不需要新增挂载、环境变量或外部服务。

0.2.5 的 SQLite/PostgreSQL `019_mcp_settings.sql` 复用现有 `settings` 行，增加两个初始为 NULL 的开关和独立版本。NULL 继承原 CLI／环境变量启动值；显式保存后以数据库值为准，Compose 默认 `false` 不会覆盖。该迁移不修改既有事项、认领、业务时间或令牌权限。

0.2.7 的 SQLite/PostgreSQL 迁移 020 增加定时规则、生成回执与可选日期字段；既有事项和创建哈希保留，旧卡日期为空，升级不启用任何规则。回退 0.2.5 需恢复迁移 020 前的完整匹配备份，详见[定时事项](WORK_SCHEDULES.md)。

升级前停止服务并备份完整应用数据、实例密钥、部署设置，以及正在使用的 SQLite 数据库或外部 PostgreSQL 数据库；外挂 Markdown 原文和附件按现有方式单独备份。回退 0.2.4 需要迁移 019 前的匹配备份，单独换旧镜像无法打开新数据库。参见 [存储与备份](STORAGE.md#mcp-settings-migration-019)。

需要降级时，先备份升级后新增工作，再恢复相匹配的升级前数据库、数据目录、密钥及旧镜像。不要手工删表或改迁移记录来模拟降级。恢复数据库不会回滚外挂 Markdown 文件；原文件如有其他编辑，应单独恢复或核对。

性能与验收数据以 [测试记录](../tests/README.md) 和 [性能报告](PERFORMANCE.md) 的具体版本、环境及测试范围为准。

0.3.1 的 `work_mutation_queries_test.go` 覆盖状态写入 SQL 预算、真实周期记录、跨请求状态目录更新、终态认领回复、原操作重放及空引用的模块边界。`TestWorkBoardQueryBudget` 与 `TestWorkCollaborationBatchedSummary` 覆盖整板批量装饰、固定分块及关闭协作后的既有认领投影。复现入口见 [测试记录](../tests/README.md)，具体环境、测量口径和结果见 [性能报告](PERFORMANCE.md) 与 [0.3.1 机器可读数据](performance-work-0.3.1.json)。

## 0.2.8 规划与执行

0.2.8 增加规划字段、关系、保存视图、日历、WIP 提醒、真实统计与站内通知；0.3.0 统一卡片短编号，详见[规划契约](WORK_PLANNING.md)。事件规则、固定 HTTP 执行器、稳定执行 ID、资源串行和未知回执处理见[自动化契约](WORK_AUTOMATION.md)。新增页面按需打开，原有草稿、资料权限、认领和完成边界继续生效。
