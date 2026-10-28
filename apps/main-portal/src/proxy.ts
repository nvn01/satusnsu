import { NextRequest, NextResponse } from "next/server";

const apiUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

export async function proxy(request: NextRequest) {
  const isLogin = request.nextUrl.pathname === "/login";
  if (!request.cookies.has("satusnsu_main_session")) {
    return isLogin ? NextResponse.next() : NextResponse.redirect(new URL("/login", request.url));
  }
  try {
    const check = await fetch(`${apiUrl}/main-portal/api/auth/me`, {
      headers: { cookie: request.headers.get("cookie") ?? "" },
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (check.ok) {
      const account = await check.json();
      if (request.nextUrl.pathname.startsWith("/admin-data") && account.profile !== "admin") return NextResponse.redirect(new URL("/", request.url));
      if (account.profile === "admin" && (isLogin || request.nextUrl.pathname === "/")) return NextResponse.redirect(new URL("/admin-data", request.url));
      return isLogin ? NextResponse.redirect(new URL("/", request.url)) : NextResponse.next();
    }
  } catch {
    // Fail closed while the API is unavailable.
  }
  return isLogin ? NextResponse.next() : NextResponse.redirect(new URL("/login", request.url));
}

export const config = { matcher: ["/", "/data-sparta", "/login", "/admin-data/:path*", "/akip/:path*", "/scientific/:path*", "/qms/:path*", "/sistu/:path*", "/services/:path*", "/cooperation/:path*", "/financial/:path*", "/overview/:path*", "/customers/:path*", "/reports/:path*"] };
