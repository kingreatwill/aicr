# AI Code Review (Go + Codex)

一个基于 Go 的 CLI 工具：
- 从 GitHub 拉取 Pull Request 的 diff
- 从 GitHub 拉取 push compare diff
- 使用 OpenAI/Codex 模型进行代码审查
- 输出 Markdown 报告
- 支持企业微信、钉钉机器人通知

详细接入说明（已有仓库如何添加）：
- `docs/ADD_AI_CODE_REVIEW_TO_EXISTING_REPO.md`

## codeup ai reviewer
https://github.com/9suijiuwanglian/codeup-ai-reviewer

可以直接发表评论

API地址

https://help.aliyun.com/zh/yunxiao/developer-reference/createchangerequestcomment?spm=a2c4g.11186623.help-menu-150040.d_5_1_4_7_15.7fc3663buva5wa&scm=20140722.H_2872990._.OR_help-T_cn~zh-V_1

## 1. 快速开始

```bash
go build -o aicr ./cmd/aicr
```

运行：

```bash
./aicr review \
  --repo owner/repo \
  --pr 123 \
  --github-token "$GITHUB_TOKEN" \
  --openai-api-key "$OPENAI_API_KEY"
```

默认会在当前目录输出 `review_pr_<pr>.md`。

push 审查（无 PR）：

```bash
./aicr review-push \
  --repo owner/repo \
  --base-sha <base_sha> \
  --head-sha <head_sha> \
  --ref-name main \
  --author "$GITHUB_ACTOR" \
  --title "Push review: main" \
  --url "https://github.com/owner/repo/compare/<base_sha>...<head_sha>" \
  --github-token "$GITHUB_TOKEN" \
  --openai-api-key "$OPENAI_API_KEY"
```

## 2. 通知支持

企业微信：

```bash
./aicr review \
  --repo owner/repo \
  --pr 123 \
  --github-token "$GITHUB_TOKEN" \
  --openai-api-key "$OPENAI_API_KEY" \
  --wecom-webhook "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx"
```

钉钉：

```bash
./aicr review \
  --repo owner/repo \
  --pr 123 \
  --github-token "$GITHUB_TOKEN" \
  --openai-api-key "$OPENAI_API_KEY" \
  --dingtalk-webhook "https://oapi.dingtalk.com/robot/send?access_token=xxx" \
  --dingtalk-secret "SECxxx"
```

## 3. 环境变量

- `GITHUB_TOKEN`
- `OPENAI_API_KEY`
- `OPENAI_BASE_URL` (默认 `https://api.openai.com/v1`)
- `OPENAI_MODEL` (默认 `gpt-5-mini`)
- `WECOM_WEBHOOK`
- `DINGTALK_WEBHOOK`
- `DINGTALK_SECRET`
- `AICR_MAX_DIFF_CHARS` (默认 `12000`)
- `AICR_TIMEOUT_SECONDS` (默认 `180`)
- `AICR_COMMENT_PR` (默认 `false`)
- `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY` (默认 `false`)

## 4. 命令参数

```bash
./aicr review --help
```

主要参数：
- `--repo owner/repo`
- `--pr <number>`
- `--base-sha <sha>`（push 审查）
- `--head-sha <sha>`（push 审查）
- `--ref-name <branch>`（push 审查）
- `--title <text>`（push 审查）
- `--url <compare_url>`（push 审查）
- `--author <actor>`（push 审查）
- `--github-token`
- `--openai-api-key`
- `--model`
- `--max-diff-chars`
- `--output`
- `--raw-output`
- `--comment-pr`
- `--comment-pr-high-critical-only`
- `--wecom-webhook`
- `--dingtalk-webhook`
- `--dingtalk-secret`

## 5. 设计说明

- GitHub 使用 REST API 拉取 PR 元信息和 diff
- OpenAI 使用 `POST /v1/responses`
- 结果要求模型返回 JSON，再转换为结构化报告
- 通知使用 Markdown 消息（企业微信/钉钉）

## 6. GitHub Actions 自动触发

已提供工作流文件：

`/.github/workflows/ai-code-review.yml`

触发方式：
- `pull_request_target` 的 `opened/synchronize/reopened/ready_for_review`
- `push`（默认所有分支：`"**"`，可按需过滤）
- 草稿 PR 会跳过（`draft == true` 时不执行）
- 每次运行会自动更新同一条 PR 评论（不会重复刷屏）
- 可选开启“仅 high/critical 才评论 PR”（其他情况只发通知）

请在仓库中配置以下 Secrets：
- `OPENAI_API_KEY`（必填）
- `WECOM_WEBHOOK`（选填）
- `DINGTALK_WEBHOOK`（选填）
- `DINGTALK_SECRET`（选填，钉钉签名机器人）

可选 Variables：
- `OPENAI_MODEL`（如 `gpt-5-mini`）
- `OPENAI_BASE_URL`
- `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY`（`true/false`）
- `AICR_GO_INSTALL_TARGET`（如 `github.com/your-org/aicr/cmd/aicr@v0.1.0`）

说明：
- 工作流使用 `pull_request_target` 以支持使用仓库 Secrets。
- 为避免执行不可信 PR 代码，工作流固定 checkout 到 `base` 分支代码，仅通过 GitHub API 读取 PR diff 做审查。
- 工作流默认传入 `--comment-pr`，将审查摘要自动评论到 PR。
- 当 `AICR_COMMENT_PR_HIGH_CRITICAL_ONLY=true` 时，仅在检测到 `high/critical` 问题后评论 PR；否则仅发送通知。
- push 触发默认执行 `review-push`，只发通知与产出报告，不写 PR 评论。
- 若之前已有机器人评论且本次不满足 `high/critical` 条件，会自动删除旧评论，避免残留过期告警。
- 工作流使用 `go install` 安装 `aicr`：优先使用 `AICR_GO_INSTALL_TARGET`，未配置时回退 `go install github.com/kingreatwill/aicr/cmd/aicr@latest`。
