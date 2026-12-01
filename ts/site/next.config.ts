import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  // The CLI installer lives in the repo; this gives it a short, stable URL.
  async redirects() {
    return [
      {
        source: "/install.sh",
        destination: "https://raw.githubusercontent.com/smallbatch-apps/line-item/main/install.sh",
        permanent: false,
      },
    ];
  },
};

export default nextConfig;
