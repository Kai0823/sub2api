# 自定义 Fork 更新与发布规则

本项目的生产版本使用 `Kai0823/sub2api`，定制代码维护在 `custom/group-quota` 分支。

## 自动工作流触发规则

当用户说“新版本更新”或表达同等意图时，执行完整流程，不停在只查看版本：

1. 拉取官方 `upstream/main` 和隔离命名空间中的官方 Tag；
2. 识别官方最新稳定版本，记录当前版本与目标版本；
3. 检查本地工作区，避免把无关文件带入提交；
4. 合并官方主分支到 `custom/group-quota`；
5. 检查额度功能、更新源、路由、Wire 注入和前端入口；
6. 推送定制分支，等待 CI 的关键 Job；
7. 关键 Job 全部通过后创建新 Tag 并推送；
8. 监控 Release，确认二进制附件、checksum 和镜像；
9. 提供生产服务器的精确更新命令；如果当前会话没有服务器连接，不假设服务器已更新；
10. 记录本次版本、提交、Release 地址、验证结果和任何失败原因。

“新版本更新”不表示复用旧 Tag、跳过测试、覆盖已有 Release 或直接执行生产破坏性命令。每次发布必须使用比当前 fork Release 更高且与 `backend/cmd/server/VERSION` 一致的版本号。

## 更新流程

每次官方 `Wei-Shaw/sub2api` 发布新版本后，按以下顺序操作：

1. 获取官方最新提交和 Tag：

   ```bash
   git fetch upstream --no-tags
   git fetch --no-tags upstream 'refs/tags/*:refs/upstream-tags/*'
   ```

   官方 Tag 存在 `refs/upstream-tags/`，避免覆盖 fork 中同名但指向定制提交的发布 Tag。不要强制覆盖已发布的 fork Tag。

2. 切换到定制分支并合并官方主分支：

   ```bash
   git switch custom/group-quota
   git merge upstream/main
   ```

3. 解决冲突并检查以下内容：

   - `backend/cmd/server/VERSION` 已更新为官方版本号；
   - `backend/internal/service/update_service.go` 仍指向 `Kai0823/sub2api`；
   - 分组额度相关文件仍然存在；
   - 前后端构建和必要测试通过。

4. 推送定制分支：

   ```bash
   git push origin custom/group-quota
   ```

5. 使用与 `VERSION` 一致的版本号创建并推送 Tag：

   ```bash
   git tag -a v<VERSION> -m "release v<VERSION>"
   git push origin v<VERSION>
   ```

6. 在 GitHub Actions 中确认 `Release` 工作流成功，并确认 Release 包含平台二进制文件和 `checksums.txt`。

7. 更新生产服务器：

   Compose 当前使用固定版本镜像。先备份 `/opt/sub2api/docker-compose.yml`，把 `sub2api` 服务的 `image` 改为本次已验证的 `ghcr.io/kai0823/sub2api:<VERSION>`；只执行 `pull` 不会自动改变固定版本号。

   ```bash
   cd /opt/sub2api
   sudo docker compose pull sub2api
   sudo docker compose up -d --force-recreate sub2api
   sudo docker compose ps
   sudo docker inspect sub2api --format '{{.Config.Image}}'
   sudo docker compose logs --tail=100 sub2api
   ```

   若本次只能操作本地仓库和 GitHub，没有服务器连接，完成发布后提供明确版本的更新命令，并如实说明尚未更新服务器。网页更新按钮只替换容器内的程序，不会修改 Compose 镜像标签；后续重建容器仍会使用 Compose 指定镜像。

8. 验证运行镜像、服务健康状态、网页登录和“分组额度”页面。

## 发布前置检查与失败处理

发布 Release 前，`CI` 至少必须满足以下结果：

- `test`：`success`；
- `frontend`：`success`；
- `golangci-lint`：`success`；
- `release-helpers`：`success`；
- `shell`：`success`，或明确确认只是 GitHub macOS runner 排队/取消且同一次运行的其他检查全部成功。

