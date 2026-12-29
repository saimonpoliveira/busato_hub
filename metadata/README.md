# Metadados do ERP

Dois arquivos CSV descrevem o schema e os rótulos do banco. Separador: `;`.

## Arquivos

| Arquivo      | Conteúdo                         |
|--------------|----------------------------------|
| `tables.csv` | Uma linha por tabela             |
| `fields.csv` | Uma linha por coluna             |

## tables.csv

| Coluna              | Descrição                    |
|---------------------|------------------------------|
| `TABLE_NAME`        | Nome da tabela no banco      |
| `TABLE_DESCRIPTION` | Descrição / título da tabela |

Tabelas documentadas:

| TABLE_NAME | TABLE_DESCRIPTION                   |
|------------|-------------------------------------|
| PCADREQ    | CADASTRO DE REQUISICAO              |
| PITENREQ   | CADASTRO DE ITENS REQUISICAO        |
| PIREQPAR   | CADASTRO PARCELAS DE REQUISICAO     |

## fields.csv

| Coluna               | Descrição                                    |
|----------------------|----------------------------------------------|
| `TABLE_NAME`         | Nome da tabela                               |
| `FIELD_NAME`         | Nome da coluna                               |
| `DESCRIPTION_LONG`   | Rótulo longo para formulários e grids        |
| `DESCRIPTION_SHORT`  | Rótulo curto para colunas estreitas          |
| `STATUS_HELP`        | Texto de ajuda do campo                      |
| `TYPE`               | Tipo SQL (char, datetime, numeric, etc.)     |
| `LEN_BYTES`          | Tamanho em bytes                             |
| `LEN`                | Tamanho em caracteres                        |
| `PRECISION`          | Precisão numérica                            |
| `SCALE`              | Escala numérica                              |
| `IS_NULLABLE`        | `0` = não nulo, `1` = aceita nulo            |
| `IS_IDENTITY`        | `0` = não, `1` = coluna identity             |

## Convenções

- `TABLE_NAME` + `FIELD_NAME` identificam unicamente cada campo
- Valores com `;` devem ir entre aspas duplas
- Salve os arquivos em UTF-8 para preservar acentuação

## Contagem atual

- 3 tabelas em `tables.csv`
- 184 campos em `fields.csv` (PCADREQ: 104, PITENREQ: 53, PIREQPAR: 27)

## Queries de exportação

Scripts SQL Server para regenerar os CSVs:

| Arquivo SQL              | Gera          | Origem principal |
|--------------------------|---------------|------------------|
| `sql/tables.csv.sql`     | `tables.csv`  | `SLISTARQ`       |
| `sql/fields.csv.sql`     | `fields.csv`  | `SILANG` + `sys.*` |

### Como exportar

1. Execute cada query no SSMS contra o banco do ERP
2. Exporte o resultado como CSV com separador `;`
3. Salve em UTF-8 como `tables.csv` e `fields.csv`
4. Para incluir novas tabelas, ajuste os filtros `IN (...)` e `LIKE` nos scripts
