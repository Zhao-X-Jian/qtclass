# ============================================================
# provider（qtclass 学员端集成层）—— 阿里云 FC 3.0 容器部署
# 应用集成层，无自有存储：课程/课时/示例读课程云（<API_BASE>/qtcloud-course）、
# 班级与报名读学习云（<API_BASE>/qtcloud-learn）、任务定义读众包云（<API_BASE>/qtcloud-crowd）；
# 身份校验上游为 qtcloud-auth（QTCLASS_API_BASE_URL 派生）；
# 支付代理为 qtcloud-pay（QTCLOUD_PAY_API_BASE + qtcloud-auth 服务账号，未配置则支付路由不可用）。
# 禁止侧车：不注入任何 OSS 内容桶/凭证。
# ============================================================

# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC（应用级）
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtclass）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtclass 数据面（多云聚合，不自持内容）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  environment_variables = {
    QTCLASS_API_BASE_URL = var.api_base_url
    # 支付代理（qtcloud-pay）：留空则支付路由返回 503，不影响既有接口
    QTCLOUD_PAY_API_BASE        = var.qtcloud_pay_api_base
    QTCLOUD_AUTH_CLIENT_ID      = var.qtcloud_auth_client_id
    QTCLOUD_AUTH_CLIENT_SECRET  = var.qtcloud_auth_client_secret
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
