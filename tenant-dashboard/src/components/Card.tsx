import type { ReactNode } from 'react';

interface CardProps {
  children: ReactNode;
  hover?: boolean;
  className?: string;
}

const Card = ({ children, hover = false, className = '' }: CardProps) => {
  const baseStyles = 'bg-white rounded-2xl border border-gray-100';
  const hoverStyles = hover ? 'transition-all duration-200 hover:shadow-lg hover:-translate-y-1' : '';
  
  return (
    <div className={`${baseStyles} ${hoverStyles} ${className}`}>
      {children}
    </div>
  );
};

export default Card;
