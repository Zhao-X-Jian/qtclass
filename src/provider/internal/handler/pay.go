package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/quanttide/qtclass-provider/internal/pay"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// PayHandler 代理 qtcloud-pay：钱包查询、订单结算、支付与运营发券。
// 身份取自身份云 sub（== pay customer_id），钱包/订单按该身份解析账户；
// 服务 token 由 provider 通过 qtcloud-auth client_credentials 换取，禁止把 X-Admin-Token 暴露给客户端。
type PayHandler struct {
	Auth   *identity.Client
	Client *pay.Client
}

func NewPayHandler(authClient *identity.Client, payClient *pay.Client) *PayHandler {
	return &PayHandler{Auth: authClient, Client: payClient}
}

func (h *PayHandler) resolveAccount(w http.ResponseWriter, r *http.Request, subject string) (*pay.Account, bool) {
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return nil, false
	}
	acc, _, err := h.Client.EnsureAccount(r.Context(), subject)
	if err != nil {
		writePayError(w, err)
		return nil, false
	}
	return acc, true
}

// Wallet GET /wallet：当前登录人的账户与余额（按 customer_id = sub 幂等查建）。
func (h *PayHandler) Wallet(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	_, raw, err := h.Client.EnsureAccount(r.Context(), p.Subject)
	if err != nil {
		writePayError(w, err)
		return
	}
	httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", raw)
}

// WalletTransactions GET /wallet/transactions：当前登录人的交易流水。
func (h *PayHandler) WalletTransactions(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	acc, ok := h.resolveAccount(w, r, p.Subject)
	if !ok {
		return
	}
	path := "/accounts/" + url.PathEscape(acc.ID) + "/transactions"
	if q := r.URL.RawQuery; q != "" {
		path += "?" + q
	}
	h.relay(w, r, http.MethodGet, path, nil)
}

// WalletCoupons GET /wallet/coupons：当前登录人的优惠券。
func (h *PayHandler) WalletCoupons(w http.ResponseWriter, r *http.Request) {
	h.walletList(w, r, "coupons")
}

// WalletVouchers GET /wallet/vouchers：当前登录人的代金券。
func (h *PayHandler) WalletVouchers(w http.ResponseWriter, r *http.Request) {
	h.walletList(w, r, "vouchers")
}

func (h *PayHandler) walletList(w http.ResponseWriter, r *http.Request, resource string) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	acc, ok := h.resolveAccount(w, r, p.Subject)
	if !ok {
		return
	}
	h.relay(w, r, http.MethodGet, "/accounts/"+url.PathEscape(acc.ID)+"/"+resource, nil)
}

// ConsumeQuote GET /learn/quote：课堂消费报价（按商品 id 或 course+lesson 派生）。
// 价格来自 qtcloud-pay 商品目录，客户端只读展示；不创建订单。
func (h *PayHandler) ConsumeQuote(w http.ResponseWriter, r *http.Request) {
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	productID := consumeProductID(r.URL.Query().Get("product_id"), r.URL.Query().Get("course"), r.URL.Query().Get("lesson"))
	if productID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "product_id or course+lesson required"})
		return
	}
	product, raw, err := h.Client.GetProduct(r.Context(), productID)
	if err != nil {
		writePayError(w, err)
		return
	}
	if !product.Active {
		httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", raw)
}

// Consume POST /learn/consume：课堂消费扣费。服务端按商品定价，忽略客户端金额；
// 订单号缺省按 sub + 商品派生（同一学员同一商品幂等），也可用 order_id 或 Idempotency-Key 指定。
func (h *PayHandler) Consume(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	acc, ok := h.resolveAccount(w, r, p.Subject)
	if !ok {
		return
	}
	body, ok := decodeJSONObject(w, r)
	if !ok {
		return
	}
	course, _ := body["course"].(string)
	lesson, _ := body["lesson"].(string)
	productID := consumeProductID(stringField(body, "product_id"), course, lesson)
	if productID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "product_id or course+lesson required"})
		return
	}
	orderID := strings.TrimSpace(stringField(body, "order_id"))
	if orderID == "" {
		orderID = firstHeader(r, "Idempotency-Key", "X-Idempotency-Key")
	}
	if orderID == "" {
		orderID = derivedOrderID("lesson", p.Subject, productID)
	}
	product, _, err := h.Client.GetProduct(r.Context(), productID)
	if err != nil {
		writePayError(w, err)
		return
	}
	if !product.Active {
		httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	forward := map[string]any{
		"order_id":    orderID,
		"account_id":  acc.ID,
		"customer_id": p.Subject,
		"product_id":  productID,
	}
	if product.Scope != "" {
		forward["scope"] = product.Scope
	}
	raw, err := json.Marshal(forward)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	h.relay(w, r, http.MethodPost, "/orders", raw)
}

