// 本地网关：把 /qtcloud-auth/* 前缀转发到身份云，并为 qtcloud-learn 的班级读取面
// 回放合成夹具（测试专用，生产走真学习云）。
//
// 为什么要它：qtclass-provider 的上游基址是 `<API_BASE>/qtcloud-auth`、`<API_BASE>/qtcloud-learn`，
// 线上由云 API 网关做这条映射；本地直连身份云时就少了一段，客户端与 provider 的地址口径会跟线上不一致。
// 这个工具补上那段，顺带回 CORS 预检——浏览器带 Authorization 请求前必先问一次，
// 不处理预检会被前端当成「没登录」。
package main

import (
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18080", "监听地址")
	upstream := flag.String("auth", "http://127.0.0.1:18090", "身份云地址")
	prefix := flag.String("prefix", "/qtcloud-auth", "前缀")
	learnFixture := flag.String("learn-fixture", "", "学习云班级夹具（classes.json）路径；给了就回放 /qtcloud-learn/classes")
	flag.Parse()

	target, err := url.Parse(*upstream)
	if err != nil {
		log.Fatalf("bad upstream: %v", err)
	}

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = strings.TrimPrefix(req.URL.Path, *prefix)
			req.Host = target.Host
		},
	}

	mux := http.NewServeMux()
	mux.Handle(*prefix+"/", proxy)
	if *learnFixture != "" {
		mux.HandleFunc("GET /qtcloud-learn/classes", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, *learnFixture)
		})
		mux.HandleFunc("PUT /qtcloud-learn/classes/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"` + r.PathValue("id") + `","course":"demo-code","name":"首期","status":"running"}`))
		})
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})

	log.Printf("gateway on %s → %s%s/*", *listen, *upstream, *prefix)
	if err := http.ListenAndServe(*listen, handler); err != nil {
		log.Fatalf("gateway error: %v", err)
	}
}
