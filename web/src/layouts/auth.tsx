import React from "react";
import { useAuth } from "react-oidc-context";
import HeadMenu from "tdesign-react/es/menu/HeadMenu";
import MenuItem from "tdesign-react/es/menu/MenuItem";
import { Outlet, history, useLocation } from "umi";
export default function () {
  const a = useLocation();
  console.log(a);
  const auth = useAuth();
  if (auth.isLoading) {
    return (
      <div>
        <div>加载中...</div>
      </div>
    );
  }

  if (!auth.isAuthenticated) {
    history.push("/login");
  }

  return (
    <div>
      <HeadMenu
        theme="light"
        logo={
          <img
            src="https://tdesign.gtimg.com/site/baseLogo-light.png"
            height="14"
            alt="logo"
            className="h-8"
          />
        }
      >
        <MenuItem value={"home"} onClick={() => history.push("/")}>
          创建短链接
        </MenuItem>
        <MenuItem value={"manage"} onClick={() => history.push("/manage")}>
          管理我的短连接
        </MenuItem>
        <MenuItem value={"docs"}>文档</MenuItem>
      </HeadMenu>
      <Outlet />
    </div>
  );
}
