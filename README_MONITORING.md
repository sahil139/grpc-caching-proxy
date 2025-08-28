# Enhanced Cache Proxy with Monitoring & Dashboard

A comprehensive caching proxy system with **Redis backend**, **FastAPI control plane**, **Prometheus metrics**, **Grafana dashboards**, and **React web interface**.

## 🚀 **New Features Added**

### **1. Prometheus Metrics (Go Service)**
- ✅ **Cache Metrics**: Hit count, miss count, cache size
- ✅ **Performance Metrics**: Request latency, request count
- ✅ **System Metrics**: Redis connection status, rules count
- ✅ **Real-time Updates**: Metrics updated every 30 seconds

### **2. Monitoring Stack**
- ✅ **Prometheus**: Metrics collection and storage
- ✅ **Grafana**: Professional dashboards and visualization
- ✅ **Custom Dashboards**: Pre-configured cache proxy metrics

### **3. React Web Dashboard**
- ✅ **Real-time Metrics**: Live charts and statistics
- ✅ **Rules Management**: Full CRUD operations for cache rules
- ✅ **Performance Charts**: Line charts, pie charts, status indicators
- ✅ **Responsive Design**: Modern, mobile-friendly interface

### **4. Docker Compose Integration**
- ✅ **Multi-service Setup**: All services in one command
- ✅ **Network Configuration**: Proper service communication
- ✅ **Volume Management**: Persistent data storage
- ✅ **Easy Deployment**: Production-ready configuration

## 🏗️ **Enhanced Architecture**

```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐
│   Client    │───▶│  Go Proxy   │───▶│   Redis    │
│             │    │   Service    │    │   Cache    │
└─────────────┘    └──────────────┘    └─────────────┘
                           │
                           ▼
                   ┌──────────────┐    ┌─────────────┐
                   │ Prometheus   │    │  FastAPI    │
                   │   Metrics    │    │  Control    │
                   │   Server     │    │   Plane     │
                   └──────────────┘    └─────────────┘
                           │                   │
                           ▼                   ▼
                   ┌──────────────┐    ┌─────────────┐
                   │   Grafana    │    │   React     │
                   │  Dashboard   │    │  Dashboard  │
                   └──────────────┘    └─────────────┘
```

## 📊 **Metrics Exposed**

### **Cache Metrics**
- `cache_hit_count` - Total cache hits by type and pattern
- `cache_miss_count` - Total cache misses by type and pattern
- `cache_size` - Current cache size for Redis and memory

### **Performance Metrics**
- `request_latency_seconds` - Request latency distribution
- `request_count_total` - Total request count by method and pattern

### **System Metrics**
- `redis_connection_status` - Redis connection health (0/1)
- `cache_rules_count` - Number of active cache rules
- `cache_rules_last_update_timestamp` - Last rules update time

## 🚀 **Quick Start with Docker Compose**

### **1. Start All Services**
```bash
# Build and start all services
make docker-up

# Or manually
docker-compose up -d
```

### **2. Access Services**
- **React Dashboard**: http://localhost:3001
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9091
- **FastAPI Control Plane**: http://localhost:8000
- **Go Proxy**: localhost:50051 (gRPC), localhost:9090 (metrics)

### **3. Stop All Services**
```bash
make docker-down
# Or
docker-compose down
```

## 🛠️ **Manual Setup (Alternative)**

### **1. Start Monitoring Services**
```bash
# Start Prometheus
make prometheus-start

# Start Grafana
make grafana-grafana-start
```

### **2. Start Core Services**
```bash
# Start Redis
make redis-start

# Start Control Plane
make control-plane

# Start Go Service with metrics
make run-redis
```

### **3. Start React Dashboard**
```bash
cd dashboard
npm install
npm start
```

## 📈 **Grafana Dashboard Setup**

### **1. Access Grafana**
- URL: http://localhost:3000
- Username: `admin`
- Password: `admin`

### **2. Add Prometheus Data Source**
- Go to Configuration → Data Sources
- Add new data source
- Type: `Prometheus`
- URL: `http://prometheus:9090`
- Access: `Server (default)`

### **3. Import Dashboard**
- Go to Dashboards → Import
- Upload `monitoring/grafana/dashboards/cache-proxy-dashboard.json`
- Select Prometheus data source
- Import dashboard

## 🎨 **React Dashboard Features**

### **Dashboard Page**
- **Real-time Metrics**: Cache hit ratio, request rate, latency
- **Performance Charts**: Time-series data with live updates
- **Cache Distribution**: Pie chart showing Redis vs Memory usage
- **System Status**: Service health indicators

