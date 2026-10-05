import type { NextConfig } from "next";

const apiInternalUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  agentRules: false,
  output: "standalone",
  poweredByHeader: false,
  // Full database workbooks may exceed the rewrite proxy's 30-second default.
  // Ordinary API handlers retain their own 15-second response deadline.
  experimental: { proxyTimeout: 95_000 },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${apiInternalUrl}/main-portal/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
