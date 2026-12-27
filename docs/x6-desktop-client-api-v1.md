---
title: X6 桌面客户端接入接口文档
subtitle: 一键登录 · 自动 API Key · 模型导入
date: 2026-12-24
---

# X6 桌面客户端接入接口文档

- 版本：v1（对应服务端分支 x6-console，sub2api v0.2.32 + X6 改动）
- 读者：桌面客户端（x6-desktop 等）开发者
- 状态：开发站可联调；生产地址 `https://x6.huibuluo.com`

> 本文所有字段名、错误码均取自服务端代码。示例里的数值（价格、余额、时间、token）只是示意，字段与结构与真实响应一致。

---

## 1. 概览

客户端要做的事只有三步：

1. **登录**：手机号短信验证码登录（新手机号自动注册），或邮箱 + 密码登录。拿到用户的 `access_token` / `refresh_token`。
2. **Bootstrap**：带 `access_token` 调 `POST /api/v1/client/bootstrap`，服务端为「这个用户 + 这台设备」找到或新建一把专属 API Key，一次性返回：完整 API Key、`base_url`、可调用模型及价格、账户余额与订阅。
3. **调用模型**：用这把 API Key 调 OpenAI 兼容接口 `<base_url>/chat/completions`。之后客户端**只需要 API Key**，用户 token 过期不影响调用模型。

计费对客户端透明：有生效中的订阅时先扣订阅额度，用完再扣账户余额。

### 1.1 流程图

```text
 客户端                                   X6 服务端
 ───────                                  ─────────
 [首次启动] 生成 device_id(UUID) 存本地
      │
      │  ① 人机验证（仅短信登录需要）
      │  GET  /x6h/challenge ───────────────▶ 返回 {key,image,thumb,n}
      │  （用户按顺序点 n 个图标）
      │  POST /x6h/verify {key,dots} ───────▶ 200 {"ok":true}
      │                                       + Set-Cookie: x6h=…（HttpOnly，15 分钟）
      │
      │  ② 发短信（带 x6h cookie）
      │  POST /api/v1/auth/sms/send ────────▶ {"message":"验证码已发送","countdown":60}
      │
      │  ③ 短信登录（新号自动注册）
      │  POST /api/v1/auth/sms/login ───────▶ {access_token, refresh_token, expires_in, user}
      │                                       或 {requires_2fa:true, temp_token}
      │                                         → POST /api/v1/auth/login/2fa
      │
      │  ④ 一键拿 key + 模型
      │  POST /api/v1/client/bootstrap ─────▶ {api_key, base_url, models[],
      │                                        user{balance, subscription}}
      │  （Authorization: Bearer <access_token>）
      │  api_key 存进系统钥匙串
      │
      │  ⑤ 调模型（只用 api_key）
      │  POST <base_url>/chat/completions ──▶ OpenAI 兼容响应
      │  （Authorization: Bearer <api_key>）
      │
      │  定期：GET /api/v1/client/models?device_id=…  刷新模型价目
      │  access_token 过期：POST /api/v1/auth/refresh 换新
      │  退出：POST /api/v1/client/logout {device_id, revoke_key}
```

---

## 2. 地址

| 环境 | 站点 | 管理接口前缀 | OpenAI 兼容网关 |
|---|---|---|---|
| 开发 | `https://test.huibuluo.com` | `https://test.huibuluo.com/api/v1` | `https://test.huibuluo.com/v1` |
| 生产 | `https://x6.huibuluo.com` | `https://x6.huibuluo.com/api/v1` | `https://x6.huibuluo.com/v1` |

- 开发站已实测（2026-12-24）：bootstrap、同设备复用、models、devices、logout 后 404 再 bootstrap 换新 Key、用返回的 Key 调 `zhipu/glm-5.3-discount` 均正常。
- 模型 id 带厂商前缀（如 `zhipu/glm-5.4-discount`），直接原样传给 `model` 字段。
- 网关地址不要写死：以 bootstrap 返回的 `base_url` 为准（服务端取后台「API 端点地址」设置，统一补成以 `/v1` 结尾；未设置时按请求的协议和主机推导）。
- 人机验证接口在站点根路径：`<站点>/x6h/challenge`、`<站点>/x6h/verify`（不在 `/api/v1` 下）。
- 全部走 HTTPS。

---

## 3. 通用约定

### 3.1 请求

- `Content-Type: application/json`，UTF-8。
- 需要登录的接口带 `Authorization: Bearer <access_token>`。
- 建议带 `Accept-Language: zh-CN`（分组/套餐名称按语言本地化）。
- **User-Agent 保持固定**（如 `x6-desktop/1.0.0 (macOS 15.2)`）。服务端可开启「会话绑定」：同一登录会话的 IP 或 UA 变化会使会话失效（见 §10）。

### 3.2 响应信封（/api/v1/* 业务接口）

成功：

```json
{ "code": 0, "message": "success", "data": { } }
```

失败（业务错误）：

```json
{ "code": 400, "message": "验证码错误或已过期", "reason": "SMS_CODE_INVALID" }
```

- `code` 等于 HTTP 状态码；**用 `reason` 判断具体错误**（稳定的大写常量），`message` 只用于展示。
- 部分错误还带 `metadata`（字符串键值对）。

### 3.3 两种例外格式

1. **认证中间件**（token 缺失/过期/无效等，出现在所有需登录的接口）：`code` 是字符串，没有 `reason`：

   ```json
   { "code": "TOKEN_EXPIRED", "message": "Token has expired" }
   ```

