package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/pay"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

func newPayMux(t *testing.T, enabled bool) (http.Handler, *capturePay) {
	t.Helper()
	auth := http.NewServeMux()
	auth.HandleFunc("POST /oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "client_credentials" || r.FormValue("client_id") != "client-id" || r.FormValue("client_secret") != "client-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"service-jwt","token_type":"Bearer","expires_in":900}`))
	})
	auth.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") {
		case testAdminToken:
			_, _ = w.Write([]byte(`{"sub":"sub-admin","username":"admin","role":"admin"}`))
		case testUserToken:
			_, _ = w.Write([]byte(`{"sub":"sub-user","username":"alice"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	})
	authUp := httptest.NewServer(auth)
	t.Cleanup(authUp.Close)

	cap := &capturePay{}
	payMux := http.NewServeMux()
	payMux.HandleFunc("POST /customers/{customer_id}/account", func(w http.ResponseWriter, r *http.Request) {
		cap.serviceToken = r.Header.Get("Authorization")
		cap.legacyServiceToken = r.Header.Get("X-Service-Token")
		customer := r.PathValue("customer_id")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"acc_` + customer + `","customer_id":"` + customer + `","balance":0}`))
	})
	payMux.HandleFunc("GET /accounts/{id}/transactions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"account_id":"` + r.PathValue("id") + `","transactions":[],"limit":"` + r.URL.Query().Get("limit") + `"}`))
	})
	payMux.HandleFunc("GET /accounts/{id}/coupons", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"account_id":"` + r.PathValue("id") + `","coupons":[]}`))
	})
	payMux.HandleFunc("GET /accounts/{id}/vouchers", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"account_id":"` + r.PathValue("id") + `","vouchers":[]}`))
	})
	payMux.HandleFunc("GET /accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"` + r.PathValue("id") + `","customer_id":"target","balance":{"amount":1200,"currency":"CNY"}}`))
	})
	payMux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.PathValue("id") {
		case "lesson:course-1:lesson-1":
			_, _ = w.Write([]byte(`{"id":"lesson:course-1:lesson-1","name":"第一课","scope":"course","amount":{"amount":10000,"currency":"CNY"},"active":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"product not found"}`))
		}
	})
	payMux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		cap.lastBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"O-1","status":"settled"}`))
	})
	payMux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "O-2" {
			_, _ = w.Write([]byte(`{"id":"O-2","account_id":"acc_other","customer_id":"other"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"O-1","account_id":"acc_sub-user","customer_id":"sub-user"}`))
	})
	payMux.HandleFunc("POST /pay", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		cap.lastBody = raw
		_, _ = w.Write([]byte(`{"pay_url":"https://pay.example.com/O-1"}`))
	})
	payMux.HandleFunc("GET /query/{order_id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"order_id":"` + r.PathValue("order_id") + `","status":"success"}`))
	})
	payMux.HandleFunc("POST /accounts/{id}/coupons", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		cap.lastBody = raw
		_, _ = w.Write([]byte(`{"account_id":"` + r.PathValue("id") + `","batch_no":"b1","count":1}`))
	})
	payUp := httptest.NewServer(payMux)
	t.Cleanup(payUp.Close)

	var client *pay.Client
	if enabled {
		client = pay.New(payUp.URL, pay.NewTokenSource(authUp.URL, "client-id", "client-secret"))
	}
	h := NewPayHandler(identity.New(authUp.URL), client)
	mux := http.NewServeMux()
	mux.Handle("GET /wallet", testMiddleware(http.HandlerFunc(h.Wallet)))
	mux.Handle("GET /wallet/transactions", testMiddleware(http.HandlerFunc(h.WalletTransactions)))
	mux.Handle("GET /wallet/coupons", testMiddleware(http.HandlerFunc(h.WalletCoupons)))
	mux.Handle("GET /wallet/vouchers", testMiddleware(http.HandlerFunc(h.WalletVouchers)))
	mux.Handle("POST /orders", testMiddleware(http.HandlerFunc(h.CreateOrder)))
	mux.Handle("GET /orders/{id}", testMiddleware(http.HandlerFunc(h.GetOrder)))
	mux.Handle("POST /pay", testMiddleware(http.HandlerFunc(h.Pay)))
	mux.Handle("GET /pay/query/{id}", testMiddleware(http.HandlerFunc(h.PayQuery)))
	mux.Handle("POST /admin/wallet/coupons", testMiddleware(http.HandlerFunc(h.AdminIssueCoupon)))
	mux.Handle("POST /admin/wallet/vouchers", testMiddleware(http.HandlerFunc(h.AdminIssueVoucher)))
	mux.HandleFunc("GET /learn/quote", h.ConsumeQuote)
	mux.Handle("POST /learn/consume", testMiddleware(http.HandlerFunc(h.Consume)))
	mux.Handle("GET /admin/wallet", testMiddleware(http.HandlerFunc(h.AdminWallet)))
	mux.Handle("GET /admin/wallet/transactions", testMiddleware(http.HandlerFunc(h.AdminWalletTransactions)))
	mux.Handle("GET /admin/wallet/coupons", testMiddleware(http.HandlerFunc(h.AdminWalletCoupons)))
	mux.Handle("GET /admin/wallet/vouchers", testMiddleware(http.HandlerFunc(h.AdminWalletVouchers)))
	return mux, cap
}

