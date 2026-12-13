package conf

import "kratosv3-monorepo/pkg/configx"

// DynamicSettings 对应 Nacos bff-dynamic.yaml 里的 dynamic 节点
// nacos 上配置文件是这样的：
// dynamic:
//
//	maintenance_mode: false
//	maintenance_message: "WMS 系统维护中，请稍后再试"
//	allow_register: true
type DynamicSettings struct {
	MaintenanceMode    bool   `json:"maintenance_mode"`
	MaintenanceMessage string `json:"maintenance_message"`
	AllowRegister      bool   `json:"allow_register"`
}

// DynamicHolder 类型别名，方便 Wire 按类型注入
type DynamicHolder = configx.DynamicHolder[DynamicSettings]
