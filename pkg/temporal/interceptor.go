package temporal

// Interceptors extend Temporal client and worker behavior with cross-cutting concerns
// such as logging, tracing, metrics, and error enrichment.
//
// Temporal SDK provides the interceptor.ClientInterceptor interface.
// Pass implementations via Config.Interceptors when creating a client.
//
// Standard for writing interceptors:
//
// 1. Implement interceptor.ClientInterceptor (and optionally interceptor.WorkerInterceptor).
//
// 2. Each interceptor should focus on a single concern (logging, tracing, metrics).
//
// 3. Constructor pattern:
//
//    func NewTracingInterceptor(tp trace.TracerProvider) interceptor.ClientInterceptor { ... }
//    func NewLoggingInterceptor(log log.Logger) interceptor.ClientInterceptor { ... }
//
// 4. Usage — pass to Config.Interceptors:
//
//    cfg := temporal.Config{
//        Host:         "localhost:7233",
//        Interceptors: []interceptor.ClientInterceptor{
//            NewTracingInterceptor(tp),
//            NewLoggingInterceptor(logger),
//        },
//    }
//    c, err := temporal.NewClient(cfg)
//
// 5. Interceptors are called in order: first registered → first executed.
//
// 6. Always delegate to next in chain — do not swallow calls.
//
// See go.temporal.io/sdk/interceptor for the full interface surface:
//   - ClientOutboundInterceptor  (ExecuteWorkflow, SignalWorkflow, QueryWorkflow, etc.)
//   - WorkflowInboundInterceptor (ExecuteWorkflow, HandleSignal, HandleQuery)
//   - WorkflowOutboundInterceptor (ExecuteActivity, ExecuteChildWorkflow, etc.)
//   - ActivityInboundInterceptor (ExecuteActivity)