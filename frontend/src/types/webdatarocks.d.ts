declare module '@webdatarocks/react-webdatarocks' {
  import type { Component } from 'react';

  export interface WebDataRocksReport {
    dataSource?: {
      data?: Record<string, unknown>[];
      filename?: string;
      type?: string;
    };
    slice?: Record<string, unknown>;
    options?: Record<string, unknown>;
    localization?: string | Record<string, unknown>;
  }

  export interface PivotProps {
    toolbar?: boolean;
    width?: string | number;
    height?: string | number;
    report?: WebDataRocksReport;
    global?: WebDataRocksReport;
    beforetoolbarcreated?: (toolbar: { getTabs: () => Array<{ id?: string }> }) => void;
    reportchange?: () => void;
    reportcomplete?: () => void;
    customizeCell?: (...args: unknown[]) => void;
  }

  export class Pivot extends Component<PivotProps> {
    webdatarocks: {
      getReport: () => Record<string, unknown>;
      dispose: () => void;
      refresh: () => void;
    };
  }
}
