import { useAuth } from "react-oidc-context";
import { Button, Input, Typography, message } from "tdesign-react";
import { useState } from "react";
import { getShortURL } from "@/service/api";

const { Title, Text } = Typography;

export default function HomePage() {
  const auth = useAuth();
  const [url, setUrl] = useState("");
  const [shortURL, setShortURL] = useState("");
  const [copied, setCopied] = useState(false);

  const handleLogout = () => {
    auth.signoutRedirect();
  };

  const handleCreate = async () => {
    const result = await getShortURL(url);
    if (!result) return;
    setShortURL(result.data);
    console.log("创建短链接:", url);
  };

  const handleCopy = async () => {
    if (!shortURL) return;
    try {
      await navigator.clipboard.writeText(shortURL);
      setCopied(true);
      message.success("已复制到剪贴板");
      setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      message.error("复制失败");
    }
  };

  const renderShortURL = () => {
    if (!shortURL) return null;
    return (
      <div className="mt-8 animate-fadeIn">
        <div className="bg-gradient-to-r from-blue-50 to-purple-50 rounded-2xl p-6 border border-blue-100">
          <div className="flex items-center justify-between mb-3">
            <Text className="text-sm font-medium text-gray-500">
              生成的短链接
            </Text>
            <Button
              size="small"
              variant="outline"
              theme="primary"
              onClick={handleCopy}
              className="rounded-full transition-all"
            >
              {copied ? (
                <>
                  {/* <CheckIcon className="w-4 h-4 mr-1" /> */}
                  <img
                    src="/icons/check.svg"
                    alt="check"
                    className="w-4 h-4 mr-1"
                  />
                  已复制
                </>
              ) : (
                <>
                  {/* <CopyIcon className="w-4 h-4 mr-1" /> */}
                  <img
                    src="/icons/copy.svg"
                    alt="copy"
                    className="w-4 h-4 mr-1"
                  />
                  复制
                </>
              )}
            </Button>
          </div>
          <div className="bg-white rounded-xl p-4 shadow-sm border border-gray-100">
            <div className="flex items-center overflow-hidden">
              <div className="flex-1 min-w-0">
                <a
                  href={shortURL}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-lg font-semibold text-blue-600 hover:text-blue-700 truncate transition-colors"
                >
                  {shortURL}
                </a>
              </div>
            </div>
          </div>
          <div className="mt-4 flex items-center justify-center text-sm text-gray-400">
            <span className="inline-flex items-center">
              <span className="w-2 h-2 bg-green-400 rounded-full mr-2"></span>
              短链接已生成，点击复制或直接访问
            </span>
          </div>
        </div>
      </div>
    );
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-purple-50 flex items-center justify-center p-4">
      <div className="w-full max-w-2xl">
        <div className="bg-white rounded-2xl shadow-xl p-8 md:p-12 border border-gray-100">
          <div className="text-center mb-10">
            <Title className="mb-3 text-3xl md:text-4xl font-bold bg-gradient-to-r from-blue-600 to-purple-600 bg-clip-text text-transparent">
              ShortURL
            </Title>
            <Text className="text-gray-500 text-lg">
              输入长链接，生成短链接
            </Text>
          </div>

          <div className="submiter space-y-4">
            <div className="relative">
              <Input
                value={url}
                onChange={(value) => setUrl(value)}
                placeholder="请输入长链接地址"
                size="large"
                className="rounded-xl border-gray-200 focus:border-blue-500 focus:ring-2 focus:ring-blue-200 transition-all"
              />
            </div>
            <Button
              theme="primary"
              onClick={handleCreate}
              size="large"
              block
              className="h-12 rounded-xl font-semibold text-base bg-gradient-to-r from-blue-500 to-purple-600 hover:from-blue-600 hover:to-purple-700 transition-all transform hover:scale-[1.02] active:scale-[0.98] shadow-lg hover:shadow-xl"
            >
              转换
            </Button>
          </div>

          {renderShortURL()}
        </div>
      </div>
    </div>
  );
}
