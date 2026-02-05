import { createContext, useContext, useState, useMemo } from 'react';
import type { ReactNode } from 'react';
import type { Session } from '../types';

interface AuthContextType {
  session: Session | null;
  setSession: (session: Session | null) => void;
  logout: () => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | null>(null);

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [session, setSession] = useState<Session | null>(null);

  const logout = () => {
    setSession(null);
  };

  const isAuthenticated = session !== null;

  const value = useMemo(
    () => ({ session, setSession, logout, isAuthenticated }),
    [session, isAuthenticated]
  );

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
};
