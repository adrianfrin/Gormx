# 贡献指南

感谢你愿意改进 GORMx。这个项目保持轻量，提交前请先确认改动清晰、测试通过、文档同步。

## 本地准备

请使用 Go 1.26.2 或更高版本。

```bash
go version
go mod tidy
```

如果需要运行代码检查，请先安装 golangci-lint 2.x。

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4
```

## 提交前检查

提交前请运行：

```bash
make check
```

这会依次执行依赖整理、测试、静态检查、竞态测试和 lint 检查。

如果没有安装 `make`，可以手动运行：

```bash
go mod tidy
go test ./...
go vet ./...
go test -race ./...
golangci-lint run ./...
```

## 提交要求

- 保持改动聚焦，避免把无关格式化或实验代码混在一起。
- 修改公开行为时，请同步更新 README 或中文文档。
- 新增或修复核心逻辑时，请补充测试。
- 错误包装优先使用 Go 标准库。
- 不新增日志库；如果后续确实需要日志能力，优先考虑标准库 `log/slog`。

## Pull Request

提交 PR 时，请说明：

- 改了什么。
- 为什么要改。
- 已经跑过哪些检查。

项目的 GitHub Actions 会自动运行测试和 lint。请确保 CI 通过后再请求合并。

