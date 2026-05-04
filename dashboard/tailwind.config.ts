import type { Config } from "tailwindcss";

export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#17202A",
        steel: "#536B78",
        ember: "#C2410C",
        signal: "#0F766E"
      }
    }
  },
  plugins: []
} satisfies Config;
