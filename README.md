# 32-asset-management 企业资产管理

纯 Go 标准库（`net/http` + stdlib）实现的企业资产管理系统，零第三方依赖，开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 或
go build -o /tmp/assetmgmt ./cmd/server && /tmp/assetmgmt
```

环境变量：`PORT`（默认 8080）、`ADDR`、`MAX_PAGE_SIZE`（默认 100）、`LOG_LEVEL`。

> 金额字段单位均为「分」（int64），例如 8000 元写作 `800000`。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/categories` | 创建分类 |
| GET | `/api/categories` | 分类列表（parent_id/status/keyword 筛选 + 分页） |
| GET | `/api/categories/{id}` | 分类详情 |
| PUT | `/api/categories/{id}` | 更新分类 |
| DELETE | `/api/categories/{id}` | 删除分类 |
| POST | `/api/assets` | 创建资产（校验分类存在、code 唯一） |
| GET | `/api/assets` | 资产列表（category_id/status/location/keyword 筛选 + 分页） |
| GET | `/api/assets/{id}` | 资产详情 |
| PUT | `/api/assets/{id}` | 更新资产 |
| DELETE | `/api/assets/{id}` | 删除资产（领用中不可删） |
| POST | `/api/allocations` | 领用资产（资产须 idle，领用后置 in_use） |
| GET | `/api/allocations` | 领用列表（asset_id/status/user_name/department 筛选） |
| GET | `/api/allocations/{id}` | 领用详情 |
| POST | `/api/allocations/{id}/overdue` | 标记领用逾期 |
| POST | `/api/allocations/{id}/return` | 归还（生成归还记录，资产回 idle/maintenance） |
| GET | `/api/returns` | 归还记录列表 |
| GET | `/api/returns/{id}` | 归还记录详情 |
| POST | `/api/stocktakes` | 创建盘点 |
| GET | `/api/stocktakes` | 盘点列表 |
| GET | `/api/stocktakes/{id}` | 盘点详情 |
| POST | `/api/stocktakes/{id}/finish` | 完成盘点（draft→done） |
| DELETE | `/api/stocktakes/{id}` | 删除盘点 |
| GET | `/api/stats/overview` | 概览统计（按分类/状态统计资产、领用统计） |

## 统一响应

```json
{"code":0,"message":"ok","data":...}
```

错误码：`400` 校验失败、`404` 不存在、`409` 冲突、`500` 内部错误。

## 目录结构

```
origin/
├── cmd/server/main.go
├── internal/
│   ├── app/        # 依赖装配
│   ├── config/     # 环境变量配置
│   ├── model/      # 领域模型 + 校验 + 状态机
│   ├── store/      # Store 接口 + 内存实现
│   ├── service/    # 业务逻辑
│   └── handler/    # HTTP 路由 + DTO
└── pkg/            # httpx / idgen / logger
```
