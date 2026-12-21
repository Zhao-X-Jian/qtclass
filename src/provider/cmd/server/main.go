package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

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

// buildRouter 组装路由。课程 / 课时 / 示例从课程云读取，任务定义从众包云读取，
// 班级与报名来自学习云（<API_BASE>/qtcloud-learn）；身份校验转发 qtcloud-auth。
// qtclass 只聚合，不自持内容、不设侧车存储；本地与 e2e 用 QTCLASS_CONTENT_DIR 目录夹具。
func buildRouter(cfg *config.Config) (*server.App, error) {
	learnClient := learn.New(cfg.LearnBase())
	src := contentSource(cfg, learnClient)
	contentHandler := handler.NewContentHandler(src)
	auth := identity.New(cfg.AuthBase())
	meHandler := handler.NewMeHandler(auth)
	enrollHandler := handler.NewCloudEnrollmentHandler(auth, learnClient)
	cohortHandler := handler.NewCohortHandler(auth, src)
	var payClient *payclient.Client
	if cfg.PayEnabled() {
		tokens := payclient.NewTokenSource(cfg.AuthBase(), cfg.AuthClientID, cfg.AuthClientSecret)
		payClient = payclient.New(cfg.PayBaseURL, tokens)
	}
	payHandler := handler.NewPayHandler(auth, payClient)

	app := server.New()

	// 内容（课程云 / 众包云 / 学习云三个上游；本地目录夹具只给开发与测试）
	app.Handle("GET /courses", contentHandler.List)
	app.Handle("GET /cohorts", contentHandler.Cohorts)
	app.Handle("GET /tasks", contentHandler.Tasks)
	app.Handle("GET /content", contentHandler.Content)

	// 身份（唯一上游：qtcloud-auth）
	app.Handle("GET /me", meHandler.ServeHTTP)

	// 报名（登录后写一条记录；身份以身份云为准）
	// 后台读全量报名需管理员角色（身份云 role=admin）
	app.Handle("POST /enroll", enrollHandler.Enroll)
	app.Handle("GET /enrollments", enrollHandler.List)
	app.Handle("GET /admin/enrollments", enrollHandler.AdminList)

	// 班级写回（管理员；更新学习云 Class，状态只进不退）
	app.Handle("PUT /admin/cohorts/{id}", cohortHandler.Update)

	// 支付（qtcloud-pay 代理；未配置 QTCLOUD_PAY_API_BASE 或 qtcloud-auth 服务账号凭据时返回 503，不影响既有接口）
	app.Handle("GET /wallet", payHandler.Wallet)
	app.Handle("GET /wallet/transactions", payHandler.WalletTransactions)
	app.Handle("GET /wallet/coupons", payHandler.WalletCoupons)
	app.Handle("GET /wallet/vouchers", payHandler.WalletVouchers)
	app.Handle("POST /orders", payHandler.CreateOrder)
	app.Handle("GET /orders/{id}", payHandler.GetOrder)
	app.Handle("POST /pay", payHandler.Pay)
	app.Handle("GET /pay/query/{id}", payHandler.PayQuery)
	app.Handle("POST /admin/wallet/coupons", payHandler.AdminIssueCoupon)
	app.Handle("POST /admin/wallet/vouchers", payHandler.AdminIssueVoucher)
	app.Handle("GET /learn/quote", payHandler.ConsumeQuote)
	app.Handle("POST /learn/consume", payHandler.Consume)
	app.Handle("GET /admin/wallet", payHandler.AdminWallet)
	app.Handle("GET /admin/wallet/transactions", payHandler.AdminWalletTransactions)
	app.Handle("GET /admin/wallet/coupons", payHandler.AdminWalletCoupons)
	app.Handle("GET /admin/wallet/vouchers", payHandler.AdminWalletVouchers)

	app.Healthz(nil)

	app.Use(httpx.CORS{}.Middleware)
	return app, nil
}

// contentSource 选上游读取面：
//   - 本地 / e2e：QTCLASS_CONTENT_DIR 直读本地夹具（课程云导出与本地众包夹具，缺省走 ContentDir/cloud），学习云仍走 <API_BASE>/qtcloud-learn
//   - 生产：课程云走 <API_BASE>/qtcloud-course，众包任务走 <API_BASE>/qtcloud-crowd，学习云走 <API_BASE>/qtcloud-learn
func contentSource(cfg *config.Config, learning content.Learning) content.Source {
	if cfg.ContentDir != "" {
		cloudDir := cfg.CourseDir
		if cloudDir == "" {
			cloudDir = filepath.Join(cfg.ContentDir, "cloud")
		}
		return content.NewDirSourceWithCourse(cfg.ContentDir, cloudDir, learning)
	}
	return content.NewAggregate(
		content.NewHTTPCloud(cfg.CourseBase()), content.NewHTTPCrowd(cfg.CrowdBase()), learning,
	)
}
