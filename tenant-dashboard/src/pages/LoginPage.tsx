import { useState, useEffect } from 'react';
import { useNavigate, Link as RouterLink } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import apiClient, { setApiKey } from '../api/client';
import type { LoginRequest } from '../types';
import Button from '../components/Button';
import Input from '../components/Input';
import Card from '../components/Card';

const LoginPage = () => {
  useEffect(() => {
    document.title = 'Login to Continue - Virallens';
  }, []);
  const navigate = useNavigate();
  const { setSession } = useAuth();
  const [formData, setFormData] = useState<LoginRequest>({
    name: '',
    api_key: '',
  });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
    setError('');
  };

  const handleSubmit = async (e: { preventDefault: () => void; stopPropagation: () => void }) => {
    e.preventDefault();
    e.stopPropagation();
    setLoading(true);
    setError('');

    try {
      const response = await apiClient.post<any>('/login', formData);

      if (response.data.success && response.data.tenant) {
        const session = {
          tenant: response.data.tenant,
          apiKey: formData.api_key,
        };
        setSession(session);
        setApiKey(formData.api_key);
        navigate('/dashboard');
      } else {
        setError(response.data.message || 'Login failed');
      }
    } catch (err: any) {
      setError(err.response?.data?.message || 'Invalid credentials');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center p-6">
      {/* Login Card */}
      <div className="w-full max-w-[440px]">
        <Card className="bg-white border-2 border-gray-200 p-8">
          {/* Logo/Title */}
          <div className="text-center mb-10">
            <h1 className="text-3xl font-bold text-gray-900 mb-2">Welcome to Virallens</h1>
            <p className="text-gray-600">Sign in to access your dashboard</p>
          </div>

          {/* Error Message */}
          {error && (
            <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg\">
              <span className="text-red-800 text-sm font-medium">{error}</span>
            </div>
          )}

          {/* Login Form */}
          <form onSubmit={handleSubmit} className="space-y-6\">
            <div className="space-y-6">
              <Input
                id="name"
                name="name"
                type="text"
                label="Tenant Name"
                placeholder="Enter your tenant name"
                value={formData.name}
                onChange={handleChange}
                disabled={loading}
                required
              />

              <Input
                id="api_key"
                name="api_key"
                type="password"
                label="API Key"
                placeholder="Enter your API key"
                value={formData.api_key}
                onChange={handleChange}
                disabled={loading}
                className="font-mono text-sm"
                required
              />
            </div>

            <Button type="submit" loading={loading} className="w-full mt-8">
              {loading ? <span>Signing in...</span> : <span>Sign In</span>}
            </Button>
          </form>

          {/* Additional Links */}
          <div className="mt-8 border-t border-gray-100">
            <p className="text-center text-sm text-gray-600">
              Don't have an account?{' '}
              <RouterLink to="/create-tenant" className="font-semibold text-blue-600 hover:text-blue-700 hover:underline transition-colors">
                Create Tenant
              </RouterLink>
            </p>
          </div>
        </Card>
      </div>
    </div>
  );
};

export default LoginPage;