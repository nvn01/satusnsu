// Keep SQL uploads out of the rewrite proxy's buffered request-body path.
// The Go handler authenticates, checks Origin and enforces its streaming cap.
export const runtime = "nodejs";
export const dynamic = "force-dynamic";

const upstream = (process.env.API_INTERNAL_URL ?? "http://localhost:8080") + "/main-portal/api/admin-data/imports";

async function forward(request: Request) {
  const headers = new Headers();
  for (const name of ["cookie", "content-type", "origin", "sec-fetch-site"]) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  const upload = request.method === "POST";
  const deadline = AbortSignal.timeout(upload ? 10 * 60_000 : 15_000);
  try {
    const init: RequestInit & { duplex?: "half" } = {
      method: request.method, headers, cache: "no-store", redirect: "error",
      signal: AbortSignal.any([request.signal, deadline]),
    };
    if (upload) { init.body = request.body; init.duplex = "half"; }
    const result = await fetch(upstream + (upload ? "" : new URL(request.url).search), init);
    const responseHeaders = new Headers({ "cache-control": "no-store" });
    for (const name of ["content-type", "x-request-id", "retry-after"]) {
      const value = result.headers.get(name);
      if (value) responseHeaders.set(name, value);
    }
    return new Response(result.body, { status: result.status, headers: responseHeaders });
  } catch {
    return Response.json({ error: "Koneksi pemeriksaan data terputus. Periksa riwayat sebelum mengunggah ulang.", code: "UPSTREAM_UNAVAILABLE" }, { status: 502, headers: { "cache-control": "no-store" } });
  }
}

export const GET = forward;
export const POST = forward;
