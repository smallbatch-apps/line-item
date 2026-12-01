import type { Metadata } from "next";
import { Inter, JetBrains_Mono } from "next/font/google";
import "./globals.css";

const inter = Inter({ variable: "--font-inter", subsets: ["latin"] });
const mono = JetBrains_Mono({ variable: "--font-jetbrains-mono", subsets: ["latin"], weight: ["400", "500"] });

export const metadata: Metadata = {
  title: "LineItem: know what your AI coding costs",
  description: "LineItem puts the cost of AI-assisted work on the ticket automatically and shows where the money goes.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${inter.variable} ${mono.variable} antialiased`}>
      <head>
        {/* Font Awesome Kit (Web Fonts + CSS), shared with the app; see .font-awesome.md */}
        <link rel="stylesheet" href="https://kit.fontawesome.com/21488cb9cb.css" crossOrigin="anonymous" />
      </head>
      <body className="font-sans">{children}</body>
    </html>
  );
}
