<template>
  <div class="dashboard-container">
    <el-card class="header-card">
      <h2>📊 监控大屏</h2>
      <span class="refresh-time">最后更新: {{ lastUpdateTime }}</span>
    </el-card>

    <!-- 指标卡片 -->
    <el-row :gutter="16" class="metrics-row">
      <el-col :span="6">
        <el-card class="metric-card" shadow="hover">
          <div class="metric-icon">📈</div>
          <div class="metric-content">
            <div class="metric-value">{{ formatNumber(metrics.todayTasks) }}</div>
            <div class="metric-label">今日任务</div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="metric-card success" shadow="hover">
          <div class="metric-icon">✅</div>
          <div class="metric-content">
            <div class="metric-value">{{ metrics.successRate }}%</div>
            <div class="metric-label">成功率</div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="metric-card warning" shadow="hover">
          <div class="metric-icon">⚡</div>
          <div class="metric-content">
            <div class="metric-value">{{ metrics.onlineExecutors }}</div>
            <div class="metric-label">在线执行器</div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="metric-card info" shadow="hover">
          <div class="metric-icon">⏱️</div>
          <div class="metric-content">
            <div class="metric-value">{{ metrics.avgDuration }}s</div>
            <div class="metric-label">平均耗时</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 任务执行趋势图 -->
    <el-card class="chart-card">
      <template #header>
        <div class="card-header">
          <span>📈 任务执行趋势（24小时）</span>
          <el-radio-group v-model="timeRange" size="small">
            <el-radio-button label="24h">今日</el-radio-button>
            <el-radio-button label="7d">本周</el-radio-button>
            <el-radio-button label="30d">本月</el-radio-button>
          </el-radio-group>
        </div>
      </template>
      <div ref="trendChartRef" style="height: 300px"></div>
    </el-card>

    <!-- 分布图表 -->
    <el-row :gutter="16">
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <span>🥧 执行器状态分布</span>
          </template>
          <div ref="executorChartRef" style="height: 250px"></div>
        </el-card>
      </el-col>
      
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <span>📊 任务耗时分布</span>
          </template>
          <div ref="durationChartRef" style="height: 250px"></div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 最近执行任务 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>🔄 最近执行任务（实时刷新）</span>
          <el-tag v-if="autoRefresh" type="success" size="small">
            <el-icon><Clock /></el-icon> 5秒自动刷新
          </el-tag>
        </div>
      </template>
      
      <el-table :data="recentTasks" style="width: 100%" stripe>
        <el-table-column prop="id" label="任务ID" width="100" />
        <el-table-column prop="name" label="任务名称" width="200" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="triggerTime" label="触发时间" width="180" />
        <el-table-column prop="duration" label="耗时" width="100">
          <template #default="{ row }">
            {{ row.duration }}s
          </template>
        </el-table-column>
        <el-table-column prop="executorId" label="执行器" width="150" />
        <el-table-column label="操作" fixed="right" width="200">
          <template #default="{ row }">
            <el-button 
              type="primary" 
              link 
              size="small"
              @click="viewDetail(row)"
            >
              查看详情
            </el-button>
            <el-button 
              type="info" 
              link 
              size="small"
              @click="viewTrace(row)"
            >
              链路追踪
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Clock } from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import dayjs from 'dayjs'
import axios from 'axios'

// 数据定义
const metrics = ref({
  todayTasks: 0,
  successRate: 0,
  onlineExecutors: 0,
  avgDuration: 0
})

const timeRange = ref('24h')
const lastUpdateTime = ref('')
const autoRefresh = ref(true)
const recentTasks = ref([])

// ECharts实例
const trendChartRef = ref<HTMLDivElement>()
const executorChartRef = ref<HTMLDivElement>()
const durationChartRef = ref<HTMLDivElement>()

let trendChart: echarts.ECharts
let executorChart: echarts.ECharts
let durationChart: echarts.ECharts
let refreshTimer: number

// 获取实时数据
const fetchRealtimeData = async () => {
  try {
    // 获取实时指标
    const metricsRes = await axios.get('/api/v1/dashboard/realtime')
    metrics.value = metricsRes.data.data
    
    // 获取最近任务
    const tasksRes = await axios.get('/api/v1/instance/recent', {
      params: { limit: 10 }
    })
    recentTasks.value = tasksRes.data.data
    
    lastUpdateTime.value = dayjs().format('HH:mm:ss')
  } catch (error) {
    console.error('获取数据失败:', error)
  }
}

// 获取趋势数据
const fetchTrendData = async () => {
  try {
    const res = await axios.get('/api/v1/dashboard/trends', {
      params: { range: timeRange.value }
    })
    updateTrendChart(res.data.data)
  } catch (error) {
    console.error('获取趋势数据失败:', error)
  }
}