2. **限流**：

   - 登录类公开接口按 IP 的限流（`/auth/sms/send`、`/auth/sms/login`、`/auth/login`、`/auth/refresh` 等），HTTP 429：

     ```json
     { "error": "rate limit exceeded", "message": "Too many requests, please try again later" }
     ```

   - 登录后接口的面板全局限流，HTTP 429：`{ "code": "RATE_LIMITED", "message": "Too many requests, please slow down and try again later" }`
   - bootstrap 专属限流（每用户 10 次/分钟），HTTP 429：

     ```json
     { "code": 429, "message": "请求过于频繁，请稍后再试", "reason": "CLIENT_RATE_LIMITED" }
     ```

   以上 429 都带 `Retry-After`（秒）。

3. **人机验证未通过**（nginx 拦截，见 §4.4），HTTP 403：`{ "code": 403, "message": "请先完成人机验证" }`

---

## 4. 人机验证（短信发送前置）

`POST /api/v1/auth/sms/send` 前面挂着 nginx `auth_request`：请求必须带一个有效的 `x6h` cookie，否则直接返回 403，请求不会到达业务服务。`x6h` cookie 由人机验证服务（GoCaptcha 图形点选）在验证通过后下发。

> 开发站注：`/api/v1/auth/sms/send` 的 auth_request 规则在短信上线前配置；配置前该接口不校验 cookie。客户端请始终先走人机验证，两种状态下都能正常工作。

### 4.1 客户端实现方式（二选一）

- **A. 内嵌 WebView**：在一个小 WebView 里打开站点页面完成验证，让 WebView 与后续 API 请求**共享 cookie 存储**（或从 WebView 的 cookie store 读出 `x6h` 再塞进你的 HTTP 客户端）。适合不想自己画验证界面的情况。
- **B. 直接调 JSON 接口，自己渲染**（推荐，体验最好）：按下面的 JSON 约定取图、收集点击坐标、提交；HTTP 客户端开启 cookie jar，保存 `/x6h/verify` 响应里的 `Set-Cookie`，随后对同一站点的 `/api/v1/auth/sms/send` 自动带上。

### 4.2 取题：`GET /x6h/challenge`

无需参数。响应 200（`Cache-Control: no-store`）：

```json
{
  "key": "9f2c4e0a7b1d3c5e8f6a2b4c",
  "image": "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQ...",
  "thumb": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
  "n": 3
}
```

| 字段 | 说明 |
|---|---|
| `key` | 题目 ID，24 位十六进制。**3 分钟内有效**，只能提交一次 |
| `image` | 主图，data URI（可直接作为 `<img src>`；自己解码时去掉 `data:…;base64,` 前缀）。**坐标系 300 × 220 像素** |
| `thumb` | 提示小图：需要依次点击的图标顺序 |
| `n` | 需要点击的个数（当前为 3） |

生成失败时 500：`{"ok":false}`。

### 4.3 交题：`POST /x6h/verify`

用户在主图上**按 thumb 给出的顺序**点 n 次。把每次点击换算成主图原始坐标（`x = 点击x × 300 / 显示宽度`，`y = 点击y × 220 / 显示高度`，取整），按顺序拍平成一维数组 `[x1, y1, x2, y2, …]`（长度 = 2n）。

请求（请求体 ≤ 4 KB）：

```json
{ "key": "9f2c4e0a7b1d3c5e8f6a2b4c", "dots": [52, 131, 188, 64, 240, 170] }
```

- 成功 200：`{"ok":true}`，并下发 cookie：
  `Set-Cookie: x6h=<pass_id>.<expires_unix>.<hmac>; Path=/; Max-Age=900; HttpOnly; Secure; SameSite=Lax`
- 失败 400：`{"ok":false}`（点错、超时、key 不存在或已用过、请求体格式错误）。**失败后这道题作废**，重新 `GET /x6h/challenge`。
- 判定：每个点落在目标图标框内（含 5 px 容差）且顺序正确。

### 4.4 通行凭证的额度

一个 `x6h` cookie：**15 分钟有效**，期间可用于 **1 次**短信发送（以及 3 次注册类请求）。所以：

- 每点一次「获取验证码」前都要有一张没用过的通行凭证；60 秒后用户要重发，需要重新做一次人机验证。
- 凭证无效 / 过期 / 已用完时，`/api/v1/auth/sms/send` 返回 HTTP 403 `{"code":403,"message":"请先完成人机验证"}`（注意没有 `reason`），客户端应弹出验证后重试。

---

## 5. 短信验证码

### 5.1 发送：`POST /api/v1/auth/sms/send`

公开接口，需要 §4 的 `x6h` cookie。

请求：

