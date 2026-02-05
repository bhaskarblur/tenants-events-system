import type { ReactNode } from 'react';

interface AlertProps {
  type: 'error' | 'success' | 'info' | 'warning';
  children: ReactNode;
  className?: string;
}

const Alert = ({ type, children, className = '' }: AlertProps) => {
  return (
    <div className={`alert-${type} ${className}`}>
      <div className="flex-1">{children}</div>
    </div>
  );
};

export default Alert;
