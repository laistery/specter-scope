# 在 Kiro IDE 接入 CTX / RTK / CodeGraph

> 给 Kiro 的自执行说明。按顺序做，每步都有"通过判据"。**没打印判据行 = 该步没完成。**

适用：Windows + Kiro **IDE**（不是 CLI）。工作区 = 本文所在目录。

---

## 0. 前置检查（先跑，不改任何东西）

```powershell
where node; node -v
where context-mode
where codegraph
where rtk
```

通过判据：三个 `where` 都有输出，`node -v` >= 20。

任一缺失就**停下**，把缺的告诉我，不要自己 `npm i -g` 装（版本会飘，见 §5）。

---

## 1. 钉版本（必须先做，否则后面全部无法归因）

```powershell
context-mode doctor
node -p "require('C:/Users/<你>/AppData/Roaming/npm/node_modules/context-mode/package.json').version"
npm view context-mode version
```

三个数字**必须一致**。不一致就先：

```powershell
context-mode upgrade
```

通过判据：把三行版本号打出来贴给我。

---

## 2. MCP：接 CodeGraph 和 CTX

新建/合并 `.kiro/settings/mcp.json`（工作区级，优先于 `~/.kiro/settings/mcp.json`）：

```json
{
  "mcpServers": {
    "context-mode": { "command": "context-mode" },
    "codegraph": { "command": "codegraph", "args": ["serve", "--mcp"] }
  }
}
```

**通过判据**：重启 Kiro 后，MCP 面板里两个 server 都是 running，且能列出工具
（CTX 至少 8 个 `ctx_*`；CodeGraph 至少 `codegraph_explore` / `codegraph_node`）。

**注意**：CodeGraph 是**按仓库**工作的。本项目要先跑一次：

```powershell
codegraph init .
codegraph status .
```

`status` 必须显示索引存在且符号数 > 0，否则 `codegraph_explore` 会永远查不到东西。

---

## 3. CTX 的规则与 hooks

### 3.1 规则（steering）

复制 `node_modules/context-mode/configs/kiro/KIRO.md` 到：

```
.kiro/steering/context-mode.md
```

不要改写内容，原样拷。这份文件定义了"什么必须走沙箱、什么被禁止"。

### 3.2 hooks

新建 `.kiro/hooks/context-mode.json`（Kiro 的 v1 schema）：

```json
{
  "version": "v1",
  "hooks": [
    {
      "name": "ctx-pre",
      "trigger": "PreToolUse",
      "matcher": "execute_bash|fs_read|@mcp",
      "action": { "type": "command", "command": "context-mode hook kiro pretooluse" }
    },
    {
      "name": "ctx-post",
      "trigger": "PostToolUse",
      "matcher": "*",
      "action": { "type": "command", "command": "context-mode hook kiro posttooluse" }
    }
  ]
}
```

**若判断 hook 没触发**（最常见原因：hook 子进程用 Git Bash 启动，找不到 `context-mode.CMD`），把 command 换成绝对路径形式：

```json
"command": "\"C:/Program Files/nodejs/node.EXE\" \"C:/Users/<你>/AppData/Roaming/npm/node_modules/context-mode/cli.bundle.mjs\" hook kiro pretooluse"
```

**通过判据**：故意让工具产生 5 MB 输出（见 §6 的负向用例），上下文里**不应**出现原文。

---

## 4. RTK：Kiro 没有原生 hook，只能二选一

先确认事实：

```powershell
rtk hook --help
```

当前 `rtk hook` 只有 claude / codex / gemini / cursor / copilot / droid / antigravity / vibe / opencode / trae，**没有 kiro**。
而 Kiro 的命令型 hook 只有两种语义：exit 0 的 stdout 进上下文；非 0 则报错并**阻塞**该工具调用。**没有"改写工具入参"的通道。**

因此二选一：

### 方案 A（推荐先用）：规则驱动

在 `.kiro/steering/token-discipline.md` 写：

```markdown
## Shell 命令纪律
- 任何 shell 命令，先 `rtk rewrite "<原命令>"`，再执行它打印的命令。
- 退出码 0 或 3 且 stdout 非空 = 有效改写，执行它。
- 退出码 1 = 无改写，原样执行原命令。
- 退出码 2 = 拒绝，不要执行。
- 禁止 `CMD=$(rtk rewrite ...) || exit 0` 这种写法（会把 exit 3 的有效改写丢掉）。
```

### 方案 B（更强但更吵）：拦截式

PreToolUse hook 对 `grep|cat|ls` 直接 `exit 1`，stderr 提示改用 `rtk rg` / `rtk read`。
缺点：每次都要模型重试一遍，多一轮对话。**先不要上，等方案 A 稳定再说。**

**通过判据**：`rtk rewrite "git status"` 能返回改写命令（exit 0 或 3）。

---

## 5. 已知坑（都是实机验证过的）

1. **版本三方不一致**：`ctx_doctor` 报 2.1.4，包内 `package.json` 写 1.0.169，npm 最新 2.1.5。
   不先统一，两台 harness 跑的不是同一版本，出问题无法归因。
2. **context-mode 的 `configs/kiro/agent.json` 不能直接用**：那是 CLI 的 agent profile 格式（`preToolUse` 驼峰键），
   IDE 要的是 §3.2 那种 v1 schema。照抄会静默不生效。
3. **Kiro IDE 只有工作区级 hooks**（`.kiro/hooks/`）。`~/.kiro/hooks/` 是 CLI V3 才读的。
4. **CodeGraph 必须先 `init`**，否则 MCP 连上了也查不到符号。
5. **Windows 控制台是 GBK**：任何写 `print` 的脚本，输出只用 ASCII（`[OK]` / `[FAIL]` / `->`），否则会在算完之后崩在编码上。

---

## 6. 验收：四条正向 + 两条负向

正向（全部要有输出，不能只说"好了"）：

```powershell
context-mode doctor                     # host config / hook round trip 必须 PASS
codegraph status .                      # 符号数 > 0
rtk rewrite "git status"                # 返回改写命令
context-mode search "test"              # 能在索引里检索（先 index 一个目录）
```

负向（**必须失败**，失败才说明防护生效）：

1. 让 shell 输出 5 MB（例：`dir /s` 或读大日志）→ 上下文里不应出现原始文本，
   而应看到"请改用 ctx_execute"之类的拦截/改写提示。
2. 让 hook 指向一个不存在的命令 → 应看到明确的 hook 报错，而不是静默通过。
   （静默通过 = hook 根本没跑，整个 CTX 形同虚设。）

**报给我的格式**：

```
版本：ctx=<x> pkg=<y> npm=<z>
MCP：ctx=<running/否> codegraph=<running/否> 工具数=<n>
hooks：pre=<触发/否> post=<触发/否>
codegraph：符号数=<n>
rtk：rewrite=<返回码>
负向1=<拦截/否> 负向2=<报错/否>
```

---

## 7. 回滚

删掉这三处即可完全恢复原状，无其他副作用：

```
.kiro/settings/mcp.json       （或只删其中两个 server 条目）
.kiro/hooks/context-mode.json
.kiro/steering/context-mode.md
```

---

## 8. 不要做的事

- 不要用 `npm i -g` 重装 codegraph（这机器上是本地 link 版，会被覆盖且无告警）。
- 不要复制 OpenCode 的 `AGENTS.md` 过来（436 行，绝大多数是另一个 harness 的规则，会白吃上下文）。
- 不要为了"看起来接上了"而跳过 §6 的负向用例。
