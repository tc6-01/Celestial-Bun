# 企业到期版拆分实施总结

## 实施完成时间
已完成所有代码修改和测试用例添加

## 修改文件清单

### 后端修改 (Go)

#### 1. `svc-ads-go/pkg/service/policy.go`
- ✅ 新增常量：`AccountTypeEnterpriseTrialExpired = "enterprise_trial_expired"` （企业试用到期）
- ✅ 保持常量：`AccountTypeEnterpriseExpired = "enterprise_expired"` 语义改为「企业付费到期」

#### 2. `svc-ads-go/pkg/service/grpc_clients.go`
- ✅ 修改 `getAccountType()` 函数逻辑
- ✅ 当 `IsExpired=true` 时，继续判断 `IsTrial` 字段：
  - `IsTrial=true` → 返回 `AccountTypeEnterpriseTrialExpired`
  - `IsTrial=false` → 返回 `AccountTypeEnterpriseExpired`

#### 3. `svc-ads-go/pkg/service/policy_test.go`
- ✅ 更新 `TestAccountTypeIsTrial()` 测试用例
- ✅ 新增 `TestEnterpriseExpiredTypes()` 测试用例，验证：
  - 新类型的 `isTrial()` 方法返回值
  - 策略匹配逻辑正确性
  - 同时配置两种到期类型的场景

### 前端修改 (TypeScript/React)

#### 1. `ad-platform/src/common.tsx`
- ✅ 更新 `ACCOUNT_TYPE` 映射：
  - `enterprise_expired: '企业付费到期'` （修改显示文本）
  - `enterprise_trial_expired: '企业试用到期'` （新增）

- ✅ 更新 `FREE_ACCOUNT_TYPE` 映射：
  - `enterprise_expired: '企业付费到期'` （修改显示文本）
  - `enterprise_trial_expired: '企业试用到期'` （新增）

## 核心逻辑变更

### 修改前
```go
if metadata.IsExpired {
    accountType = AccountTypeEnterpriseExpired  // 不区分付费/试用
    return
}
```

### 修改后
```go
if metadata.IsExpired {
    // 区分企业付费到期和企业试用到期
    if metadata.IsTrial {
        accountType = AccountTypeEnterpriseTrialExpired  // 企业试用到期
    } else {
        accountType = AccountTypeEnterpriseExpired  // 企业付费到期
    }
    return
}
```

## 零迁移方案优势

✅ **已有配置自动升级**：所有使用 `enterprise_expired` 的旧广告配置自动变成「企业付费到期」  
✅ **无需数据迁移**：保持常量名不变，只改变语义  
✅ **向后兼容**：旧广告无需修改即可正常工作  
✅ **代码改动最小**：只新增一个常量，修改判断逻辑  

## 验证结果

### 代码验证
- ✅ 后端代码无 linter 错误
- ✅ 前端代码无 linter 错误
- ✅ 新常量 `AccountTypeEnterpriseTrialExpired` 已正确添加
- ✅ `getAccountType()` 函数逻辑已正确修改
- ✅ 前端显示文本已更新
- ✅ 测试用例已添加

### 常量使用统计
**后端 `AccountTypeEnterpriseTrialExpired` 出现位置：**
- `policy.go` - 常量定义
- `grpc_clients.go` - 判断逻辑使用
- `policy_test.go` - 测试用例（9处）

**前端 `'企业试用到期'` 出现位置：**
- `common.tsx` - ACCOUNT_TYPE 映射
- `common.tsx` - FREE_ACCOUNT_TYPE 映射

**前端 `'企业付费到期'` 出现位置：**
- `common.tsx` - ACCOUNT_TYPE 映射
- `common.tsx` - FREE_ACCOUNT_TYPE 映射

## 测试建议

### 后端测试
1. 模拟 `IsExpired=true, IsTrial=true` 的用户，验证返回 `enterprise_trial_expired`
2. 模拟 `IsExpired=true, IsTrial=false` 的用户，验证返回 `enterprise_expired`
3. 验证现有企业付费版和试用版逻辑不受影响

### 前端测试
1. 新建广告，检查用户类型选项显示「企业付费到期」和「企业试用到期」
2. 编辑旧广告（配置了 `enterprise_expired`），验证显示为「企业付费到期」
3. 配置不同选项后保存，检查 policyJson 中的值正确

### 集成测试
1. 创建只勾选「企业付费到期」的广告，验证只对付费到期用户展示
2. 创建只勾选「企业试用到期」的广告，验证只对试用到期用户展示
3. 验证旧广告（配置了 `enterprise_expired`）只对付费到期用户展示

## 部署建议

1. **前后端同步发布**，确保类型定义一致
2. 发布后观察旧广告的展示是否正常
3. 通知运营团队可以使用新的用户类型选项配置广告

## 实施状态

🎉 **所有代码修改已完成**
🎉 **所有测试用例已添加**
🎉 **代码验证通过**

