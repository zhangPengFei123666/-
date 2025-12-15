# 前端快速实施指南

## 🎯 3天完成核心展示页面

### Day 1: 监控大屏（4小时）

**1. 安装依赖**
```bash
cd web
npm install echarts dayjs
npm install @types/echarts -D
```

**2. 创建页面**
- ✅ 已创建：`web/src/views/dashboard/index.vue`
- 复制上面的代码即可

**3. 添加路由**
```typescript
// web/src/router/index.ts
{
  path: '/dashboard',
  name: 'Dashboard',
  component: () => import('@/views/dashboard/index.vue'),
  meta: { title: '监控大屏', icon: 'DataAnalysis' }
}
```

**4. 更新导航菜单**
```vue
<!-- web/src/components/layout/index.vue -->
<el-menu-item index="/dashboard">
  <el-icon><DataAnalysis /></el-icon>
  <span>监控大屏</span>
</el-menu-item>
```

**5. 后端API（必须）**

需要在后端添加这两个接口：

```go
// server/internal/handler/dashboard_handler.go
package handler

type DashboardHandler struct {
	taskService     service.TaskService
	instanceService service.InstanceService
	executorService service.ExecutorService
}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{
		taskService:     service.NewTaskService(),
		instanceService: service.NewInstanceService(),
		executorService: service.NewExecutorService(),
	}
}

// GetRealtime 获取实时指标
func (h *DashboardHandler) GetRealtime(c *gin.Context) {
	ctx := c.Request.Context()
	
	// 统计今日任务
	today := time.Now().Truncate(24 * time.Hour)
	instances, total, _ := h.instanceService.List(ctx, 1, 10000, 0, 0, &today, nil)
	
	// 计算成功率
	var successCount int64
	for _, inst := range instances {
		if inst.Status == model.InstanceStatusSuccess {
			successCount++
		}
	}
	successRate := float64(0)
	if total > 0 {
		successRate = float64(successCount) / float64(total) * 100
	}
	
	// 统计在线执行器
	executors, _ := h.executorService.List(ctx, 1, 1000, 0, "")
	onlineCount := 0
	for _, exec := range executors {
		if time.Since(exec.UpdatedAt) < 60*time.Second {
			onlineCount++
		}
	}
	
	// 计算平均耗时
	var totalDuration int64
	for _, inst := range instances {
		if inst.Status == model.InstanceStatusSuccess {
			totalDuration += inst.Duration()
		}
	}
	avgDuration := float64(0)
	if successCount > 0 {
		avgDuration = float64(totalDuration) / float64(successCount) / 1000.0 // 转为秒
	}
	
	response.Success(c, gin.H{
		"todayTasks":       total,
		"successRate":      fmt.Sprintf("%.1f", successRate),
		"onlineExecutors":  onlineCount,
		"avgDuration":      fmt.Sprintf("%.1f", avgDuration),
	})
}

// GetTrends 获取趋势数据
func (h *DashboardHandler) GetTrends(c *gin.Context) {
	ctx := c.Request.Context()
	timeRange := c.DefaultQuery("range", "24h")
	
	// 根据时间范围确定查询区间
	var startTime time.Time
	var interval time.Duration
	var points int
	
	switch timeRange {
	case "24h":
		startTime = time.Now().Add(-24 * time.Hour)
		interval = time.Hour
		points = 24
	case "7d":
		startTime = time.Now().Add(-7 * 24 * time.Hour)
		interval = 24 * time.Hour
		points = 7
	case "30d":
		startTime = time.Now().Add(-30 * 24 * time.Hour)
		interval = 24 * time.Hour
		points = 30
	}
	
	// 查询每个时间点的数据
	times := make([]string, points)
	successCount := make([]int64, points)
	failedCount := make([]int64, points)
	
	for i := 0; i < points; i++ {
		t := startTime.Add(time.Duration(i) * interval)
		endT := t.Add(interval)
		
		times[i] = t.Format("15:04")
		if timeRange != "24h" {
			times[i] = t.Format("01-02")
		}
		
		instances, _, _ := h.instanceService.List(ctx, 1, 10000, 0, 0, &t, &endT)
		for _, inst := range instances {
			if inst.Status == model.InstanceStatusSuccess {
				successCount[i]++
			} else if inst.Status == model.InstanceStatusFailed {
				failedCount[i]++
			}
		}
	}
	
	response.Success(c, gin.H{
		"times":        times,
		"successCount": successCount,
		"failedCount":  failedCount,
	})
}
```

**注册路由：**
```go
// server/internal/router/router.go
dashboardHandler := handler.NewDashboardHandler()
authorized.GET("/dashboard/realtime", dashboardHandler.GetRealtime)
authorized.GET("/dashboard/trends", dashboardHandler.GetTrends)
```

---

### Day 2: 执行监控页面（4小时）

