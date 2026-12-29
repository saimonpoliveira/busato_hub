-- Staging de parcelas de requisição no SQL Server
-- Convenção: primeiro campo RECNUM IDENTITY (ver .cursor/rules/sqlserver-tables.mdc)

IF OBJECT_ID(N'dbo.BUSATO_STAGING_PIREQPAR', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.BUSATO_STAGING_PIREQPAR (
        RECNUM                            INT IDENTITY(1,1) NOT NULL,
        SUSR_ID                           CHAR(20)      NOT NULL,
        PIREQPAR_RECNUM                   INT           NULL,
        PIREQPAR_PCADREQ_COD              CHAR(8)       NULL,
        PIREQPAR_PARCELA                  SMALLINT      NULL,
        PIREQPAR_DT_VENCTO                DATETIME      NULL,
        PIREQPAR_VALOR                    NUMERIC(20,8) NULL,
        PIREQPAR_COD_FORNEC               CHAR(8)       NULL,
        PIREQPAR_DOCUMENTO                CHAR(20)      NULL,
        PIREQPAR_ST_ADIANTAMENTO          CHAR(1)       NULL,
        PIREQPAR_SYNC_SALVA_DT            DATETIME      NULL,
        PIREQPAR_SYNC_SALVA_CC            CHAR(8)       NULL,
        PIREQPAR_CINDICE                  CHAR(8)       NULL,
        PIREQPAR_VALOR_INDICE             NUMERIC(20,8) NULL,
        PIREQPAR_VLR_PARC_MOEDA_PADR      NUMERIC(14,2) NULL,
        PIREQPAR_VLR_ADIANTADO_TITULO     NUMERIC(14,2) NULL,
        PIREQPAR_TITULO_GERADO            CHAR(1)       NULL,
        PIREQPAR_CODIGO_BARRAS            CHAR(50)      NULL,
        PIREQPAR_COD_BANCO                CHAR(8)       NULL,
        PIREQPAR_COD_CONTA                CHAR(64)      NULL,
        PIREQPAR_PROV_ADIANTAMENTO        CHAR(1)       NULL,
        PIREQPAR_CONFERIDO                CHAR(1)       NULL,
        PIREQPAR_VALOR_VINCULADO          NUMERIC(14,2) NULL,
        PIREQPAR_ACRESCIMO                NUMERIC(14,2) NULL,
        PIREQPAR_JURO                     NUMERIC(14,2) NULL,
        PIREQPAR_MULTA                    NUMERIC(14,2) NULL,
        PIREQPAR_DESCONTO                 NUMERIC(14,2) NULL,
        PIREQPAR_GERADA_ANTES_AUTORIZACAO CHAR(1)       NULL,
        PIREQPAR_TIPO_PIX                 CHAR(2)       NULL,
        PIREQPAR_CHAVE_PIX                CHAR(100)     NULL,
        CONSTRAINT PK_BUSATO_STAGING_PIREQPAR PRIMARY KEY (RECNUM)
    );
END;
