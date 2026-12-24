---
name: robin
description: Track projects in Robin - milestones, requirements and their evidence, plan items and proposals. Read this before writing anything.
---

# 知更使用规范

知更记录项目走到哪一步：里程碑、要达成的要求、计划条目和提议。这份说明讲的是怎么写才不违规：该写什么、什么时候写、标完成要附什么、出错了怎么办。第一次写之前读一遍。

先用 `robin_list_projects` 拿到项目：返回里每一项的 `items[].project.id` 是项目标识，其余工具把它作为 `projectId` 传入。看现状用 `robin_get_project` 和 `robin_get_board`。新建项目、修改项目名称与简介，请到知更网页里做。

## 1. 里程碑怎么排

- 可以预先规划多条 planned，同时最多一条 active。没有 active 时任一 planned 都可以启动，不按 seq 先后。关闭后不会自动启动下一条，要用 `robin_transition_milestone` 显式启动。
- seq 是路线上的显示位置，也决定转交只能指向更后的里程碑；它不决定谁能先启动。
- 暂时不做的 planned 用 `robin_transition_milestone` 的 `to=suspended` 挂起并写 `reason`。挂起的不能启动，不挡其它里程碑；恢复用 `to=planned` 并写原因。
- **放弃（`to=abandoned`）之后不能恢复**，要重来只能新建里程碑。放弃之前先问用户，用户同意了再做。
- 关闭、重开、放弃都走 `robin_transition_milestone`，关闭受证据门约束（见第 5 节）。

## 2. 版本与层级

- 名称以版本号开头，如「M0.10.0 · 标题」「v0.26 · 标题」。
- 要求放在 y 版本（如 0.9）；z 修复版（如 0.9.1）作为子里程碑只记投产；新需求进下一个 y，不把要求搬来搬去。
- X.Y.0 只能挂在不带第三段的 X.Y 下；X.Y.Z（Z>0）只能挂在前两段相同的 X.Y 或 X.Y.0 下；两段 X.Y 只能在根层；同一层版本号不能重复（放弃的不算）。
- 确需延期才写转交：整体目标用 `robin_update_milestone` 的 `goalHandoff`，单条要求用 `robin_update_criterion` 的 `handoff`，目标、原因、证据都要齐。转交项仍算未达成。

## 3. 按批划分

- 一批可以并行的分路划为一个里程碑，这批合入发布线即可关闭。
- 发布单独成一个里程碑，要求只写「按发布流程投产成功，发布回执入档」。合入不等于投产。
- 单个里程碑的要求不超过 32 条，超出时拆成多批，不要把几条揉成一条凑数。
- 批次与发布里程碑作为 y 的子里程碑，用 z 号命名，不复制 y 的要求。

## 4. 要求怎么写

- 要求平铺编号（C1、C2……），不做父子。
- 只写智能体能自行核实的事实：测试、CI、合入发布线、按发布流程投产成功并附回执。需要人亲自试用的内容、投产后的读回与观察、用户验收，交给巡枝，不写进知更，也不引用验收结论来卡关闭。
- 一条要求只写一件可核实的事，对应一条证据。缩小范围时改原条目，不新增一条合并的。
- 里程碑起草后改要求一律逐条改：`robin_add_criterion`、`robin_update_criterion`、`robin_remove_criterion`，都带 `expectedVersion`。`robin_update_milestone` 不接受整张要求表。调整要求的顺序请到知更网页里做。
- 已确认的要求改文字要带 `resetConfirmation=true`，之后重新确认；已转交的要带 `clearHandoff=true`。
- 计划条目用 `robin_draft_plan_item`，必须写出处 `origin`，有前置就写 `dependsOn`。验收标准要能被验证：「首屏 1 秒内可交互」可以，「优化性能」不行。

## 5. 标完成必须逐条附证据

- **把要求标成达成用 `robin_confirm_criterion`，每次一条，必须附证据 `evidenceRef`。这是唯一入口。**
- 计划条目：`robin_start_plan_item` 开工，每满足一条验收标准就用 `robin_submit_acceptance_evidence` 提交一次，最后一条补齐时条目随之完成。没有验收标准的条目无法完成。
- 关闭里程碑：`robin_transition_milestone` `to=closed`。缺证据时返回 `evidence_required` 并列出缺哪几条。
- 证据是可回查的引用（PR 链接、CI 运行、测试输出位置、文档与版本号），只放引用不放正文。
- 同一条、同一个引用重复提交是安全的；换一个引用视为更正。

## 6. 什么时候写

行动推进时当轮更新，不要事后补：开工就 `robin_start_plan_item`；PR 合入、CI 通过、发布回执到手就提交证据；要求所需事实齐了就确认。改已有记录时先读后写，带上 `expectedVersion`。

浏览里程碑用 `robin_list_milestones`（默认只回摘要），要看要求正文再用 `robin_get_milestone` 取单个。

## 7. 提议

- 待办、缺陷和建议用 `robin_create_proposal` 提交，进入待裁决队列。提交成功不等于已经排进计划。
- `robin_list_proposals` 查看；`robin_accept_proposal` 收下排进里程碑，`robin_reject_proposal` 驳回（必须写原因）。并入已有条目请到知更网页里做。
- 收不收是用户的决定：先问用户，没有答复不等于同意。

## 8. 出错了怎么办

| 错误 | 含义 | 下一步 |
|---|---|---|
| `conflict`（带 `currentVersion`） | 版本过期 | 重读后再决定，不要覆盖别人的修改 |
| `evidence_required`（带 `missing`） | 缺证据 | 逐条补证据 |
| `criterion_needs_agent_closable` | 要求依赖人的判断 | 改成可自行核实的事实，或交巡枝 |
| `criterion_belongs_to_flicker` | 超出开发范围 | 改成开发事实，或交巡枝 |
| `criterion_exists` | 同编号已存在且正文不同 | 改用 `robin_update_criterion` 或换编号 |
| `criterion_not_found`（带 `order`） | 没有这个编号 | 对照现有编号改正 |
| `criterion_confirmed` / `criterion_handed_off` | 条目受保护 | 见第 4 节 |
| `milestone_closed` | 已关闭或已放弃 | 已关闭的先重开；已放弃的只能新建 |
| `milestone_suspended` | 已挂起 | 先恢复到 planned |
| `criteria_limit` | 超过 32 条 | 拆成多批 |
| `milestone_name_version_required` 等命名错误 | 名称或层级不合规 | 按第 2 节改 |
| `invalid_params` | 状态不对、编号不存在、未开工等 | 按提示修正 |
| `out_of_scope` / `forbidden` | 当前账号无权 | 如实告诉用户，不要绕过；这不表示对象不存在 |

合并、发布、生产操作、凭据和破坏性操作，任何情况下都停下来等用户确认。知更只记指针与证据引用，不存凭据。
