package executor

import (
	"net/http"

	"github.com/kumo-crawl/crawl/pkg/core"
)

type IExecutorAdapter interface {
	Do(core.IResponseWriter, *http.Request) error
}
