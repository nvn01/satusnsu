import { NextRequest, NextResponse } from "next/server";
import { portalHome, portalLoginHref, resolvePortalRoute, safeReturnPath } from "./lib/portal-routes";
import { entryHeader, isEntryPath } from "./lib/portal-entry";
import { readSession } from "./lib/portal-server";

export async function proxy(request: NextRequest) {
  const { pathname, search, searchParams } = request.nextUrl;
  const login = pathname === "/login";
  const headers = new Headers(request.headers);
  headers.delete(entryHeader);
  const next = () => NextResponse.next({ request: { headers } });
  const signIn = () => login ? next() : NextResponse.redirect(new URL(portalLoginHref(pathname + search), request.url));
  if (!request.cookies.has("satusnsu_main_session")) return signIn();

  // For a direct entry, the layout checks the session once before rendering.
  // Only the path crosses this boundary. Never trust account data from headers.
  if (request.method === "GET" && !search && isEntryPath(pathname) && !headers.has("rsc")) {
    headers.set(entryHeader, pathname);
    return next();
  }
  const session = await readSession(headers.get("cookie") ?? "");
  if (!session) return signIn();
  if (login) {
    const requested = safeReturnPath(searchParams.get("next"));
    return NextResponse.redirect(new URL(requested ?? portalHome(session.user), request.url));
  }
  const route = resolvePortalRoute(pathname, searchParams, session.user);
  if (!route.error && route.href !== pathname + search) return NextResponse.redirect(new URL(route.href, request.url));
  return next();
}

export const config = { matcher: ["/((?!api(?:/|$)|_next(?:/|$)|healthz(?:/|$)|.*\\.[^/]+$).*)"] };
