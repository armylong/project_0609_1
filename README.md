# ERP System - 进销存管理系统

## 项目简介

一个功能完整的企业进销存管理系统后端服务，涵盖产品管理、仓库管理、供应商/客户管理、采购订单/退货、销售订单/退货、库存管理（库存流水/盘点）、财务管理（付款/收款/账目）、操作日志、数据报表（仪表盘/销售报表/采购报表/库存报表）等核心业务模块。采用 Go 语言开发，基于 Gin 框架构建 RESTful API，使用 SQLite 作为持久化存储，无需外部中间件依赖，可通过 Dockerfile 独立启动运行。

## 技术栈

- **语言**: Go 1.22
- **Web 框架**: Gin
- **数据库**: SQLite (modernc.org/sqlite - 纯 Go 实现，无 CGO 依赖)
- **认证**: JWT (golang-jwt/jwt/v5)
- **参数校验**: validator/v10

## 项目结构

```
erp-system/
├── main.go                          # 应用入口
├── config.yaml                      # 配置文件
├── Dockerfile                       # Docker 构建
├── config/                          # 配置加载
│   └── config.go
├── internal/                        # 核心业务代码
│   ├── handler/                     # HTTP 请求处理
│   │   ├── auth.go                  # 认证 (登录/个人信息/密码修改)
│   │   ├── product.go               # 产品/分类管理
│   │   ├── order.go                 # 采购/销售订单与退货
│   │   ├── partner.go               # 供应商/客户管理
│   │   └── inventory.go             # 库存/盘点管理
│   ├── middleware/                   # 中间件 (JWT认证/角色权限/CORS/日志/恢复)
│   │   └── middleware.go
│   ├── model/                       # 数据模型
│   │   ├── user.go                  # 用户模型
│   │   ├── product.go               # 产品/分类模型
│   │   ├── warehouse.go             # 仓库模型
│   │   ├── supplier.go              # 供应商模型
│   │   ├── customer.go              # 客户模型
│   │   ├── purchase.go              # 采购订单/退货模型
│   │   ├── sales.go                 # 销售订单/退货模型
│   │   ├── inventory.go             # 库存/流水/盘点模型
│   │   ├── finance.go               # 付款/收款/账目/操作日志模型
│   │   └── report.go                # 报表/仪表盘模型
│   ├── repository/                  # 数据访问层
│   │   ├── user.go
│   │   ├── product.go
│   │   ├── partner.go
│   │   ├── purchase.go
│   │   ├── sales.go
│   │   ├── inventory.go
│   │   └── finance.go
│   ├── router/                      # 路由定义
│   │   └── router.go
│   └── service/                     # 业务逻辑层
│       ├── auth.go
│       ├── user.go
│       ├── product.go
│       ├── partner.go
│       ├── purchase.go
│       ├── sales.go
│       ├── inventory.go
│       ├── finance.go
│       └── report.go
└── pkg/                             # 公共工具包
    ├── database/                    # 数据库初始化与迁移
    │   └── sqlite.go
    ├── response/                    # 统一响应格式
    │   └── response.go
    ├── utils/                       # 工具函数 (密码哈希/订单号生成)
    │   └── utils.go
    └── validator/                   # 参数校验器
        └── validator.go
```

## 功能模块

### 1. 用户与认证
- 用户登录 (JWT Token)
- 个人信息查看
- 密码修改/重置
- 用户管理 (增删改查)
- 基于角色的权限控制 (admin/manager/warehouse/accountant/sales)

### 2. 产品管理
- 产品增删改查
- 产品分类管理 (树形结构)
- 分类图标/排序

### 3. 仓库管理
- 仓库增删改查
- 仓库列表/详情

### 4. 供应商管理
- 供应商增删改查
- 供应商列表/详情

### 5. 客户管理
- 客户增删改查
- 客户列表/详情

### 6. 采购管理
- 采购订单创建/提交/审批/取消
- 采购退货创建/提交/审批
- 采购订单明细管理

### 7. 销售管理
- 销售订单创建/提交/审批/发货/完成/取消
- 销售退货创建/提交/审批
- 销售订单明细管理

