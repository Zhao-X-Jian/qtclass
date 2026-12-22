// Package handler 提供 qtclass-provider 的 HTTP 处理器：内容下发、账号资料与报名/支付代理。
package handler

import (
	"log"
	"net/http"

	"github.com/quanttide/qtclass-provider/internal/content"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// ContentHandler 下发内容数据：字节来自 content.Source（OSS 或本地目录），
// 自己不存数据、不读文件。读不到回 503，不猜字段、不给半份载荷。
type ContentHandler struct {
	src content.Source
}

func NewContentHandler(src content.Source) *ContentHandler {
	return &ContentHandler{src: src}
}

// List GET /courses：课程目录契约（{"courses":[...]}，Studio / Lite 共用）。
func (h *ContentHandler) List(w http.ResponseWriter, _ *http.Request) {
	h.serve(w, h.src.Courses)
}

// Content GET /content：Lite 内容载荷——课程、班级、示例、课时一次拿全。
// 带 version 字段，Lite 按版本决定能否渲染；数据不同步时给提示而不是猜字段。
func (h *ContentHandler) Content(w http.ResponseWriter, _ *http.Request) {
	h.serve(w, h.src.Content)
}

// Cohorts GET /cohorts：班级载荷（招生状态、限额、报名窗口与入口）。
func (h *ContentHandler) Cohorts(w http.ResponseWriter, _ *http.Request) {
	h.serve(w, h.src.Cohorts)
}

func (h *ContentHandler) serve(w http.ResponseWriter, load func() ([]byte, error)) {
	body, err := load()
	if err != nil {
		log.Printf("handler: %v", err)
		httpx.WriteRaw(w, http.StatusServiceUnavailable, "application/json; charset=utf-8", []byte(`{"error":"content unavailable"}`))
		return
	}
	httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", body)
}
