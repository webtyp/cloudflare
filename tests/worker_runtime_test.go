//go:build !wasm

package cloudflare_test

import (
	"os"
	"strings"
	"testing"
)

// workerMJS is the source that assets/embed.go embeds with //go:embed and goflare deploys as
// the main module (edge.js), next to the goesm output of the edge (app.js).
const workerMJS = "../assets/worker.mjs"

// TestWorkerRuntime_StartsOncePerIsolate pins the two properties that keep the
// Worker correct AND cheap under concurrent traffic. Both were violated by the
// code that hung veltylabs/iam in production (Cloudflare error 1101, log:
// "the Workers runtime canceled this request because it detected that your
// Worker's code had hung and would never generate a response").
//
// The old shape started a fresh Go instance per request:
//
//	async function run(ctx) {
//	  const go = new Go();
//	  let ready;
//	  const readyPromise = new Promise((resolve) => { ready = resolve; });
//	  globalThis.workers = { ready: () => { ready(); } };   // ← shared slot
//	  const instance = new WebAssembly.Instance(cachedModule, go.importObject);
//	  go.run(instance, ctx);
//	  await readyPromise;
//	}
//	async function fetch(req, env, ctx) {
//	  const binding = {};
//	  await run(createRuntimeContext({ env, ctx, binding }));   // ← every request
//	  ...
//	}
//
// That costs a full WebAssembly instantiation plus a complete main() — schema
// sync, config parse, the lot — on every single request, and it reassigns one
// shared globalThis slot each time, so overlapping requests resolve each other's
// startup promises. Starting once per isolate removes both at once: the cost is
// paid on the first request only, and with a single instance there is only ever
// one handshake to get wrong.
func TestWorkerRuntime_StartsOncePerIsolate(t *testing.T) {
	src, err := os.ReadFile(workerMJS)
	if err != nil {
		t.Fatalf("read %s: %v", workerMJS, err)
	}
	js := string(src)

	// 1. The readiness handshake must not travel through a shared global.
	//    Only globalThis.context belongs to the Go instance; every other global
	//    name — globalThis.workers included — is shared by every request in the isolate.
	if strings.Contains(js, "globalThis.workers") {
		t.Error("worker.mjs still routes the readiness handshake through globalThis.workers: " +
			"that slot is shared by every request in the isolate, so one request's Ready() " +
			"resolves another's startup promise and the first hangs until the runtime cancels it")
	}

	// 2. Startup must be memoized at module scope, so N concurrent requests await
	//    ONE instance instead of each building their own.
	fetchBody, ok := functionBody(js, "async function fetch(")
	if !ok {
		t.Fatal("could not locate the fetch entry point in worker.mjs")
	}

	// A binding minted inside fetch is the signature of the per-request design:
	// binding is what a Go instance registers handleRequest on, so a fresh one per
	// request means a fresh instance per request. Reusing one instance means the
	// binding it registered on outlives the request that created it.
	if strings.Contains(fetchBody, "const binding") {
		t.Error("fetch() mints a new binding per request: that binding is what a Go instance " +
			"registers handleRequest on, so a fresh one forces a fresh instance — a full wasm " +
			"instantiation plus a complete main() re-run (schema sync included) on every request")
	}
	// Importing the Go module inside fetch would re-run main() (schema sync included) on
	// every request: the import belongs to start(), which runs once.
	if strings.Contains(fetchBody, "import(") {
		t.Error("fetch() imports the Go module per request: main() must run once per isolate")
	}

	// 3. Startup must not hang when Go never registers its handler. A main() that prints an
	//    error and returns (missing binding, missing secret) never calls ready(); because
	//    startup is cached for the life of the isolate, an unbounded wait hangs EVERY later
	//    request with nothing logged. start() races ready against a bounded timeout that
	//    rejects with a named error.
	startBody, ok := functionBody(js, "async function start(")
	if !ok {
		t.Fatal("could not locate start() in worker.mjs")
	}
	if !strings.Contains(startBody, "Promise.race(") || !strings.Contains(startBody, "setTimeout(") ||
		!strings.Contains(startBody, "did not register a request handler") {
		t.Error("start() waits for ready() without a bound: a main() that returns without " +
			"registering a handler would leave startup pending forever, hanging every request " +
			"in the isolate with no diagnostic")
	}
}

// The edge is JavaScript only (goesm): the module Worker never instantiates WebAssembly.
func TestWorkerRuntime_HasNoWebAssembly(t *testing.T) {
	src, err := os.ReadFile(workerMJS)
	if err != nil {
		t.Fatalf("read %s: %v", workerMJS, err)
	}
	for _, wasm := range []string{"WebAssembly", ".wasm", "new Go()", "go.run("} {
		if strings.Contains(string(src), wasm) {
			t.Errorf("worker.mjs mentions %q: the edge is a goesm ES Module, never WebAssembly", wasm)
		}
	}
}

func functionBody(src, marker string) (string, bool) {
	i := strings.Index(src, marker)
	if i < 0 {
		return "", false
	}
	open := strings.Index(src[i:], "{")
	if open < 0 {
		return "", false
	}
	open += i

	depth := 0
	for j := open; j < len(src); j++ {
		switch src[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[open+1 : j], true
			}
		}
	}
	return "", false
}
