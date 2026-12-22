package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/quanttide/qtclass-provider/internal/auth"
	"github.com/quanttide/qtclass-provider/internal/config"
	"github.com/quanttide/qtclass-provider/internal/content"
	"github.com/quanttide/qtclass-provider/internal/handler"
	"github.com/quanttide/qtclass-provider/internal/learn"
	payclient "github.com/quanttide/qtclass-provider/internal/pay"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/server"
)

func main() {
	cfg := config.Load()
	app, err := buildRouter(cfg)
	if err != nil {
		log.Fatalf("router: %v", err)
	}
	log.Printf("qtclass-provider starting on %s (auth=%s)", cfg.Addr, cfg.AuthBase())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg.Addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// buildRouter 组装路由。课程 / 课时 / 示例从课程云读取，班级与报名来自学习云
// （<API_BASE>/qtcloud-learn）；身份令牌经本地 RS256 验签（公钥来自身份云 JWKS 或静态公钥），
// 账号资料与平台角色仍以身份云 /userinfo 为准。
// qtclass 只聚合，不自持内容、不设侧车存储；本地与 e2e 用 QTCLASS_CONTENT_DIR 目录夹具。
// 众包任务面（GET /tasks 与 /content 的 tasks）已下线。
func buildRouter(cfg *config.Config) (*server.App, error) {
	learnClient := learn.New(cfg.LearnBase())
	src := contentSource(cfg, learnClient)
	contentHandler := handler.NewContentHandler(src)
	authClient := identity.New(cfg.AuthBase())
	meHandler := handler.NewMeHandler(authClient)
	enrollHandler := handler.NewCloudEnrollmentHandler(authClient, learnClient)
	cohortHandler := handler.NewCohortHandler(authClient, src)
	var payClient *payclient.Client
	if cfg.PayEnabled() {
		tokens := payclient.NewTokenSource(cfg.AuthBase(), cfg.AuthClientID, cfg.AuthClientSecret)
		payClient = payclient.New(cfg.PayBaseURL, tokens)
	}
	payHandler := handler.NewPayHandler(authClient, payClient)

	verifier, err := auth.NewVerifier(auth.Config{JWKSURL: cfg.AuthJWKS(), PublicKey: cfg.AuthPublicKey})
	if err != nil {
		return nil, err
	}
	requireAuth := protect(auth.Middleware(verifier))

	app := server.New()

	// 内容（课程云与学习云两个上游；本地目录夹具只给开发与测试）
	app.Handle("GET /courses", contentHandler.List)
	app.Handle("GET /cohorts", contentHandler.Cohorts)
	app.Handle("GET /content", contentHandler.Content)

	// 身份（唯一上游：qtcloud-auth）
	app.Handle("GET /me", requireAuth(meHandler.ServeHTTP))

	// 报名（登录后写一条记录；身份以身份云为准）
	// 后台读全量报名需管理员角色（身份云 role=admin）
	app.Handle("POST /enroll", requireAuth(enrollHandler.Enroll))
	app.Handle("GET /enrollments", requireAuth(enrollHandler.List))
	app.Handle("GET /admin/enrollments", requireAuth(enrollHandler.AdminList))

	// 班级写回（管理员；更新学习云 Class，状态只进不退）
	app.Handle("PUT /admin/cohorts/{id}", requireAuth(cohortHandler.Update))

	// 支付（qtcloud-pay 代理；未配置 QTCLOUD_PAY_API_BASE 或 qtcloud-auth 服务账号凭据时返回 503，不影响既有接口）
	app.Handle("GET /wallet", requireAuth(payHandler.Wallet))
	app.Handle("GET /wallet/transactions", requireAuth(payHandler.WalletTransactions))
	app.Handle("GET /wallet/coupons", requireAuth(payHandler.WalletCoupons))
	app.Handle("GET /wallet/vouchers", requireAuth(payHandler.WalletVouchers))
	app.Handle("POST /orders", requireAuth(payHandler.CreateOrder))
	app.Handle("GET /orders/{id}", requireAuth(payHandler.GetOrder))
	app.Handle("POST /pay", requireAuth(payHandler.Pay))
	app.Handle("GET /pay/query/{id}", requireAuth(payHandler.PayQuery))
	app.Handle("POST /admin/wallet/coupons", requireAuth(payHandler.AdminIssueCoupon))
	app.Handle("POST /admin/wallet/vouchers", requireAuth(payHandler.AdminIssueVoucher))
	app.Handle("GET /learn/quote", payHandler.ConsumeQuote)
	app.Handle("POST /learn/consume", requireAuth(payHandler.Consume))
	app.Handle("GET /admin/wallet", requireAuth(payHandler.AdminWallet))
	app.Handle("GET /admin/wallet/transactions", requireAuth(payHandler.AdminWalletTransactions))
	app.Handle("GET /admin/wallet/coupons", requireAuth(payHandler.AdminWalletCoupons))
	app.Handle("GET /admin/wallet/vouchers", requireAuth(payHandler.AdminWalletVouchers))

	app.Healthz(nil)

	app.Use(httpx.CORS{}.Middleware)
	return app, nil
}

// protect 把鉴权中间件包在处理器外面（只读契约与 /healthz 保持公开）。
func protect(mw func(http.Handler) http.Handler) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return mw(next).ServeHTTP
	}
}

// contentSource 选上游读取面：
//   - 本地 / e2e：QTCLASS_CONTENT_DIR 直读本地夹具（课程云导出，缺省走 ContentDir/cloud），学习云仍走 <API_BASE>/qtcloud-learn
//   - 生产：课程云走 <API_BASE>/qtcloud-course，学习云走 <API_BASE>/qtcloud-learn
func contentSource(cfg *config.Config, learning content.Learning) content.Source {
	if cfg.ContentDir != "" {
		cloudDir := cfg.CourseDir
		if cloudDir == "" {
			cloudDir = filepath.Join(cfg.ContentDir, "cloud")
		}
		return content.NewDirSourceWithCourse(cloudDir, learning)
	}
	return content.NewAggregate(content.NewHTTPCloud(cfg.CourseBase()), learning)
}