// AdminWallet GET /admin/wallet?customer_id=：管理员查看指定学员账户与余额。
func (h *PayHandler) AdminWallet(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.adminAccount(w, r)
	if !ok {
		return
	}
	h.relay(w, r, http.MethodGet, "/accounts/"+url.PathEscape(acc.ID), nil)
}

// AdminWalletTransactions GET /admin/wallet/transactions?customer_id=：管理员查看指定学员交易流水。
func (h *PayHandler) AdminWalletTransactions(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.adminAccount(w, r)
	if !ok {
		return
	}
	path := "/accounts/" + url.PathEscape(acc.ID) + "/transactions"
	if q := r.URL.RawQuery; q != "" {
		path += "?" + q
	}
	h.relay(w, r, http.MethodGet, path, nil)
}

// AdminWalletCoupons GET /admin/wallet/coupons?customer_id=：管理员查看指定学员优惠券。
func (h *PayHandler) AdminWalletCoupons(w http.ResponseWriter, r *http.Request) {
	h.adminWalletList(w, r, "coupons")
}

// AdminWalletVouchers GET /admin/wallet/vouchers?customer_id=：管理员查看指定学员代金券。
func (h *PayHandler) AdminWalletVouchers(w http.ResponseWriter, r *http.Request) {
	h.adminWalletList(w, r, "vouchers")
}

func (h *PayHandler) adminWalletList(w http.ResponseWriter, r *http.Request, resource string) {
	acc, ok := h.adminAccount(w, r)
	if !ok {
		return
	}
	h.relay(w, r, http.MethodGet, "/accounts/"+url.PathEscape(acc.ID)+"/"+resource, nil)
}

func (h *PayHandler) adminAccount(w http.ResponseWriter, r *http.Request) (*pay.Account, bool) {
	if !requireAdmin(w, r, h.Auth) {
		return nil, false
	}
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return nil, false
	}
	customerID := strings.TrimSpace(r.URL.Query().Get("customer_id"))
	if customerID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "customer_id required"})
		return nil, false
	}
	acc, _, err := h.Client.EnsureAccount(r.Context(), customerID)
	if err != nil {
		writePayError(w, err)
		return nil, false
	}
	return acc, true
}

// CreateOrder POST /orders：下单并结算。服务端按商品目录定价（必须带 product_id，
// 拒绝客户端传入 amount）；account_id / customer_id 由服务端注入，order_id 缺失时取
// Idempotency-Key 请求头（保证重试幂等）。
func (h *PayHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	body, ok := decodeJSONObject(w, r)
	if !ok {
		return
	}
	productID := stringField(body, "product_id")
	if productID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "product_id required"})
		return
	}
	if _, has := body["amount"]; has {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "amount not allowed"})
		return
	}
	product, _, err := h.Client.GetProduct(r.Context(), productID)
	if err != nil {
		writePayError(w, err)
		return
	}
	if !product.Active {
		httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	acc, ok := h.resolveAccount(w, r, p.Subject)
	if !ok {
		return
	}
	orderID, _ := body["order_id"].(string)
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		orderID = firstHeader(r, "Idempotency-Key", "X-Idempotency-Key")
	}
	if orderID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id required"})
		return
	}
	body["order_id"] = orderID
	body["product_id"] = productID
	if product.Scope != "" {
		body["scope"] = product.Scope
	}
	body["account_id"] = acc.ID
	body["customer_id"] = p.Subject
	raw, err := json.Marshal(body)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	h.relay(w, r, http.MethodPost, "/orders", raw)
}

// GetOrder GET /orders/{id}：查询订单，校验订单归属当前登录人。
func (h *PayHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	acc, ok := h.resolveAccount(w, r, p.Subject)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "order id required"})
		return
	}
	resp, err := h.Client.Do(r.Context(), http.MethodGet, "/orders/"+url.PathEscape(id), nil)
	if err != nil {
		writePayError(w, err)
		return
	}
	var order struct {
		AccountID  string `json:"account_id"`
		CustomerID string `json:"customer_id"`
	}
	if err := json.Unmarshal(resp.Body, &order); err != nil {
		httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": "pay upstream unavailable"})
		return
	}
	if order.AccountID != acc.ID && order.CustomerID != p.Subject {
		httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	httpx.WriteRaw(w, resp.StatusCode, "application/json; charset=utf-8", resp.Body)
}