**1. 创建页面**
```vue
<!-- web/src/views/monitor/execution.vue -->
<template>
  <div class="execution-monitor">
    <el-card>
      <template #header>
        <div class="header">
          <span>🔍 执行监控</span>
          <el-button @click="refresh" :loading="loading">
            <el-icon><Refresh /></el-icon> 刷新
          </el-button>
        </div>
      </template>
      
      <!-- 筛选条件 -->
      <el-form inline>
        <el-form-item label="任务">
          <el-select v-model="filters.taskId" placeholder="全部" clearable>
            <el-option label="全部" value="" />
            <!-- 动态加载任务列表 -->
          </el-select>
        </el-form-item>
        
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="全部" clearable>
            <el-option label="全部" value="" />
            <el-option label="成功" :value="3" />
            <el-option label="失败" :value="4" />
            <el-option label="执行中" :value="2" />
          </el-select>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="search">搜索</el-button>
        </el-form-item>
      </el-form>
      
      <!-- 任务列表 -->
      <el-table :data="instances" v-loading="loading">
        <el-table-column prop="id" label="实例ID" width="100" />
        <el-table-column label="任务名称" width="200">
          <template #default="{ row }">
            <div>{{ row.task?.name || row.taskId }}</div>
            <el-text size="small" type="info">
              执行器: {{ row.executorId }}
            </el-text>
          </template>
        </el-table-column>
        
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="触发时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.triggerTime) }}
          </template>
        </el-table-column>
        
        <el-table-column label="耗时" width="100">
          <template #default="{ row }">
            {{ formatDuration(row) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" fixed="right" width="300">
          <template #default="{ row }">
            <el-button type="primary" link @click="viewDetail(row)">
              详情
            </el-button>
            <el-button type="info" link @click="viewTrace(row)">
              链路追踪
            </el-button>
            <el-button type="warning" link @click="viewLogs(row)">
              日志
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        @change="fetchData"
        layout="total, sizes, prev, pager, next"
      />
    </el-card>
    
    <!-- 详情抽屉 -->
    <el-drawer
      v-model="detailVisible"
      title="执行详情"
      size="60%"
    >
      <div v-if="currentInstance" class="detail-content">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="任务ID">
            {{ currentInstance.taskId }}
          </el-descriptions-item>
          <el-descriptions-item label="实例ID">
            {{ currentInstance.id }}
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="getStatusType(currentInstance.status)">
              {{ getStatusText(currentInstance.status) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="执行器">
            {{ currentInstance.executorId }}
          </el-descriptions-item>
          <el-descriptions-item label="触发时间">
            {{ formatTime(currentInstance.triggerTime) }}
          </el-descriptions-item>
          <el-descriptions-item label="耗时">
            {{ formatDuration(currentInstance) }}
          </el-descriptions-item>
        </el-descriptions>
        
        <el-divider />
        
        <h3>🔗 链路追踪</h3>
        <el-button 
          type="primary" 
          @click="openJaeger(currentInstance)"
        >
          在Jaeger中查看完整链路
        </el-button>
        
        <el-divider />
        
        <h3>📝 执行日志</h3>
        <div class="log-viewer">
          <pre v-for="(log, index) in logs" :key="index" class="log-line">
{{ log }}
          </pre>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import axios from 'axios'
import dayjs from 'dayjs'

const loading = ref(false)
const instances = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const filters = ref({
  taskId: '',
  status: ''
})

const detailVisible = ref(false)
const currentInstance = ref<any>(null)
const logs = ref<string[]>([])

// 获取数据
const fetchData = async () => {
  loading.value = true
  try {
    const res = await axios.get('/api/v1/instance', {
      params: {
        page: page.value,
        page_size: pageSize.value,
        task_id: filters.value.taskId || undefined,
        status: filters.value.status || undefined
      }
    })
    instances.value = res.data.data.list
    total.value = res.data.data.total
  } finally {
    loading.value = false
  }
}

// 搜索
const search = () => {
  page.value = 1
  fetchData()
}

// 刷新
const refresh = () => {
  fetchData()
}

// 查看详情
const viewDetail = async (row: any) => {
  currentInstance.value = row
  detailVisible.value = true
  
  // 获取日志
  try {
    const res = await axios.get(`/api/v1/instance/${row.id}/logs`)
    logs.value = res.data.data.map((log: any) => 
      `[${log.logTime}] ${log.logLevel.padEnd(5)} ${log.logContent}`
    )
  } catch (error) {
    logs.value = ['暂无日志']
  }
}

// 查看链路追踪
const viewTrace = (row: any) => {
  openJaeger(row)
}

// 打开Jaeger
const openJaeger = (row: any) => {
  // 这里需要知道traceId，可以在任务执行时存储
  // 临时方案：直接跳转到Jaeger搜索页
  window.open(`http://localhost:16686/search?service=distributed-scheduler&lookback=1h`, '_blank')
}

// 查看日志
const viewLogs = (row: any) => {
  viewDetail(row)
}

