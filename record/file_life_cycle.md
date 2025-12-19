# 石墨文档文件生命周期详解

> 基于 svc-file 代码深度解析，涵盖文件从创建到删除的完整生命周期

## 📚 目录

- [文档概述](#文档概述)
- [核心概念](#核心概念)
- [文件创建流程](#文件创建流程)
- [文件权限管理](#文件权限管理)
- [文件协作机制](#文件协作机制)
- [文件分享系统](#文件分享系统)
- [文件删除与回收站](#文件删除与回收站)
- [文件处理器详解](#文件处理器详解)
- [数据模型与存储](#数据模型与存储)

---

## 文档概述

石墨文档的文件生命周期是一个复杂的系统，涉及创建、权限管理、协作、分享、删除等多个环节。本文档基于 `svc-file` 服务的源码分析，深入解析每个环节的实现细节。

**参考资料：**
- [svc-file圣经](https://shimo.im/docs/R13j87KmeVCaYNk5)
- 回收站一期: https://shimo.im/docs/MbpGKfQq7CKsvSw
- 企业回收站: https://shimo.im/docs/Yh99GPXT6pDDCXHr

---

## 核心概念

### 文件类型系统

```go
// 主要文件类型
type FileType int32
const (
    FileType_UNKNOWN_FILE FileType = 0
    FileType_DOCUMENT     FileType = 1  // 文档
    FileType_DIRECTORY    FileType = 2  // 文件夹
    FileType_FILE         FileType = 3  // 普通文件
)

// 文档子类型
const (
    DocumentSubTypeShortcut = 99  // 快捷方式
    DocumentSubTypeDocs = 0       // 轻文档
    DocumentSubTypeSheet = 2      // 表格
    // ... 更多子类型
)
```

### 桌面系统架构

#### 桌面节点类型

| 类型 | 数量统计 | 状态 | 说明 |
|------|---------|------|------|
| `NodeType_USER_DESKTOP` | 4000+ | 历史遗留 | 旧版个人桌面，基本废弃 |
| `NodeType_USER_DESKTOP_MIGRATE` | 40亿 | 当前主流 | 新版桌面，支持协作空间迁移 |

**桌面迁移策略：**
- 系统已完成 99.9999% 用户的桌面迁移
- 配置项：`isDoubleWriteDesktopFile = false # 应该已废弃`
- MIGRATE 版本是当前的标准桌面类型

### 文件存储位置

```go
// 文件根节点类型决定存储位置
switch root.Type {
case treepb.NodeType_USER_DESKTOP_MIGRATE:
    // 个人桌面文件
case treepb.NodeType_SPACE:
    // 协作空间文件  
case treepb.NodeType_USER_TRASH:
    // 回收站文件
}
```

---

## 文件创建流程

### 创建方式分类

#### 1. 预创建模式（上传文件）
**流程：** 预创建 → 上传内容 → 完成创建

```go
// 预创建参数
type PreCreateParams struct {
    Type      FileType
    SubType   int32
    Parent    string    // 父目录GUID
    ShareMode ShareMode
    After     string    // 排序位置
}
```

**关键步骤：**
1. **权限检查**：验证用户是否可在目标位置创建文件
2. **配额检查**：检查空间容量是否足够
3. **预创建记录**：创建带删除标记的临时记录
4. **返回文件信息**：供后续上传使用

#### 2. 直接创建模式（页面创建）

**API接口：**
- APP端：`POST /api/files`
- WEB端：`/files/create/:fileType`

**创建流程：**

```go
func (f *service) Create(ctx context.Context, param CreateParam) (*filepb.FileNode, fileprocessor.FP, error) {
    // 1. 检查创建权限和配额
    needAddAdmin, teamID, err := f.CheckCreateFilePermissionAndCheckQuotaAndNeedAddAdmin(...)
    
    // 2. 生成创建后回调
    afterCreateFileCallback := f.GenerateAfterCreateFileCallback(
        ctx, needAddAdmin, userID, teamID, fileType, ...)
    
    // 3. 执行文件创建
    fileInfo, err := f.fileRepository.CreateFile(...)
    
    return fileNode, fileProcessor, nil
}
```

### 权限自动设置机制

#### 桌面文件权限继承

**何时发生：** 在 `newFileProcessor` 权限计算时自动触发

```go
// GetEffectiveAdmins() - 桌面文件继承所有者权限
if root != nil && root.Type == treepb.NodeType_USER_DESKTOP_MIGRATE {
    result = append(result, &entity.Collaborator{
        FileGUID:   entity.RootDesktop,
        TargetType: entity.RoleTargetTypeUSER,
        TargetID:   root.Id,  // 桌面所有者
        Role:       entity.RoleAdmin,
    })
}
```

#### 空间文件创建者权限

**何时发生：** 文件创建后的回调中自动执行

```go
// GenerateAfterCreateFileCallback() - 空间文件创建者成为管理员
if needAddAdmin {
    err := f.roleRepository.AddAdmin(ctx, []int64{fileID}, 
        filepb.RoleType_USER, userID, userID, utils.GetUnixTimestamp())
}
```

**触发条件：**
- ✅ 在协作空间中创建文件
- ✅ 创建者不是父文件夹的有效管理员
- ❌ 桌面文件（通过继承获得权限）

---

## 文件权限管理

### 权限类型体系

```go
type Role int32
const (
    RoleNone        Role = 0   // 无权限/禁止访问
    RoleReader      Role = 1   // 只读
    RoleCommentator Role = 2   // 评论
    RoleEditor      Role = 3   // 编辑
    RoleAdmin       Role = 4   // 管理员
)

type RoleTargetType int
const (
    RoleTargetTypeUSER       RoleTargetType = 1  // 用户
    RoleTargetTypeDEPARTMENT RoleTargetType = 2  // 部门
    RoleTargetTypeTEAM       RoleTargetType = 3  // 企业
    RoleTargetTypeGROUP      RoleTargetType = 4  // 群组
)
```

### 文件处理器（FileProcessor）权限计算

#### 初始化流程

```go
func (fpCtrl *ctrl) newFileProcessor(ctx context.Context, files entity.Files) (*FileProcessor, error) {
    // 1. 基础数据加载
    fileProcessor.loadAncestors()          // 加载祖先节点
    fileProcessor.traversalTree()          // 遍历树结构
    fileProcessor.loadAncestorFiles()      // 加载祖先文件
    
    // 2. 权限相关加载
    fileProcessor.loadCollaborators()      // 🔥 加载协作者
    fileProcessor.loadRoles()              // 加载角色权限
    
    // 3. 临时协作者
    if common.Config.EnableTempCollaborate && !isAdmin {
        fileProcessor.loadCurrentUserTempRoles()
    }
    
    return fileProcessor, nil
}
```

#### 权限继承机制

**桌面文件权限继承时机：**

| 方法 | 触发时机 | 作用 |
|------|---------|------|
| `GetEffectiveAdmins()` | 查询文件管理员时 | 桌面所有者自动成为管理员 |
| `ChooseEffectiveCollaborator()` | 计算用户权限时 | 桌面所有者获得管理员权限 |

**继承条件：**
```go
// 条件1：文件根节点是桌面
root.Type == treepb.NodeType_USER_DESKTOP_MIGRATE

// 条件2：父节点是桌面且用户匹配
parent.Type == treepb.NodeType_USER_DESKTOP_MIGRATE && parent.Id == userID
```

### 权限优先级

```go
// SelectCollaboratorByPriority() - 权限优先级排序
rolesPriority := []Role{
    RoleAdmin,        // 最高优先级
    RoleNone,         // 禁止访问
    RoleEditor,       // 编辑权限
    RoleCommentator,  // 评论权限
    RoleReader,       // 只读权限
}
```

**目标类型优先级：**
1. **直接用户权限**（最高优先级）
2. 群写扩散用户权限
3. 企业权限
4. 部门权限
5. 群组权限

---

## 文件协作机制

### 协作者管理API

**核心gRPC接口：**
```protobuf
// file/service.proto
rpc modifyRole(ModifyRoleRequest) returns (google.protobuf.Empty);
rpc removeRole(RemoveRoleRequest) returns (google.protobuf.Empty);
```

### 协作者类型

#### 1. 个人协作者
```sql
-- 查询用户直接协作权限
SELECT * FROM file_role 
WHERE file_id = ? AND target_type = 1 AND target_id = ?;

-- 查询用户管理员权限
SELECT * FROM file_admin 
WHERE file_id = ? AND target_type = 1 AND target_id = ?;
```

#### 2. 部门协作者
```sql
-- 检查用户部门关系
SELECT node_type, node_id, parent_type, parent_id 
FROM edge 
WHERE parent_type = ? AND parent_id = ? AND is_removed = 0;
```

#### 3. 外部协作者
```sql
-- 查询外部协作者记录
SELECT * FROM `svc_outsider`.`outsiders` 
WHERE team_id = ? AND user_id = ?;

-- 查询文件分享权限
SELECT * FROM `svc_file`.`file_share` 
WHERE file_id = ?;
```

### 协作者添加流程

```go
// Collaborators.Add() - 添加协作者
func (c *Collaborators) Add(inviter *UserInfo, targetType RoleTargetType, 
    targetID int64, role Role) error {
    
    // 1. 检查协作者数量限制
    if len(c.items) >= c.MaxCollaboratorsCount {
        return ErrTooManyCollaborators
    }
    
    // 2. 创建或更新协作者
    collaborator := NewCollaborator(inviter, c.FileGUID, targetType, targetID, role)
    c.items[targetType][targetID] = collaborator
    
    // 3. 记录变更
    c.added[targetType][targetID] = collaborator
    
    return nil
}
```

---

## 文件分享系统

### 分享模式

```go
type ShareMode int32
const (
    ShareMode_PRIVATE     ShareMode = 0  // 私有
    ShareMode_TEAM_READ   ShareMode = 1  // 企业内可读
    ShareMode_TEAM_EDIT   ShareMode = 2  // 企业内可编辑
    ShareMode_PUBLIC_READ ShareMode = 3  // 公开可读
    ShareMode_PUBLIC_EDIT ShareMode = 4  // 公开可编辑
)
```

### 公开分享逻辑

#### 分享状态检查
```go
// 公开分享处理逻辑
if fileInfo.ShareMode.IsPublicShare() && 
   (fileInfo.ShareModeExpiredAt == 0 || fileInfo.ShareModeExpiredAt > int32(time.Now().Unix())) {
    
    // 创建者ID检查（历史兼容）
    if fileInfo.Created.ID > common.Config.ClosePublicShareBeforeUid {
        // 为历史用户创建分享记录
        fileShare = createHistoricalFileShare(fileInfo)
    }
}
```

#### 分享权限计算
```go
func (f *FileProcessor) getRoleFromFileShareMode(fileEntity *File) Role {
    shareMode, status := f.GetShareMode(fileEntity)
    
    // 个人文件公开分享失效时的处理
    if fileTeamID <= 0 && shareMode.IsPublicShare() && !status.IsValid() {
        userInfo := f.ctrl.reqCtxUtil.GetUserInfo(f.ctx)
        if userInfo.AccountTypeMetadata.IsPersonalPremium || 
           userInfo.AccountTypeMetadata.IsEnterprise {
            role = shareMode.ToRole()  // 保持原权限
        } else {
            role = ShareModePrivate.ToRole()  // 降级为私有
        }
    }
    
    return role
}
```

---

## 文件删除与回收站

### 回收站体系

#### 双层回收站设计
1. **个人回收站**：用户删除文件的第一层
2. **企业回收站**：个人回收站彻底删除后的第二层

#### 回收站类型

| 回收站类型 | 管理权限 | 自动清理 | API路径 |
|------------|----------|----------|---------|
| 个人回收站 | 用户个人 | ❌ | `GET /lizard-api/trashes` |
| 企业回收站 | 企业高级版 | ✅ | `GET /panda-api/search/sudo/enterprise_trashes/search` |

### 删除流程详解

#### 1. 删除到个人回收站

```sql
-- 添加到用户回收站
INSERT INTO user_trash (guid, user_id, created_by, created_at) 
VALUES (?, ?, ?, ?);

-- 更新文件状态（软删除）
UPDATE file SET deleted_at = ?, deleted_by = ? 
WHERE id = ?;
```

#### 2. 彻底删除（进入企业回收站）

**API：** `DELETE /lizard-api/trashes`

```sql
-- 更新用户回收站记录
UPDATE user_trash 
SET deleted_at = ?, deleted_by = ? 
WHERE guid IN (?) AND user_id = ?;

-- 添加到企业回收站
INSERT IGNORE INTO enterprise_trash (guid, team_id, created_by, created_at) 
VALUES (?, ?, ?, ?);

-- 删除协作权限
DELETE FROM file_role WHERE file_id IN (?);
DELETE FROM file_admin WHERE file_id IN (?);
```

### 自动清理机制

#### 清理任务配置
```toml
[cron.autoDeleteTrashesExpire]
enableDistributedTask = true
delayExecType = "skip"
spec = "0 0 1 * *"  # 每天凌晨1点执行
```

#### 清理逻辑实现

##### 1. 个人回收站清理
```sql
-- 扫描需要清理的用户（最近60天）
SELECT user_id FROM user_trash
WHERE user_id > ? AND deleted_at IS NULL 
  AND created_at < ? 
GROUP BY user_id ORDER BY user_id LIMIT 1000;

-- 查询用户配额设置
SELECT quota, quantity FROM quotas 
JOIN quota_desc ON quotas.quota_id = quota_desc.id
WHERE target_id = ? AND target_type = ?;

-- 清理过期文件
SELECT guid FROM user_trash
WHERE user_id = ? AND created_at <= ? 
  AND deleted_at IS NULL;
```

##### 2. 企业回收站清理
```sql
-- 获取企业清理规则
SELECT team_id, user_duration, team_duration 
FROM enterprise_trash_remove_setting
WHERE id > ? ORDER BY id LIMIT 1000;

-- 清理企业回收站文件
SELECT guid FROM enterprise_trash
WHERE team_id = ? AND created_at <= ? 
  AND deleted_at IS NULL;

-- 执行删除
INSERT INTO enterprise_trash (guid, team_id, deleted_at, deleted_by)
VALUES (?, ?, ?, ?) 
ON DUPLICATE KEY UPDATE deleted_at = VALUES(deleted_at);
```

---

## 文件处理器详解

### FileProcessor 核心职责

`FileProcessor` 是文件权限计算和业务逻辑的核心组件，负责：

1. **权限计算**：动态计算用户对文件的权限
2. **继承处理**：处理桌面文件的权限继承
3. **协作者管理**：加载和管理文件协作者信息
4. **树结构遍历**：处理文件的层级关系

### 初始化过程详解

```go
func (fpCtrl *ctrl) newFileProcessor(ctx context.Context, files entity.Files) (*FileProcessor, error) {
    // 基础信息设置
    fileProcessor := &FileProcessor{
        ctx:                       ctx,
        fileInfos:                 fileInfos,
        fileIDToFileInfo:          make(map[int64]*entity.File),
        UserMatchedDepartmentsSet: make(map[int64]common.Int64Set),
        UserMatchedGroupsSet:      make(map[int64]common.Int64Set),
    }
    
    // 🔥 关键步骤
    err := fileProcessor.loadAncestors()        // 1. 加载祖先节点
    fileProcessor.traversalTree()               // 2. 遍历树结构  
    fileProcessor.addSpaceRoot()                // 3. 添加空间根节点
    err = fileProcessor.loadAncestorFiles()     // 4. 加载祖先文件
    err = fileProcessor.loadCollaborators()     // 5. 🔥 加载协作者
    err = fileProcessor.loadRoles()             // 6. 加载角色权限
    
    return fileProcessor, nil
}
```

### 协作者加载机制

#### loadCollaborators() 详细流程

```go
func (f *FileProcessor) loadCollaborators() error {
    // 1. 过滤可能有权限的文件
    for _, fileInfo := range f.fileIDToFileInfo {
        if !f.fileMayHaveRolesOrAdmins(fileInfo.ID) {
            continue  // 跳过回收站文件等
        }
        fileInfos = append(fileInfos, fileInfo)
    }
    
    // 2. 调用 repository 加载
    err := f.ctrl.fileEntityRepository.LoadCollaborators(f.ctx, fileInfos)
    return err
}
```

#### LoadCollaborators() Repository实现

```go
func (fer FileEntityRepository) LoadCollaborators(ctx context.Context, files entity.Files) error {
    // 1. 并发查询协作者和管理员
    eg.Go(func() error {
        fileRoles, err = fer.querier.GetRoles(egCtx, fileIDs)
        return err
    })
    eg.Go(func() error {
        fileAdmins, err = fer.querier.GetAdmins(egCtx, fileIDs)
        return err
    })
    
    // 2. 构造协作者对象
    for _, fileRole := range fileRoles {
        collaborators = append(collaborators, &entity.Collaborator{
            FileGUID:   file.GUID,
            TargetType: entity.RoleTargetType(fileRole.TargetType),
            TargetID:   fileRole.TargetID,
            Role:       entity.Role(fileRole.RoleID),
            Created: &entity.UserIDAndTime{
                ID:   fileRole.CreatedBy,  // 🔥 协作者添加人
                Time: time.Unix(int64(fileRole.CreatedAt), 0),
            },
        })
    }
    
    // 3. 设置到文件对象
    file.Collaborators = entity.NewCollaborators(file.GUID, collaborators, maxCount)
    return nil
}
```

---

## 数据模型与存储

### 核心数据表

#### 1. 文件主表
```sql
-- file 表：文件基础信息
CREATE TABLE `file` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `guid` varchar(255) NOT NULL,
  `name` varchar(1000) NOT NULL,
  `type` tinyint(4) NOT NULL,
  `sub_type` int(11) NOT NULL,
  `size` bigint(20) NOT NULL DEFAULT '0',
  `share_mode` tinyint(4) NOT NULL DEFAULT '0',
  `is_desktop` tinyint(1) NOT NULL DEFAULT '0',
  `is_legacy` tinyint(1) NOT NULL DEFAULT '0',
  `created_by` bigint(20) unsigned NOT NULL,
  `created_at` int(11) NOT NULL,
  `deleted_by` bigint(20) unsigned DEFAULT NULL,
  `deleted_at` int(11) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `guid` (`guid`)
);
```

#### 2. 权限相关表
```sql
-- file_role 表：文件协作者权限
CREATE TABLE `file_role` (
  `file_id` bigint(20) unsigned NOT NULL,
  `target_type` int(11) NOT NULL,
  `target_id` bigint(20) unsigned NOT NULL,
  `role_id` bigint(20) unsigned NOT NULL,
  `created_by` bigint(20) unsigned NOT NULL,
  `created_at` int(11) NOT NULL,
  PRIMARY KEY (`file_id`,`target_type`,`target_id`)
);

-- file_admin 表：文件管理员
CREATE TABLE `file_admin` (
  `file_id` bigint(20) unsigned NOT NULL,
  `target_type` int(11) NOT NULL,
  `target_id` bigint(20) unsigned NOT NULL,
  `created_by` bigint(20) unsigned NOT NULL,
  `created_at` int(11) NOT NULL,
  PRIMARY KEY (`file_id`,`target_type`,`target_id`)
);
```

#### 3. 回收站表
```sql
-- user_trash 表：个人回收站
CREATE TABLE `user_trash` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `guid` varchar(255) NOT NULL,
  `user_id` bigint(20) unsigned NOT NULL,
  `created_by` bigint(20) unsigned NOT NULL,
  `created_at` int(11) NOT NULL,
  `deleted_by` bigint(20) unsigned DEFAULT NULL,
  `deleted_at` int(11) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `guid_user_id` (`guid`,`user_id`)
);

-- enterprise_trash 表：企业回收站
CREATE TABLE `enterprise_trash` (
  `guid` varchar(255) NOT NULL,
  `team_id` bigint(20) unsigned NOT NULL,
  `created_by` bigint(20) unsigned NOT NULL,
  `created_at` int(11) NOT NULL,
  `deleted_by` bigint(20) unsigned DEFAULT NULL,
  `deleted_at` int(11) DEFAULT NULL,
  PRIMARY KEY (`guid`,`team_id`)
);
```

### 关键查询示例

#### 权限查询
```sql
-- 查询文件的所有协作者
SELECT fr.*, fa.* FROM file_role fr
LEFT JOIN file_admin fa ON fr.file_id = fa.file_id
WHERE fr.file_id = ?;

-- 查询用户在文件上的权限
SELECT role_id FROM file_role 
WHERE file_id = ? AND target_type = 1 AND target_id = ?
UNION
SELECT 4 as role_id FROM file_admin 
WHERE file_id = ? AND target_type = 1 AND target_id = ?;
```

#### 文件层级查询
```sql
-- 通过 tree 服务查询文件路径
-- tree.GetAncestors() -> 获取文件的所有祖先节点
-- tree.TraversalTree() -> 遍历树结构，填充 fileIDToRootNodeKey
```

---

## 总结

石墨文档的文件生命周期是一个高度复杂的系统，通过精心设计的权限继承、协作管理、分享控制和回收站机制，实现了灵活且安全的文件管理。

**核心设计原则：**

1. **权限优先级**：用户直接权限 > 继承权限 > 默认权限
2. **安全性**：多层权限检查，细粒度访问控制
3. **性能优化**：FileProcessor 批量处理，减少数据库查询
4. **业务灵活性**：支持个人、企业、外部协作等多种场景
5. **数据安全**：双层回收站设计，防止数据意外丢失

**关键技术特点：**

- **动态权限计算**：实时计算用户权限，支持复杂继承关系
- **批量处理机制**：FileProcessor 一次性处理多个文件的权限
- **配置驱动**：通过配置控制功能开关和业务逻辑
- **历史兼容性**：支持旧版桌面系统的平滑迁移

这套文件生命周期管理系统不仅满足了当前的业务需求，也为未来的功能扩展提供了良好的架构基础。
