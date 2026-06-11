package main

import (
	"errors"
	"fmt"
)

// SDKVersion selects which nacos-sdk-go major version to use.
type SDKVersion string

const (
	SDKVersionV1 SDKVersion = "v1"
	SDKVersionV2 SDKVersion = "v2"
)

// NacosConfig holds the configuration for Nacos client.
//
// 鉴权优先级 (与 nacos-sdk-go 行为一致):
//  1. AccessKey/SecretKey 全部非空 -> 走阿里云 MSE / ACM 的 ak/sk 签名鉴权.
//  2. 否则回退到 Username/Password (开源 Nacos / MSE 开源控制台账号).
//
// 同时填 ak/sk 和 username/password 是允许的 (sdk 会优先 ak/sk),
// 但生产环境不建议混填, 容易在 audit 时产生歧义.
type NacosConfig struct {
	ServerAddr string
	Namespace  string
	Username   string
	Password   string
	// AccessKey / SecretKey 用于阿里云 MSE Nacos 开启 RAM 鉴权后的访问.
	// 来源: 阿里云账号 AccessKey ID / AccessKey Secret (或子账号).
	// 注意是 RAM 用户的 ak/sk, **不是** Nacos 实例的开源控制台密码.
	AccessKey  string
	SecretKey  string
	ReadOnly   bool
	SDKVersion SDKVersion
}

// HasAccessKey 当 ak/sk 都非空时返回 true, 表示应使用 ak/sk 鉴权.
func (c *NacosConfig) HasAccessKey() bool {
	return c.AccessKey != "" && c.SecretKey != ""
}

// ConfigItem is a single entry in a config page.
type ConfigItem struct {
	DataId string
	Group  string
}

// ConfigPage is a paginated list of config items, abstracted across SDK versions.
type ConfigPage struct {
	TotalCount int
	PageItems  []ConfigItem
}

// NacosClient is the SDK-version-agnostic interface used by the MCP tools.
type NacosClient interface {
	IsReadOnly() bool
	GetConfig(dataId, group string) (string, error)
	SearchConfig(search, group string) (*ConfigPage, error)
	ListConfigs(group string, pageNo, pageSize int) (*ConfigPage, error)
	PublishConfig(dataId, group, content, configType string) (bool, error)
	UpdateConfig(dataId, group, content, configType string) (bool, error)
	Close()
}

// ErrReadOnly is returned when a write operation is attempted in read-only mode
var ErrReadOnly = errors.New("nacos-mcp is running in read-only mode: publishing and modifying configs are not allowed")

// NewNacosClient dispatches to the right SDK implementation based on config.SDKVersion.
func NewNacosClient(config *NacosConfig) (NacosClient, error) {
	switch config.SDKVersion {
	case SDKVersionV1:
		return newNacosClientV1(config)
	case "", SDKVersionV2:
		return newNacosClientV2(config)
	default:
		return nil, fmt.Errorf("unsupported NACOS_SDK_VERSION %q (expected v1 or v2)", config.SDKVersion)
	}
}
