import request from "@/utils/request";

export async function getShortURL(origin: string) {
  return await request.post<API.Restful<string>>(`/api/shorturl`, {
    data: { origin },
  });
}
