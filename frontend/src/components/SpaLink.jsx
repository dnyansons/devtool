import React from 'react';
import { routeToPath } from '../utils/seoRouter';

export default function SpaLink({
  route,
  onNavigate,
  questions = [],
  onClick,
  className,
  style,
  children,
  ...rest
}) {
  const href = routeToPath(route, questions);
  const handleClick = (e) => {
    if (onClick) onClick(e);
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) {
      return;
    }
    e.preventDefault();
    onNavigate?.(route);
  };

  return (
    <a href={href} onClick={handleClick} className={className} style={style} {...rest}>
      {children}
    </a>
  );
}
