# 项目约定

## 定位

内部状态看板：星图展示游戏服/站点后端的连通性，右栏列网站与公告。交付物是单个静态二进制，前端产物 `go:embed` 进二进制，全部状态在 `DATA_DIR`。

## 命令

```bash
just check    # go vet + go test + 前端 vue-tsc
just build    # 构建前端并交叉编译 .dist/app-linux-amd64 / arm64
just run      # 本机起服务（DATA_DIR 默认 .data，端口 8080）
just stop     # 按端口停掉本机这份服务
```

临时实例：`DATA_DIR=~/.cache/scope-status-local HOST=127.0.0.1 PORT=18085 just run`。

## 分层

- `api → app → core / store` 单向依赖；`core` 不 import 上层。
- HTTP 只用标准库 `net/http`，路由手写；错误体统一 `{"code", "detail"}`。
- 依赖只有 `gopkg.in/yaml.v3` 与 `golang.org/x/crypto`，新增依赖需要理由。
- 后端文案在 `i18n/*.lang`（JSON），前端文案在 `frontend/i18n/*.lang`；未知键原样返回。
- 前端样式：主题变量与跨组件按钮在 `frontend/src/style.css`，组件样式写在各自 `.vue` 的 `<style scoped>`。

## 数据与探测

- 配置 `<DATA_DIR>/source.yaml`，公告 `<DATA_DIR>/messages/`；附件按 sha256 存池。
- 公告标题必填，正文与附件可为空；删除是 `isDeleted` 标记 + 回收无人引用的附件。
- 探测由 `Monitor.Stream` 按 `STREAM_INTERVAL` 定时跑；前端每 5 秒轮询 `/api/status` 与 `/api/messages`，不用长连接。

## 提交

- 提交信息用中文，一行概括；正交改动分行。
- 推两个远端：`git push origin HEAD && git push local HEAD`。
- 不提交密钥、真实 `DATA_DIR` 数据与截图之外的本地状态（`.scratch/`、`.shots/`、`.dist/` 已忽略）。

## 部署（线上）

- 线上是 k3s：`k8s.scope-status.yaml` 含 Deployment/PVC/ConfigMap；镜像 `latest` + 日期 tag，CI 在 push main 后构建并推送 ghcr + ACR。
- 改镜像后确认 pod 拉到新 digest（节点可能缓存 `latest`），必要时清镜像缓存再滚动。
- 部署细节属于线上运维，不在本仓库展开；不要擅自改动线上配置。

## 文档

- README 描述当前实现；`DESIGN.md` 由用户主导，未经明确授权不要改。
- 发现文档与实现不一致时先报告，不要自行大改。