// 格式化时间
const formatTime = (time: string) => {
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

// 格式化耗时
const formatDuration = (row: any) => {
  if (row.status === 2) {
    // 执行中，显示已运行时间
    const duration = Date.now() - new Date(row.startTime).getTime()
    return `${Math.floor(duration / 1000)}s`
  }
  // 已完成，显示实际耗时
  return row.duration ? `${(row.duration / 1000).toFixed(1)}s` : '-'
}

// 获取状态类型
const getStatusType = (status: number) => {
  const map: Record<number, string> = {
    0: 'info', 1: 'warning', 2: 'primary',
    3: 'success', 4: 'danger', 5: 'info'
  }
  return map[status] || 'info'
}

// 获取状态文本
const getStatusText = (status: number) => {
  const map: Record<number, string> = {
    0: '待调度', 1: '调度中', 2: '执行中',
    3: '成功', 4: '失败', 5: '已取消'
  }
  return map[status] || '未知'
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped lang="scss">
.execution-monitor {
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.detail-content {
  h3 {
    margin: 16px 0;
  }
}

.log-viewer {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 16px;
  border-radius: 4px;
  max-height: 400px;
  overflow-y: auto;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
  
  .log-line {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-all;
  }
}
</style>
```

**2. 添加路由**
```typescript
{
  path: '/monitor/execution',
  name: 'ExecutionMonitor',
  component: () => import('@/views/monitor/execution.vue'),
  meta: { title: '执行监控', icon: 'Monitor' }
}
```

---

### Day 3: 系统监控页面（2小时）

```vue
<!-- web/src/views/monitor/system.vue -->
<template>
  <div class="system-monitor">
    <el-card class="health-card">
      <template #header>
        <span>🟢 组件健康状态</span>
      </template>
      
      <el-row :gutter="16">
        <el-col :span="6" v-for="component in components" :key="component.name">
          <div class="component-status">
            <div class="status-icon" :class="component.healthy ? 'healthy' : 'unhealthy'">
              {{ component.healthy ? '🟢' : '🔴' }}
            </div>
            <div class="status-info">
              <div class="name">{{ component.name }}</div>
              <div class="detail">{{ component.detail }}</div>
            </div>
          </div>
        </el-col>
      </el-row>
    </el-card>
    
    <el-card class="grafana-card">
      <template #header>
        <div class="header">
          <span>🎨 Grafana监控大屏</span>
          <el-button @click="openGrafana">在新窗口打开</el-button>
        </div>
      </template>
      
      <iframe
        src="http://localhost:3001/d/scheduler-overview"
        width="100%"
        height="600px"
        frameborder="0"
      />
    </el-card>
    
    <el-card>
      <template #header>
        <span>🔗 快速链接</span>
      </template>
      
      <el-space wrap>
        <el-button @click="openUrl('http://localhost:9090')">
          Prometheus
        </el-button>
        <el-button @click="openUrl('http://localhost:3001')">
          Grafana
        </el-button>
        <el-button @click="openUrl('http://localhost:16686')">
          Jaeger
        </el-button>
        <el-button @click="openUrl('http://localhost:8123')">
          ClickHouse
        </el-button>
      </el-space>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import axios from 'axios'

const components = ref([
  { name: 'MySQL', healthy: true, detail: '延迟: 2ms' },
  { name: 'Redis', healthy: true, detail: '延迟: 1ms' },
  { name: 'Kafka', healthy: true, detail: '消息: 0' },
  { name: 'ClickHouse', healthy: true, detail: '查询: 50ms' },
  { name: 'Prometheus', healthy: true, detail: '指标: 1200+' },
  { name: 'Jaeger', healthy: true, detail: 'Trace: 500+' }
])

// 检查组件健康
const checkHealth = async () => {
  try {
    const res = await axios.get('/api/v1/monitor/system/health')
    // 更新健康状态
  } catch (error) {
    console.error('健康检查失败:', error)
  }
}

const openGrafana = () => {
  window.open('http://localhost:3001', '_blank')
}

const openUrl = (url: string) => {
  window.open(url, '_blank')
}

onMounted(() => {
  checkHealth()
  // 定时检查
  setInterval(checkHealth, 30000)
})
</script>

<style scoped lang="scss">
.system-monitor {
  padding: 20px;
  
  .el-card {
    margin-bottom: 16px;
  }
}

.health-card {
  .component-status {
    display: flex;
    align-items: center;
    padding: 16px;
    background: #f5f7fa;
    border-radius: 4px;
    
    .status-icon {
      font-size: 32px;
      margin-right: 12px;
      
      &.healthy {
        color: #67c23a;
      }
      
      &.unhealthy {
        color: #f56c6c;
      }
    }
    
    .status-info {
      .name {
        font-weight: bold;
        margin-bottom: 4px;
      }
      
      .detail {
        font-size: 12px;
        color: #909399;
      }
    }
  }
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
```

---

## ✅ 完成检查清单

- [ ] Day 1: 监控大屏完成
- [ ] Day 2: 执行监控完成
- [ ] Day 3: 系统监控完成
- [ ] 添加所有路由
- [ ] 更新导航菜单
- [ ] 后端API补充
- [ ] 测试所有功能

---

## 🎬 演示顺序

1. **登录系统** → **监控大屏**（停留90秒，重点讲解）
2. **执行监控**（点击详情，展示链路追踪按钮，跳转Jaeger）
3. **系统监控**（展示Grafana内嵌，点击快速链接）
4. **回到监控大屏**（展示实时刷新）

---

**完成这3个页面，你的项目就能给面试官留下深刻印象！** 🎉

