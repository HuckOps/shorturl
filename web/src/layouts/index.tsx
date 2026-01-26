import { Link, Outlet } from "umi";
import styles from "./index.less";
import { Menu } from "tdesign-react";
import type { MenuValue } from "tdesign-react";
import "tdesign-react/es/style/index.css";
import { useState } from "react";
import { AuthProvider, useAuth } from "react-oidc-context";
import Auth from "./auth";
import { WebStorageStateStore } from "oidc-client-ts";

const { HeadMenu, MenuItem } = Menu;
export default function Layout() {
  const oidcConfig = {
    authority: process.env.UMI_APP_OIDC_PROVIDER,
    client_id: process.env.UMI_APP_CLIENT_ID,
    redirect_uri: `${window.location.origin}/callback`,
    response_type: "code",
    scope: "openid profile email",
    automaticSilentRenew: true,
    loadUserInfo: true,
    userStore: new WebStorageStateStore({ store: window.localStorage }),
  };

  return (
    <AuthProvider {...oidcConfig}>
      <Auth />
    </AuthProvider>
  );
}
