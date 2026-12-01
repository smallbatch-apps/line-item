import type { Metadata } from "next";
import { Inter, JetBrains_Mono } from "next/font/google";
import "./globals.css";

const inter = Inter({ variable: "--font-inter", subsets: ["latin"] });
const mono = JetBrains_Mono({ variable: "--font-jetbrains-mono", subsets: ["latin"], weight: ["400", "500"] });

export const metadata: Metadata = {
  title: "line-item",
  description: "What every ticket cost, by category and model.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${inter.variable} ${mono.variable} h-full antialiased`}>
      <head>
        {/* Font Awesome Kit (Web Fonts + CSS); see .font-awesome.md */}
        <link rel="stylesheet" href="https://kit.fontawesome.com/21488cb9cb.css" crossOrigin="anonymous" />
      </head>
      <body className="min-h-full font-sans">{children}</body>
    </html>
  );
}
