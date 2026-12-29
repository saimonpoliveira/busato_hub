import Editor, { type OnMount } from '@monaco-editor/react';
import { theme as antdTheme } from 'antd';
import { forwardRef, useImperativeHandle, useRef } from 'react';
import type { editor } from 'monaco-editor';
import { useTheme } from '../../theme/ThemeProvider';
import './monacoSetup';

export interface SqlEditorHandle {
  /** SQL que deve rodar: a seleção quando existe, senão o conteúdo todo. */
  getExecuteSql: () => string;
}

/** Acima disso o editor para de crescer e o conteúdo rola dentro dele. */
export const SQL_EDITOR_MAX_HEIGHT = 600;

interface SqlEditorProps {
  value: string;
  onChange: (value: string) => void;
  onExecute?: (sql: string) => void;
  height?: number | string;
  maxHeight?: number | string;
}

function resolveSqlToExecute(instance: editor.IStandaloneCodeEditor): string {
  const selection = instance.getSelection();
  const model = instance.getModel();
  if (selection && model && !selection.isEmpty()) {
    const selected = model.getValueInRange(selection).trim();
    if (selected) {
      return selected;
    }
  }
  return instance.getValue();
}

export const SqlEditor = forwardRef<SqlEditorHandle, SqlEditorProps>(function SqlEditor(
  { value, onChange, onExecute, height = '100%', maxHeight = SQL_EDITOR_MAX_HEIGHT },
  ref,
) {
  const { mode } = useTheme();
  const {
    token: { colorBorder, borderRadius },
  } = antdTheme.useToken();
  const editorRef = useRef<editor.IStandaloneCodeEditor | null>(null);
  // Ref para o callback porque a ação do Monaco é registrada uma única vez, no mount.
  const onExecuteRef = useRef(onExecute);
  onExecuteRef.current = onExecute;

  useImperativeHandle(
    ref,
    () => ({
      getExecuteSql: () => (editorRef.current ? resolveSqlToExecute(editorRef.current) : value),
    }),
    [value],
  );

  const handleMount: OnMount = (instance, monaco) => {
    editorRef.current = instance;
    instance.addAction({
      id: 'executar-sql',
      label: 'Executar SQL',
      keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter],
      run: () => onExecuteRef.current?.(resolveSqlToExecute(instance)),
    });
  };

  return (
    <div
      style={{
        height,
        maxHeight,
        minHeight: 0,
        border: `1px solid ${colorBorder}`,
        borderRadius,
        overflow: 'hidden',
      }}
    >
      <Editor
        height="100%"
        defaultLanguage="sql"
        theme={mode === 'dark' ? 'vs-dark' : 'vs'}
        value={value}
        onChange={(content) => onChange(content ?? '')}
        onMount={handleMount}
        options={{
          minimap: { enabled: false },
          automaticLayout: true,
          fontSize: 13,
          tabSize: 2,
          wordWrap: 'on',
          scrollBeyondLastLine: false,
        }}
      />
    </div>
  );
});