只要 `test`、`frontend`、`golangci-lint` 或 `release-helpers` 失败，就停止发布，先修复代码并重新推送。不要通过勾选版本不匹配选项绕过版本检查，也不要用旧 Tag 覆盖失败发布。

如果只有 `shell` Job 显示 `cancelled`：

1. 打开该 CI 运行的 Jobs 明细；
2. 确认其他四项都是 `success`；
3. 在 GitHub Actions 中对该运行选择 **Re-run failed jobs**；
4. 如果重跑仍被取消，等待 GitHub runner 恢复后再次重跑；
5. 不要把 macOS runner 的排队取消当成应用代码失败，也不要因此删除 Tag 或回滚定制代码。

判断依据：如果 Job 结束时间约为开始时间后 15 分钟，日志包中没有 `shell` 目录或任何 shell 步骤日志，而其他 Job 均已成功，说明 Job 在 macOS runner 分配阶段被取消，测试脚本甚至没有启动。该现象由 GitHub Hosted Runner 的容量或排队调度造成。

Release 工作流本身必须成功，并且 Release 页面必须有平台安装包和 `checksums.txt`。只有这两个条件都满足后，才允许更新生产服务器。发布操作完成后，把生产镜像标签固定到已验证的版本，并使用 `docker inspect` 检查实际运行镜像。

项目已经生成 Darwin Intel 和 Apple Silicon 安装包。macOS CI 的单次 runner 取消属于外部调度问题，不代表 macOS 二进制或部署脚本不支持。

## 失败归档规则

任何失败都要在修复完成后追加到本手册的“已遇到的问题与原因”部分，至少记录：

- 版本和提交；
- 失败工作流、Job 和步骤；
- 可复现的错误摘要；
- 根因；
- 修复提交；
- 下次的预防检查。

修复后必须重新运行受影响的检查。只有修复提交和重跑结果都通过，才能继续创建或确认 Release。外部 runner 取消要单独标记为环境问题，不能写成代码修复已完成。

## 每次完成后的报告格式

完成后报告以下信息：

```text
官方版本：vX.Y.Z
定制提交：<commit>
Release：https://github.com/Kai0823/sub2api/releases/tag/vX.Y.Z
CI：test / frontend / golangci-lint / release-helpers / shell
镜像：ghcr.io/kai0823/sub2api:X.Y.Z
服务器：已更新，或“未连接服务器，仅提供更新命令”
额度功能：已检查页面、API Key 摘要、权限过滤和更新源
```

## 已遇到的问题与原因

### 1. Docker 命令提示 permission denied

现象：

```text
permission denied while trying to connect to the Docker API at unix:///var/run/docker.sock
```

原因：当前 SSH 用户没有访问 Docker Socket 的权限。

处理方式：临时给 Docker 命令加 `sudo`。如果希望永久免 `sudo`，执行：

```bash
sudo usermod -aG docker ubuntu
newgrp docker
```

仍然无权限时退出 SSH 并重新登录。不要因此重新安装 Docker。

### 2. 只执行 `docker compose pull` 但版本没有变化

原因：生产环境的 `docker-compose.yml` 使用固定镜像标签。`pull` 只拉取配置中已有的标签，不会自动改成新版本。

处理方式：先修改 `image`，再执行 `pull` 和 `up`：

```bash
sudo sed -i 's#ghcr.io/kai0823/sub2api:<OLD_VERSION>#ghcr.io/kai0823/sub2api:<NEW_VERSION>#' docker-compose.yml
sudo docker compose pull sub2api
sudo docker compose up -d --force-recreate sub2api
```

### 3. Release 构建报 `undefined: handlers` 和 `declared and not used: handlers`

原因：自定义分组额度 Handler 被加入后，`wire_gen.go` 在创建 Router 之后才声明 `handlers`，形成先使用后声明；后面的声明又被 Go 判定为未使用。

处理方式：先创建 `channelMonitorQuotaFetcher`、`GroupQuotaService`、`GroupQuotaHandler` 和 `handlers`，再传给 `server.ProvideRouter`。修改生成文件后必须重新运行 Release 构建。

