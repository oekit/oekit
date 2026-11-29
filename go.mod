module github.com/oekit/oekit

go 1.26.0

// ---- oekit BOM：矩阵兼容快照的地板 require（勿手改/勿 tidy，见 README）----
require (
	github.com/oekit/authx v0.15.0
	github.com/oekit/bootstrap v0.7.16
	github.com/oekit/bootstrap/nacos v0.3.26
	github.com/oekit/bootstrap/obs v0.2.27
	github.com/oekit/concurrency v0.41.0
	github.com/oekit/core v0.19.0
	github.com/oekit/core/transport/hertzbridge v0.1.1
	github.com/oekit/data v0.25.1
	github.com/oekit/etcdx v0.4.0
	github.com/oekit/gormx v0.16.0
	github.com/oekit/hertz v0.15.0
	github.com/oekit/hertz/crudh v0.1.0
	github.com/oekit/hertz/health/redischeck v0.1.0
	github.com/oekit/hertz/validatorh v0.1.0
	github.com/oekit/httpx v0.15.0
	github.com/oekit/k8s v0.3.3
	github.com/oekit/kitex v0.10.2
	github.com/oekit/kitex/cmd/thrift2openapi v0.1.0
	github.com/oekit/kitex/istio v0.7.0
	github.com/oekit/kitex/observability/tracing/instrumentation/kitexotel v0.7.17
	github.com/oekit/logx v0.13.0
	github.com/oekit/logx/hertzlog v0.1.2
	github.com/oekit/logx/hlog v0.1.12
	github.com/oekit/logx/kitexlog v0.1.12
	github.com/oekit/logx/sink v0.1.2
	github.com/oekit/metrics v0.4.3
	github.com/oekit/middleware v0.24.0
	github.com/oekit/network v0.13.0
	github.com/oekit/nns v0.11.0
	github.com/oekit/nns-endpoint v0.5.3
	github.com/oekit/pkg v0.62.0
	github.com/oekit/redisx v0.16.8
	github.com/oekit/registry v0.9.0
	github.com/oekit/registry/nacos v0.2.0
	github.com/oekit/registry/nacosimpl v0.3.0
	github.com/oekit/timertask v0.5.13
	github.com/oekit/timertask/redis v0.2.22
	github.com/oekit/tracing v0.5.0
	github.com/oekit/tracing/gormotel v0.1.0
	github.com/oekit/tracing/redisotel v0.1.0
	github.com/oekit/workflow v0.11.5
)
