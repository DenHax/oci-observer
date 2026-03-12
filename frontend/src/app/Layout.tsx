import { useAuth } from './AuthContext';
import { LoginPage } from '../features/auth/ui/Login';
import { TreePage } from '../features/tree/ui/TreePage';
import './Layout.css';

export function Layout() {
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
          <span className="navbar-user">{username}</span>
          <button onClick={logout} className="logout-button">
            Logout
          </button>
        </div>
      </header>
      
      <main className="main-content">
        <TreePage />
      </main>
    </div>
  );
}
