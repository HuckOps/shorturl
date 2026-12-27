/** Cloudflare Turnstile 服务端校验（官方测试密钥永远通过，便于本地开发） */
export async function verifyTurnstile(token: string, ip: string, secret: string): Promise<boolean> {
  if (!token) return false;
  const form = new FormData();
  form.append("secret", secret);
  form.append("response", token);
  if (ip) form.append("remoteip", ip);
  try {
    const res = await fetch("https://challenges.cloudflare.com/turnstile/v0/siteverify", {
      method: "POST",
      body: form,
    });
    const data: { success: boolean } = await res.json();
    return data.success === true;
  } catch {
    return false;
  }
}
