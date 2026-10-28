import type { NextConfig } from "next";

const apiInternalUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  agentRules: false,
  output: "standalone",
  poweredByHeader: false,
  // Full database workbooks may exceed the rewrite proxy's 30-second default.
  // Ordinary API handlers retain their own 15-second response deadline.
  // Evidence uses an 8 MiB base64 envelope; AKIP accepts a 16 MiB workbook
  // with multipart headers. Individual API handlers enforce their own limits.
  experimental: { proxyTimeout: 95_000, proxyClientMaxBodySize: "18mb" },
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
