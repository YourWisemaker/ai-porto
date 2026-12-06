package controllers

import (
	"context"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/services"
)

// CVController serves the chat page and the CV markdown from the cvs table.
type CVController struct {
	cv func(ctx context.Context) (*services.CV, error)
}

func NewCVController() *CVController {
	return &CVController{cv: services.DefaultCVStore.Current}
}

func (r *CVController) Page(ctx http.Context) http.Response {
	cv, err := r.cv(ctx.Context())
	if err != nil {
		return notSetUp(ctx, err)
	}

	return ctx.Response().Data(http.StatusOK, "text/html; charset=utf-8", cv.Page)
}

func (r *CVController) Markdown(ctx http.Context) http.Response {
	cv, err := r.cv(ctx.Context())
	if err != nil {
		return notSetUp(ctx, err)
	}

	return ctx.Response().Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(cv.Body))
}

func notSetUp(ctx http.Context, err error) http.Response {
	facades.Log().Error("cv: load failed: ", err)
	return ctx.Response().Data(http.StatusServiceUnavailable, "text/plain; charset=utf-8",
		[]byte("The CV is not set up yet. Insert one row (id 1) into the cvs table. See README."))
}
