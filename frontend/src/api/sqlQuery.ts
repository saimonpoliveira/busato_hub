import { api } from './client';

export interface SqlQueryRequest {
  datasource_id: number;
  sql: string;
  max_rows?: number;
}

/** Linhas vêm como vetores porque uma consulta ad hoc pode repetir nome de coluna. */
export interface SqlQueryResult {
  columns: string[];
  rows: unknown[][];
  row_count: number;
  rows_affected?: number;
  elapsed_ms: number;
  is_result_set: boolean;
  truncated: boolean;
}

export interface SqlSchemaObject {
  name: string;
  type: string;
  schema?: string;
}

export async function executeSqlQuery(payload: SqlQueryRequest): Promise<SqlQueryResult> {
  const { data } = await api.post<SqlQueryResult>('/sql-query/execute', payload);
  return data;
}

export async function fetchSqlSchemaObjects(datasourceId: number): Promise<SqlSchemaObject[]> {
  const { data } = await api.get<SqlSchemaObject[]>('/sql-query/schema', {
    params: { datasource_id: datasourceId },
  });
  return data;
}

export function qualifiedObjectName(object: SqlSchemaObject): string {
  return object.schema ? `${object.schema}.${object.name}` : object.name;
}