```json
{ "phone": "13800138000", "scene": "login" }
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `phone` | 是 | 中国大陆 11 位手机号。服务端会去掉空格、`-`、`+86` / `86` 前缀，再校验 `^1[3-9]\d{9}$` |
| `scene` | 是 | 用途：`login`（登录，新号自动注册）、`register`（与 `login` 相同）、`reset`（找回密码）、`bind`（登录后绑定/更换手机号） |

客户端登录用 `scene: "login"`。

成功：

```json
{ "code": 0, "message": "success", "data": { "message": "验证码已发送", "countdown": 60 } }
```

`countdown`：客户端发送按钮的倒计时秒数。

限制（服务端）：

| 规则 | 值 | 超出时 |
|---|---|---|
| 同一手机号冷却 | 60 秒 | 429 `SMS_COOLDOWN` |
| 同一手机号每日 | 10 条 | 429 `SMS_DAILY_LIMIT` |
| 同一 IP 每日 | 20 条 | 429 `SMS_DAILY_LIMIT` |
| 接口按 IP | 5 次/分钟 | 429（§3.3 限流格式） |
| 验证码 | 6 位数字，5 分钟有效，输错 5 次作废 | 见 §5.2 |

错误：

| HTTP | reason | message | 说明 |
|---|---|---|---|
| 400 | （无） | 请输入手机号 | 请求体不是 JSON 或缺 `phone`/`scene`，`reason` 为空 |
| 400 | `PHONE_INVALID` | 请输入正确的 11 位中国大陆手机号 | |
| 400 | `SMS_SCENE_INVALID` | 无效的验证码用途 | |
| 403 | `SMS_DISABLED` | 短信验证暂未开放 | 后台未启用短信，客户端应隐藏短信登录（见 §5.4） |
| 403 | （无，nginx） | 请先完成人机验证 | §4.4 |
| 429 | `SMS_COOLDOWN` | 发送太频繁，请稍后再试 | |
| 429 | `SMS_DAILY_LIMIT` | 今日发送次数已达上限，请明天再试 | |
| 503 | `SMS_SEND_FAILED` | 短信发送失败，请稍后再试 | 运营商侧失败，本次不计入冷却/限额 |
| 503 | `SERVICE_UNAVAILABLE` | service temporarily unavailable | |

> `scene=reset` 时，未注册的手机号也返回同样的成功响应（不会真的发短信），防止枚举账号。

### 5.2 短信登录：`POST /api/v1/auth/sms/login`

公开接口。手机号已注册 → 登录；未注册且站点开放注册 → **自动注册并登录**。

请求：

```json
{
  "phone": "13800138000",
  "code": "482913",
  "invitation_code": "",
  "aff_code": "",
  "promo_code": ""
}
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `phone` | 是 | 同 §5.1 |
| `code` | 是 | 6 位短信验证码（scene=login 发的） |
| `invitation_code` | 否 | 注册邀请码。站点开启邀请制（公开设置 `invitation_code_enabled=true`）时，**新用户必填**；老用户登录忽略。兼容字段名 `invite_code` |
| `aff_code` | 否 | 邀请返利码（推广链接里的 aff） |
| `promo_code` | 否 | 注册优惠码 |

