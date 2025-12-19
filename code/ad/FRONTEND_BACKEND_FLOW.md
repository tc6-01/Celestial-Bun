# 前后端广告保存和编辑流程

## 📊 完整数据流图

```mermaid
sequenceDiagram
    participant 用户 as 运营人员
    participant 前端UI as 前端界面<br/>(AdUpload.tsx)
    participant API as 前端API层<br/>(api.ts)
    participant 后端路由 as 后端路由<br/>(router.go)
    participant 后端控制器 as 后端控制器<br/>(admin.go)
    participant 后端服务 as 后端服务<br/>(ad.go)
    participant 数据库 as MySQL数据库
    
    Note over 用户,数据库: 新建广告流程
    
    用户->>前端UI: 1. 填写广告表单<br/>勾选用户类型
    Note right of 前端UI: 用户类型选项：<br/>✓ 企业付费到期<br/>✓ 企业试用到期
    
    前端UI->>前端UI: 2. 构建 policyJson
    Note right of 前端UI: {<br/>  accountTypesV2: [<br/>    "enterprise_expired",<br/>    "enterprise_trial_expired"<br/>  ],<br/>  minViews: 100,<br/>  allowUrls: [...],<br/>  ...<br/>}
    
    前端UI->>API: 3. 调用 api.addAd(submitData)
    Note right of API: PUT /api/admin/ads<br/>Content-Type: application/x-www-form-urlencoded
    
    API->>后端路由: 4. HTTP PUT 请求
    Note right of API: 参数:<br/>- name: 广告名称<br/>- position: 广告位置<br/>- policyJson: JSON字符串<br/>- imagesJson: 图片信息<br/>- ...
    
    后端路由->>后端控制器: 5. adminController.New(c)
    
    后端控制器->>后端控制器: 6. 解析表单参数
    Note right of 后端控制器: c.PostForm("policyJson")<br/>获取 policyJson 字符串
    
    后端控制器->>后端服务: 7. Service.NewAd(ad)
    Note right of 后端控制器: ad.Policy = policyJson 字符串
    
    后端服务->>数据库: 8. 插入广告记录
    Note right of 后端服务: INSERT INTO ads<br/>(name, policy, ...) VALUES<br/>(name, policyJson, ...)
    
    数据库-->>后端服务: 9. 返回广告ID
    
    后端服务->>后端服务: 10. ad.ToDTO()
    Note right of 后端服务: 将广告转换为DTO对象
    
    后端服务-->>后端控制器: 11. 返回 AdDTO
    后端控制器-->>后端路由: 12. JSON响应
    后端路由-->>API: 13. HTTP 200 OK
    API-->>前端UI: 14. 返回广告对象
    前端UI-->>用户: 15. 显示成功提示
    
    Note over 用户,数据库: 编辑广告流程
    
    用户->>前端UI: 16. 打开编辑页面
    前端UI->>API: 17. api.getAdInfo({id})
    API->>后端路由: 18. GET /api/admin/ads/:id
    后端路由->>后端控制器: 19. adminController.GetOne(c)
    后端控制器->>后端服务: 20. Service.ListAdmin(params)
    后端服务->>数据库: 21. SELECT * FROM ads WHERE id=?
    数据库-->>后端服务: 22. 返回广告数据
    后端服务->>后端服务: 23. ad.ToAdminDTO()
    Note right of 后端服务: GetPolicyFromJSON(ad.Policy)<br/>将 policyJson 字符串<br/>解析为 Policy 对象
    后端服务-->>后端控制器: 24. 返回 AdAdminDTO
    Note right of 后端服务: policy.accountTypesV2 = [<br/>  "enterprise_expired",<br/>  "enterprise_trial_expired"<br/>]
    后端控制器-->>API: 25. JSON响应
    API-->>前端UI: 26. 返回广告详情
    前端UI->>前端UI: 27. 回填表单数据
    Note right of 前端UI: initialValue: policy.accountTypesV2<br/>显示已勾选的用户类型
    
    用户->>前端UI: 28. 修改表单并保存
    前端UI->>API: 29. api.updateAd(updateAd, {id})
    API->>后端路由: 30. PATCH /api/admin/ads/:id
    后端路由->>后端控制器: 31. adminController.Modify(c)
    后端控制器->>后端服务: 32. Service.UpdateAd(ad)
    后端服务->>数据库: 33. UPDATE ads SET policy=? WHERE id=?
    数据库-->>后端服务: 34. 更新成功
    后端服务-->>后端控制器: 35. 返回更新后的DTO
    后端控制器-->>API: 36. JSON响应
    API-->>前端UI: 37. 返回成功
    前端UI-->>用户: 38. 显示成功提示
```

