import type { ButtonHTMLAttributes } from 'react';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary';
  loading?: boolean;
  children: React.ReactNode;
}

const Button = ({ 
  variant = 'primary', 
  loading = false, 
  children, 
  disabled,
  className = '',
  ...props 
}: ButtonProps) => {
  const isDisabled = disabled || loading;
  
  const baseStyles = 'inline-flex items-center justify-center font-semibold transition-all duration-200 rounded-xl';
  
  const variantStyles = variant === 'primary' 
    ? 'bg-gradient-to-r from-blue-500 to-purple-600 text-white py-3.5 px-8 shadow-lg hover:shadow-xl hover:-translate-y-0.5 active:translate-y-0 disabled:opacity-50 disabled:cursor-not-allowed'
    : 'bg-white border-2 border-gray-200 text-gray-900 py-3.5 px-8 hover:border-blue-500 hover:text-blue-500 hover:shadow-md disabled:opacity-50 disabled:cursor-not-allowed';
  
  return (
    <button
      className={`${baseStyles} ${variantStyles} ${className}`}
      disabled={isDisabled}
      {...props}
    >
      {loading && <span className="inline-block animate-spin h-4 w-4 mr-2 border-2 border-white border-t-transparent rounded-full"></span>}
      {children}
    </button>
  );
};

export default Button;
