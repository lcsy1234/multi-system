export function rowNumberColumn(page = 1, pageSize = 0) {
  return {
    key: 'rowNumber', title: '序号', width: 64,
    render: (_value: unknown, _row: unknown, index: number) => (page - 1) * pageSize + index + 1,
  };
}
