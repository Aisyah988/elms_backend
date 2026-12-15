package handlers

import (
	"net/http"

	"github.com/Aisyah988/elms_backend/app/auth/models"
	"github.com/Aisyah988/elms_backend/app/auth/services"
	"github.com/Aisyah988/elms_backend/middlewares"
	"github.com/Aisyah988/elms_backend/utils"
	"github.com/Aisyah988/elms_backend/utils/response"
	"github.com/gin-gonic/gin"
)

type AuthHandler interface {
	Login(ctx *gin.Context)
	Logout(ctx *gin.Context)
	Me(ctx *gin.Context)
}

type authConstructor struct {
	authService  services.AuthService
	cookieSecure bool
}

func clientMeta(ctx *gin.Context) models.ClientMeta {
	return models.ClientMeta{IP: ctx.ClientIP(), UserAgent: ctx.Request.UserAgent(), RequestID: ctx.GetString(response.KeyReqID)}
}

// sessionCookie membuat cookie sesi (session cookie: hilang saat browser ditutup; masa berlaku dijaga server).
func (h *authConstructor) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: middlewares.SessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteLaxMode,
	}
}

// Login implements AuthHandler.
func (h *authConstructor) Login(ctx *gin.Context) {
	var req models.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, utils.ErrValidation("data login tidak valid",
			utils.FieldError{Field: "body", Message: "harus JSON dengan identifier dan password"}))
		return
	}
	result, err := h.authService.Login(ctx.Request.Context(), req, clientMeta(ctx))
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	http.SetCookie(ctx.Writer, h.sessionCookie(result.RawToken, 0))
	response.OK(ctx, "Login berhasil", result.Info)
}

// Logout implements AuthHandler. Cookie dihapus walau sesi sudah tidak ada.
func (h *authConstructor) Logout(ctx *gin.Context) {
	raw, _ := ctx.Cookie(middlewares.SessionCookie)
	if err := h.authService.Logout(ctx.Request.Context(), raw, clientMeta(ctx)); err != nil {
		response.Fail(ctx, err)
		return
	}
	http.SetCookie(ctx.Writer, h.sessionCookie("", -1))
	ctx.Status(http.StatusNoContent)
}

// Me implements AuthHandler. Principal sudah disiapkan middleware Authenticate.
func (h *authConstructor) Me(ctx *gin.Context) {
	p, ok := middlewares.GetPrincipal(ctx)
	if !ok {
		response.Fail(ctx, utils.NewAppError(http.StatusUnauthorized, utils.CodeUnauthenticated, "belum login"))
		return
	}
	response.OK(ctx, "OK", models.NewSessionInfo(p))
}

func InitAuthHandler(service services.AuthService, cookieSecure bool) AuthHandler {
	return &authConstructor{authService: service, cookieSecure: cookieSecure}
}
