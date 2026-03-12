import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { AuthProvider } from './app/AuthContext';
import { Layout } from './app/Layout';
import { TreePage } from './features/tree/ui/TreePage';
import { ArtifactPage } from './features/artifact/ui/ArtifactPage';
import './shared/i18n';
import './index.css';

function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Routes>
          <Route path="/" element={<Layout />}>
            <Route index element={<TreePage />} />
            <Route path="artifact/:repoPath/:tag" element={<ArtifactPage />} />
          </Route>
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  );
}

export default App;
