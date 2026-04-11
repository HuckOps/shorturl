declare namespace API {
  interface Restful<T> {
    code: number;
    msg: string;
    data: T;
  }
  interface Pagination<T> {
    total: number;
    items: T[];
  }
  interface ShortURL {
    id: number;
    origin: string;
    shortURL: string;
    createdAt: string;
    enabled: boolean;
  }
}
