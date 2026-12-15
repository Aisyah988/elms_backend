// Package response menyeragamkan bentuk respons JSON.
//
// Pola kantor: handler tidak menulis JSON sendiri, cukup mengisi context:
//
//	ctx.Set("response_message", "...")   // pesan
//	ctx.Set("response_data", data)       // isi (opsional)
//	ctx.Status(404)                      // status (opsional, default 200)
//
// Middleware Formatter menulis amplop JSON di akhir request.
package response

import (
	"net/http"

	"github.com/Aisyah988/elms_backend/utils"
	"github.com/gin-gonic/gin"
)

const (
	KeyMessage = "response_message"
	KeyData    = "response_data"
	KeyCode    = "response_code"
	KeyErrors  = "response_errors"
	KeyReqID   = "request_id"
)

// Envelope adalah bentuk respons untuk semua endpoint.
type Envelope struct {
	Success   bool               `json:"success"`
	Message   string             `json:"message"`
	Code      string             `json:"code,omitempty"` // hanya saat error
	Data      any                `json:"data,omitempty"`
	Errors    []utils.FieldError `json:"errors,omitempty"`
	RequestID string             `json:"request_id,omitempty"`
}

// OK mengisi pesan dan data sukses (status default 200; panggil ctx.Status untuk 201 dst).
func OK(ctx *gin.Context, message string, data any) {
	ctx.Set(KeyMessage, message)
	if data != nil {
		ctx.Set(KeyData, data)
	}
}

// Fail mengisi error. *utils.AppError dipakai apa adanya; error lain menjadi 500 tanpa membocorkan detail.
func Fail(ctx *gin.Context, err error) {
	if ae, ok := utils.AsAppError(err); ok {
		ctx.Status(ae.Status)
		ctx.Set(KeyMessage, ae.Message)
		ctx.Set(KeyCode, ae.Code)
		if len(ae.Fields) > 0 {
			ctx.Set(KeyErrors, ae.Fields)
		}
		if ae.Data != nil {
			ctx.Set(KeyData, ae.Data)
		}
		return
	}
	utils.Log("error", "Unhandled error", err.Error()+" request_id="+ctx.GetString(KeyReqID))
	ctx.Status(http.StatusInternalServerError)
	ctx.Set(KeyMessage, "terjadi kesalahan pada server")
	ctx.Set(KeyCode, utils.CodeInternalError)
}

// Write menulis amplop JSON dari nilai yang diisi di context.
// Dipanggil oleh middleware Formatter dan Recovery.
func Write(ctx *gin.Context) {
	if ctx.Writer.Written() {
		return
	}
	status := ctx.Writer.Status()
	if status == http.StatusNoContent || status == http.StatusNotModified {
		ctx.Writer.WriteHeaderNow()
		return
	}
	env := Envelope{Success: status < 400, RequestID: ctx.GetString(KeyReqID)}
	env.Message = ctx.GetString(KeyMessage)
	env.Code = ctx.GetString(KeyCode)
	if v, ok := ctx.Get(KeyData); ok {
		env.Data = v
	}
	if v, ok := ctx.Get(KeyErrors); ok {
		env.Errors, _ = v.([]utils.FieldError)
	}
	if !env.Success {
		defaults(status, &env)
	} else if env.Message == "" {
		env.Message = "OK"
	}
	ctx.JSON(status, env)
}

// defaults mengisi kode dan pesan untuk error yang dibuat framework (404 rute, 405) atau handler yang lupa mengisi.
func defaults(status int, env *Envelope) {
	code, msg := utils.CodeInternalError, "terjadi kesalahan"
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		code, msg = utils.CodeValidationFailed, "permintaan tidak valid"
	case http.StatusUnauthorized:
		code, msg = utils.CodeUnauthenticated, "belum login"
	case http.StatusForbidden:
		code, msg = utils.CodeForbidden, "akses ditolak"
	case http.StatusNotFound:
		code, msg = utils.CodeNotFound, "tidak ditemukan"
	case http.StatusMethodNotAllowed:
		code, msg = utils.CodeMethodNotAllowed, "metode tidak diizinkan"
	case http.StatusTooManyRequests:
		code, msg = utils.CodeRateLimited, "terlalu banyak permintaan"
	case http.StatusServiceUnavailable:
		code, msg = utils.CodeServiceUnavailable, "layanan tidak tersedia"
	}
	if env.Code == "" {
		env.Code = code
	}
	if env.Message == "" {
		env.Message = msg
	}
}
