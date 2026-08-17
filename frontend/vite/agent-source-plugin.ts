import type { Plugin } from "vite";
import { mkdir, writeFile } from "node:fs/promises";
import path from "node:path";
import type { IncomingMessage, ServerResponse } from "node:http";

const OUT_DIR = ".agent";

/**
 * The in-page snippet. Kept as a self-contained string (no imports) so it can be
 * injected verbatim by `transformIndexHtml`. It observes DOM mutations and
 * runtime errors and POSTs the latest state to the dev-only middleware above.
 *
 * Design notes:
 * - The endpoint URL is an *absolute* `http://127.0.0.1:<port>` address, not a
 *   relative `/__agent/...` path. The native Wails WebView loads the page from a
 *   `wails://localhost:<port>` custom scheme and proxies it to the Vite dev
 *   server; a relative fetch resolves against that scheme and Wails' proxy drops
 *   the POST body. Posting to the HTTP origin directly bypasses the proxy so the
 *   body arrives intact (a plain browser is unaffected — same origin).
 * - `debouncedThrottle` coalesces bursts into at most one invocation per second
 *   (trailing edge) with an immediate first call.
 * - All `fetch` calls swallow failures so the snippet is inert when the
 *   endpoint is absent (production build, file://, etc.).
 */
const SNIPPET = `(() => {
  const BASE = "__AGENT_BASE_URL__";
  const POST_DOM = BASE + "/__agent/page-source";
  const POST_ERRORS = BASE + "/__agent/page-errors";
  const LIMIT = 200;

  function debouncedThrottle(fn, wait) {
    let timer = null;
    let last = 0;
    return (...args) => {
      const now = Date.now();
      const remaining = wait - (now - last);
      if (remaining <= 0) {
        last = now;
        fn(...args);
        return;
      }
      if (timer !== null) clearTimeout(timer);
      timer = setTimeout(() => {
        last = Date.now();
        timer = null;
        fn(...args);
      }, remaining);
    };
  }

  function post(url, body, contentType) {
    fetch(url, {
      method: "POST",
      headers: { "Content-Type": contentType },
      body,
    }).catch(() => {});
  }

  function serialize(value) {
    try {
      if (value instanceof Error) {
        return value.stack ?? value.message;
      }
      if (typeof value === "string") return value;
      return JSON.stringify(value) ?? String(value);
    } catch {
      return String(value);
    }
  }

  // --- DOM capture -----------------------------------------------------------

  let lastHtml = null;
  const captureDom = debouncedThrottle(() => {
    const html = document.documentElement.outerHTML;
    if (html === lastHtml) return;
    lastHtml = html;
    post(POST_DOM, html, "text/plain;charset=utf-8");
  }, 1000);

  const observer = new MutationObserver(() => captureDom());
  observer.observe(document.documentElement, {
    subtree: true,
    childList: true,
    attributes: true,
    characterData: true,
  });
  captureDom();

  // --- Error capture ---------------------------------------------------------

  const errors = [];
  function recordError(entry) {
    entry.timestamp = Date.now();
    errors.push(entry);
    if (errors.length > LIMIT) errors.splice(0, errors.length - LIMIT);
  }

  // Note: posted as text/plain (not application/json) deliberately. The body is
  // still JSON, but text/plain is a CORS "simple" content type, so the
  // cross-origin POST from the wails:// WebView to http://127.0.0.1 needs no
  // preflight; application/json would trigger an OPTIONS preflight the
  // middleware does not answer, silently dropping the request.
  const flushErrors = debouncedThrottle(() => {
    post(POST_ERRORS, JSON.stringify(errors), "text/plain;charset=utf-8");
  }, 1000);

  function record(kind, message) {
    recordError({ kind, message });
    flushErrors();
  }

  window.addEventListener("error", (event) => {
    record("error", serialize(event.error ?? event.message));
  });

  window.addEventListener("unhandledrejection", (event) => {
    record("unhandledrejection", serialize(event.reason));
  });

  const originalConsoleError = console.error.bind(console);
  console.error = (...args) => {
    record("console.error", args.map(serialize).join(" "));
    originalConsoleError(...args);
  };
})();`;

/** Read the raw request body as a UTF-8 string. */
function readBody(req: IncomingMessage): Promise<string> {
  return new Promise((resolve, reject) => {
    const chunks: Buffer[] = [];
    req.on("data", (chunk: Buffer) => chunks.push(chunk));
    req.on("end", () => resolve(Buffer.concat(chunks).toString("utf-8")));
    req.on("error", reject);
  });
}

function makeSinkHandler(
  root: string,
  filename: string,
): (req: IncomingMessage, res: ServerResponse) => void {
  return (req, res) => {
    if (req.method !== "POST") {
      res.statusCode = 405;
      res.end();
      return;
    }

    readBody(req)
      .then(async (body) => {
        const dir = path.join(root, OUT_DIR);
        await mkdir(dir, { recursive: true });
        await writeFile(path.join(dir, filename), body, "utf-8");
        res.statusCode = 204;
        res.end();
      })
      .catch((err) => {
        console.error("[agent-source] write failed:", err);
        res.statusCode = 500;
        res.end();
      });
  };
}

export function agentSourcePlugin(): Plugin {
  let baseUrl = "http://127.0.0.1:9245";
  return {
    name: "agent-source",
    apply: "serve",
    configureServer(server) {
      const root = server.config.root;
      const { host, port } = server.config.server;
      // The WebView must be able to reach the dev server by loopback; `host`
      // may be a boolean (listen on all interfaces) in which case use loopback.
      const hostname =
        typeof host === "string" && host !== "0.0.0.0" && host !== "::"
          ? host
          : "127.0.0.1";
      baseUrl = `http://${hostname}:${port}`;

      server.middlewares.use(
        "/__agent/page-source",
        makeSinkHandler(root, "page-source.html"),
      );
      server.middlewares.use(
        "/__agent/page-errors",
        makeSinkHandler(root, "page-errors.json"),
      );
    },
    transformIndexHtml() {
      return [
        {
          tag: "script",
          attrs: { type: "module" },
          children: SNIPPET.replaceAll("__AGENT_BASE_URL__", baseUrl),
          injectTo: "head-prepend",
        },
      ];
    },
  };
}
