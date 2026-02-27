# 在已有仓库接入 AI Code Review（明细说明）

本文说明如何把当前这套 `Go + Codex + GitHub Actions + 企业微信/钉钉` 能力接入到你已经存在的仓库。

## 1. 目标能力

接入后，PR 触发时会自动：
1. 拉取 PR diff。
2. 调用 OpenAI/Codex 审查。
3. 产出 Markdown 报告（artifact）。
4. 可选评论到 PR（支持只在 `high/critical` 时评论）。
5. 推送企业微信/钉钉通知。

并且支持 push 触发时自动：
1. 拉取 `before..after` compare diff。
2. 进行 AI 审查。
3. 推送通知（不写 PR 评论）。

## 2. 前置条件

1. 你的仓库在 GitHub。
2. 有可用的 `OPENAI_API_KEY`。
3. （可选）企业微信机器人 webhook。
4. （可选）钉钉机器人 webhook 和 secret。

## 3. 接入方案（推荐：独立子目录）

推荐把审查工具放在仓库子目录，避免影响你现有项目结构和依赖。

建议目录：

```text
your-repo/
  tools/aicr/
    cmd/aicr/main.go
    internal/...
    go.mod
  .github/workflows/ai-code-review.yml
```

### 3.1 拷贝工具代码

从当前项目拷贝以下内容到你的目标仓库：

1. `cmd/aicr/` -> `tools/aicr/cmd/aicr/`
2. `internal/` -> `tools/aicr/internal/`
3. `go.mod` -> `tools/aicr/go.mod`

说明：
1. `tools/aicr/go.mod` 保持独立 module 即可，不会污染你主项目依赖。
2. 若你要改 module 名，请同时更新 `tools/aicr/cmd/aicr/main.go` 内 import 前缀。

### 3.2 添加 GitHub Actions

拷贝工作流到目标仓库：

1. `.github/workflows/ai-code-review.yml`

然后把 workflow 里的构建/执行目录改为 `tools/aicr`。关键改法如下：

```yaml
- name: Install reviewer (go install)
  env:
    AICR_GO_INSTALL_TARGET: ${{ vars.AICR_GO_INSTALL_TARGET }}
  working-directory: tools/aicr
  run: |
    if [ -n "${AICR_GO_INSTALL_TARGET:-}" ]; then
      go install "${AICR_GO_INSTALL_TARGET}"
    else
      go install github.com/kingreatwill/aicr/cmd/aicr@latest
    fi
    echo "$(go env GOPATH)/bin" >> "$GITHUB_PATH"

- name: Run AI review and send notifications
  working-directory: tools/aicr
  run: |
    aicr review \
      --repo "${{ github.repository }}" \
      --pr "${{ github.event.pull_request.number }}" \
      --output "review_pr_${{ github.event.pull_request.number }}.md" \
      --comment-pr
```

push 审查命令示例：

```yaml
- name: Run AI push review and send notifications
  working-directory: tools/aicr
  run: |
    aicr review-push \
      --repo "${{ github.repository }}" \
      --base-sha "${{ github.event.before }}" \
      --head-sha "${{ github.sha }}"
```

artifact 路径也要对应目录：

```yaml
path: tools/aicr/review_pr_${{ github.event.pull_request.number }}.md
```

push 分支过滤（按需修改）：

```yaml
on:
  push:
    branches:
      - "**"     # 全部分支
      # - main   # 只监听 main 时可改成这样
```

## 4. GitHub 仓库配置

在 `Settings -> Secrets and variables -> Actions` 配置：

### 4.1 Secrets（必选/可选）

1. `OPENAI_API_KEY`（必填）
2. `WECOM_WEBHOOK`（选填）
3. `DINGTALK_WEBHOOK`（选填）
4. `DINGTALK_SECRET`（选填）

### 4.2 Variables（可选）

1. `OPENAI_MODEL`（如 `gpt-5-mini`）
2. `OPENAI_BASE_URL`（私有网关场景）
3. `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY`
   - `true`：仅发现 `high/critical` 才评论 PR
   - `false`：每次都更新 PR 评论
4. `AICR_GO_INSTALL_TARGET`
   - 示例：`github.com/your-org/aicr/cmd/aicr@v0.1.0`
   - 作用：从独立工具仓库安装，不需要把审查代码复制进业务仓库
   - 不配置时默认使用：`github.com/kingreatwill/aicr/cmd/aicr@latest`

## 5. 推荐工作流权限

工作流建议使用（当前模板已是此配置）：

```yaml
permissions:
  contents: read
  issues: write
  pull-requests: write
```

说明：
1. `issues: write` 用于 PR 评论（PR 评论走 issues comments API）。
2. `pull-requests: write` 保留给 PR 相关操作。

## 6. 安全建议（必须）

1. 事件使用 `pull_request_target`（需要读取仓库 secrets）。
2. `checkout` 固定到 `base` 分支，不执行 PR 头分支代码。
3. 审查内容通过 GitHub API 拉 PR diff，不直接运行 PR 代码。
4. push 审查也通过 GitHub compare diff，不执行变更代码。

## 7. 验证接入是否成功

1. 提交一个测试 PR（可先改一个小文件）。
2. 打开 PR 后看 `Actions`：应触发 `AI Code Review`。
3. 推送到指定分支后也应触发 `AI Code Review`（push job）。
4. 检查：
   - 是否生成 artifact：`review_pr_<n>.md`
   - push 触发时是否生成 `review_push_<sha7>.md`
   - 是否发送企业微信/钉钉通知（如配置）
   - 是否自动评论 PR（如启用 `--comment-pr`）
5. 若启用 `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY=true`：
   - 无高危问题：不评论（并清理历史机器人评论）
   - 有高危问题：自动评论并更新同一条评论

## 8. 常见问题排查

1. 报错 `Missing required secret: OPENAI_API_KEY`
   - 未配置该 Secret，或环境读取不到。
2. PR 不评论
   - 检查 workflow 是否传了 `--comment-pr`。
   - 检查权限是否包含 `issues: write`。
   - 若启用了 `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY=true`，确认本次是否有 `high/critical`。
3. 只看到通知，没有评论
   - push 触发默认不评论 PR，这是预期行为。
   - PR 触发时与上一条一致，优先检查策略开关和严重级别。
4. 钉钉推送失败
   - 校验 webhook/secret 是否匹配同一个机器人。
5. 企业微信推送失败
   - 校验 webhook key 是否有效、机器人权限是否允许 markdown。

## 9. 你可以直接用的最小配置

如果你想最快上线，先做这三步：

1. 拷贝 `tools/aicr` + `.github/workflows/ai-code-review.yml`
2. 配置 `OPENAI_API_KEY`
3. 提交一个 PR 验证

后续再加企业微信/钉钉和高危评论策略。
