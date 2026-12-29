/*
  Exporta metadados de campos para fields.csv
  Origens: SILANG + sys.objects / sys.columns / sys.types
  Separador do CSV: ;
*/

SELECT
    o.name AS TABLE_NAME,
    REPLACE(s.OBJ, o.name + '.', '') AS FIELD_NAME,
    dbo.BUSATO_REMOVE_ACENTO_VARCHAR_MAX(s.LABEL_LONG) AS DESCRIPTION_LONG,
    dbo.BUSATO_REMOVE_ACENTO_VARCHAR_MAX(s.LABEL_SHORT) AS DESCRIPTION_SHORT,
    dbo.BUSATO_REMOVE_ACENTO_VARCHAR_MAX(s.STATUS_HELP) AS STATUS_HELP,
    t.name AS [TYPE],
    c.max_length AS LEN_BYTES,

    CASE
        WHEN t.name IN ('nvarchar', 'nchar') THEN c.max_length / 2
        ELSE c.max_length
    END AS LEN,

    c.precision AS [PRECISION],
    c.scale AS SCALE,
    c.is_nullable AS IS_NULLABLE,
    c.is_identity AS IS_IDENTITY

FROM silang s

INNER JOIN sys.objects o
    ON o.name = LEFT(s.OBJ, CHARINDEX('.', s.OBJ) - 1)

INNER JOIN sys.columns c
    ON c.object_id = o.object_id
   AND c.name = SUBSTRING(
        s.OBJ,
        CHARINDEX('.', s.OBJ) + 1,
        LEN(s.OBJ)
    )

INNER JOIN sys.types t
    ON c.user_type_id = t.user_type_id

WHERE (
       s.OBJ LIKE 'PCADREQ%'
    OR s.OBJ LIKE 'PITENREQ%'
    OR s.OBJ LIKE 'PIREQPAR%'
)
  AND s.NUMERO_CAMPO <> 0

ORDER BY o.name, s.NUMERO_CAMPO;
