# GoGrabTask API

[English](API.md) | [简体中文](API.zh-CN.md)

JSON 接口统一使用 `/api/v1` 前缀。登录成功后会设置 HttpOnly Cookie；API 客户端
也可以发送 `Authorization: Bearer <token>`。

错误响应格式统一为：

```json
{
  "error": {
    "code": "invalid_transition",
    "message": "The task is no longer in a state that allows this action."
  }
}
```

## 公开接口

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/healthz` | 进程健康检查 |
| `GET` | `/readyz` | PostgreSQL 和 Redis 就绪检查 |
| `GET` | `/api/v1/meta` | 产品版本、语言和协议 |
| `POST` | `/api/v1/auth/login` | 创建登录会话 |
| `GET` | `/api/v1/public/settings` | 查询公开看板访问方式 |
| `GET` | `/api/v1/public/tasks` | 只读任务列表；设置密码后通过 `X-Public-Password` 发送 |

## 登录后接口

使用初始密码创建、或被重置为临时密码的用户，只能调用 `/auth/me`、`/auth/logout`
和 `/auth/change-password`。完成改密前，其他接口会返回
`password_change_required`。

使用 Cookie 登录的浏览器写请求同时受到 `SameSite=Lax`、精确来源校验和 CORS
白名单保护；非浏览器客户端建议使用 `Authorization: Bearer <token>`。

### 会话与用户

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/auth/me` | 当前用户 |
| `POST` | `/auth/logout` | 注销当前会话 |
| `POST` | `/auth/change-password` | 修改自己的密码 |
| `GET` | `/users` | 查询权限范围内的团队用户 |
| `POST` | `/users` | 创建用户 |
| `PATCH` | `/users/:id` | 修改角色、部门、资料或启用状态 |
| `POST` | `/users/:id/reset-password` | 生成临时密码并注销该用户会话 |

### 任务

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/dashboard/stats` | 查询实时流程数量 |
| `GET` | `/weeks` | 查询包含任务的 ISO 周 |
| `GET` | `/tasks` | 筛选和分页查询任务 |
| `POST` | `/tasks` | 创建任务 |
| `GET` | `/tasks/export` | 将当前筛选结果导出为 UTF-8 CSV |
| `GET` | `/tasks/:id` | 任务详情 |
| `PATCH` | `/tasks/:id` | 编辑任务或重新提交被退回任务 |
| `DELETE` | `/tasks/:id` | 删除任务 |
| `GET` | `/tasks/:id/events` | 审计时间线 |
| `POST` | `/tasks/:id/review` | 通过或退回新任务 |
| `POST` | `/tasks/:id/window` | 开启或关闭单个抢单窗口 |
| `POST` | `/tasks/:id/claim` | 原子抢单 |
| `POST` | `/tasks/:id/return` | 将自己的任务退回任务池 |
| `POST` | `/tasks/:id/transfer` | 转交任务 |
| `POST` | `/tasks/:id/submission` | Multipart 成果说明和可选材料 |
| `POST` | `/tasks/:id/submission-review` | 通过、要求修改或废止 |
| `GET` | `/tasks/:id/material` | 下载成果材料 |
| `POST` | `/task-windows/batch` | 按 ISO 周批量开启或关闭 |

任务列表查询参数：

- `page`、`page_size`
- `week_key`
- `status`
- `department`
- `search`
- `scope=mine|created|review`

### 志愿与设置

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/preferences?week_key=...` | 查询个人或管理范围内的志愿 |
| `PUT` | `/preferences/me` | 覆盖当前用户的有序志愿 |
| `POST` | `/preferences/assign` | 执行某一周的公平分配 |
| `PUT` | `/settings/public` | 配置公开任务看板 |
| `GET` | `/ws` | 登录鉴权实时 WebSocket |

## 请求示例

`GET /api/v1/meta` 还会返回构建版本、提交号、UTC 构建时间、是否启用演示数据和
当前上传大小限制。

登录：

```bash
curl -c cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' \
  http://localhost:8080/api/v1/auth/login
```

创建任务：

```bash
curl -b cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "检查客服操作手册",
    "description": "检查责任人并移除过期步骤。",
    "points": 3,
    "department": "Platform",
    "week_key": "2026W30",
    "scheduled_at": "2026-07-27T01:00:00Z",
    "claim_deadline": "2026-08-02T10:00:00Z"
  }' \
  http://localhost:8080/api/v1/tasks
```

抢单：

```bash
curl -b cookies.txt -X POST \
  http://localhost:8080/api/v1/tasks/TASK_UUID/claim
```

提交成果：

```bash
curl -b cookies.txt \
  -F 'feedback=已更新全部责任人并删除七条过期步骤。' \
  -F 'material=@./evidence.zip' \
  http://localhost:8080/api/v1/tasks/TASK_UUID/submission
```
