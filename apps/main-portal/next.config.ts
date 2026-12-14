import type { NextConfig } from "next";

const apiInternalUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  agentRules: false,
  output: "standalone",
  poweredByHeader: false,
  // Full database workbooks may exceed the rewrite proxy's 30-second default.
  // Ordinary API handlers retain their own 15-second response deadline.
  // Sistu source files and AKIP accept 16 MiB files with multipart headers;
  // ordinary evidence retains its 8 MiB JSON limit. Handlers enforce limits.
  // Send route styles with the first document so a cold page can paint before
  // the separate stylesheet round trip, even on a throttled connection.
  experimental: { inlineCss: true, proxyTimeout: 95_000, proxyClientMaxBodySize: "18mb" },
  async redirects() {
    // Compatibility for old bookmarks, served by the same portal container.
    return [
      { source: "/cmc", has: [{ type: "host", value: "labmassa.satusnsu.site" }], destination: "https://data.satusnsu.site/scientific/cmc", permanent: true },
      { source: "/:path*", has: [{ type: "host", value: "labmassa.satusnsu.site" }], destination: "https://data.satusnsu.site/", permanent: true },
    ];
  },
  async rewrites() {
    return { afterFiles: [
      {
        source: "/api/:path*",
        destination: `${apiInternalUrl}/main-portal/api/:path*`,
      },
    ] };
  },
};

export default nextConfig;