## 🔍 详细技术说明

### 1. 前端保存广告请求

#### **文件位置**
- `ad-platform/src/containers/AdUpload.tsx` - 第 357-489 行

#### **关键代码**
```typescript
handleSubmitAd = () => {
  validateFields(async (err: any, informValues: any) => {
    const {
      accountTypesV2 = [],  // 用户勾选的用户类型数组
      minViews,
      allowUrls,
      // ... 其他字段
    } = informValues;

    // 构建 policyJson 对象
    const policyJson: model.PolicyJsonModel = {
      minIpRank,
      minViews,
      allowUrls: Array.isArray(allowUrls) ? allowUrls : allowUrls.split('\n'),
      accountTypesV2,  // 包含 ["enterprise_expired", "enterprise_trial_expired"]
      disallowUIDs,
      allowUIDs,
    };

    // 准备提交数据
    const submitData: model.AddAdInput = {
      name,
      position: positionInput,
      policyJson: JSON.stringify(policyJson),  // 转为JSON字符串
      // ... 其他字段
    };

    // 发送请求
    if (!id || action === 'copy') {
      await api.addAd(submitData);  // 新建广告
    } else {
      await api.updateAd(submitData, { id: data.id });  // 更新广告
    }
  });
};
```

#### **HTTP 请求格式**

**新建广告：**
```http
PUT /api/admin/ads
Content-Type: application/x-www-form-urlencoded

name=测试广告&position=pc_small_blue_bar&policyJson={"accountTypesV2":["enterprise_expired","enterprise_trial_expired"],"minViews":100}&...
```

**更新广告：**
```http
PATCH /api/admin/ads/2020022100012
Content-Type: application/x-www-form-urlencoded

name=测试广告&policyJson={"accountTypesV2":["enterprise_trial_expired"]}&...
```

---

### 2. 后端处理请求

#### **路由配置**
文件：`svc-ads-go/pkg/router/router.go`

```go
adminGroup := router.Group("/admin/ads")
{
    adminGroup.PUT("", adminController.New)      // 新建广告
    adminGroup.PATCH("/:id", adminController.Modify)  // 更新广告
    adminGroup.GET("/:id", adminController.GetOne)    // 获取广告详情
}
```

#### **控制器处理**
文件：`svc-ads-go/pkg/router/api/admin.go`

**新建广告（第 33-103 行）：**
```go
func (o AdminController) New(c *gin.Context) {
    // 从表单中获取 policyJson 字符串
    policyJson := strings.TrimSpace(c.PostForm("policyJson"))
    
    ad := &service.Ad{
        ID:       o.Service.NewID(),
        Name:     strings.TrimSpace(c.PostForm("name")),
        Position: strings.TrimSpace(c.PostForm("position")),
        Policy:   policyJson,  // 直接存储 JSON 字符串
        // ... 其他字段
    }
    
    if dto, err := o.Service.NewAd(ad); err == nil {
        c.JSON(http.StatusOK, dto)
    }
}
```

