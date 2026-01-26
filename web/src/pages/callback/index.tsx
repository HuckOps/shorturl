import { useEffect } from "react";
import { useAuth } from "react-oidc-context";
import { useNavigate } from "umi";
import { Typography } from "tdesign-react";

const { Text } = Typography;

export default function CallbackPage() {
  const auth = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    if (auth.isAuthenticated) {
      navigate("/");
    }
  }, [auth.isAuthenticated, navigate]);

  if (auth.error) {
    return (
      <div style={{ padding: "20px", textAlign: "center" }}>
        <Text>登录失败: {auth.error.message}</Text>
      </div>
    );
  }

  return (
    <div style={{ padding: "20px", textAlign: "center" }}>
      <Text>正在验证身份...</Text>
    </div>
  );
}
