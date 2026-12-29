/*
  Exporta metadados de tabelas para tables.csv
  Origem: SLISTARQ
  Separador do CSV: ;
*/

SELECT
    ARQUIVO AS TABLE_NAME,
    DESCRICAO AS TABLE_DESCRIPTION
FROM SLISTARQ
WHERE ARQUIVO IN ('PCADREQ', 'PITENREQ', 'PIREQPAR');
