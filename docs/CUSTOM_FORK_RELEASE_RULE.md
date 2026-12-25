# 自定义 Fork 更新与发布规则

本项目的生产版本使用 `Kai0823/sub2api`，定制代码维护在 `custom/group-quota` 分支。

## 更新流程

每次官方 `Wei-Shaw/sub2api` 发布新版本后，按以下顺序操作：

1. 获取官方最新提交和 Tag：

   ```bash
   git fetch upstream --tags
   ```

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

   ```bash
   cd /opt/sub2api
   sudo docker compose pull sub2api
   sudo docker compose up -d --force-recreate sub2api
   sudo docker compose ps
   ```

8. 验证运行镜像、服务健康状态、网页登录和“分组额度”页面。

## 保护规则

- 不直接在生产服务器执行 `git pull`。
- 不执行 `docker compose down -v`，避免删除数据库和 Redis 持久化卷。
- 不跳过 GitHub Release 成功检查就更新生产服务器。
- 不重复使用旧版本号发布新代码；如需重新发布，必须确认 Tag 指向正确提交并使用项目允许的重发选项。
- 合并官方更新后，如果官方修改了 Wire 注入、路由、更新服务或前端入口，必须重新检查定制功能。
