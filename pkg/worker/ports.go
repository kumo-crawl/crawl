package worker

import "github.com/kumo-crawl/crawl/pkg/core"

type IExecutor interface {
	Execute(req *core.Request, res core.IResponseWriter) error
}
