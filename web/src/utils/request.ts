import { useAuth } from "react-oidc-context";
import { extend, RequestInterceptor, RequestOptionsInit } from "umi-request";
import { getUser, removeUser } from "./oidc";
import { message } from "tdesign-react";
import { history } from "umi";

const errorHandler = (error: any): false => {
  console.log(error);
  //   message.error(error);
  //   message.error(error?.data?.msg);
  //   console.log(error?.data?.msg);
  return false;
};

const request = extend({
  baseURL: "/api",
  errorHandler: errorHandler,
});

request.interceptors.request.use((url, options) => {
  const user = getUser();
  if (user) {
    options.headers = {
      ...options.headers,
      Authorization: `Bearer ${user.access_token}`,
    };
  }
  return { url, options };
});

request.interceptors.response.use(async (handler, options) => {
  const resp = await handler.json();
  if (handler.status >= 400) {
    if (handler.status === 401) {
      removeUser();
      history.push("/login");
    }
    message.error(resp?.msg || "Request failed");
    return Promise.reject();
  }
  return Promise.resolve(resp);
});

export default request;
