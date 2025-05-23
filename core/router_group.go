package core

import (
	"path"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/sdk/utils/ginlog"
)

// RouterGroupWrap gin路由的扩展
// 主要有用于日志的控制
type RouterGroupWrap struct {
	*gin.RouterGroup
}

// 设置是否打印路由日志的选项
func setRouteLogOption(basepath, relativePath string, opt []ginlog.Option) {
	options := ginlog.Options{}
	for _, o := range opt {
		o(&options)
	}
	path := path.Join(basepath, relativePath)
	if options.LogReq == utils.Disable {
		ginlog.IgnoreReq(path)
	}
	if options.LogRsp == utils.Disable {
		ginlog.Ignore(path)
	}
}

// POST is a shortcut for router.Handle("POST", path, handle).
func (grp *RouterGroupWrap) POST(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.POST(relativePath, handlers)
}

// GET is a shortcut for router.Handle("GET", path, handle).
func (grp *RouterGroupWrap) GET(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.GET(relativePath, handlers)
}

// DELETE is a shortcut for router.Handle("DELETE", path, handle).
func (grp *RouterGroupWrap) DELETE(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.DELETE(relativePath, handlers)
}

// PATCH is a shortcut for router.Handle("PATCH", path, handle).
func (grp *RouterGroupWrap) PATCH(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.PATCH(relativePath, handlers)
}

// PUT is a shortcut for router.Handle("PUT", path, handle).
func (grp *RouterGroupWrap) PUT(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.PUT(relativePath, handlers)
}

// OPTIONS is a shortcut for router.Handle("OPTIONS", path, handle).
func (grp *RouterGroupWrap) OPTIONS(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.OPTIONS(relativePath, handlers)
}

// HEAD is a shortcut for router.Handle("HEAD", path, handle).
func (grp *RouterGroupWrap) HEAD(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.HEAD(relativePath, handlers)
}

// Any registers a route that matches all the HTTP methods.
// GET, POST, PUT, PATCH, HEAD, OPTIONS, DELETE, CONNECT, TRACE.
func (grp *RouterGroupWrap) Any(relativePath string, handlers gin.HandlerFunc, opt ...ginlog.Option) gin.IRoutes {
	setRouteLogOption(grp.RouterGroup.BasePath(), relativePath, opt)
	return grp.RouterGroup.Any(relativePath, handlers)
}
