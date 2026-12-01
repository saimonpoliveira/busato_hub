import type { CrudPageConfig } from '../../types/requisicao';

export const certificadosConfig: CrudPageConfig = {
  title: 'Certificado',
  endpoint: 'dfe-certificates',
  idFields: ['id'],
  formModalWidth: 560,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.6, gridOnly: true },
    { name: 'apelido', label: 'Apelido', type: 'text', required: true, maxLength: 100, gridWidth: 2 },
    { name: 'file_name', label: 'Arquivo', type: 'text', gridWidth: 2, gridOnly: true },
    { name: 'arquivo', label: 'Arquivo', type: 'file', required: true, formOnly: true },
    { name: 'senha', label: 'Senha', type: 'password', required: true, maxLength: 200, formOnly: true },
  ],
};
