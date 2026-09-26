import { NextRequest, NextResponse } from "next/server";

const apiUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

export async function proxy(request: NextRequest) {
  if (!request.cookies.has("satusnsu_massa_session")) {
    return NextResponse.redirect(new URL("/login", request.url));
  }
  try {
    const check = await fetch(`${apiUrl}/api/auth/me`, {
      headers: { cookie: request.headers.get("cookie") ?? "" },
      cache: "no-store",
    });
    if (check.ok) return NextResponse.next();
  } catch {
    // Fail closed while the API is unavailable.
  }
  return NextResponse.redirect(new URL("/login", request.url));
}

export const config = { matcher: ["/", "/data-sparta", "/sertifikat"] };
