import { Outlet } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAuth } from './AuthContext';
import { LoginPage } from '../features/auth/ui/Login';
import { LanguageSwitcher } from '../features/ui/LanguageSwitcher';
import './Layout.css';

export function Layout() {
  const { t } = useTranslation();
  const { isAuthenticated, isLoading, username, registry, logout } = useAuth();

  if (isLoading) {
    return (
      <div className="layout-loading">
        <div className="loading-spinner"></div>
      </div>
    );
  }

  if (!isAuthenticated) {
    return <LoginPage />;
  }

  return (
    <div className="layout">
      <header className="navbar">
        <div className="navbar-left">
          <a href="/" className="navbar-brand">OCI Registry</a>
          {registry && <span className="navbar-registry">{registry}</span>}
        </div>
        <div className="navbar-right">
          <LanguageSwitcher />
          <span className="navbar-user">{username}</span>
          <button onClick={logout} className="logout-button">
            {t('nav.logout')}
          </button>
        </div>
      </header>
      
      <main className="main-content">
        <Outlet />
      </main>
    </div>
  );
}
