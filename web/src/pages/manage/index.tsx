import { deleteShortURL, enableShortURL, getShortURLs } from "@/service/api";
import { useEffect, useState } from "react";
import { Button, message, Popconfirm, Switch, Table } from "tdesign-react";
import Title from "tdesign-react/es/typography/Title";

export default function () {
  const [total, setTotal] = useState(0);
  const [shorturls, setShortURLs] = useState<API.ShortURL[]>([]);

  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);

  const [loading, setLoading] = useState(false);

  const fetchShortURLs = async () => {
    setLoading(true);
    const result = await getShortURLs(currentPage, pageSize);
    if (!result) return;

    setTotal(result.data.total);
    setShortURLs(result.data.items);
    setLoading(false);
  };

  useEffect(() => {
    fetchShortURLs();
  }, [currentPage, pageSize]);

  const handlerDelete = async (id: number) => {
    const result = await deleteShortURL(id);
    if (!result) return;
    message.success("删除成功");
    fetchShortURLs();
  };
  const columns = [
    {
      title: "短链接ID",
      colKey: "id",
      key: "id",
    },
    {
      title: "原始URL",
      colKey: "origin",
      key: "origin",
    },
    {
      title: "短链接",
      colKey: "shortURL",
      key: "shortURL",
    },
    {
      title: "创建时间",
      colKey: "createdAt",
      key: "createdAt",
    },
    {
      title: "操作",
      colKey: "actions",
      key: "actions",
      cell: ({ row }: { row: API.ShortURL }) => (
        <div>
          <Switch
            value={row.enabled}
            onChange={async (checked) => {
              const result = await enableShortURL(
                row.id,
                checked ? true : false
              );
              if (!result) return;
              message.success("操作成功");
              fetchShortURLs();
            }}
          />
        </div>
      ),
    },
  ];
  return (
    <div className="container mx-auto px-4">
      <Title>管理我的短连接</Title>
      <Table
        loading={loading}
        columns={columns}
        data={shorturls}
        rowKey="id"
        pagination={{
          current: currentPage,
          pageSize: pageSize,
          total: total,
          onChange: (pageInfo) => setCurrentPage(pageInfo.current),
          onPageSizeChange: (size) => setPageSize(size),
          pageSizeOptions: [10, 20, 30, 40],
        }}
      ></Table>
    </div>
  );
}
