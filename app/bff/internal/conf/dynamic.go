package conf

import (
	"kratosv3-monorepo/pkg/configx"
	pkgmw "kratosv3-monorepo/pkg/middleware"
)

// DynamicSettings 对应 Nacos 动态配置中心中的 `dynamic` 节点（支持零重启实时热更新）。
//
// ============================================================================
// 新环境 Nacos 完整配置示例（可直接复制粘贴到 Nacos 控制台）：
//   - Namespace : kratos（对应 app/bff/configs/config.yaml 中的 registry.nacos.namespace_id）
//   - Group     : DEFAULT_GROUP
//   - Data ID   : bff-dynamic.yaml（必须保留 .yaml 后缀，Kratos 据此选择 YAML 解码器）
//   - 配置格式  : YAML
//   - 独立文件版: 仓库根目录 deploy/nacos/bff-dynamic.yaml
// ============================================================================
//
// dynamic:
//   # 1. 全站维护开关：true 时 BFF 直接拦截所有请求返回 503
//   maintenance_mode: false
//   maintenance_message: "系统例行升级维护中，请 5 分钟后再试"
//
//   # 2. 新用户注册开关：false 时精准拦截 /v1/auth/register 返回 403
//   allow_register: true
//
//   # 3. 运行期热切日志级别：debug / info / warn / error（无锁生效，排障神器）
//   log_level: "info"
//
//   # 4. 规则驱动的多维度、双模式动态路由限流（新增/删除/调整任意接口均无需改代码或重启）
//   rate_limit:
//     enabled: true
//     # 全局默认限流引擎：
//     #   - "local" : 单机内存令牌桶（微秒级零网络开销，内置 TTL+容量上限防 OOM）
//     #   - "redis" : Redis + Lua 集群分布式令牌桶（多副本精确共享总配额；Redis 异常自动降级为 local）
//     default_mode: "local"
//     key_prefix: "app:rl"
//     rules:
//       # 示例 0：图形验证码接口按 IP 限流（防刷图消耗 CPU / Redis 内存）
//       - operation: "/api.bff.v1.AuthService/GetCaptcha"
//         scope: "ip"
//         mode: "local"
//         qps: 5
//         burst: 10
//       # 示例 A：登录接口防单 IP 暴力破解（按客户端 IP 隔离，走 Redis 集群统一计数）
//       - operation: "/api.bff.v1.AuthService/Login"
//         scope: "ip"
//         mode: "redis"
//         qps: 5
//         burst: 10
//       # 示例 B：注册接口按 IP 严格限流（走单机内存模式）
//       - operation: "/api.bff.v1.AuthService/Register"
//         scope: "ip"
//         mode: "local"
//         qps: 2
//         burst: 5
//       # 示例 C：管理员新增用户接口按已登录用户 ID 隔离（防单账号脚本刷接口）
//       - operation: "/api.bff.v1.AuthService/CreateUser"
//         scope: "user"
//         mode: "local"
//         qps: 5
//         burst: 10
//       # 示例 D：全接口通配符兜底规则（未单独配置的接口统一按单 IP 限制 100 QPS）
//       - operation: "*"
//         scope: "ip"
//         qps: 100
//         burst: 200
type DynamicSettings struct {
	MaintenanceMode    bool                  `json:"maintenance_mode"`    // 是否开启全站维护模式（true 返回 503）
	MaintenanceMessage string                `json:"maintenance_message"` // 维护模式提示文案
	AllowRegister      bool                  `json:"allow_register"`      // 是否允许公开注册（false 返回 403）
	LogLevel           string                `json:"log_level"`           // 动态日志级别（debug/info/warn/error）
	RateLimit          pkgmw.RateLimitConfig `json:"rate_limit"`          // 动态路由限流规则表（支持 local/redis 双模式切换）
}

// DynamicHolder 基于泛型 atomic.Pointer 的无锁热更新配置容器别名，方便 Wire 按类型注入
type DynamicHolder = configx.DynamicHolder[DynamicSettings]

// DefaultDynamicSettings 当 Nacos 首次未配置或部分字段缺省时的安全兜底默认值
func DefaultDynamicSettings(defaultLogLevel string) DynamicSettings {
	return DynamicSettings{
		MaintenanceMode:    false,
		MaintenanceMessage: "系统维护中，请稍后再试",
		AllowRegister:      true,
		LogLevel:           defaultLogLevel,
		RateLimit: pkgmw.RateLimitConfig{
			Enabled:     true,
			DefaultMode: pkgmw.RateLimitModeLocal,
			KeyPrefix:   "app:rl",
			Rules: []pkgmw.RateLimitRule{
				{
					Operation: "/api.bff.v1.AuthService/GetCaptcha",
					Scope:     pkgmw.RateLimitScopeIP,
					Mode:      pkgmw.RateLimitModeLocal,
					QPS:       5,
					Burst:     10,
				},
				{
					Operation: "/api.bff.v1.AuthService/Login",
					Scope:     pkgmw.RateLimitScopeIP,
					Mode:      pkgmw.RateLimitModeLocal,
					QPS:       5,
					Burst:     10,
				},
				{
					Operation: "/api.bff.v1.AuthService/Register",
					Scope:     pkgmw.RateLimitScopeIP,
					Mode:      pkgmw.RateLimitModeLocal,
					QPS:       2,
					Burst:     5,
				},
				{
					Operation: "*",
					Scope:     pkgmw.RateLimitScopeIP,
					QPS:       100,
					Burst:     200,
				},
			},
		},
	}
}
