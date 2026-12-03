import { NextRequest, NextResponse } from "next/server";
import { portalHome, portalHref, portalLoginHref, resolvePortalRoute, safeReturnPath, type RouteAccount } from "./lib/portal-routes";

const apiUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

export async function proxy(request: NextRequest) {
  const isLogin = request.nextUrl.pathname === "/login";
  if (!request.cookies.has("satusnsu_main_session")) {
    return isLogin ? NextResponse.next() : NextResponse.redirect(new URL(portalLoginHref(request.nextUrl.pathname + request.nextUrl.search), request.url));
  }
  try {
    const check = await fetch(`${apiUrl}/main-portal/api/auth/me`, {
      headers: { cookie: request.headers.get("cookie") ?? "" },
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (check.ok) {
      const account = await check.json() as RouteAccount;
      if (isLogin) {
        const requested = safeReturnPath(request.nextUrl.searchParams.get("next"));
        return NextResponse.redirect(new URL(requested ? portalHref(requested, account) : portalHome(account), request.url));
      }
      const route = resolvePortalRoute(request.nextUrl.pathname, request.nextUrl.searchParams, account);
      const destination = route.href;
      // Auth-dependent aliases preserve selected audience and lab membership.
      // Forbidden explicit scopes are rendered by the shared access boundary.
      if (!route.error && destination !== request.nextUrl.pathname + request.nextUrl.search) return NextResponse.redirect(new URL(destination, request.url));
      return NextResponse.next();
    }
  } catch {
    // Fail closed while the API is unavailable.
  }
  return isLogin ? NextResponse.next() : NextResponse.redirect(new URL(portalLoginHref(request.nextUrl.pathname + request.nextUrl.search), request.url));
}

export const config = { matcher: ["/((?!api(?:/|$)|_next(?:/|$)|healthz(?:/|$)|.*\\.[^/]+$).*)"] };
