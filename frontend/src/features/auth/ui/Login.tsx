import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useAuth } from '../../../app/AuthContext';
import { getErrorMessage } from '../../../shared/lib/errors';
import { ApiError } from '../../../shared/api/client';
import './Login.css';

export function LoginPage() {
  const { t } = useTranslation();
  const { login } = useAuth();
  const [registry, setRegistry] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setIsSubmitting(true);

    try {
      await login(registry, username, password);
    } catch (err) {
      if (err instanceof ApiError) {
        switch (err.code) {
          case "invalid_registry":
            setError(t("errors.invalidRegistry"));
            break;
          case "invalid_credentials":
            setError(t("errors.invalidCredentials"));
            break;
          case "registry_unreachable":
          case "connection_timeout":
            setError(t("errors.registryUnreachable"));
            break;
          default:
            setError(t("errors.loginFailed"));
        }
      } else {
        setError(getErrorMessage(t, err));
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="login-container">
      <div className="login-card">
        <h1 className="login-title">{t("auth.title")}</h1>
        <p className="login-subtitle">{t("auth.subtitle")}</p>
        
        <form onSubmit={handleSubmit} className="login-form">
          <div className="form-group">
            <label htmlFor="registry">{t("auth.registryLabel")}</label>
            <input
              id="registry"
              type="text"
              value={registry}
              onChange={(e) => setRegistry(e.target.value)}
              placeholder="zot.dhlaptop.duckdns.org"
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="username">{t("auth.username")}</label>
            <input
              id="username"
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="admin"
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="password">{t("auth.password")}</label>
            <input
              id="password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              required
            />
          </div>

          {error && <div className="error-message">{error}</div>}

          <button type="submit" className="login-button" disabled={isSubmitting}>
            {isSubmitting ? t("auth.signingIn") : t("auth.signIn")}
          </button>
        </form>
      </div>
    </div>
  );
}
