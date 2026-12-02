# 怎么体现 Kiro:讨论记录

状态(2026-11-08 更新):**已实施。** 这份文件是当时的讨论记录。现在的做法和用法见 `docs/KIRO_LINK.md`,规格在 `.kiro/specs/specter-scope/`。

已做:A 层(`.kiro` 里的回溯 spec、steering、hooks)、B 层的 1(Kiro 额度专页)、2(Kiro hooks 通过文件驱动角色,已在真实窗口里验证出现 KIRO WORKING)、3(MCP `specter_status`,自测通过)。
没做完:在用户自己的 `.kiro/settings/mcp.json` 里加上 MCP 配置(代理无权写入);把仓库放到 GitHub 并写最终提交说明。

## 1. 评审看什么

来自 2025 届 Kiroween 的公开页面(2026 届细则请到规则页再确认):

- 作品按"潜在价值、Kiro 的实现、创意"评分。
  [Kiroween 页面](https://kiroween-2025.devpost.com/)
- 必须交一份说明 Kiro 用法的文字,评审靠它判断 Kiro 在开发中是否真的起了作用。
  [Decoding Kiroween](https://dev.to/brian_mk/decoding-kiroween-4nm)
- Costume Contest 看重打磨过的、令人难忘的界面。
- 官方介绍点名的 Kiro 能力:specs、agent hooks、steering、MCP。
  [This is Kiroween](https://kiro.dev/blog/kiroween-2025/)
- 其他活动的规则里写明:`.kiro/` 目录(specs、steering、agents、hooks)是评委评估 Kiro 用法的证据,提交前要确认没被默认排除。

## 2. 现状差距(2026-11-07 查到的)

- 项目目录不是 git 仓库,没有 LICENSE,没有根目录 README。
- `.kiro/` 里只有 context-mode 的 hooks 和 steering,是我为工具链配的,与产品无关。
- **没有 `.kiro/specs/`。** 到目前为止项目主要是对话式开发。

## 3. 诚实原则

不能把现有代码包装成"先写 spec 后开发"。可信的做法:

- 对已完成部分写"回溯 spec",并在说明里明说它是回溯写的。
- 对**新功能**走真实的 spec 流程(需求、设计、任务,再实现)。
- 如实写测试抓到过的缺陷。例如:`?skin=__proto__` 能骗过皮肤检查(自测抓到);盾条在实时模式下无故掉血(阈值没跟着改)。

## 4. 两层方案

### A. 开发过程的证据(评审看 `.kiro`)

- `.kiro/specs/specter-scope/`:requirements(EARS 写法)、design、tasks。内容:7 个状态与迁移规则、盾条、只读与隐私红线、各档视图、皮肤、反应系统。
- `.kiro/steering/`:
  - product:只读、不显示金额、不弹窗、字段白名单。
  - tech:单文件页面、颜色只能在调色块里、测试命令。
  - skins:新增皮肤要提供的五个部件、配色规则、对比度要求。
- 项目自己的 hooks:保存页面时跑自测;保存 Go 文件时跑 `go test`。
- 属性测试:状态机、盾条、字段白名单。做法:把页面里的纯函数用 `vm` 载入 Node,配 fast-check。
- 说明文字:写清楚 spec 在哪里发现了问题、hooks 替我省了什么。

### B. 产品本身用上 Kiro(最有辨识度)

1. **Kiro 额度做成专页。** 数据里已经有 `kiro` provider。点击切换时有一页专门显示 Kiro 用量和上限。
2. **Kiro hooks 驱动角色。** 写一个 Kiro hook,把"agent 完成一轮""spec 任务完成""工具调用被拒"这些事件追加到本地事件文件,监视器**只读地跟随**这个文件。不开端口,不扩大攻击面。角色反应:任务完成庆祝,被拒时猫炸毛。
3. **MCP(第二阶段,可选)。** 做一个只读的 `specter_status` 工具,让 Kiro 能问"网关现在健康吗、额度还剩多少"。配合 steering 写"额度低于 15% 时先问用户再做大改动"。
4. **品牌。** 不使用 Kiro 的 logo(商标)。"附身的幽灵态"可以在文案里致敬。

## 5. 约束提醒

- `.kiro/settings/` 下的文件(含 `mcp.json`)我无法写,要用户自己改。
- 事件文件只用 loopback 之外零暴露的方式(文件),不要加监听端口。
- 事件内容只保留类型和时间,不记录提示词、回答、路径。

## 6. 建议顺序(等恢复这件事时)

1. 搭 `.kiro`:steering、项目 hooks、回溯 spec。
2. 给"Kiro 联动"写真实 spec,再实现 B 的第 2 点。
3. Kiro 额度专页。
4. 时间够再做 MCP。
5. 补 git 仓库、LICENSE、README,写 Kiro 用法说明。