### 8. 库存管理
- 库存查询 (按仓库/产品)
- 库存流水记录
- 库存盘点 (创建/完成/取消)
- 自动库存变动 (采购入库/销售出库)

### 9. 财务管理
- 付款记录管理
- 收款记录管理
- 财务账户管理
- 财务报表

### 10. 操作日志
- 操作日志记录
- 管理员日志查询

### 11. 数据报表
- 仪表盘统计 (总览数据)
- 销售报表 (按时间/产品/客户)
- 采购报表 (按时间/产品/供应商)
- 库存报表 (库存分布/预警)

## 数据库设计

共 15 张数据表：

| 表名 | 说明 |
|------|------|
| users | 用户表 |
| product_categories | 产品分类表 |
| products | 产品表 |
| warehouses | 仓库表 |
| suppliers | 供应商表 |
| customers | 客户表 |
| purchase_orders | 采购订单表 |
| purchase_order_items | 采购订单明细表 |
| purchase_returns | 采购退货表 |
| purchase_return_items | 采购退货明细表 |
| sales_orders | 销售订单表 |
| sales_order_items | 销售订单明细表 |
| sales_returns | 销售退货表 |
| sales_return_items | 销售退货明细表 |
| inventory | 库存表 |
| inventory_movements | 库存流水表 |
| stock_checks | 盘点表 |
| stock_check_items | 盘点明细表 |
| payments | 付款记录表 |
| receipts | 收款记录表 |
| finance_accounts | 财务账户表 |
| operation_logs | 操作日志表 |

## API 概览

### 认证
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/login | 用户登录 |
| GET | /api/v1/auth/profile | 个人信息 |
| PUT | /api/v1/auth/password | 修改密码 |

### 产品管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/products | 产品列表 |
| GET | /api/v1/products/:id | 产品详情 |
| POST | /api/v1/products | 创建产品 |
| PUT | /api/v1/products/:id | 更新产品 |
| GET | /api/v1/products/categories/tree | 分类树 |

### 采购管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/purchases/orders | 采购订单列表 |
| POST | /api/v1/purchases/orders | 创建采购订单 |
| PUT | /api/v1/purchases/orders/:id/submit | 提交订单 |
| PUT | /api/v1/purchases/orders/:id/approve | 审批订单 |

### 销售管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/sales/orders | 销售订单列表 |
| POST | /api/v1/sales/orders | 创建销售订单 |
| PUT | /api/v1/sales/orders/:id/ship | 发货 |
| PUT | /api/v1/sales/orders/:id/complete | 完成 |

### 库存管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/inventory | 库存列表 |
| GET | /api/v1/inventory/movements | 库存流水 |
| POST | /api/v1/inventory/checks | 创建盘点 |

### 财务管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/finance/payments | 付款列表 |
| POST | /api/v1/finance/payments | 创建付款 |
| GET | /api/v1/finance/receipts | 收款列表 |
| GET | /api/v1/finance/report | 财务报表 |

### 报表
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/reports/dashboard | 仪表盘 |
| GET | /api/v1/reports/sales | 销售报表 |
| GET | /api/v1/reports/purchases | 采购报表 |
| GET | /api/v1/reports/inventory | 库存报表 |

## 快速开始

### 环境要求
- Go 1.22+

### 本地运行

```bash
cd erp-system
go mod tidy
go run main.go
```

服务默认启动在 `http://localhost:8080`

### Docker 运行

```bash
docker build -t erp-system .
docker run -d -p 8080:8080 erp-system
```

### 默认账号
- 管理员: `admin` / `admin123`

## 订单状态流转

### 采购订单
```
草稿(0) → 已提交(1) → 已审批(2) → 已入库(3)
   ↓
已取消(4)
```

### 销售订单
```
草稿(0) → 已提交(1) → 已审批(2) → 已发货(3) → 已完成(4)
   ↓
已取消(5)
```

## 可构造的开发任务示例

1. 为采购订单添加批量导入功能
2. 实现库存预警自动通知
3. 新增销售报价单功能
4. 添加产品多单位换算支持
5. 实现财务对账功能
6. 为报表添加数据导出 (Excel/CSV)
7. 新增供应商评级系统
8. 实现多仓库调拨功能
9. 添加审批流程自定义配置
10. 实现产品批次管理与追溯
