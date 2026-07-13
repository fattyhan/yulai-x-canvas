package handler

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"yulai-canvas/backend/internal/config"
	"yulai-canvas/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const (
	oauthStateCookie    = "canvas_oauth_state"
	oauthReturnToCookie = "canvas_oauth_return_to"
	gatewayKeyIDHeader  = "X-Canvas-Gateway-Key-Id"
)

type AuthHandler struct {
	cfg *config.Config
	svc *service.GatewayService
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg, svc: service.NewGatewayService(cfg)}
}

func (h *AuthHandler) GatewayStart(c *gin.Context) {
	state, err := service.NewOAuthState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Fail("创建登录状态失败"))
		return
	}
	returnTo := normalizeReturnTo(c.Query("returnTo"), h.cfg.WebBaseURL)
	setCookie(c, h.cfg, oauthStateCookie, state, 300)
	setCookie(c, h.cfg, oauthReturnToCookie, base64.RawURLEncoding.EncodeToString([]byte(returnTo)), 300)

	callback := webBasePathURL(h.serverBaseURL(c), "/api/v1/auth/gateway/callback")
	authorizePath := "/api/canvas/v1/oauth/authorize"
	query := url.Values{}
	query.Set("redirect_uri", callback)
	query.Set("state", state)
	authorizePath += "?" + query.Encode()
	authorizeURL := joinWebURL(h.cfg.GatewayWebBaseURL, authorizePath)
	log.Info().
		Str("return_to", returnTo).
		Str("callback", callback).
		Str("gateway_authorize_url", authorizeURL).
		Msg("canvas gateway oauth start")
	c.Redirect(http.StatusFound, authorizeURL)
}

func (h *AuthHandler) GatewayCallback(c *gin.Context) {
	stateCookie, err := c.Cookie(oauthStateCookie)
	if err != nil || stateCookie == "" || stateCookie != c.Query("state") {
		c.JSON(http.StatusUnauthorized, Fail("登录状态已失效，请重新登录"))
		return
	}
	session, err := h.svc.ExchangeGatewayCode(c.Request.Context(), c.Query("code"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, Fail(err.Error()))
		return
	}
	value, err := service.EncodeSession(*session, h.cfg.SessionSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Fail("保存登录态失败"))
		return
	}
	setCookie(c, h.cfg, service.CanvasSessionCookie, value, int(time.Until(time.Unix(session.ExpiresAt, 0)).Seconds()))
	clearCookie(c, h.cfg, oauthStateCookie)

	returnTo := "/"
	if encoded, err := c.Cookie(oauthReturnToCookie); err == nil && encoded != "" {
		if decoded, err := base64.RawURLEncoding.DecodeString(encoded); err == nil {
			returnTo = normalizeReturnTo(string(decoded), h.cfg.WebBaseURL)
		}
	}
	clearCookie(c, h.cfg, oauthReturnToCookie)
	c.Redirect(http.StatusFound, joinWebURL(h.cfg.WebBaseURL, returnTo))
}

func (h *AuthHandler) Me(c *gin.Context) {
	session, ok := h.session(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, Fail("未登录"))
		return
	}
	c.JSON(http.StatusOK, OK(session))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	clearCookie(c, h.cfg, service.CanvasSessionCookie)
	c.JSON(http.StatusOK, OK(nil))
}

func (h *AuthHandler) GatewayConfig(c *gin.Context) {
	session, ok := h.session(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, Fail("未登录"))
		return
	}
	cfg, err := h.svc.BuildGatewayConfig(session.UserID, webBasePathURL(h.serverBaseURL(c), "/api/v1/gateway"))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrUnauthorized) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, Fail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, OK(cfg))
}