type capturePay struct {
	serviceToken       string
	legacyServiceToken string
	lastBody           []byte
}

func doPayReq(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", testAuthorization("Bearer "+token))
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPayUnavailableAndUnauthorized(t *testing.T) {
	h, _ := newPayMux(t, false)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/wallet", "", ""), 401)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/wallet", "user-token", ""), 503)
}

func TestWalletAndWalletLists(t *testing.T) {
	h, cap := newPayMux(t, true)
	rec := doPayReq(t, h, http.MethodGet, "/wallet", "user-token", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"id":"acc_sub-user"`) {
		t.Fatalf("wallet body = %s", rec.Body.String())
	}
	if cap.serviceToken != "Bearer service-jwt" {
		t.Fatalf("authorization = %q", cap.serviceToken)
	}
	if cap.legacyServiceToken != "" {
		t.Fatalf("legacy X-Service-Token = %q", cap.legacyServiceToken)
	}

	rec = doPayReq(t, h, http.MethodGet, "/wallet/transactions?limit=5&offset=0", "user-token", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"limit":"5"`) || !strings.Contains(rec.Body.String(), `"account_id":"acc_sub-user"`) {
		t.Fatalf("transactions body = %s", rec.Body.String())
	}
	for _, path := range []string{"/wallet/coupons", "/wallet/vouchers"} {
		rec = doPayReq(t, h, http.MethodGet, path, "user-token", "")
		assertHTTPStatus(t, rec, 200)
		if !strings.Contains(rec.Body.String(), `"acc_sub-user"`) {
			t.Fatalf("%s body = %s", path, rec.Body.String())
		}
	}
}

func TestCreateOrderInjectsIdentityAndIdempotency(t *testing.T) {
	h, cap := newPayMux(t, true)

	// 服务端按 product_id 取价：身份字段由服务端注入，scope 取商品目录
	body := `{"order_id":"O-1","product_id":"lesson:course-1:lesson-1","account_id":"acc_evil","customer_id":"evil","scope":"evil"}`
	rec := doPayReq(t, h, http.MethodPost, "/orders", "user-token", body)
	assertHTTPStatus(t, rec, 201)
	var forward map[string]any
	if err := json.Unmarshal(cap.lastBody, &forward); err != nil {
		t.Fatal(err)
	}
	if forward["account_id"] != "acc_sub-user" || forward["customer_id"] != "sub-user" ||
		forward["order_id"] != "O-1" || forward["product_id"] != "lesson:course-1:lesson-1" ||
		forward["scope"] != "course" {
		t.Fatalf("forwarded body = %s", cap.lastBody)
	}
	if _, has := forward["amount"]; has {
		t.Fatalf("client amount must not be forwarded: %s", cap.lastBody)
	}

	// 客户端传 amount 一律拒绝
	rec = doPayReq(t, h, http.MethodPost, "/orders", "user-token", `{"order_id":"O-1","product_id":"lesson:course-1:lesson-1","amount":1}`)
	assertHTTPStatus(t, rec, http.StatusBadRequest)
	if !strings.Contains(rec.Body.String(), `"amount not allowed"`) {
		t.Fatalf("amount reject body = %s", rec.Body.String())
	}

	// 缺 product_id → 400
	rec = doPayReq(t, h, http.MethodPost, "/orders", "user-token", `{"order_id":"O-1","scope":"course"}`)
	assertHTTPStatus(t, rec, http.StatusBadRequest)
	if !strings.Contains(rec.Body.String(), `"product_id required"`) {
		t.Fatalf("product_id reject body = %s", rec.Body.String())
	}

	// 无 order_id 时取 Idempotency-Key 请求头
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"product_id":"lesson:course-1:lesson-1"}`))
	req.Header.Set("Authorization", testAuthorization("Bearer user-token"))
	req.Header.Set("Idempotency-Key", "order-from-header")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assertHTTPStatus(t, rec, 201)
	if err := json.Unmarshal(cap.lastBody, &forward); err != nil || forward["order_id"] != "order-from-header" {
		t.Fatalf("forwarded body = %s", cap.lastBody)
	}

	// 两者都没有 → 400
	rec = doPayReq(t, h, http.MethodPost, "/orders", "user-token", `{"product_id":"lesson:course-1:lesson-1"}`)
	assertHTTPStatus(t, rec, 400)

	// 未登记 / 未上架商品 → 404
	rec = doPayReq(t, h, http.MethodPost, "/orders", "user-token", `{"order_id":"O-1","product_id":"nope"}`)
	assertHTTPStatus(t, rec, 404)

	// 未配置支付代理 → 503
	disabled, _ := newPayMux(t, false)
	rec = doPayReq(t, disabled, http.MethodPost, "/orders", "user-token", `{"order_id":"O-1","product_id":"lesson:course-1:lesson-1"}`)
	assertHTTPStatus(t, rec, 503)
}

func TestGetOrderOwnership(t *testing.T) {
	h, _ := newPayMux(t, true)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/orders/O-1", "user-token", ""), 200)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/orders/O-2", "user-token", ""), 404)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/orders/O-1", "", ""), 401)
}

func TestPayAndQuery(t *testing.T) {
	h, cap := newPayMux(t, true)
	rec := doPayReq(t, h, http.MethodPost, "/pay", "user-token", `{"order_id":"O-1","amount":99.99,"subject":"课程"}`)
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(string(cap.lastBody), `"order_id":"O-1"`) {
		t.Fatalf("pay body = %s", cap.lastBody)
	}
	rec = doPayReq(t, h, http.MethodPost, "/pay", "user-token", `{"amount":99.99}`)
	assertHTTPStatus(t, rec, 400)

	rec = doPayReq(t, h, http.MethodGet, "/pay/query/O-1", "user-token", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"order_id":"O-1"`) {
		t.Fatalf("query body = %s", rec.Body.String())
	}
}

