package middlewares

import (
	"net/http"

	"github.com/Aisyah988/elms_backend/app/auth/models"
	"github.com/Aisyah988/elms_backend/app/auth/services"
	"github.com/Aisyah988/elms_backend/utils"
	"github.com/Aisyah988/elms_backend/utils/response"
	"github.com/gin-gonic/gin"
)

const (
	SessionCookie = "elms_session"
	CSRFHeader    = "X-CSRF-Token"
	principalKey  = "principal"
)

// Authenticate memvalidasi cookie sesi, memeriksa CSRF untuk metode bermutasi,
// lalu menyimpan Principal di context. Jangan dipasang pada endpoint publik (login).
func Authenticate(authService services.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		raw, err := ctx.Cookie(SessionCookie)
		if err != nil || raw == "" {
			response.Fail(ctx, utils.NewAppError(http.StatusUnauthorized, utils.CodeUnauthenticated, "sesi tidak ada, silakan login"))
			ctx.Abort()
			return
		}
		principal, err := authService.Authenticate(ctx.Request.Context(), raw)
		if err != nil {
			response.Fail(ctx, err)
			ctx.Abort()
			return
		}
		if isUnsafe(ctx.Request.Method) && !utils.EqualConstTime(ctx.GetHeader(CSRFHeader), principal.CSRFToken) {
			response.Fail(ctx, utils.NewAppError(http.StatusForbidden, utils.CodeForbidden, "token CSRF tidak valid"))
			ctx.Abort()
			return
		}
		ctx.Set(principalKey, principal)
		ctx.Next()
	}
}

// RequirePermission mengizinkan request bila principal memiliki SALAH SATU permission.
// Harus dipasang setelah Authenticate.
func RequirePermission(perms ...models.Permission) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		p, ok := GetPrincipal(ctx)
		if !ok {
			response.Fail(ctx, utils.NewAppError(http.StatusUnauthorized, utils.CodeUnauthenticated, "sesi tidak ada, silakan login"))
			ctx.Abort()
			return
		}
		if !p.HasAny(perms...) {
			response.Fail(ctx, utils.NewAppError(http.StatusForbidden, utils.CodeForbidden, "tidak memiliki permission untuk aksi ini"))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// GetPrincipal mengambil Principal yang disiapkan Authenticate.
func GetPrincipal(ctx *gin.Context) (*models.Principal, bool) {
	v, ok := ctx.Get(principalKey)
	if !ok {
		return nil, false
	}
	p, ok := v.(*models.Principal)
	return p, ok
}

func isUnsafe(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}
