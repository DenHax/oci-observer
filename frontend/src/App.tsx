import { AuthProvider } from './app/AuthContext';
import { Layout } from './app/Layout';
import './index.css';

function App() {
  return (
    <AuthProvider>
      <Layout />
    </AuthProvider>
  );
}

export default App;
