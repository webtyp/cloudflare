// The JS half of a webtyp edge: Cloudflare calls this module Worker, and it calls the Go edge
// compiled to an ES Module by goesm (app.js): the whole edge is JavaScript.
//
// Go's main() runs once per isolate, on the first event, with env in globalThis.context —
// workers.Handle (Go) registers binding.handleRequest and calls binding.ready(). Every later
// request reuses that one instance: the startup promise is memoized at module scope.
import { connect } from "cloudflare:sockets";

// startTimeoutMs bounds how long the first event waits for Go to register its handler. A main()
// that prints an error and returns (a missing binding or secret) never calls ready(); without a
// bound, the cached startup promise would hang every request in the isolate with nothing logged.
const startTimeoutMs = 20000;

let started;
const binding = {};

async function start(env) {
  // The context handed to the isolate's single Go instance: only isolate-stable values. The
  // per-request ExecutionContext is deliberately absent — captured once, it would be stale for
  // every request after the first.
  globalThis.context = { env, connect, binding };
  let ready;
  const readyPromise = new Promise((resolve) => {
    ready = resolve;
  });
  binding.ready = () => ready();
  await import("./app.js");
  let timer;
  const timeout = new Promise((_, reject) => {
    timer = setTimeout(
      () =>
        reject(
          new Error(
            "goflare: Go main() did not register a request handler within " +
              startTimeoutMs / 1000 +
              "s — check the Worker's logs for the error it printed before returning"
          )
        ),
      startTimeoutMs
    );
  });
  try {
    await Promise.race([readyPromise, timeout]);
  } finally {
    clearTimeout(timer);
  }
}

function ensureStarted(env) {
  if (started === undefined) {
    started = start(env);
  }
  return started;
}

async function fetch(req, env, ctx) {
  await ensureStarted(env);
  const res = await binding.handleRequest(req);
  const out = new Response(res.body, res);
  out.headers.set("x-goflare", "__GOFLARE_VERSION__");
  return out;
}

async function scheduled(event, env, ctx) {
  await ensureStarted(env);
  return binding.runScheduler(event);
}

async function queue(batch, env, ctx) {
  await ensureStarted(env);
  return binding.handleQueueMessageBatch(batch);
}

export default {
  fetch,
  scheduled,
  queue,
};
