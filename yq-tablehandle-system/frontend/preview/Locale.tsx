import { ConfigProvider } from 'antd';
import zhCN from 'antd/es/locale/zh_CN';
import 'moment/locale/zh-cn';
import type { ReactNode } from 'react';

export default function Locale({children}:{children:ReactNode}) {
  return <ConfigProvider locale={zhCN}>{children}</ConfigProvider>;
}
