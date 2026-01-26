import { User } from "oidc-client-ts";
export function getUser() {
  const oidcStorage = localStorage.getItem(
    `oidc.user:${process.env.UMI_APP_OIDC_PROVIDER}:${process.env.UMI_APP_CLIENT_ID}`
  );
  if (!oidcStorage) {
    return null;
  }

  return User.fromStorageString(oidcStorage);
}

export function removeUser() {
  localStorage.removeItem(
    `oidc.user:${process.env.UMI_APP_OIDC_PROVIDER}:${process.env.UMI_APP_CLIENT_ID}`
  );
}
