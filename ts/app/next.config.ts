import type { NextConfig } from "next";

// The Go server owns all data and auth. The browser only talks to this app;
// /api/* is proxied to the Go server so its session cookie and redirects
// stay on this origin.
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiUrl}/:path*` }];
  },
};

export default nextConfig;
