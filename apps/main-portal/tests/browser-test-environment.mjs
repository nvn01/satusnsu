export function assertBrowserTestEnvironment(origins, env = process.env) {
  if (env.GITHUB_ACTIONS !== "true" && env.SATUSNSU_LOCAL_TESTS !== "true") {
    throw new Error("Use GitHub Actions or explicitly opt in to local fixture tests with SATUSNSU_LOCAL_TESTS=true.");
  }
  if (!origins.length || origins.some(origin => {
    const url = new URL(origin);
    return url.protocol !== "http:" || !["localhost", "127.0.0.1", "[::1]"].includes(url.hostname);
  })) throw new Error("Fixture browser tests require loopback HTTP origins.");
  return env.GITHUB_ACTIONS === "true" ? "ci" : "local";
}
