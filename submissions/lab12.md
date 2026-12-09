# Lab 12

## Task 1

Scaffold: Spin 3.4 `http-go`, TinyGo 0.41, Go 1.26, Spin Go SDK v2.2.1. `wasm/main.go` serves `GET /time` as JSON with Unix seconds and Moscow UTC+3 time. `wasm/spin.toml` routes `/time`, sets `allowed_outbound_hosts = []`, and builds with `-target=wasip1 -buildmode=c-shared`.

Build: `spin build` — successful; `main.wasm`: 368,585 bytes.

Run: `spin up`; `curl http://127.0.0.1:3000/time` returned HTTP 200, `Content-Type: application/json`, for example:

```json
{"unix":1796704674,"iso":"2026-12-08T04:37:54+03:00","hour_minute":"04:37","timezone":"UTC+03:00"}
```

a. Browser `js/wasm` uses JavaScript glue and browser APIs. Server WASI instead uses a host ABI; the runtime supplies only granted system capabilities.
b. `c-shared` exports the component interface Spin expects to call. A standalone WASI command exports `_start`, which is a different interface.
c. `allowed_outbound_hosts = []` grants no outbound hosts to the component. This follows least privilege at the host capability boundary; Docker `--network none` disables container networking more broadly.
d. TinyGo does not provide the full Go time-zone database and has limited reflection support. This handler avoids both by using UTC+3 arithmetic and formatting JSON directly.

## Task 2

Test rig: Windows x64 host; Lab 6 Docker 29.1.3 in the existing Ubuntu 22.04 Vagrant VM. Warm runs used `hyperfine --warmup 5 --runs 50` and `curl.exe`. Cold start is elapsed time from restarting/starting a runtime to its first successful HTTP response; five samples per runtime.

| Measurement | Lab 6 Docker | Lab 12 Spin |
|---|---:|---:|
| Artifact size | 5,758,029 bytes (Docker image virtual size) | 368,585 bytes (`main.wasm`) |
| Cold start p50 (5 samples) | 2,406 ms | 554 ms |
| Warm latency p50 (50 samples) | 61.62 ms | 21.26 ms |
| Warm latency p95 (50 samples) | 81.91 ms | 24.57 ms |

Docker warm requests crossed an SSH port forward into the VM; Spin requests stayed on localhost. The warm latency numbers include `curl.exe` process startup and this network-path difference, so they are specific to this test setup. Docker cold start measured restarting the existing container, without pulling or extracting its image.

e. The measured Docker restart includes Docker/container startup and application readiness. Spin startup includes launching the Spin host and loading the component. Image extraction was not part of this Docker restart measurement.
f. WASM fits small stateless edge handlers and multi-tenant plugins that benefit from compact artifacts and a capability sandbox. Docker remains a good fit for stateful services, broad OS/library support, and workloads requiring arbitrary syscalls.
g. A WASM tenant cannot issue arbitrary host syscalls or directly read another tenant's memory through the component interface; Linux containers share the host kernel and depend on its syscall boundary.

## Bonus

`wasm-cli/main.go` implements the same JSON response as a standalone WASI command. Build: `tinygo build -o main.wasm -target=wasi -no-debug ./main.go`. Run: `wasmtime run --env REQUEST_METHOD=GET --env PATH_INFO=/time main.wasm`. Both commands succeeded; CLI artifact: 194,919 bytes. Five `wasmtime run` cold invocations had p50 42.51 ms.

h. The Spin component implements the `wasi:http` component interface, not a command-line `_start` entry point, so bare `wasmtime run` cannot serve it as a CLI module.
i. Spin adds the HTTP server loop, manifest routing, component lifecycle, and outbound-host policy around the WebAssembly runtime.
j. Per-invocation `wasmtime run` fits short batch or CGI-style jobs. Spin's persistent HTTP host fits request handlers serving repeated network traffic.
