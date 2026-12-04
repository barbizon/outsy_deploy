import React from 'react';
import ReactDOM from 'react-dom/client';
import { CssBaseline } from '@mui/material';
import App from './components/App';
import Login from './components/Login';
import { AuthProvider, useAuth } from './contexts/AuthContext';
import './i18n';
import './index.css';

function Root() {
  const { user } = useAuth();
  return user ? <App /> : <Login />;
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <CssBaseline />
    <AuthProvider>
      <Root />
    </AuthProvider>
  </React.StrictMode>,
);
