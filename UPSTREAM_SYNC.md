# 上游 `luyuan-cpp/xuanming-server-mmo` Bug 修复同步说明

本仓库（`lhl-java/huluqiankun-server`）基于纯净历史瘦身的 [`luyuan-cpp/xuanming-server-mmo`](https://github.com/luyuan-cpp/xuanming-server-mmo) 上游基线建立，并保留 `upstream` 远端同步链路。

## 零侵入隔离原则（确保后续同步上游 Bug 修复零冲突）

1. **绝不修改上游原有文件**：《葫里乾坤》局外平台服务端逻辑全部放在独立新增目录：
   - `go/huli_lobby/`（多端登录、版本化云存档、仙灵无痛成长、6 位房号开黑大厅、零 P2W 良心商城与永不过期通行证、HMAC 战斗票据/重连补票与结算回调）
   - `go/huli_ws_gateway/`（单域 HTTPS/WSS 网关，兼容 WebGL/微信/抖音/快手小游戏）
   - `proto/huli/`（平台服 ↔ 独立战斗服轻量契约）
2. **不依赖上游旧战斗服**：《葫里乾坤》多人联机战斗由独立子模块 `server-battle`（`lhl-java/huluqiankun-battle-server`）承载。

## 同步上游严重/普通 Bug 修复

```powershell
# 1. 如刚克隆主控仓，先在主控仓配置 upstream 远端：
pwsh ./tools/setup_remotes.ps1

# 2. 在 server-platform 目录精准合入上游单个修复提交：
.\tools\sync_upstream_bugfix.ps1 -Commit <upstream_commit_sha>

# 3. 按日期查看并合入自基线以来的上游提交：
.\tools\sync_upstream_bugfix.ps1 -Since "2026-12-01T00:00:00Z" -ListOnly
.\tools\sync_upstream_bugfix.ps1 -Since "2026-12-01T00:00:00Z" -Apply
```
