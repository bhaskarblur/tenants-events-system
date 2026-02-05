import { useState, useEffect } from 'react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import apiClient from '../api/client';
import type { CreateTenantRequest, Tenant } from '../types';
import Button from '../components/Button';
import Input from '../components/Input';
import Card from '../components/Card';

const CreateTenantPage = () => {
  const navigate = useNavigate();
  
  useEffect(() => {
    document.title = 'Create Tenant - Virallens';
  }, []);
  const [tenantName, setTenantName] = useState('');
  const [createdTenant, setCreatedTenant] = useState<Tenant | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [copied, setCopied] = useState(false);

  const handleSubmit = async (e: { preventDefault: () => void; stopPropagation: () => void }) => {
    e.preventDefault();
    e.stopPropagation();
    
    // Client-side validation
    const trimmedName = tenantName.trim();
    if (trimmedName !== tenantName.toLowerCase()) {
      setError('Tenant name must be lowercase');
      return;
    }
    if (trimmedName.includes(' ')) {
      setError('Tenant name cannot contain spaces');
      return;
    }
    if (!/^[a-z0-9_-]+$/.test(trimmedName)) {
      setError('Tenant name can only contain lowercase letters, numbers, underscores, and hyphens');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await apiClient.post<Tenant>('/tenants', {
        name: trimmedName,
      } as CreateTenantRequest);

      setCreatedTenant(response.data);
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to create tenant');
    } finally {
      setLoading(false);
    }
  };

  const handleCopy = () => {
    if (createdTenant?.api_key) {
      navigator.clipboard.writeText(createdTenant.api_key);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center p-6">
      {/* Create Tenant Card */}
      <div className="w-full max-w-[440px]">
        <Card className="bg-white border-2 border-gray-200 p-8">
          {/* Header */}
          <div className="text-center mb-10">
            <h1 className="text-3xl font-bold text-gray-900 mb-2">Create New Tenant</h1>
            <p className="text-gray-600">Get started with your event tracking</p>
          </div>

          {createdTenant ? (
            <>
              <div className="mb-6 p-6 bg-green-50 border border-green-200 rounded-lg animate-fade-in">
                <h3 className="text-lg font-semibold text-green-900 mb-3">✓ Tenant Created Successfully!</h3>
                <div className="space-y-4">
                  <div>
                    <label htmlFor="created-tenant-name" className="block text-sm font-semibold text-gray-600 mb-2">Tenant Name</label>
                    <div className="flex items-center gap-3">
                      <input
                        id="created-tenant-name"
                        type="text"
                        value={createdTenant.name}
                        readOnly
                        className="flex-1 px-4 py-3 bg-white border border-gray-200 rounded-lg text-gray-900 font-medium text-sm"
                      />
                    </div>
                  </div>
                  
                  <div>
                    <label htmlFor="created-api-key" className="block text-sm font-semibold text-gray-600 mb-2">API Key</label>
                    <div className="flex items-center gap-3">
                      <input
                        id="created-api-key"
                        type="text"
                        value={createdTenant.api_key}
                        readOnly
                        className="flex-1 px-4 py-3 bg-white border border-gray-200 rounded-lg text-gray-900 font-mono text-xs"
                      />
                      <button
                        onClick={handleCopy}
                        className="flex-shrink-0 px-4 py-3 bg-gradient-to-r from-purple-500 to-blue-600 text-white rounded-lg hover:shadow-lg transition-all duration-200 hover:scale-105 active:scale-95 text-sm font-semibold"
                      >
                        {copied ? 'Copied!' : 'Copy'}
                      </button>
                    </div>
                  </div>
                </div>
                <p className="mt-4 text-sm text-green-700 bg-green-100/50 p-3 rounded-lg">
                  ⚠️ Save your API key securely - you won't be able to see it again!
                </p>
              </div>
              
              <Button
                onClick={() => navigate('/login')}
                className="w-full mt-6"
              >
                Go to Login
              </Button>
            </>
          ) : (
            <>
              {error && (
                <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg">
                  <span className="text-red-800 text-sm font-medium">{error}</span>
                </div>
              )}

              <form onSubmit={handleSubmit} className="space-y-6">
                <Input
                  id="tenantName"
                  type="text"
                  label="Tenant Name"
                  placeholder="e.g., techcorp, my-startup (lowercase, no spaces)"
                  value={tenantName}
                  onChange={(e) => setTenantName(e.target.value)}
                  disabled={loading}
                  required
                />

                <Button type="submit" loading={loading} className="w-full mt-8">
                  {loading ? (
                    <span>Creating...</span>
                  ) : (
                    <span>Create Tenant</span>
                  )}
                </Button>
              </form>

              <div className="mt-8 border-t border-gray-100">
                <p className="text-center text-sm text-gray-600">
                  Already have an account?{' '}
                  <RouterLink to="/login" className="font-semibold text-purple-600 hover:text-purple-700 hover:underline transition-colors">
                    Login
                  </RouterLink>
                </p>
              </div>
            </>
          )}
        </Card>
      </div>
    </div>
  );
};

export default CreateTenantPage;
