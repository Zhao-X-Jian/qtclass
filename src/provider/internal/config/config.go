// Package config 提供集中化环境变量配置。
package config

import (
	"strings"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	qtconfig "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
)

// Config 是服务端全部配置。
// 上游三个：qtcloud-auth（身份）、qtcloud-course（课程/课时内容实体与展示投影）、
// qtcloud-learn（班级与报名）；qtclass 只聚合，不自持内容、不设侧车存储。
// 众包云（qtcloud-crowd）已不再接入：任务面随 Lite 实践页一并下线。
type Config struct {
	Addr             string // 监听地址，默认 ":8080"
	APIBaseURL       string // API 网关基址（QTCLASS_API_BASE_URL），派生身份云 / 课程云 / 学习云
	ContentDir       string // 本地夹具目录（QTCLASS_CONTENT_DIR）：开发与 e2e 直读，为空全走上游 HTTP
	CourseDir        string // 课程云导出目录（QTCLASS_COURSE_DIR）：本地直读 courses.json / lessons.json；为空时用 ContentDir/cloud
	PayBaseURL       string // 支付云基址（QTCLOUD_PAY_API_BASE）：留空则支付代理不可用
	AuthClientID     string // qtcloud-auth 服务账号 client_id（QTCLOUD_AUTH_CLIENT_ID）
	AuthClientSecret string // qtcloud-auth 服务账号 client_secret（QTCLOUD_AUTH_CLIENT_SECRET）
	AuthJWKSURL      string // 身份云 JWKS 端点（QTCLASS_AUTH_JWKS_URL）；留空取 <AuthBase>/jwks
	AuthPublicKey    string // 身份云公钥（QTCLASS_AUTH_PUBLIC_KEY，PEM 或 base64(PEM) 单行）；配了则不做 JWKS 拉取
}

// Load 从环境变量加载配置，缺失时使用默认值。
func Load() *Config {
	return &Config{
		Addr:             qtconfig.OS().String("LISTEN_ADDR", ":8080"),
		APIBaseURL:       qtconfig.OS().String("QTCLASS_API_BASE_URL", "https://api.quanttide.com"),
		ContentDir:       qtconfig.OS().String("QTCLASS_CONTENT_DIR", ""),
		CourseDir:        qtconfig.OS().String("QTCLASS_COURSE_DIR", ""),
		PayBaseURL:       qtconfig.OS().String("QTCLOUD_PAY_API_BASE", ""),
		AuthClientID:     qtconfig.OS().String("QTCLOUD_AUTH_CLIENT_ID", ""),
		AuthClientSecret: qtconfig.OS().String("QTCLOUD_AUTH_CLIENT_SECRET", ""),
		AuthJWKSURL:      qtconfig.OS().String("QTCLASS_AUTH_JWKS_URL", ""),
		AuthPublicKey:    qtconfig.OS().String("QTCLASS_AUTH_PUBLIC_KEY", ""),
	}
}

// PayEnabled 支付代理是否可用：支付云基址、auth 服务账号与身份云基址都配了才启用，缺一项不影响既有接口。
func (c *Config) PayEnabled() bool {
	return strings.TrimSpace(c.PayBaseURL) != "" &&
		strings.TrimSpace(c.AuthClientID) != "" &&
		strings.TrimSpace(c.AuthClientSecret) != "" &&
		strings.TrimSpace(c.AuthBase()) != ""
}

// AuthBase 身份云上游基址（qtcloud-auth）。
func (c *Config) AuthBase() string { return identity.AuthBaseURL(c.APIBaseURL) }

// AuthJWKS 身份云公钥端点：QTCLASS_AUTH_JWKS_URL 优先，缺省取 <AuthBase>/jwks。
func (c *Config) AuthJWKS() string {
	if url := strings.TrimSpace(c.AuthJWKSURL); url != "" {
		return url
	}
	base := strings.TrimSpace(c.AuthBase())
	if base == "" {
		return ""
	}
	return strings.TrimRight(base, "/") + "/jwks"
}

// CourseBase 课程云基址（内容实体上游，<base>/qtcloud-course）。
func (c *Config) CourseBase() string { return strings.TrimRight(c.APIBaseURL, "/") + "/qtcloud-course" }

// LearnBase 学习云基址（班级与报名上游，<base>/qtcloud-learn）。
func (c *Config) LearnBase() string { return strings.TrimRight(c.APIBaseURL, "/") + "/qtcloud-learn" }
