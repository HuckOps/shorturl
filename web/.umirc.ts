import { defineConfig } from "umi";

export default defineConfig({
  routes: [
    { path: "/", component: "index" },
    { path: "/manage", component: "manage" },
    { path: "/login", component: "login" },
    { path: "/callback", component: "callback" },
    { path: "/docs", component: "docs" },
  ],
  npmClient: "pnpm",
  define: {
    "process.env.UMI_APP_OIDC_PROVIDER": JSON.stringify(
      process.env.UMI_APP_OIDC_PROVIDER || "http://localhost:8080/realms/master"
    ),
    "process.env.UMI_APP_CLIENT_ID": JSON.stringify(
      process.env.UMI_APP_CLIENT_ID || "shorturl-client"
    ),
  },
  tailwindcss: {},
  plugins: ["@umijs/plugins/dist/tailwindcss"],
  proxy: {
    "/api": {
      target: "http://localhost:8888",
      changeOrigin: true,
    },
  },
  esbuildMinifyIIFE: true,
});
