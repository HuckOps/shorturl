import request from "@/utils/request";

export async function getShortURL(origin: string) {
  return await request.post<API.Restful<string>>(`/api/shorturl`, {
    data: { origin },
  });
}

export async function getShortURLs(page: number, pageSize: number) {
  return await request.get<API.Restful<API.Pagination<API.ShortURL>>>(
    `/api/shorturl`,
    {
      data: { page, pageSize },
    }
  );
}

export async function deleteShortURL(id: number) {
  return await request.delete<API.Restful<any>>(`/api/shorturl/${id}`);
}

export async function enableShortURL(id: number, enabled: boolean) {
  return await request.put<API.Restful<any>>(`/api/shorturl/${id}`, {
    data: { enabled },
  });
}