**更新广告（第 149-228 行）：**
```go
func (o AdminController) Modify(c *gin.Context) {
    adID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
    ad := o.Service.GetAdByID(adID)
    
    // 更新 policyJson
    ad.Policy = strings.TrimSpace(c.PostForm("policyJson"))
    
    if dto, err := o.Service.UpdateAd(ad); err == nil {
        c.JSON(http.StatusOK, dto)
    }
}
```

**获取广告详情（第 106-123 行）：**
```go
func (o AdminController) GetOne(c *gin.Context) {
    id := c.Param("id")
    params := &service.ListAdminParams{
        ID:    id,
        Limit: 1,
    }
    dtos, count := o.Service.ListAdmin(params)
    if count == 1 {
        c.JSON(http.StatusOK, dtos[0])  // 返回 AdAdminDTO
    }
}
```

---

### 3. 后端解析和使用 policyJson

#### **数据模型**
文件：`svc-ads-go/pkg/service/policy.go`

```go
// Policy 展现策略
type Policy struct {
    MinViews       interface{}        `json:"minViews"`
    AllowURLs      []string           `json:"allowUrls"`
    AccountTypes   []AccountType      `json:"accountTypesV2"`  // 对应前端的 accountTypesV2
    AllowUIDs      string             `json:"allowUIDs"`
    AllowUIDMap    map[int64]struct{} `json:"-"`
    DisallowUIDs   string             `json:"disallowUIDs"`
    DisallowUIDMap map[int64]struct{} `json:"-"`
}

// GetPolicyFromJSON 从JSON字符串解析策略对象
func GetPolicyFromJSON(policyStr string) *Policy {
    if policyStr == "" {
        return newDefaultPolicy()
    }
    var policy Policy
    if err := json.Unmarshal([]byte(policyStr), &policy); err != nil {
        return newDefaultPolicy()
    }
    // 解析 UID 列表为 map
    if len(policy.AllowUIDs) > 0 {
        policy.AllowUIDMap = splitToMap(policy.AllowUIDs, "\n")
    }
    if len(policy.DisallowUIDs) > 0 {
        policy.DisallowUIDMap = splitToMap(policy.DisallowUIDs, "\n")
    }
    return &policy
}
```

#### **转换为 DTO**
文件：`svc-ads-go/pkg/service/models.go`

```go
func (ad Ad) ToAdminDTO() AdAdminDTO {
    var clientConfig map[string]interface{}
    _ = json.Unmarshal([]byte(ad.ClientConfig), &clientConfig)
    
    // 将 JSON 字符串解析为 Policy 对象
    policy := GetPolicyFromJSON(ad.Policy)
    
    var images []Image
    _ = json.Unmarshal([]byte(ad.Images), &images)
    
    return AdAdminDTO{
        // ... 其他字段
        Policy: policy,  // Policy 对象，包含 accountTypesV2 数组
    }
}
```

#### **匹配用户类型**
文件：`svc-ads-go/pkg/service/grpc_clients.go`

```go
func (g *GRPCClients) CanShowAdsOnUser(ctx context.Context, userID int64, policy *Policy) (bool, string) {
    // 获取用户的账户类型
    accountType, err := g.GetAccountType(ctx, userID)
    if err != nil {
        return false, "get_account_type_fails: " + err.Error()
    }
    
    // 检查策略中是否包含该账户类型
    return policy.HasAccountType(accountType), fmt.Sprintf("accountType:%s", accountType)
}
```

文件：`svc-ads-go/pkg/service/policy.go`

```go
// HasAccountType 检查账户类型是否在策略列表中
func (p Policy) HasAccountType(accountType AccountType) (has bool) {
    if len(p.AccountTypes) == 0 {
        return false
    }
    for _, v := range p.AccountTypes {
        if accountType == v {
            return true
        }
    }
    return false
}
```

---

## 🎯 关键数据示例

### 前端发送的 policyJson（新方案）