func TestAdminIssueCouponRequiresAdmin(t *testing.T) {
	h, cap := newPayMux(t, true)
	body := `{"customer_id":"target","type":"discount","rate":90,"scope":"course","expires_at":"2026-12-31T00:00:00Z","count":1,"batch_no":"b1"}`
	assertHTTPStatus(t, doPayReq(t, h, http.MethodPost, "/admin/wallet/coupons", "user-token", body), 403)
	rec := doPayReq(t, h, http.MethodPost, "/admin/wallet/coupons", "admin-token", body)
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"acc_target"`) {
		t.Fatalf("issue body = %s", rec.Body.String())
	}
	if strings.Contains(string(cap.lastBody), `"customer_id"`) {
		t.Fatalf("customer_id should be stripped: %s", cap.lastBody)
	}
}

func TestConsumeQuoteAndConsume(t *testing.T) {
	h, cap := newPayMux(t, true)

	rec := doPayReq(t, h, http.MethodGet, "/learn/quote?course=course-1&lesson=lesson-1", "", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"amount":10000`) {
		t.Fatalf("quote body = %s", rec.Body.String())
	}
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/learn/quote", "", ""), 400)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/learn/quote?course=course-1&lesson=missing", "", ""), 404)

	// 服务端按商品取价：忽略客户端金额与身份字段
	body := `{"course":"course-1","lesson":"lesson-1","amount":1,"account_id":"acc_evil","customer_id":"evil"}`
	rec = doPayReq(t, h, http.MethodPost, "/learn/consume", "user-token", body)
	assertHTTPStatus(t, rec, 201)
	var forwarded map[string]any
	if err := json.Unmarshal(cap.lastBody, &forwarded); err != nil {
		t.Fatal(err)
	}
	if forwarded["account_id"] != "acc_sub-user" || forwarded["customer_id"] != "sub-user" ||
		forwarded["product_id"] != "lesson:course-1:lesson-1" || forwarded["scope"] != "course" {
		t.Fatalf("forwarded body = %s", cap.lastBody)
	}
	if _, has := forwarded["amount"]; has {
		t.Fatalf("client amount must not be forwarded: %s", cap.lastBody)
	}

	// 未登录 401
	assertHTTPStatus(t, doPayReq(t, h, http.MethodPost, "/learn/consume", "", body), 401)
	// 重复提交同派生订单号（幂等由 pay 保证，这里断言请求体确定性）
	rec = doPayReq(t, h, http.MethodPost, "/learn/consume", "user-token", body)
	assertHTTPStatus(t, rec, 201)
	if !strings.Contains(string(cap.lastBody), `"order_id":"lesson-`) {
		t.Fatalf("derived order id missing: %s", cap.lastBody)
	}
}

func TestAdminWalletReadRequiresAdmin(t *testing.T) {
	h, _ := newPayMux(t, true)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/admin/wallet?customer_id=target", "", ""), 401)
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/admin/wallet?customer_id=target", "user-token", ""), 403)
	rec := doPayReq(t, h, http.MethodGet, "/admin/wallet?customer_id=target", "admin-token", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"id":"acc_target"`) {
		t.Fatalf("wallet body = %s", rec.Body.String())
	}
	rec = doPayReq(t, h, http.MethodGet, "/admin/wallet/transactions?customer_id=target&limit=5", "admin-token", "")
	assertHTTPStatus(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"limit":"5"`) {
		t.Fatalf("transactions body = %s", rec.Body.String())
	}
	for _, path := range []string{"/admin/wallet/vouchers?customer_id=target", "/admin/wallet/coupons?customer_id=target"} {
		rec = doPayReq(t, h, http.MethodGet, path, "admin-token", "")
		assertHTTPStatus(t, rec, 200)
	}
	assertHTTPStatus(t, doPayReq(t, h, http.MethodGet, "/admin/wallet", "admin-token", ""), 400)
}
