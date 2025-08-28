import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import './Navigation.css';

const Navigation = () => {
  const location = useLocation();

  return (
    <nav className="navigation">
      <div className="nav-brand">
        <h2>Cache Proxy</h2>
      </div>
      <ul className="nav-links">
        <li className={location.pathname === '/' ? 'active' : ''}>
          <Link to="/">Dashboard</Link>
        </li>
        <li className={location.pathname === '/rules' ? 'active' : ''}>
          <Link to="/rules">Rules Management</Link>
        </li>
      </ul>
      <div className="nav-external">
        <a href="http://localhost:3000" target="_blank" rel="noopener noreferrer">
          Grafana
        </a>
        <a href="http://localhost:9091" target="_blank" rel="noopener noreferrer">
          Prometheus
        </a>
      </div>
    </nav>
  );
};

export default Navigation;
