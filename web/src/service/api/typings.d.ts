declare namespace API {
  interface Restful<T> {
    code: number;
    msg: string;
    data: T;
  }
}