**成功（无二次验证）**：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "rt_3q9...",
    "expires_in": 86400,
    "token_type": "Bearer",
    "user": {
      "id": 1024,
      "email": "13800138000@phone.x6.local",
      "username": "",
      "role": "user",
      "balance": 0,
      "frozen_balance": 0,
      "concurrency": 5,
      "status": "active",
      "allowed_groups": [],
      "last_active_at": "2026-12-24T11:20:31Z",
      "created_at": "2026-12-24T11:20:31Z",
      "updated_at": "2026-12-24T11:20:31Z",
      "balance_notify_enabled": false,
      "balance_notify_threshold_type": "",
      "balance_notify_threshold": null,
      "balance_notify_extra_emails": [],
      "total_recharged": 0,
      "rpm_limit": 0,
      "phone_masked": "138****8000",
      "phone_bound": true
    }
  }
}
```

说明：

- `refresh_token`、`expires_in` 在极少数情况下（会话存储故障）可能缺省，此时只有 `access_token`；客户端应容忍。
- 手机号注册的用户 `email` 是占位地址 `<手机号>@phone.x6.local`（不能收信）。**展示时用 `phone_masked`**，不要显示这个邮箱。
- 响应里不区分「登录」还是「新注册」。

**需要二次验证（用户开了 TOTP）**：

```json
{
  "code": 0,
  "message": "success",
  "data": { "requires_2fa": true, "temp_token": "b1f0…", "user_email_masked": "138****8000" }
}
```

判断方法：`data.requires_2fa === true`（此时没有 `access_token`）。让用户输入身份验证器里的 6 位码，调：

`POST /api/v1/auth/login/2fa`

```json
{ "temp_token": "b1f0…", "totp_code": "123456" }
```

成功响应与上面「成功（无二次验证）」完全相同。失败：400 `Invalid or expired 2FA session`（temp_token 过期，回到登录），400 `TOTP_INVALID_CODE`，429 `TOTP_TOO_MANY_ATTEMPTS`。

**错误**：

| HTTP | reason | message |
|---|---|---|
| 400 | （无） | 请输入手机号和验证码 |
| 400 | `PHONE_INVALID` | 请输入正确的 11 位中国大陆手机号 |
| 400 | `SMS_CODE_INVALID` | 验证码错误或已过期 |
| 400 | `SMS_CODE_EXHAUSTED` | 验证码错误次数过多，请重新获取 |
| 400 | `INVITATION_CODE_REQUIRED` | invitation code is required（新用户、邀请制） |
| 400 | `INVITATION_CODE_INVALID` | invalid or used invitation code |
| 403 | `SMS_DISABLED` | 短信验证暂未开放 |
| 403 | `SMS_LOGIN_UNAVAILABLE` | 该手机号未注册，当前未开放注册 |
| 403 | `USER_NOT_ACTIVE` | 账号已被停用，请联系管理员 |
| 403 | `BACKEND_MODE_ADMIN_ONLY` | Backend mode is active. Only admin login is allowed. |
| 429 | （§3.3 格式） | 每 IP 20 次/分钟 |
| 503 | `SERVICE_UNAVAILABLE` | service temporarily unavailable |

### 5.3 邮箱 + 密码登录（备选）：`POST /api/v1/auth/login`

```json
{ "email": "user@example.com", "password": "******" }
```

- `email` 必须是邮箱格式（**手机号不能当账号走密码登录**；手机号用户请用短信登录）。
- 若后台开启了 Turnstile/腾讯验证码，还需 `turnstile_token` 或 `tencent_captcha_ticket` + `tencent_captcha_randstr`（X6 站点目前未启用）。
- 成功 / 二次验证分支的响应与 §5.2 相同。密码错误 401 `INVALID_CREDENTIALS`；账号停用 403 `USER_NOT_ACTIVE`。

### 5.4 先读公开设置：`GET /api/v1/settings/public`

不需要登录。客户端启动时读一次，决定登录界面显示什么：

| 字段 | 用途 |
|---|---|
| `sms_enabled` | `true` 才显示短信登录（短信已启用且配置齐全） |
| `registration_enabled` | 是否开放注册（关闭时新手机号会得到 `SMS_LOGIN_UNAVAILABLE`） |
| `invitation_code_enabled` | 是否邀请制（新用户需填邀请码） |
| `promo_code_enabled` | 是否显示优惠码输入框 |
| `totp_enabled` | 站点是否启用二次验证 |
| `api_base_url` | 后台配置的 API 端点（bootstrap 已替你处理，可忽略） |
| `backend_mode_enabled` | 后台模式（仅管理员可登录），为 `true` 时客户端无法使用 |
| `site_name` | 站点名 |

---

## 6. Token 有效期与刷新

### 6.1 有效期

- `access_token`：JWT，有效期 = 登录响应的 `expires_in` 秒（服务端默认配置 24 小时 = 86400；以返回值为准）。
- `refresh_token`：默认 30 天有效。
- 用户改密码、被停用、在网页端「退出所有会话」时，已有 token 立即失效。

**客户端拿到 API Key 之后，调用模型只用 API Key，不受 token 过期影响。** token 只在调用 `/api/v1/client/*` 等账户接口时需要。

### 6.2 刷新：`POST /api/v1/auth/refresh`

公开接口（不带 Authorization）。建议在 access_token 剩余不足 5 分钟时，或任何接口返回 `{"code":"TOKEN_EXPIRED"}` 时调用。

请求：

```json
{ "refresh_token": "rt_3q9..." }
```

成功：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "rt_8kd...",
    "expires_in": 86400,
    "token_type": "Bearer"
  }
}
```

- **轮转**：每次刷新都会返回**新的 refresh_token**，旧的立即作废。必须用新值覆盖本地存储。并发刷新时只有一个请求成功，其余得到 `REFRESH_TOKEN_INVALID` —— 客户端应保证同一时间只有一个刷新请求（加锁/单飞）。
- 每 IP 30 次/分钟。

错误（均为 §3.2 信封格式）：

| HTTP | reason | 处理 |
|---|---|---|
| 400 | （无） | 请求体缺 `refresh_token` |
| 401 | `REFRESH_TOKEN_INVALID` | 无效或已被使用 → 回到登录 |
| 401 | `REFRESH_TOKEN_EXPIRED` | 过期 → 回到登录 |
| 401 | `TOKEN_REVOKED` | 改过密码 → 回到登录 |
| 401 | `SESSION_BINDING_MISMATCH` | 会话绑定开启且 IP/UA 变化 → 回到登录 |
| 403 | `USER_NOT_ACTIVE` | 账号停用 |
| 403 | （无） | Backend mode is active. Only admin login is allowed. |
| 503 | `SERVICE_UNAVAILABLE` | 稍后重试 |

### 6.3 退出登录：`POST /api/v1/auth/logout`

```json
{ "refresh_token": "rt_8kd..." }
```

撤销该 refresh_token，响应 `{"code":0,"message":"success","data":{"message":"Logged out successfully"}}`。客户端退出时建议：先调 §7.3 `/client/logout`，再调本接口。

### 6.4 认证中间件错误（所有需登录接口）

格式见 §3.3，HTTP 401：

| code | 含义 | 处理 |
|---|---|---|
| `UNAUTHORIZED` | 没带 Authorization | 补上 |
| `INVALID_AUTH_HEADER` | 不是 `Bearer <token>` 格式 | 修正 |
| `EMPTY_TOKEN` | token 为空 | |
| `TOKEN_EXPIRED` | access_token 过期 | §6.2 刷新后重试一次 |
| `INVALID_TOKEN` | token 无效 | 回到登录 |
| `USER_NOT_FOUND` | 用户不存在 | 回到登录 |
| `USER_INACTIVE` | 账号被停用/封禁 | 提示联系客服 |
| `TOKEN_REVOKED` | 改密码后旧 token | 回到登录 |
| `SESSION_BINDING_MISMATCH` | 会话指纹（IP/UA）变化 | 回到登录 |

另：后台模式下普通用户访问登录后接口返回 403 `{"code":403,"message":"Backend mode is active. User self-service is disabled."}`。

---

## 7. 客户端接口 `/api/v1/client/*`

全部需要 `Authorization: Bearer <access_token>`，认证与 `/api/v1/user/*` 相同（被封禁用户、后台模式同样拦截）。

### 7.0 device_id 规则

- 客户端**首次安装**时生成一个 UUID（推荐 v4）作为 `device_id`，持久化在本地（与 API Key 一起放系统钥匙串，或应用数据目录），**重装前不要变**。
- 格式：8–64 个字符，只能是字母、数字和 `- _ . :`。服务端按**小写**比较（大小写不同视为同一台设备）。
- 同一用户 + 同一 `device_id` = 同一把 key；换账号登录会得到该账号自己的 key。

### 7.1 一键拿 Key：`POST /api/v1/client/bootstrap`

**每用户 10 次/分钟**。登录成功后调用一次；客户端启动时若本地已有 key，也可以再调一次来校验/更新（幂等，不会产生新 key）。

请求：

```json
{
  "device_id": "6f1c2a8e-3b7d-4c9a-8e21-0d5f4b3a2c10",
  "device_name": "杨的 MacBook",
  "client": "x6-desktop",
  "client_version": "1.0.0"
}
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `device_id` | 是 | §7.0 |
| `device_name` | 否 | 设备名，展示用，最长 64 字符（超出截断）。空则为「未命名设备」 |
| `client` | 否 | 客户端标识，最长 32 字符 |
| `client_version` | 否 | 客户端版本，最长 32 字符 |

服务端行为：

1. 找这个用户这台设备之前的 key：**存在、属于本人、状态 active、未过期** → 原样返回（`key_created=false`）。
2. 否则新建一把（`key_created=true`）：名称 `X6 客户端 · <device_name>`，绑定用户的默认分组（与网页「新建密钥」默认一致：「全部模型」复合分组），无额度上限、无过期时间。
3. 记录设备信息（设备名、客户端版本、IP、最后活跃时间）。

所以：用户在网页端停用/删除了这把 key、key 过期、或客户端用 `revoke_key=true` 退出过 → 下次 bootstrap 自动换一把新 key。

响应（`Cache-Control: no-store`）：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "api_key": "sk-8c1f0e4a9b2d47c3a6e5f1029b7d3c4e8a1f6b2c9d0e7f3a",
    "key_id": 3187,
    "key_name": "X6 客户端 · 杨的 MacBook",
    "key_created": true,
    "device_id": "6f1c2a8e-3b7d-4c9a-8e21-0d5f4b3a2c10",
    "base_url": "https://test.huibuluo.com/v1",
    "group": {
      "id": 2,
      "name": "全部模型",
      "platform": "composite",
      "rate_multiplier": 1,
      "peak_rate_enabled": false
    },
    "models": [
      {
        "id": "zhipu/glm-5.4-discount",
        "vendor": "zhipu",
        "billing_mode": "token",
        "currency": "USD",
        "rate_multiplier": 1,
        "input_price_per_mtok": 0.7,
        "output_price_per_mtok": 2.2,
        "cache_read_price_per_mtok": 0.13,
        "cache_write_price_per_mtok": 0.7,
        "pricing": { "billing_mode": "token", "input_price": 7e-7, "output_price": 2.2e-6, "cache_write_price": 7e-7, "cache_write_1h_price": 7e-7, "cache_write_12h_price": null, "cache_read_price": 1.3e-7, "image_input_price": null, "image_output_price": null, "per_request_price": null, "intervals": [] }
      },
      {
        "id": "deepseek/deepseek-flash-discount",
        "vendor": "deepseek",
        "billing_mode": "token",
        "currency": "USD",
        "rate_multiplier": 1,
        "input_price_per_mtok": 0.174,
        "output_price_per_mtok": 0.696,
        "cache_read_price_per_mtok": 0.00348,
        "cache_write_price_per_mtok": 0.174,
        "pricing": { "billing_mode": "token", "input_price": 1.74e-7, "output_price": 6.96e-7, "cache_write_price": 1.74e-7, "cache_write_1h_price": 1.74e-7, "cache_write_12h_price": null, "cache_read_price": 3.48e-9, "image_input_price": null, "image_output_price": null, "per_request_price": null, "intervals": [] }
      }
    ],
    "user": {
      "id": 1024,
      "display": "138****8000",
      "phone_masked": "138****8000",
      "balance": 12.5,
      "currency": "USD",
      "subscription": {
        "id": 77,
        "group_id": 9,
        "plan": "积分月卡 · 标准",
        "monthly_limit_usd": 30,
        "monthly_used_usd": 4.2,
        "monthly_remaining_usd": 25.8,
        "daily_limit_usd": null,
        "daily_used_usd": 0.8,
        "weekly_limit_usd": null,
        "weekly_used_usd": 4.2,
        "expires_at": "2027-01-23T11:20:31Z"
      },
      "subscriptions": [ { "id": 77, "group_id": 9, "plan": "积分月卡 · 标准", "monthly_limit_usd": 30, "monthly_used_usd": 4.2, "monthly_remaining_usd": 25.8, "daily_limit_usd": null, "daily_used_usd": 0.8, "weekly_limit_usd": null, "weekly_used_usd": 4.2, "expires_at": "2027-01-23T11:20:31Z" } ]
    }
  }
}
```

字段说明：

**顶层**

| 字段 | 类型 | 说明 |
|---|---|---|
| `api_key` | string | **完整 API Key**。只在这个接口返回；立即存入系统钥匙串，不要写日志 |
| `key_id` | int | key 的 ID（网页端「API 密钥」页可见同一把） |
| `key_name` | string | key 名称 |
| `key_created` | bool | 本次是否新建 |
| `device_id` | string | 规范化（小写）后的 device_id |
| `base_url` | string | OpenAI 兼容网关地址，已以 `/v1` 结尾 |
| `group` | object\|null | key 绑定的分组；模型目录取不到时为 null |
| `models` | array | 这把 key 能调用的模型（见下）；目录暂不可用时为 `[]`，key 照常返回，稍后用 §7.2 刷新 |
| `user` | object | 账户摘要 |

**group**

| 字段 | 说明 |
|---|---|
| `id` / `name` / `platform` | 分组 ID、名称（按 Accept-Language 本地化）、平台（`composite` = 多厂商复合分组） |
| `rate_multiplier` | 分组倍率 |
| `user_rate_multiplier` | 该用户的专属倍率（有才出现，优先于分组倍率） |
| `peak_rate_enabled` / `peak_start` / `peak_end` / `peak_rate_multiplier` | 高峰时段倍率（开启时才有后三项）；**不含在 `*_per_mtok` 里** |

**models[]**

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 模型 ID，调用时 `model` 填它 |
| `display_name` | string | 展示名（可能缺省，缺省就显示 `id`） |
| `vendor` | string | 厂商：`openai`、`anthropic`、`google`、`zhipu`、`moonshot`、`deepseek`、`alibaba`、`minimax`、`xiaomi`、`tencent`、`stepfun`、`xai`、`bytedance`、`baidu`；识别不了时回落为渠道平台名或 `other` |
| `platform` | string | 服务端实际路由的渠道平台（可能缺省） |
| `context_window` | int | 上下文窗口（token）。当前多数模型**不提供**，字段缺省 |
| `billing_mode` | string | `token`（按 token）、`per_request`（按次）、`image`（图片） |
| `currency` | string | 固定 `USD` |
| `rate_multiplier` | number | 下面价格已乘的倍率（用户专属倍率优先，否则分组倍率） |
| `input_price_per_mtok` | number\|null | 输入价，USD / 百万 token（已乘倍率；取后台给该模型定的价，与实际扣费一致），null = 未配置 |
| `output_price_per_mtok` | number\|null | 输出价，同上 |
| `cache_read_price_per_mtok` | number\|null | 缓存命中读取价，同上 |
| `cache_write_price_per_mtok` | number\|null | 缓存写入价（5 分钟档），同上 |
| `per_request_price` | number | 按次价（USD/次，已乘倍率），只有按次模型有 |
| `pricing` | object | 原始价目（**USD / token，未乘倍率**），与「模型广场」同口径；`intervals` 为长上下文阶梯（多档时给出，每档 `min_tokens`/`max_tokens`/`input_price`…） |
| `time_pricing` | object | 分时倍率 `{timezone, weekdays_only?, periods:[{start_time,end_time,multiplier}]}`，有才出现 |

> 模型列表与用这把 key 调 `GET <base_url>/models` 得到的列表一致（服务端走的是同一段代码）。价格是计费口径的实收价（不含高峰/分时倍率与长上下文阶梯的上浮，见 `group.peak_*`、`time_pricing`、`pricing.intervals`）。

**user**

| 字段 | 说明 |
|---|---|
| `id` | 用户 ID |
| `display` | 展示名：脱敏手机号，否则脱敏邮箱，否则用户名 |
| `phone_masked` / `email_masked` | 有才出现（手机号用户不返回占位邮箱） |
| `balance` | 账户余额（USD） |
| `currency` | `USD` |
| `subscription` | 当前优先扣费的订阅（多个生效订阅时取**最早到期**的那个，与扣费顺序一致）；没有订阅为 `null` |
| `subscriptions` | 全部生效中的订阅，结构同 `subscription`；没有为 `[]` |

**subscription**

| 字段 | 说明 |
|---|---|
| `id` / `group_id` | 订阅 ID、订阅分组 ID |
| `plan` | 套餐名（订阅分组名，本地化） |
| `monthly_limit_usd` / `monthly_used_usd` / `monthly_remaining_usd` | 本月额度 / 已用 / 剩余（USD 积分）；没有月度上限时 limit 和 remaining 为 null |
| `daily_limit_usd` / `daily_used_usd`、`weekly_limit_usd` / `weekly_used_usd` | 日、周额度（没有上限时 limit 为 null） |
| `expires_at` | 到期时间（RFC 3339，UTC） |

错误：

| HTTP | reason | message | 说明 |
|---|---|---|---|
| 400 | `CLIENT_INVALID_DEVICE_ID` | device_id 必填，8–64 位，只能包含字母、数字和 - _ . : | 请求体不是 JSON、缺 device_id 或格式不对 |
| 403 | `USER_NOT_ACTIVE` | user is not active | 账号停用 |
| 403 | `GROUP_NOT_ALLOWED` 等 | | 默认分组不允许该用户绑定（管理员配置问题） |
| 409 | `CLIENT_NO_DEFAULT_GROUP` | 没有可绑定的默认分组，请联系管理员 | |
| 429 | `CLIENT_RATE_LIMITED` | 请求过于频繁，请稍后再试 | 每用户 10 次/分钟，看 `Retry-After` |
| 401 | §6.4 | | token 问题 |
| 其他 | 创建 key 的通用限制 | | 例如用户 key 数量达到上限 |

### 7.2 刷新模型价目：`GET /api/v1/client/models?device_id=<device_id>`

不新建 key，只返回该设备当前 key 的模型目录。建议客户端启动时、以及每 6–24 小时刷新一次。

响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "key_id": 3187,
    "base_url": "https://test.huibuluo.com/v1",
    "group": { "id": 2, "name": "全部模型", "platform": "composite", "rate_multiplier": 1, "peak_rate_enabled": false },
    "models": [ { "id": "zhipu/glm-5.4-discount", "vendor": "zhipu", "billing_mode": "token", "currency": "USD", "rate_multiplier": 1, "input_price_per_mtok": 0.7, "output_price_per_mtok": 2.2, "cache_read_price_per_mtok": 0.13, "cache_write_price_per_mtok": 0.7 } ]
  }
}
```

`models[]` 结构同 §7.1。不返回 key 明文。

错误：

| HTTP | reason | 处理 |
|---|---|---|
| 400 | `CLIENT_INVALID_DEVICE_ID` | 缺 `device_id` 或格式错 |
| 404 | `CLIENT_DEVICE_NOT_FOUND` | 该设备没 bootstrap 过、已登出，或 key 已被停用/删除/过期 → 调 §7.1 bootstrap 重新拿 key |
| 503 | `CLIENT_MODELS_UNAVAILABLE` | 目录暂不可用，稍后重试 |

### 7.3 设备登出：`POST /api/v1/client/logout`

请求：

```json
{ "device_id": "6f1c2a8e-3b7d-4c9a-8e21-0d5f4b3a2c10", "revoke_key": true }
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `device_id` | 是 | |
| `revoke_key` | 否，默认 false | `true`：把这台设备的 key 置为停用（`inactive`，网页端可见、可重新启用），下次 bootstrap 会发新 key。`false`：只记录登出，key 保持可用，下次 bootstrap 返回同一把 |

建议：用户主动「退出账号」时用 `true`；只是切换界面/暂时登出用 `false`。客户端无论哪种都应删除本地保存的 key 和 token。

响应：

```json
{ "code": 0, "message": "success", "data": { "device_id": "6f1c2a8e-3b7d-4c9a-8e21-0d5f4b3a2c10", "key_id": 3187, "key_revoked": true } }
```

错误：400 `CLIENT_INVALID_DEVICE_ID`；404 `CLIENT_DEVICE_NOT_FOUND`（这台设备没有记录）。

### 7.4 设备列表：`GET /api/v1/client/devices`

列出当前用户的客户端设备（最近活跃在前，最多 200 条），供「设备管理」界面使用。不返回 key 明文。

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "device_id": "6f1c2a8e-3b7d-4c9a-8e21-0d5f4b3a2c10",
        "device_name": "杨的 MacBook",
        "client": "x6-desktop",
        "client_version": "1.0.0",
        "status": "active",
        "key_id": 3187,
        "key_name": "X6 客户端 · 杨的 MacBook",
        "key_masked": "sk-8c1f…3f3a",
        "key_status": "active",
        "key_last_used_at": "2026-12-24T11:40:02Z",
        "last_ip": "203.0.113.24",
        "last_seen_at": "2026-12-24T11:20:31Z",
        "created_at": "2026-12-24T11:20:31Z"
      }
    ]
  }
}
```

| 字段 | 说明 |
|---|---|
| `status` | `active`（可用）、`logged_out`（已登出）、`key_disabled`（key 被停用/过期/删除） |
| `key_id` | 关联的 key ID（可能为 null） |
| `key_name` / `key_masked` / `key_status` / `key_last_used_at` | key 还在时才出现 |
| `logged_out_at` | 登出时间，登出过才出现 |

---

## 8. 调用模型

用 bootstrap 返回的 `api_key` 和 `base_url`，按 OpenAI 接口格式调用。**这里不再用 access_token。**

### 8.1 Chat Completions

```bash
curl https://test.huibuluo.com/v1/chat/completions \
  -H "Authorization: Bearer $X6_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "zhipu/glm-5.4-discount",
    "messages": [
      {"role": "system", "content": "你是一个乐于助人的助手。"},
      {"role": "user", "content": "用一句话介绍你自己"}
    ],
    "stream": true
  }'
```

- `model` 取 `models[].id`。
- 支持 `stream: true`（SSE，`data: {...}` 行，以 `data: [DONE]` 结束）。
- 响应与 OpenAI Chat Completions 格式一致。

### 8.2 列模型（可选）

```bash
curl https://test.huibuluo.com/v1/models -H "Authorization: Bearer $X6_API_KEY"
```

返回 `{"object":"list","data":[{"id":"zhipu/glm-5.4-discount",...}]}`，与 bootstrap 的 `models[].id` 同一集合（但不带价格）。

### 8.3 网关错误格式

网关（`/v1/*`）有两类错误：

1. **API Key 鉴权 / 额度检查**（请求还没转发到模型）：`{"code":"<字符串>","message":"..."}`

   ```json
   { "code": "INSUFFICIENT_BALANCE", "message": "Insufficient account balance" }
   ```

2. **模型调用过程中的错误**：OpenAI 错误格式 `{"error":{"type":"...","message":"..."}}`。

常见鉴权错误：

| HTTP | code | 含义 | 客户端处理 |
|---|---|---|---|
| 401 | `INVALID_API_KEY` / `API_KEY_REQUIRED` | key 无效或缺失（含已删除） | 调 §7.1 bootstrap 换新 key（需要有效 access_token，没有就让用户重新登录） |
| 401 | `API_KEY_DISABLED` | key 被停用 | 同上 |
| 401 | `USER_INACTIVE` / `USER_NOT_FOUND` | 账号停用 / 不存在 | 提示联系客服 |
| 403 | `API_KEY_EXPIRED` | key 过期 | bootstrap 换新 key |
| 403 | `INSUFFICIENT_BALANCE` | 余额不足（且没有可用订阅额度） | 提示充值 |
| 403 | `GROUP_NOT_ALLOWED` | 分组不再允许该用户使用 | 联系客服 |
| 429 | `API_KEY_QUOTA_EXHAUSTED` 或 OpenAI 格式 `insufficient_quota` | 额度用尽 | 提示充值 |
| 429 | `INVALID_AUTH_RATE_LIMITED` | 短时间内无效 key 尝试过多 | 停止重试，检查 key |
| 429 / 5xx / 529 | （OpenAI 格式） | 频率限制或上游暂时不可用 | 退避重试 |

---

## 9. 错误码速查

| reason / code | HTTP | 出处 | 含义 |
|---|---|---|---|
| `请先完成人机验证`（message，无 reason） | 403 | nginx | 缺少/无效/已用完的 `x6h` 通行凭证 |
| `PHONE_INVALID` | 400 | 短信 | 手机号格式错误 |
| `SMS_SCENE_INVALID` | 400 | 短信 | scene 非法 |
| `SMS_DISABLED` | 403 | 短信 | 短信未启用 |
| `SMS_COOLDOWN` | 429 | 短信 | 60 秒内重复发送 |
| `SMS_DAILY_LIMIT` | 429 | 短信 | 手机号/IP 当日上限 |
| `SMS_SEND_FAILED` | 503 | 短信 | 运营商发送失败 |
| `SMS_CODE_INVALID` | 400 | 短信登录 | 验证码错误或过期 |
| `SMS_CODE_EXHAUSTED` | 400 | 短信登录 | 输错 5 次，需重新获取 |
| `SMS_LOGIN_UNAVAILABLE` | 403 | 短信登录 | 新号且未开放注册 |
| `INVITATION_CODE_REQUIRED` | 400 | 注册 | 邀请制需邀请码 |
| `INVITATION_CODE_INVALID` | 400 | 注册 | 邀请码无效/已用 |
| `INVALID_CREDENTIALS` | 401 | 密码登录 | 邮箱或密码错误 |
| `USER_NOT_ACTIVE` | 403 | 登录/刷新/bootstrap | 账号停用 |
| `BACKEND_MODE_ADMIN_ONLY` | 403 | 登录 | 后台模式 |
| `TOTP_INVALID_CODE` | 400 | 二次验证 | 动态码错误 |
| `TOTP_TOO_MANY_ATTEMPTS` | 429 | 二次验证 | 尝试过多 |
| `REFRESH_TOKEN_INVALID` | 401 | 刷新 | 无效/已使用 |
| `REFRESH_TOKEN_EXPIRED` | 401 | 刷新 | 过期 |
| `TOKEN_REVOKED` | 401 | 刷新/认证 | 改过密码 |
| `SESSION_BINDING_MISMATCH` | 401 | 刷新/认证 | IP/UA 变化导致会话失效 |
| `UNAUTHORIZED` / `INVALID_AUTH_HEADER` / `EMPTY_TOKEN` | 401 | 认证 | Authorization 头问题 |
| `TOKEN_EXPIRED` | 401 | 认证 | access_token 过期，刷新后重试 |
| `INVALID_TOKEN` / `USER_NOT_FOUND` | 401 | 认证 | 重新登录 |
| `USER_INACTIVE` | 401 | 认证 | 账号停用/封禁 |
| `RATE_LIMITED` | 429 | 登录后接口 | 面板全局限流 |
| `CLIENT_INVALID_DEVICE_ID` | 400 | client | device_id 缺失或格式错 |
| `CLIENT_DEVICE_NOT_FOUND` | 404 | client | 设备无记录/已登出/key 不可用 → bootstrap |
| `CLIENT_NO_DEFAULT_GROUP` | 409 | client | 没有可绑定的默认分组 |
| `CLIENT_RATE_LIMITED` | 429 | client | bootstrap 每用户 10 次/分钟 |
| `CLIENT_MODELS_UNAVAILABLE` | 503 | client | 模型目录暂不可用 |
| `SERVICE_UNAVAILABLE` | 503 | 通用 | 稍后重试 |

---

## 10. 安全与实现建议

1. **API Key 存系统钥匙串**：macOS Keychain、Windows Credential Manager（DPAPI）、Linux Secret Service（libsecret）。不要明文写配置文件，不要打日志、不要上报崩溃日志。`refresh_token` 同样放钥匙串。
2. **device_id 稳定**：首次安装生成一次并持久化；不要用硬件序列号、MAC 地址等可识别信息（用随机 UUID）。重装后换新 device_id 会生成新 key，旧设备 key 可在网页端或 §7.4/§7.3 清理。
3. **只在 bootstrap 拿明文 key**：其他接口都不返回明文。本地 key 丢失就再 bootstrap 一次（同设备返回同一把）。
4. **单飞刷新 token**：refresh_token 一次性，并发刷新会让除第一个外的请求失败（§6.2）。
5. **固定 User-Agent**：服务端可能开启会话绑定（IP 或 UA 变化即作废登录会话）。UA 固定可避免客户端升级小版本以外的误伤；IP 变化（换网络）仍可能触发，此时让用户重新登录即可 —— **已拿到的 API Key 不受影响**。
6. **退出账号**：`/client/logout`（`revoke_key: true`）→ `/auth/logout` → 清除本地 key、token。
7. **人机验证不要自动化**：不要尝试程序识别验证码；`x6h` cookie 是 HttpOnly，WebView 方案下从 cookie store 读取，JSON 方案下由 HTTP 客户端 cookie jar 自动管理。
8. **HTTPS 校验**：不要关闭证书校验；不要把 key 放在 URL 查询参数里。
9. **价格展示**：以 `*_per_mtok`（USD/百万 token，已乘倍率）为主；高峰/分时倍率另行提示（`group.peak_*`、`time_pricing`）。订阅剩余额度看 `user.subscription.monthly_remaining_usd`。

---

## 附录 A：最小接入伪代码

```text
on_first_launch:
    device_id = keychain.get("x6.device_id") or keychain.set("x6.device_id", uuid4())

login_with_sms(phone):
    ch = GET  /x6h/challenge
    dots = ui.ask_user_to_click(ch.image, ch.thumb, ch.n)      # 坐标换算到 300x220
    r  = POST /x6h/verify {key: ch.key, dots}                  # cookie jar 保存 x6h
    if !r.ok: retry with new challenge
    POST /api/v1/auth/sms/send {phone, scene:"login"}          # 403 → 重新人机验证
    code = ui.ask_code(countdown)
    res = POST /api/v1/auth/sms/login {phone, code, invitation_code?}
    if res.data.requires_2fa:
        res = POST /api/v1/auth/login/2fa {temp_token, totp_code}
    keychain.set("x6.refresh_token", res.data.refresh_token)
    access_token = res.data.access_token

bootstrap():
    b = POST /api/v1/client/bootstrap {device_id, device_name, client:"x6-desktop", client_version}
    keychain.set("x6.api_key", b.data.api_key)
    config.base_url = b.data.base_url
    ui.models = b.data.models
    ui.account = b.data.user

chat(messages, model):
    POST {base_url}/chat/completions  Authorization: Bearer {api_key}
    on 401: bootstrap() then retry once (refresh access_token first if TOKEN_EXPIRED)
```

## 附录 B：服务端实现备注（给后端同事）

- 设备关联存在表 `x6_client_devices`（迁移 `901_x6_client_devices.sql`，唯一键 `(user_id, device_id)`）；key 本身就是普通 API Key，网页端「API 密钥」页可见、可停用/删除。
- 同设备并发 bootstrap：进程内按 (user, device) 加锁 + 数据库 upsert；多实例部署时极端并发下可能多建一把 key，后写入的那把生效，前一把成为普通闲置 key。
- 服务端日志只记录 `api_key_id`，不记录 key 明文。