func (h *AuthHandler) GatewayProxy(c *gin.Context) {
	origin := c.GetHeader("Origin")
	if c.Request.Method == http.MethodOptions {
		writeGatewayProxyCORS(c.Writer.Header(), origin, h.cfg.WebBaseURL)
		log.Info().
			Str("method", c.Request.Method).
			Str("origin", origin).
			Bool("cors_allowed", sameOrigin(origin, h.cfg.WebBaseURL)).
			Str("request_method", c.GetHeader("Access-Control-Request-Method")).
			Str("request_headers", c.GetHeader("Access-Control-Request-Headers")).
			Str("path", c.Param("path")).
			Msg("canvas gateway proxy preflight")
		c.Status(http.StatusNoContent)
		return
	}
	session, ok := h.session(c)
	if !ok {
		writeGatewayProxyCORS(c.Writer.Header(), origin, h.cfg.WebBaseURL)
		c.JSON(http.StatusUnauthorized, Fail("未登录"))
		return
	}
	path := c.Param("path")
	if !allowedGatewayProxyPath(path) {
		writeGatewayProxyCORS(c.Writer.Header(), origin, h.cfg.WebBaseURL)
		c.JSON(http.StatusForbidden, Fail("不允许的网关代理路径"))
		return
	}
	token, err := h.svc.RelayToken(session.UserID, gatewayKeyID(c))
	if err != nil {
		writeGatewayProxyCORS(c.Writer.Header(), origin, h.cfg.WebBaseURL)
		c.JSON(http.StatusForbidden, Fail("当前账号没有可用网关令牌"))
		return
	}
	target, err := url.Parse(h.cfg.GatewayRelayBaseURL)
	if err != nil {
		writeGatewayProxyCORS(c.Writer.Header(), origin, h.cfg.WebBaseURL)
		c.JSON(http.StatusInternalServerError, Fail("网关地址配置错误"))
		return
	}
	targetPath := gatewayRelayTargetPath(target.Path, path)
	targetURL := gatewayProxyTargetURL(target, targetPath, c.Request.URL.RawQuery)
	requestBody, requestBodyBytes, requestBodyTruncated, requestBodyLogged, requestBodyErr := captureProxyBody(c.Request.Header.Get("Content-Type"), c.Request.Body, h.cfg.GatewayProxyLogBody, h.cfg.GatewayProxyLogBodyMaxBytes)
	if requestBodyLogged {
		c.Request.Body = io.NopCloser(bytes.NewReader(requestBodyBytes))
	}
	if requestBodyErr != nil {
		log.Warn().Err(requestBodyErr).Str("method", c.Request.Method).Str("gateway_url", targetURL).Msg("canvas gateway proxy request body log failed")
	}
	log.Info().
		Str("method", c.Request.Method).
		Int("user_id", session.UserID).
		Int("token_id", gatewayKeyID(c)).
		Str("origin", origin).
		Bool("cors_allowed", sameOrigin(origin, h.cfg.WebBaseURL)).
		Str("path", path).
		Str("gateway_url", targetURL).
		Str("content_type", c.Request.Header.Get("Content-Type")).
		Int64("content_length", c.Request.ContentLength).
		Bool("body_logged", requestBodyLogged).
		Bool("body_truncated", requestBodyTruncated).
		Str("body", requestBody).
		Msg("canvas gateway proxy request")
	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.URL.Path = targetPath
		req.URL.RawQuery = c.Request.URL.RawQuery
		req.Host = target.Host
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Huiliu-Api-User", strconv.Itoa(session.UserID))
		req.Header.Set("X-Canvas-User-Id", strconv.Itoa(session.UserID))
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		stripGatewayProxyCORS(resp.Header)
		writeGatewayProxyCORS(resp.Header, origin, h.cfg.WebBaseURL)
		responseBody, responseBodyBytes, responseBodyTruncated, responseBodyLogged, responseBodyErr := captureProxyBody(resp.Header.Get("Content-Type"), resp.Body, h.cfg.GatewayProxyLogBody, h.cfg.GatewayProxyLogBodyMaxBytes)
		if responseBodyLogged {
			resp.Body = io.NopCloser(bytes.NewReader(responseBodyBytes))
			resp.ContentLength = int64(len(responseBodyBytes))
			resp.Header.Set("Content-Length", strconv.Itoa(len(responseBodyBytes)))
		}
		if responseBodyErr != nil {
			log.Warn().Err(responseBodyErr).Str("method", c.Request.Method).Str("gateway_url", targetURL).Msg("canvas gateway proxy response body log failed")
		}
		log.Info().
			Str("method", c.Request.Method).
			Int("user_id", session.UserID).
			Int("token_id", gatewayKeyID(c)).
			Str("origin", origin).
			Bool("cors_allowed", sameOrigin(origin, h.cfg.WebBaseURL)).
			Str("gateway_url", targetURL).
			Int("status_code", resp.StatusCode).
			Str("content_type", resp.Header.Get("Content-Type")).
			Int64("content_length", resp.ContentLength).
			Bool("body_logged", responseBodyLogged).
			Bool("body_truncated", responseBodyTruncated).
			Str("body", responseBody).
			Msg("canvas gateway proxy response")
		return nil
	}
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		log.Warn().Err(err).Str("method", req.Method).Str("path", path).Msg("canvas gateway proxy failed")
		writeGatewayProxyCORS(rw.Header(), origin, h.cfg.WebBaseURL)
		c.JSON(http.StatusBadGateway, Fail("网关请求失败"))
	}
	proxy.ServeHTTP(c.Writer, c.Request)
}

func gatewayKeyID(c *gin.Context) int {
	id, _ := strconv.Atoi(strings.TrimSpace(c.GetHeader(gatewayKeyIDHeader)))
	return id
}

func (h *AuthHandler) session(c *gin.Context) (*service.CanvasSession, bool) {
	value, err := c.Cookie(service.CanvasSessionCookie)
	if err != nil || value == "" {
		return nil, false
	}
	session, err := service.DecodeSession(value, h.cfg.SessionSecret)
	return session, err == nil
}

