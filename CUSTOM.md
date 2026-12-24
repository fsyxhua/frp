# FRP 自定义功能和上游同步

默认分支 dev 保留自定义功能。upstream 只快进到 fatedier/frp 的 dev。sync/official-dev 仅用于已通过验证的候选版本，请勿在这两个分支直接开发。

## 功能约定

- WS 和 WSS 默认路径为 /~!frp。客户端 transport.websocketPath 和服务端 websocketPath 应一致，命令行使用 --websocket_path。路径按请求的转义路径精确匹配，不含查询参数。WSS 测试通过本地反向代理终止 TLS。
- 官方两参数 DialHookWebsocket 和默认 NewWebsocketListener 可直接使用。原 Fork 的三参数调用改用 DialHookWebsocketWithPath，全局 SetFrpWebsocketPath 改为 NewWebsocketListenerWithPath 的实例参数。
- 通过 ClientTransportConfig.SetPoolCount(0) 显式禁用预建连接，未指定时默认 1。普通反序列化不记录零值是否显式设置，调用方应保留可选值并调用该方法。
- Service.OnlineWireProtocolCounts 按当前在线客户端统计 v1 和 v2，排除离线记录。
- 保留 build-push.sh 和 dockerfiles 下的两份专用构建文件。回归工作流检查脚本语法和文件存在性，不发布镜像。

## 自动同步

在 Fork 的 Actions 设置中启用工作流并允许 GitHub Actions 创建拉取请求。仅在 dev 上运行同步，每天北京时间 03:00 或手动触发。若上游历史分叉，检查后人工处理，禁止强推覆盖。若合并冲突，查看工作流摘要日志和冲突 Issue。

工作流先快进镜像，再用只读任务验证两个指定提交的合并结果。测试通过且两个分支未移动时才推送候选分支、创建或更新 PR。失败时已有 PR 可能仍指向之前的候选，合并前应核对提交和最新验证结果。选择 Create a merge commit，避免 squash 或 rebase 丢失共同祖先。同步工作流不自动合并或发布。若上游工作流文件变更导致令牌权限不足，请用有权限的本地 Git 快进镜像后重跑。

## 本地排查

首次使用时添加官方远程仓库，已有则跳过。

```bash
git remote add upstream https://github.com/fatedier/frp.git
git fetch --no-tags upstream dev
git fetch origin dev
git merge-tree --write-tree origin/dev upstream/dev
git diff --stat upstream/dev...origin/dev
```

需解决冲突时，从 origin/dev 创建临时分支，合并 upstream/dev，保留双方测试并执行以下检查。将临时分支提交为 PR，合并后关闭冲突 Issue。

```bash
make web-ci
go test -race -count=1 -run '^TestFSYX' ./pkg/config/v1 ./server
go test -mod=readonly ./assets/... ./cmd/... ./client/... ./server/... ./pkg/...
go build -mod=readonly ./cmd/frpc ./cmd/frps
```

竞态检测需要支持 CGO 的工具链。新增功能优先放入 fsyx_ 前缀文件，补充 TestFSYX 用例并更新工作流中的必测清单。
