package core

// HandlerWrapper wraps the HandlerFunc and returns the equivalent
type HandlerWrapper func(HandleFunc) HandleFunc

// CascadeWrapper cascade HandlerWrapper 链式处理器
// 保证 wrapper 执行顺序由左至右被执行
func CascadeWrapper(wrappers ...HandlerWrapper) HandlerWrapper {
	return func(handler HandleFunc) HandleFunc {
		fn := func(ctx *CtxParam, data interface{}) error {
			return handler(ctx, data)
		}

		return func(ctx *CtxParam, data interface{}) error {
			for i := len(wrappers); i > 0; i-- {
				fn = wrappers[i-1](fn)
			}

			return fn(ctx, data)
		}
	}
}