func setCookie(c *gin.Context, cfg *config.Config, name string, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearCookie(c *gin.Context, cfg *config.Config, name string) {
	setCookie(c, cfg, name, "", -1)
}

func (h *AuthHandler) serverBaseURL(c *gin.Context) string {
	if base := strings.TrimSpace(h.cfg.ServerBaseURL); base != "" {
		return strings.TrimRight(base, "/")
	}
	return requestBaseURL(c)
}

func requestBaseURL(c *gin.Context) string {
	scheme := c.GetHeader("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
	}
	host := c.GetHeader("X-Forwarded-Host")
	if host == "" {
		host = c.Request.Host
	}
	return scheme + "://" + host
}

func normalizeReturnTo(raw string, webBaseURL string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "/"
	}
	base, err := url.Parse(webBaseURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, base.Scheme) || !strings.EqualFold(parsed.Host, base.Host) {
		return "/"
	}
	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	if parsed.RawQuery != "" {
		path += "?" + parsed.RawQuery
	}
	if parsed.Fragment != "" {
		path += "#" + parsed.Fragment
	}
	return path
}

func joinWebURL(baseURL string, returnTo string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return returnTo
	}
	target, err := url.Parse(returnTo)
	if err != nil {
		base.Path = "/"
		base.RawQuery = ""
		base.Fragment = ""
		return base.String()
	}
	base.Path = target.Path
	base.RawQuery = target.RawQuery
	base.Fragment = target.Fragment
	return base.String()
}

func webBasePathURL(baseURL string, path string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return path
	}
	base.Path = singleJoiningSlash(strings.TrimRight(base.Path, "/"), path)
	base.RawQuery = ""
	base.Fragment = ""
	return base.String()
}

func stripGatewayProxyCORS(header http.Header) {
	for _, name := range []string{
		"Access-Control-Allow-Origin",
		"Access-Control-Allow-Credentials",
		"Access-Control-Allow-Methods",
		"Access-Control-Allow-Headers",
		"Access-Control-Expose-Headers",
	} {
		header.Del(name)
	}
}

func writeGatewayProxyCORS(header http.Header, origin string, allowedOrigin string) {
	stripGatewayProxyCORS(header)
	if origin != "" && sameOrigin(origin, allowedOrigin) {
		header.Set("Access-Control-Allow-Origin", origin)
		header.Set("Access-Control-Allow-Credentials", "true")
	}
	header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Canvas-Gateway-Key-Id")
	header.Set("Vary", "Origin")
}

func sameOrigin(origin string, allowed string) bool {
	return strings.TrimRight(origin, "/") == strings.TrimRight(allowed, "/")
}

func gatewayProxyTargetURL(target *url.URL, targetPath string, rawQuery string) string {
	next := *target
	next.Path = targetPath
	next.RawQuery = rawQuery
	return next.String()
}

func captureProxyBody(contentType string, body io.ReadCloser, enabled bool, maxBytes int) (string, []byte, bool, bool, error) {
	if !enabled || body == nil || !loggableProxyBody(contentType) {
		return "", nil, false, false, nil
	}
	data, err := io.ReadAll(body)
	_ = body.Close()
	if err != nil {
		return "", nil, false, false, err
	}
	maxBytes = normalizeLogBodyMaxBytes(maxBytes)
	truncated := len(data) > maxBytes
	if truncated {
		return string(data[:maxBytes]), data, true, true, nil
	}
	return string(data), data, false, true, nil
}

func loggableProxyBody(contentType string) bool {
	value := strings.ToLower(contentType)
	return strings.Contains(value, "json") || strings.Contains(value, "text/") || strings.Contains(value, "x-www-form-urlencoded")
}

func normalizeLogBodyMaxBytes(value int) int {
	if value <= 0 {
		return 8192
	}
	if value > 65536 {
		return 65536
	}
	return value
}

func allowedGatewayProxyPath(path string) bool {
	return strings.HasPrefix(path, "/v1/") || path == "/v1" || strings.HasPrefix(path, "/v1beta/") || path == "/v1beta"
}

func singleJoiningSlash(a, b string) string {
	aSlash := strings.HasSuffix(a, "/")
	bSlash := strings.HasPrefix(b, "/")
	switch {
	case aSlash && bSlash:
		return a + b[1:]
	case !aSlash && !bSlash:
		return a + "/" + b
	default:
		return a + b
	}
}

func gatewayRelayTargetPath(basePath string, requestPath string) string {
	base := strings.TrimRight(basePath, "/")
	path := requestPath
	lowerBase := strings.ToLower(base)
	if strings.HasSuffix(lowerBase, "/v1") && (path == "/v1" || strings.HasPrefix(path, "/v1/")) {
		path = strings.TrimPrefix(path, "/v1")
	} else if strings.HasSuffix(lowerBase, "/v1beta") && (path == "/v1beta" || strings.HasPrefix(path, "/v1beta/")) {
		path = strings.TrimPrefix(path, "/v1beta")
	}
	if path == "" {
		path = "/"
	}
	return singleJoiningSlash(basePath, path)
}