```json
{
  "accountTypesV2": [
    "enterprise_expired",        // 企业付费到期
    "enterprise_trial_expired"   // 企业试用到期
  ],
  "minViews": 100,
  "allowUrls": [
    "https://shimo.im/docs/xxx"
  ],
  "disallowUIDs": "123\n456",
  "allowUIDs": ""
}
```

### 数据库存储格式

```sql
-- ads 表中的 policy 字段（TEXT 类型）
{
  "accountTypesV2": ["enterprise_expired", "enterprise_trial_expired"],
  "minViews": 100,
  "allowUrls": ["https://shimo.im/docs/xxx"],
  "disallowUIDs": "123\n456",
  "allowUIDs": ""
}
```

### 后端返回的 AdAdminDTO

```json
{
  "id": 2020022100012,
  "name": "测试广告",
  "position": "pc_small_blue_bar",
  "policy": {
    "accountTypesV2": [
      "enterprise_expired",        // 前端显示为「企业付费到期」
      "enterprise_trial_expired"   // 前端显示为「企业试用到期」
    ],
    "minViews": 100,
    "allowUrls": ["https://shimo.im/docs/xxx"],
    "disallowUIDs": "123\n456",
    "allowUIDs": ""
  },
  "images": [...],
  "stats": {...}
}
```

---

## 🔄 广告展示时的匹配流程

```mermaid
flowchart TD
    Start[用户访问文档] --> GetAds[获取当前位置的广告列表]
    GetAds --> GetUserType[调用 GetAccountType<br/>获取用户账户类型]
    
    GetUserType --> CheckExpired{IsEnterprise &&<br/>IsExpired?}
    CheckExpired -->|是| CheckTrial{IsTrial?}
    CheckExpired -->|否| OtherTypes[其他用户类型]
    
    CheckTrial -->|是| TrialExpired[AccountType =<br/>enterprise_trial_expired]
    CheckTrial -->|否| PaidExpired[AccountType =<br/>enterprise_expired]
    
    TrialExpired --> MatchPolicy[遍历广告的 Policy]
    PaidExpired --> MatchPolicy
    OtherTypes --> MatchPolicy
    
    MatchPolicy --> CheckMatch{Policy.AccountTypes<br/>包含用户类型?}
    CheckMatch -->|是| ShowAd[展示广告]
    CheckMatch -->|否| NextAd[检查下一个广告]
    
    NextAd --> MatchPolicy
    ShowAd --> End[返回广告列表]
```

---

## ✅ 实施后的效果

### 零迁移方案的优势

1. **旧广告自动升级**
   - 数据库中存储的 `"accountTypesV2": ["enterprise_expired"]` 
   - 自动匹配**企业付费到期**用户（因为常量名保持不变）
   - 不会匹配**企业试用到期**用户

2. **新广告灵活配置**
   - 可单独勾选「企业付费到期」
   - 可单独勾选「企业试用到期」
   - 可同时勾选两者

3. **前端显示优化**
   - 旧广告编辑时显示「企业付费到期」（已勾选）
   - 新广告可选择「企业付费到期」或「企业试用到期」

---

## 📝 总结

### 前端保存流程
1. 用户勾选用户类型（如「企业付费到期」、「企业试用到期」）
2. 构建 `policyJson` 对象，包含 `accountTypesV2` 数组
3. 调用 `api.addAd()` 或 `api.updateAd()`，发送 `policyJson` 的 JSON 字符串

### 后端处理流程
1. 接收 `policyJson` 字符串参数
2. 直接存储到数据库的 `policy` 字段（TEXT 类型）
3. 返回广告详情时，调用 `GetPolicyFromJSON()` 解析为 `Policy` 对象
4. 展示广告时，调用 `HasAccountType()` 匹配用户的账户类型

### 核心机制
- **前端→后端**：JSON 字符串传输
- **后端存储**：TEXT 字段存储 JSON
- **后端使用**：解析为 Go 结构体，使用数组匹配
- **零迁移**：保持常量名不变，改变语义

