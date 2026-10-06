let redirecting = false;

export async function apiFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const response = await fetch(input, init);
  if (response.status === 401 && typeof window !== "undefined" && window.location.pathname !== "/login") {
    if (!redirecting) {
      redirecting = true;
      window.location.replace("/login");
    }
    // Stop callers from rendering an expired-session error during navigation.
    throw new DOMException("Mengalihkan ke halaman masuk.", "AbortError");
  }
  return response;
}
