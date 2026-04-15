# JWT 配置和使用说明

## 配置说明

在 `dpilot-dev.yaml` 或 `dpilot-prod.yaml` 配置文件中添加 JWT 配置：

```yaml
jwt:
  secret: "your_jwt_secret_here"  # JWT 密钥，建议使用强随机字符串
  expireHours: 168                # Token 过期时间（小时），168小时 = 7天
```

## 配置结构

JWT 配置已添加到 `EnvConfig` 结构中：

```go
type EnvConfig struct {
    // ... 其他配置
    Jwt struct {
        Secret      string  // JWT 密钥
        ExpireHours int     // Token 过期时间（小时）
    }
    // ...
}
```

## API 接口

### 1. 公开接口（无需认证）

#### 用户登录
- **URL**: `POST /v1/login`
- **请求体**:
```json
{
    "username": "用户名",
    "password": "密码"
}
```
- **响应**:
```json
{
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 168
}
```

#### 用户注册
- **URL**: `POST /v1/register`
- **请求体**:
```json
{
    "username": "用户名",
    "password": "密码"
}
```
- **响应**:
```json
{
    "message": "注册成功"
}
```

### 2. 需要认证的接口

所有 `/v1/auth/*` 路径下的接口都需要 JWT 认证。

#### 请求头设置
```
Authorization: Bearer <your_jwt_token>
```

#### 示例：受保护的接口
- **URL**: `POST /v1/auth/dify/func`
- **请求头**: `Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...`

### 3. 需要管理员权限的接口

所有 `/v1/auth/admin/*` 路径下的接口需要管理员权限（role = "admin"）。

## JWT 工具类使用

### 生成 Token

```go
import "github.com/sohu-mptc/dpilot/server/pkg/utils/jwtutils"

token, err := jwtutils.GenerateToken(
    userID,      // 用户ID
    username,    // 用户名
    role,        // 角色：user 或 admin
    secret,      // JWT 密钥
    expireHours, // 过期时间（小时）
)
```

### 解析 Token

```go
claims, err := jwtutils.ParseToken(tokenString, secret)
if err != nil {
    // Token 无效或已过期
}

// 获取用户信息
userID := claims.UserID
username := claims.Username
role := claims.Role
```

### 密码加密

```go
// 加密密码
hashedPassword, err := jwtutils.HashPassword(password)

// 验证密码
isValid := jwtutils.CheckPassword(password, hashedPassword)
```

## 中间件说明

### AuthMiddleware - JWT 认证中间件

验证请求头中的 JWT token，并将用户信息存入上下文。

```go
router.Use(middleware.AuthMiddleware(jwtSecret))
```

在 handler 中获取用户信息：

```go
func (h *Handler) SomeHandler(c *gin.Context) {
    userID, _ := c.Get("user_id")
    username, _ := c.Get("username")
    role, _ := c.Get("role")
    
    // 使用用户信息
}
```

### AdminMiddleware - 管理员权限中间件

检查用户是否具有管理员权限（必须在 AuthMiddleware 之后使用）。

```go
adminGroup := authGroup.Group("/admin")
adminGroup.Use(middleware.AdminMiddleware())
```

## 使用示例

### 客户端请求示例

```bash
# 1. 登录获取 token
curl -X POST http://localhost:10030/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password123"}'

# 响应: {"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...","expires_in":168}

# 2. 使用 token 访问受保护的接口
curl -X POST http://localhost:10030/v1/auth/dify/func \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"key":"value"}'
```

### JavaScript 示例

```javascript
// 登录
const loginResponse = await fetch('http://localhost:10030/v1/login', {
    method: 'POST',
    headers: {
        'Content-Type': 'application/json',
    },
    body: JSON.stringify({
        username: 'admin',
        password: 'password123'
    })
});

const { token } = await loginResponse.json();

// 使用 token 访问受保护的接口
const response = await fetch('http://localhost:10030/v1/auth/dify/func', {
    method: 'POST',
    headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
    },
    body: JSON.stringify({
        key: 'value'
    })
});
```

## 注意事项

1. **密钥安全**: `jwt.secret` 应该使用强随机字符串，不要使用简单的密码
2. **生产环境**: 在生产环境中，建议使用环境变量或密钥管理服务来存储 JWT 密钥
3. **Token 存储**: 客户端应该安全地存储 token（如 localStorage 或 httpOnly cookie）
4. **过期时间**: 根据业务需求调整 `expireHours`，建议不要设置过长
5. **HTTPS**: 生产环境中应该使用 HTTPS 来保护 token 传输
6. **用户验证**: `auth_handler.go` 中的登录和注册逻辑是示例代码，需要根据实际业务需求实现数据库操作

## 依赖

项目已包含以下依赖：

- `github.com/golang-jwt/jwt/v5` - JWT token 生成和解析
- `golang.org/x/crypto` - 密码加密（bcrypt）
- `github.com/gin-gonic/gin` - HTTP 框架
