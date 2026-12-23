export async function register() {
  if (process.env.NEXT_RUNTIME === "nodejs") {
    const { limitIdleApiConnections } = await import("./lib/api-connections");
    limitIdleApiConnections(process.env.API_INTERNAL_URL ?? "http://localhost:8080");
  }
}
