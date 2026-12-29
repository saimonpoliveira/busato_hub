import { LockOutlined, UserOutlined } from '@ant-design/icons';
import { Alert, Button, Card, Form, Input, Typography, theme } from 'antd';
import axios from 'axios';
import { useState } from 'react';
import { Navigate, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';

const { Title, Paragraph } = Typography;

interface LoginFormValues {
  id: string;
  password: string;
}

const LAST_USER_KEY = 'busato-hub-last-user';

function lerUltimoUsuario(): string {
  return localStorage.getItem(LAST_USER_KEY)?.trim() ?? '';
}

function guardarUltimoUsuario(userId: string) {
  const id = userId.trim();
  if (!id) {
    return;
  }
  localStorage.setItem(LAST_USER_KEY, id);
}

export function LoginPage() {
  const { login, isAuthenticated, isLoading } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const ultimoUsuario = lerUltimoUsuario();
  const { token } = theme.useToken();
  const { colorBgLayout, colorBgContainer, borderRadiusLG } = token;

  const inputStyles = {
    affixWrapper: {
      backgroundColor: colorBgContainer,
      borderColor: token.colorBorder,
    },
    input: {
      backgroundColor: 'transparent',
      color: token.colorText,
    },
  };

  const from = (location.state as { from?: string } | null)?.from ?? '/';

  if (!isLoading && isAuthenticated) {
    return <Navigate to={from} replace />;
  }

  const handleFinish = async (values: LoginFormValues) => {
    setSubmitting(true);
    setError(null);
    try {
      await login({ id: values.id.trim(), password: values.password });
      guardarUltimoUsuario(values.id);
      navigate(from, { replace: true });
    } catch (err) {
      const apiMessage = axios.isAxiosError(err)
        ? (err.response?.data as { message?: string } | undefined)?.message
        : undefined;
      setError(apiMessage?.trim() || 'Usuário ou senha inválidos.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'grid',
        placeItems: 'center',
        padding: 24,
        background: colorBgLayout,
      }}
    >
      <Card
        style={{
          width: '100%',
          maxWidth: 420,
          borderRadius: borderRadiusLG,
          background: colorBgContainer,
        }}
      >
        <Title level={3} style={{ marginBottom: 8 }}>
          Busato Hub
        </Title>
        <Paragraph type="secondary" style={{ marginBottom: 24 }}>
          Entre com seu usuário do ERP.
        </Paragraph>

        {error && <Alert type="error" message={error} showIcon style={{ marginBottom: 16 }} />}

        <Form
          layout="vertical"
          onFinish={handleFinish}
          requiredMark={false}
          initialValues={{ id: ultimoUsuario }}
        >
          <Form.Item
            label="Usuário"
            name="id"
            rules={[{ required: true, message: 'Informe o usuário' }]}
          >
            <Input
              prefix={<UserOutlined />}
              placeholder="ID do usuário"
              autoComplete="username"
              autoFocus={!ultimoUsuario}
              styles={inputStyles}
            />
          </Form.Item>

          <Form.Item
            label="Senha"
            name="password"
            rules={[{ required: true, message: 'Informe a senha' }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="Senha"
              autoComplete="current-password"
              autoFocus={Boolean(ultimoUsuario)}
              styles={inputStyles}
            />
          </Form.Item>

          <Button type="primary" htmlType="submit" block loading={submitting}>
            Entrar
          </Button>
        </Form>
      </Card>
    </div>
  );
}