// Pay POST /pay：发起渠道支付（微信 JSAPI / 支付宝网页），透传 pay /pay。
func (h *PayHandler) Pay(w http.ResponseWriter, r *http.Request) {
	if _, ok := principal(w, r); !ok {
		return
	}
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	body, ok := decodeJSONObject(w, r)
	if !ok {
		return
	}
	orderID, _ := body["order_id"].(string)
	if strings.TrimSpace(orderID) == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id required"})
		return
	}
	raw, err := json.Marshal(body)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	h.relay(w, r, http.MethodPost, "/pay", raw)
}

// PayQuery GET /pay/query/{id}：支付状态查询，映射到 pay GET /query/{order_id}。
func (h *PayHandler) PayQuery(w http.ResponseWriter, r *http.Request) {
	if _, ok := principal(w, r); !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "order id required"})
		return
	}
	h.relay(w, r, http.MethodGet, "/query/"+url.PathEscape(id), nil)
}

// AdminIssueCoupon POST /admin/wallet/coupons：运营按交付给指定学员发优惠券。
func (h *PayHandler) AdminIssueCoupon(w http.ResponseWriter, r *http.Request) {
	h.adminIssue(w, r, "coupons")
}

// AdminIssueVoucher POST /admin/wallet/vouchers：运营按交付给指定学员发代金券。
func (h *PayHandler) AdminIssueVoucher(w http.ResponseWriter, r *http.Request) {
	h.adminIssue(w, r, "vouchers")
}

func (h *PayHandler) adminIssue(w http.ResponseWriter, r *http.Request, resource string) {
	if !requireAdmin(w, r, h.Auth) {
		return
	}
	if h.Client == nil {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	body, ok := decodeJSONObject(w, r)
	if !ok {
		return
	}
	customerID, _ := body["customer_id"].(string)
	if strings.TrimSpace(customerID) == "" {
		customerID, _ = body["customerId"].(string)
	}
	customerID = strings.TrimSpace(customerID)
	if customerID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "customer_id required"})
		return
	}
	delete(body, "customer_id")
	delete(body, "customerId")
	if _, has := body["batch_no"]; !has {
		if key := firstHeader(r, "Idempotency-Key", "X-Idempotency-Key"); key != "" {
			body["batch_no"] = key
		}
	}
	acc, _, err := h.Client.EnsureAccount(r.Context(), customerID)
	if err != nil {
		writePayError(w, err)
		return
	}
	raw, err := json.Marshal(body)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	h.relay(w, r, http.MethodPost, "/accounts/"+url.PathEscape(acc.ID)+"/"+resource, raw)
}

func (h *PayHandler) relay(w http.ResponseWriter, r *http.Request, method, path string, body []byte) {
	resp, err := h.Client.Do(r.Context(), method, path, body)
	if err != nil {
		writePayError(w, err)
		return
	}
	httpx.WriteRaw(w, resp.StatusCode, "application/json; charset=utf-8", resp.Body)
}

func decodeJSONObject(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.UseNumber()
	var body map[string]any
	if err := dec.Decode(&body); err != nil || body == nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return nil, false
	}
	return body, true
}

func firstHeader(r *http.Request, names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(r.Header.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

func stringField(body map[string]any, key string) string {
	value, _ := body[key].(string)
	return strings.TrimSpace(value)
}

func consumeProductID(productID, course, lesson string) string {
	productID = strings.TrimSpace(productID)
	if productID != "" {
		return productID
	}
	course, lesson = strings.TrimSpace(course), strings.TrimSpace(lesson)
	if course == "" || lesson == "" {
		return ""
	}
	return "lesson:" + course + ":" + lesson
}

func derivedOrderID(prefix, subject, productID string) string {
	sum := sha256.Sum256([]byte(subject + "|" + productID))
	return prefix + "-" + hex.EncodeToString(sum[:16])
}

func writePayError(w http.ResponseWriter, err error) {
	var apiErr *pay.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": "pay authorization failed"})
		case http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity:
			if len(apiErr.Body) > 0 && json.Valid(apiErr.Body) {
				httpx.WriteRaw(w, apiErr.StatusCode, "application/json; charset=utf-8", apiErr.Body)
			} else {
				httpx.WriteJSON(w, apiErr.StatusCode, map[string]string{"error": apiErr.Code})
			}
		default:
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": "pay upstream unavailable"})
		}
		return
	}
	if errors.Is(err, pay.ErrUnavailable) {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
		return
	}
	httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pay unavailable"})
}
