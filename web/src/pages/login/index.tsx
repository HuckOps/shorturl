import { useAuth } from "react-oidc-context";
import { Button, Card, Space, Typography } from "tdesign-react";
import { useNavigate } from "umi";

const { Title, Paragraph } = Typography;

export default function Login() {
  const auth = useAuth();
  const navigate = useNavigate();

  if (auth.isLoading) {
    return (
      <div style={{ padding: "20px", textAlign: "center" }}>
        <Typography.Text>加载中...</Typography.Text>
      </div>
    );
  }

  if (auth.isAuthenticated) {
    navigate("/");
    return null;
  } else {
    auth.signinRedirect();
  }

  return (
    <div
      style={{
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
        minHeight: "80vh",
      }}
    >
      正在跳转到登录页面......
    </div>
  );
}
