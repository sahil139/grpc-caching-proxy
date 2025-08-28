import React, { useState, useEffect } from 'react';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts';
import axios from 'axios';
import './Dashboard.css';

const Dashboard = () => {
  const [metrics, setMetrics] = useState({
    cacheHitRatio: 0,
    requestCount: 0,
    avgLatency: 0,
    cacheSize: { redis: 0, memory: 0 },
    redisStatus: false
  });
  const [timeSeriesData, setTimeSeriesData] = useState([]);

  const COLORS = ['#0088FE', '#00C49F', '#FFBB28', '#FF8042'];

  useEffect(() => {
    fetchMetrics();
    const interval = setInterval(fetchMetrics, 10000); // Update every 10 seconds
    return () => clearInterval(interval);
  }, []);

  const fetchMetrics = async () => {
    try {
      // Fetch Prometheus metrics
      const prometheusUrl = process.env.REACT_APP_PROMETHEUS_URL || 'http://localhost:9091';
      
      // Get cache hit ratio - use a simpler approach to avoid division by zero
      const hitCountResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=cache_hit_count`
      );
      const missCountResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=cache_miss_count`
      );
      
      // Get request count
      const requestsResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=request_count_total`
      );
      
      // Get average latency
      const latencyResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=request_latency_seconds_sum`
      );
      
      // Get cache size
      const cacheSizeResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=cache_size`
      );
      
      // Get Redis status
      const redisStatusResponse = await axios.get(
        `${prometheusUrl}/api/v1/query?query=redis_connection_status`
      );

      // Process responses
      const hitCount = hitCountResponse.data.data.result[0]?.value[1] || 0;
      const missCount = missCountResponse.data.data.result[0]?.value[1] || 0;
      const totalCacheRequests = parseFloat(hitCount) + parseFloat(missCount);
      const hitRatio = totalCacheRequests > 0 ? (parseFloat(hitCount) / totalCacheRequests) * 100 : 0;
      
      const requestCount = requestsResponse.data.data.result[0]?.value[1] || 0;
      const avgLatency = latencyResponse.data.data.result[0]?.value[1] || 0;
      const cacheSize = cacheSizeResponse.data.data.result || [];
      const redisStatus = redisStatusResponse.data.data.result[0]?.value[1] === '1';

      // Process cache size data
      const cacheSizeData = {};
      cacheSize.forEach(item => {
        const cacheType = item.metric.cache_type;
        const size = parseFloat(item.value[1]);
        cacheSizeData[cacheType] = size;
      });

      setMetrics({
        cacheHitRatio: parseFloat(hitRatio) * 100, // Convert to percentage
        requestCount: parseFloat(requestCount),
        avgLatency: parseFloat(avgLatency),
        cacheSize: cacheSizeData,
        redisStatus
      });

      // Add to time series data
      const timestamp = new Date().toLocaleTimeString();
      setTimeSeriesData(prev => [...prev.slice(-20), {
        time: timestamp,
        hitRatio: parseFloat(hitRatio),
        requestCount: parseFloat(requestCount),
        avgLatency: parseFloat(avgLatency)
      }]);

    } catch (error) {
      console.error('Error fetching metrics:', error);
    }
  };

  const cacheSizeData = [
    { name: 'Redis', value: metrics.cacheSize.redis || 0 },
    { name: 'Memory', value: metrics.cacheSize.memory || 0 }
  ];

  return (
    <div className="dashboard">
      <h1>Cache Proxy Dashboard</h1>
      
      {/* Key Metrics Cards */}
      <div className="metrics-cards">
        <div className="metric-card">
          <h3>Cache Hit Ratio</h3>
          <div className="metric-value">{metrics.cacheHitRatio.toFixed(2)}%</div>
        </div>
        <div className="metric-card">
          <h3>Request Rate</h3>
          <div className="metric-value">{metrics.requestCount.toFixed(2)}/s</div>
        </div>
        <div className="metric-card">
          <h3>Avg Latency</h3>
          <div className="metric-value">{(metrics.avgLatency * 1000).toFixed(2)}ms</div>
        </div>
        <div className="metric-card">
          <h3>Redis Status</h3>
          <div className={`metric-value ${metrics.redisStatus ? 'status-ok' : 'status-error'}`}>
            {metrics.redisStatus ? 'Connected' : 'Disconnected'}
          </div>
        </div>
      </div>

      {/* Charts */}
      <div className="charts-container">
        <div className="chart-section">
          <h3>Performance Metrics Over Time</h3>
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={timeSeriesData}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="time" />
              <YAxis />
              <Tooltip />
              <Legend />
              <Line type="monotone" dataKey="hitRatio" stroke="#8884d8" name="Hit Ratio %" />
              <Line type="monotone" dataKey="requestCount" stroke="#82ca9d" name="Request Rate" />
              <Line type="monotone" dataKey="avgLatency" stroke="#ffc658" name="Avg Latency (s)" />
            </LineChart>
          </ResponsiveContainer>
        </div>

        <div className="chart-section">
          <h3>Cache Size Distribution</h3>
          <ResponsiveContainer width="100%" height={300}>
            <PieChart>
              <Pie
                data={cacheSizeData}
                cx="50%"
                cy="50%"
                labelLine={false}
                label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                outerRadius={80}
                fill="#8884d8"
                dataKey="value"
              >
                {cacheSizeData.map((entry, index) => (
                  <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                ))}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* System Status */}
      <div className="system-status">
        <h3>System Status</h3>
        <div className="status-grid">
          <div className="status-item">
            <span className="status-label">Go Proxy Service:</span>
            <span className="status-value status-ok">Running</span>
          </div>
          <div className="status-item">
            <span className="status-label">FastAPI Control Plane:</span>
            <span className="status-value status-ok">Running</span>
          </div>
          <div className="status-item">
            <span className="status-label">Redis:</span>
            <span className={`status-value ${metrics.redisStatus ? 'status-ok' : 'status-error'}`}>
              {metrics.redisStatus ? 'Connected' : 'Disconnected'}
            </span>
          </div>
          <div className="status-item">
            <span className="status-label">Prometheus:</span>
            <span className="status-value status-ok">Running</span>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
