// Package middlewares berisi middleware Gin lintas-modul.
package middlewares

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/Aisyah988/elms_backend/utils"
	"github.com/Aisyah988/elms_backend/utils/response"
	"github.com/gin-gonic/gin"
)

// RequestID memakai X-Request-ID klien bila valid, selain itu membuat baru.
func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.GetHeader("X-Request-ID")
		if !utils.ValidRequestID(id) {
			id = utils.NewRequestID()
		}
		ctx.Set(response.KeyReqID, id)
		ctx.Header("X-Request-ID", id)
		ctx.Next()
	}
}

// AccessLog mencatat satu baris log per request.
func AccessLog() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		utils.Log("info", "HTTP", fmt.Sprintf("%s %s status=%d bytes=%d ms=%d request_id=%s",
			ctx.Request.Method, ctx.Request.URL.Path, ctx.Writer.Status(), ctx.Writer.Size(),
			time.Since(start).Milliseconds(), ctx.GetString(response.KeyReqID)))
	}
}

// Recovery mengubah panic menjadi respons 500 dan mencatat stack trace.
func Recovery() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			utils.Log("error", "Panic", fmt.Sprintf("%v request_id=%s\n%s", rec, ctx.GetString(response.KeyReqID), debug.Stack()))
			if !ctx.Writer.Written() {
				ctx.Status(http.StatusInternalServerError)
				ctx.Set(response.KeyMessage, "terjadi kesalahan pada server")
				ctx.Set(response.KeyCode, utils.CodeInternalError)
				response.Write(ctx)
			}
			ctx.Abort()
		}()
		ctx.Next()
	}
}

// SecurityHeaders memasang header keamanan dasar untuk API JSON.
func SecurityHeaders() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("X-Content-Type-Options", "nosniff")
		ctx.Header("X-Frame-Options", "DENY")
		ctx.Header("Referrer-Policy", "no-referrer")
		ctx.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		ctx.Header("Cache-Control", "no-store")
		ctx.Next()
	}
}

// Formatter menulis amplop JSON dari response_message/response_data setelah handler selesai.
// Pasang paling dalam (setelah Recovery) agar panic ditangani Recovery.
func Formatter() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		response.Write(ctx)
	}
}
