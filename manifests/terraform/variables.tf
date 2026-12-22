variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtclass"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "image" {
  description = "FC 容器镜像（ACR 地址）。由 CI 注入"
  type        = string
}

variable "api_base_url" {
  description = "上游 API 网关基址（QTCLASS_API_BASE_URL）：课程云与学习云分别派生 /qtcloud-course、/qtcloud-learn"
  type        = string
  default     = "https://api.quanttide.com"
}

variable "qtcloud_pay_api_base" {
  description = "支付云基址（QTCLOUD_PAY_API_BASE）；留空则支付代理不可用，既有接口不受影响"
  type        = string
  default     = ""
}

variable "qtcloud_auth_client_id" {
  description = "qtcloud-auth 服务账号 client_id（QTCLOUD_AUTH_CLIENT_ID）；与 client_secret 同时配置才启用支付代理"
  type        = string
  default     = ""
}

variable "qtcloud_auth_client_secret" {
  description = "qtcloud-auth 服务账号 client_secret（QTCLOUD_AUTH_CLIENT_SECRET），用于 client_credentials 换取服务 JWT；留空则支付代理不可用"
  type        = string
  sensitive   = true
  default     = ""
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}
