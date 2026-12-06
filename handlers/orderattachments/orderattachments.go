package orderattachments

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

type Options struct {
	Download bool `json:"download"`
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().With("attachment").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}
	if order.Attachment == nil {
		return web.Abort(http.StatusNotFound)
	}

	var options Options
	r.QueryInto(&options)

	if options.Download {
		return web.DiskDownload(storage.From(r), order.Attachment.Path, order.Attachment.OriginalName)
	}

	return web.DiskFile(storage.From(r), order.Attachment.Path)
}