### 4. CI 的 GolangCI 报 `File is not properly formatted (gofmt)`

原因：`group_quota_service.go` 的结构体字段对齐不是 Go 格式化后的结果。GitHub CI 开启了 gofmt 检查，本地肉眼看起来正确也会失败。

处理方式：在提交前运行：

```bash
gofmt -w backend/internal/service/group_quota_service.go
gofmt -l backend/internal/service/group_quota_service.go
```

第二条命令没有输出才可以提交。

### 5. GitHub Actions 总状态失败，但应用检查实际通过

原因：CI 中的 macOS `shell` Job 曾长时间排队，随后被 GitHub 取消；后端单元测试、集成测试、前端检查、GolangCI 和 Release 工具检查均已成功。

判断方式：进入失败的 CI 运行，查看 Jobs 明细。若只有 `shell` 是 `cancelled`，而 `test`、`frontend`、`golangci-lint` 和 `release-helpers` 都是 `success`，这不是额度功能或 Go 构建失败。Release 工作流可以独立成功。

### 6. Actions 页面显示 No workflows found 或没有运行记录

原因：Fork 仓库默认可能没有启用 GitHub Actions，或者工作流首次运行前没有授权。

处理方式：在 fork 的 `Actions` 页面点击启用工作流，确认 `Release` 工作流存在后再运行。不要在没有工作流运行记录时重复创建 Tag。

### 7. 官方 Tag 与 fork 的定制 Tag 冲突

原因：官方和 fork 可能都存在同名标签，例如 `v0.2.33`。如果直接执行 `git fetch upstream --tags`，本地标签可能被覆盖或指向错误提交。

处理方式：把官方标签放到独立命名空间：

```bash
git fetch upstream --no-tags
git fetch --no-tags upstream 'refs/tags/*:refs/upstream-tags/*'
```

不要强制移动已经发布的 fork Tag。发布新版本时使用新的版本号，并先确认远程没有同名 Tag。

### 8. 更新按钮和 Fork 不是同一个来源

原因：更新服务默认指向官方仓库。若 `backend/internal/service/update_service.go` 仍是 `Wei-Shaw/sub2api`，网站更新按钮会下载官方二进制并覆盖定制功能。

处理方式：确认：

```go
githubRepo = "Kai0823/sub2api"
```

这项修改必须进入发布二进制，不能只改当前源码后直接使用旧镜像。

### 9. 本地发布工具测试在 Windows 报权限或编码错误

现象可能包括临时目录 `PermissionError`、YAML `gbk` 解码错误或找不到 `bash`。

原因：项目 Release 工具按 GitHub Ubuntu runner 设计；Windows 本地 Python 默认编码和 Shell 环境不同。这些错误不代表 GitHub Actions 的 Linux 发布环境失败。

处理方式：以 GitHub Actions 的 `release-helpers` 结果为准。若需要本地验证，使用 WSL 或 Linux 环境，并确保以 UTF-8 读取文件。

### 10. 只看 Release 页面源码附件判断发布成功

原因：GitHub 在没有正式 Release 资产时也可能显示源码压缩包。源码附件不代表 GoReleaser 已成功生成可运行二进制。

判断方式：正式 Release 必须同时包含：

- `sub2api_<VERSION>_linux_amd64.tar.gz`
- `sub2api_<VERSION>_linux_arm64.tar.gz`
- 其他目标平台包
- `checksums.txt`

缺少这些文件时不要更新生产服务器。

## 保护规则

- 不直接在生产服务器执行 `git pull`。
- 不执行 `docker compose down -v`，避免删除数据库和 Redis 持久化卷。
- 不跳过 GitHub Release 成功检查就更新生产服务器。
- 不重复使用旧版本号发布新代码，也不移动已正式发布的 Tag。发布前核实 Tag 指向包含定制功能和本次官方更新的提交。
- 合并官方更新后，如果官方修改了 Wire 注入、路由、更新服务或前端入口，必须重新检查定制功能。