### **Rules Management Page**
- **Create Rules**: Add new cache rules with patterns and TTL
- **Edit Rules**: Modify existing rules in real-time
- **Delete Rules**: Remove rules with confirmation
- **Live Updates**: Rules automatically sync with FastAPI

## 🔧 **Configuration**

### **Environment Variables**
```bash
# Go Service
REDIS_ADDR=redis:6379
CONTROL_URL=http://fastapi-control-plane:8000

# React Dashboard
REACT_APP_API_URL=http://localhost:8000
REACT_APP_PROMETHEUS_URL=http://localhost:9091

# Grafana
GF_SECURITY_ADMIN_PASSWORD=admin
```

### **Ports**
- **3000**: Grafana
- **3001**: React Dashboard
- **50051**: Go gRPC Service
- **8000**: FastAPI Control Plane
- **9090**: Go Metrics Server
- **9091**: Prometheus
- **6379**: Redis

## 📊 **Monitoring Queries**

### **Cache Hit Ratio**
```promql
rate(cache_hit_count[5m]) / (rate(cache_hit_count[5m]) + rate(cache_miss_count[5m])) * 100
```

### **Request Rate**
```promql
rate(request_count_total[5m])
```

### **95th Percentile Latency**
```promql
histogram_quantile(0.95, rate(request_latency_seconds_bucket[5m]))
```

### **Cache Size**
```promql
cache_size
```

## 🧪 **Testing the System**

### **1. Generate Load**
```bash
# Run the test client
make client

# Or manually
./bin/client
```

### **2. Monitor Metrics**
- Check Prometheus: http://localhost:9091
- View Grafana Dashboard: http://localhost:3000
- Use React Dashboard: http://localhost:3001

### **3. Manage Rules**
- Create rules via React dashboard
- Monitor rule changes in real-time
- Verify metrics updates

## 🐛 **Troubleshooting**

### **Common Issues**

1. **Prometheus Can't Scrape Metrics**
   - Check if Go service is running on port 9090
   - Verify network connectivity in Docker Compose
   - Check Prometheus configuration

2. **Grafana Can't Connect to Prometheus**
   - Ensure Prometheus is running
   - Check data source URL: `http://prometheus:9090`
   - Verify Docker network configuration

3. **React Dashboard Can't Fetch Data**
   - Check FastAPI service is running
   - Verify environment variables
   - Check browser console for CORS issues

### **Debug Commands**
```bash
# Check service status
docker-compose ps

# View logs
docker-compose logs -f [service-name]

# Check metrics endpoint
curl http://localhost:9090/metrics

# Test Prometheus API
curl "http://localhost:9091/api/v1/query?query=up"
```

## 📈 **Performance Considerations**

### **Metrics Collection**
- **Scrape Interval**: 10 seconds for Go service, 15 seconds for others
- **Retention**: 200 hours of metrics data
- **Storage**: Persistent volumes for Prometheus and Grafana

### **Dashboard Updates**
- **Real-time**: Metrics update every 10 seconds
- **Charts**: 20 data points for time-series visualization
- **Responsiveness**: Optimized for mobile and desktop

## 🔒 **Security Notes**

### **Default Credentials**
- **Grafana**: admin/admin (change in production)
- **Redis**: No authentication (add in production)
- **Metrics**: No authentication (consider adding in production)

### **Production Recommendations**
- Use secrets management for passwords
- Enable TLS for all services
- Implement proper authentication
- Use private networks for internal communication

## 🚀 **Scaling Considerations**

### **Horizontal Scaling**
- Multiple Go proxy instances
- Redis cluster for high availability
- Load balancer for gRPC traffic
- Multiple Prometheus instances with federation

### **Vertical Scaling**
- Increase Redis memory limits
- Adjust Prometheus retention
- Optimize Go service memory usage
- Scale Grafana resources

## 📚 **API Reference**

### **Prometheus Metrics Endpoint**
- **URL**: `/metrics`
- **Format**: Prometheus text format
- **Authentication**: None (add in production)

### **Health Check Endpoints**
- **Go Service**: `http://localhost:9090/health`
- **FastAPI**: `http://localhost:8000/health`
- **Prometheus**: `http://localhost:9091/-/healthy`

## 🤝 **Contributing**

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## 📄 **License**

This project is licensed under the MIT License.

## 🔗 **Related**

- [Prometheus](https://prometheus.io/)
- [Grafana](https://grafana.com/)
- [React](https://reactjs.org/)
- [Chart.js](https://www.chartjs.org/)
- [Recharts](https://recharts.org/)
- [Docker Compose](https://docs.docker.com/compose/)
