import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "@paice/design/globals.css";
import View from "./view";


const inter = Inter({ subsets: ["latin"] });

export const metadata: Metadata = {
  title: "PAiCE",
  description: "Programming Practice Platform",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <link rel="icon" type="image/svg+xml" href="/paice-logo.svg" />
      <body className={inter.className}>
        <div className="w-screen h-screen flex flex-col bg-[#F6F8FA]">
          <View children={children} />
        </div>
      </body>
    </html>
  );
}