// 更新趋势图
const updateTrendChart = (data: any) => {
  if (!trendChart) return
  
  const option = {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['成功', '失败']
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: data.times
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '成功',
        type: 'line',
        smooth: true,
        data: data.successCount,
        itemStyle: { color: '#67C23A' }
      },
      {
        name: '失败',
        type: 'line',
        smooth: true,
        data: data.failedCount,
        itemStyle: { color: '#F56C6C' }
      }
    ]
  }
  
  trendChart.setOption(option)
}

// 初始化执行器饼图
const initExecutorChart = () => {
  executorChart = echarts.init(executorChartRef.value!)
  
  const option = {
    tooltip: {
      trigger: 'item'
    },
    series: [
      {
        type: 'pie',
        radius: '70%',
        data: [
          { value: 15, name: '在线', itemStyle: { color: '#67C23A' } },
          { value: 2, name: '离线', itemStyle: { color: '#909399' } }
        ],
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        }
      }
    ]
  }
  
  executorChart.setOption(option)
}

// 初始化耗时柱状图
const initDurationChart = () => {
  durationChart = echarts.init(durationChartRef.value!)
  
  const option = {
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: ['<1s', '1-5s', '>5s']
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: '{value}%'
      }
    },
    series: [
      {
        type: 'bar',
        data: [
          { value: 80, itemStyle: { color: '#67C23A' } },
          { value: 15, itemStyle: { color: '#E6A23C' } },
          { value: 5, itemStyle: { color: '#F56C6C' } }
        ],
        barWidth: '50%'
      }
    ]
  }
  
  durationChart.setOption(option)
}

// 格式化数字
const formatNumber = (num: number) => {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + '万'
  }
  return num.toLocaleString()
}

// 获取状态类型
const getStatusType = (status: number) => {
  const typeMap: Record<number, string> = {
    0: 'info',
    1: 'warning',
    2: 'primary',
    3: 'success',
    4: 'danger',
    5: 'info'
  }
  return typeMap[status] || 'info'
}

// 获取状态文本
const getStatusText = (status: number) => {
  const textMap: Record<number, string> = {
    0: '待调度',
    1: '调度中',
    2: '执行中',
    3: '成功',
    4: '失败',
    5: '已取消'
  }
  return textMap[status] || '未知'
}

// 查看详情
const viewDetail = (row: any) => {
  // 跳转到执行详情页
  window.open(`/monitor/execution?id=${row.id}`, '_blank')
}

// 查看链路追踪
const viewTrace = (row: any) => {
  // 跳转到Jaeger
  if (row.traceId) {
    window.open(`http://localhost:16686/trace/${row.traceId}`, '_blank')
  } else {
    ElMessage.warning('该任务没有链路追踪信息')
  }
}

// 启动定时刷新
const startAutoRefresh = () => {
  refreshTimer = window.setInterval(() => {
    fetchRealtimeData()
  }, 5000) // 5秒刷新一次
}

// 停止定时刷新
const stopAutoRefresh = () => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
}

// 组件挂载
onMounted(() => {
  // 初始化图表
  trendChart = echarts.init(trendChartRef.value!)
  initExecutorChart()
  initDurationChart()
  
  // 获取数据
  fetchRealtimeData()
  fetchTrendData()
  
  // 启动自动刷新
  startAutoRefresh()
  
  // 窗口大小改变时重绘图表
  window.addEventListener('resize', () => {
    trendChart?.resize()
    executorChart?.resize()
    durationChart?.resize()
  })
})

// 组件卸载
onUnmounted(() => {
  stopAutoRefresh()
  trendChart?.dispose()
  executorChart?.dispose()
  durationChart?.dispose()
})
</script>

<style scoped lang="scss">
.dashboard-container {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

.header-card {
  margin-bottom: 16px;
  
  :deep(.el-card__body) {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 20px;
  }
  
  h2 {
    margin: 0;
    font-size: 20px;
  }
  
  .refresh-time {
    color: #909399;
    font-size: 14px;
  }
}

.metrics-row {
  margin-bottom: 16px;
}

.metric-card {
  cursor: pointer;
  transition: all 0.3s;
  
  &:hover {
    transform: translateY(-4px);
  }
  
  :deep(.el-card__body) {
    display: flex;
    align-items: center;
    padding: 24px;
  }
  
  .metric-icon {
    font-size: 48px;
    margin-right: 16px;
  }
  
  .metric-content {
    flex: 1;
  }
  
  .metric-value {
    font-size: 32px;
    font-weight: bold;
    color: #409eff;
    margin-bottom: 4px;
  }
  
  .metric-label {
    font-size: 14px;
    color: #909399;
  }
  
  &.success .metric-value {
    color: #67c23a;
  }
  
  &.warning .metric-value {
    color: #e6a23c;
  }
  
  &.info .metric-value {
    color: #909399;
  }
}

.chart-card {
  margin-bottom: 16px;
  
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-weight: bold;
  }
}

.table-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-weight: bold;
  }
}
</style>
