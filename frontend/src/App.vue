<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElConfigProvider } from 'element-plus'

const activeTab = ref('targets')

const targets = reactive([
  { id: '1', name: '测试目标', url: 'https://example.com/login', authType: 'form', group: 'default', isLogin: true }
])

const tasks = reactive([
  { id: '1', name: '测试任务', targetURL: 'https://example.com/login', mode: 'password_first', status: 'pending', progress: 0 }
])

const currentTask = ref<any>(null)
const isRunning = ref(false)

const newTarget = reactive({
  name: '',
  url: '',
  authType: 'form',
  group: 'default'
})

const newTask = reactive({
  name: '',
  targetURL: '',
  mode: 'password_first',
  username: '',
  password: '',
  maxConcurrent: 5,
  interval: 1
})

const analyzeResult = ref<any>(null)

const analyzeURL = async () => {
  if (!newTarget.url) return
  try {
    const result = await (window as any).targetService.Analyze(newTarget.url)
    if (result) {
      analyzeResult.value = JSON.parse(result)
    }
  } catch (e) {
    console.error('Analyze failed:', e)
  }
}

const addTarget = async () => {
  if (!newTarget.name || !newTarget.url) return
  try {
    await (window as any).targetService.Create(newTarget)
    targets.push({ ...newTarget, id: Date.now().toString(), isLogin: analyzeResult.value?.isLogin })
    Object.assign(newTarget, { name: '', url: '', authType: 'form', group: 'default' })
    analyzeResult.value = null
  } catch (e) {
    console.error('Add target failed:', e)
  }
}

const startTask = async () => {
  if (!newTask.targetURL) return
  try {
    const req = {
      name: newTask.name || 'Task-' + Date.now(),
      targetURL: newTask.targetURL,
      mode: newTask.mode,
      username: newTask.username,
      password: newTask.password,
      options: {
        maxConcurrent: newTask.maxConcurrent,
        interval: newTask.interval
      }
    }
    const task = await (window as any).taskService.Create(req)
    currentTask.value = task
    tasks.push(task)
    await (window as any).taskService.Start(task.id)
    isRunning.value = true
  } catch (e) {
    console.error('Start task failed:', e)
  }
}

const stopTask = async () => {
  if (!currentTask.value) return
  try {
    await (window as any).taskService.Stop(currentTask.value.id)
    isRunning.value = false
  } catch (e) {
    console.error('Stop task failed:', e)
  }
}

const pollProgress = () => {
  if (!currentTask.value || !isRunning.value) return
  setTimeout(async () => {
    try {
      const task = await (window as any).taskService.Get(currentTask.value.id)
      if (task) {
        currentTask.value = task
        if (task.status === 'completed' || task.status === 'failed' || task.status === 'stopped') {
          isRunning.value = false
        }
      }
      if (isRunning.value) {
        pollProgress()
      }
    } catch (e) {
      console.error('Poll progress failed:', e)
    }
  }, 1000)
}

onMounted(() => {
  setInterval(() => {
    if (isRunning.value) {
      pollProgress()
    }
  }, 1000)
})
</script>

<template>
  <el-config-provider>
    <div class="app-container">
      <header class="app-header">
        <h1>WebBrute - Web 弱口令爆破工具</h1>
      </header>
      
      <div class="main-content">
        <aside class="sidebar">
          <el-menu :default-active="activeTab" class="sidebar-menu">
            <el-menu-item index="targets" @click="activeTab = 'targets'">
              <el-icon><Location /></el-icon>
              <span>目标管理</span>
            </el-menu-item>
            <el-menu-item index="tasks" @click="activeTab = 'tasks'">
              <el-icon><List /></el-icon>
              <span>爆破任务</span>
            </el-menu-item>
            <el-menu-item index="results" @click="activeTab = 'results'">
              <el-icon><Document /></el-icon>
              <span>结果报告</span>
            </el-menu-item>
          </el-menu>
        </aside>
        
        <main class="content">
          <div v-if="activeTab === 'targets'" class="panel">
            <h2>目标管理</h2>
            
            <el-card class="add-form">
              <template #header>
                <span>添加目标</span>
              </template>
              <el-form :model="newTarget" label-width="100px">
                <el-form-item label="目标名称">
                  <el-input v-model="newTarget.name" placeholder="输入目标名称" />
                </el-form-item>
                <el-form-item label="目标URL">
                  <el-input v-model="newTarget.url" placeholder="https://example.com/login">
                    <template #append>
                      <el-button @click="analyzeURL">分析</el-button>
                    </template>
                  </el-input>
                </el-form-item>
                <el-form-item label="认证类型">
                  <el-select v-model="newTarget.authType">
                    <el-option label="表单认证" value="form" />
                    <el-option label="HTTP Basic" value="basic" />
                    <el-option label="HTTP Digest" value="digest" />
                    <el-option label="NTLM" value="ntlm" />
                  </el-select>
                </el-form-item>
                <el-form-item label="分组">
                  <el-input v-model="newTarget.group" placeholder="default" />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="addTarget">添加</el-button>
                </el-form-item>
              </el-form>
              
              <div v-if="analyzeResult" class="analyze-result">
                <el-tag :type="analyzeResult.isLogin ? 'success' : 'warning'">
                  {{ analyzeResult.isLogin ? '检测为登录页面' : '未检测为登录页面' }}
                </el-tag>
                <el-tag type="info">认证类型: {{ analyzeResult.auth_type }}</el-tag>
                <el-tag :type="analyzeResult.has_captcha ? 'warning' : 'success'">
                  {{ analyzeResult.has_captcha ? '有验证码' : '无验证码' }}
                </el-tag>
              </div>
            </el-card>
            
            <el-card class="target-list">
              <template #header>
                <span>目标列表</span>
              </template>
              <el-table :data="targets" stripe>
                <el-table-column prop="name" label="名称" />
                <el-table-column prop="url" label="URL" show-overflow-tooltip />
                <el-table-column prop="authType" label="认证类型" />
                <el-table-column prop="group" label="分组" />
                <el-table-column label="操作" width="120">
                  <template #default="{ row }">
                    <el-button size="small" @click="newTask.targetURL = row.url">使用</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-card>
          </div>
          
          <div v-if="activeTab === 'tasks'" class="panel">
            <h2>爆破任务</h2>
            
            <el-card class="task-form">
              <template #header>
                <span>创建任务</span>
              </template>
              <el-form :model="newTask" label-width="100px">
                <el-form-item label="任务名称">
                  <el-input v-model="newTask.name" placeholder="自动生成" />
                </el-form-item>
                <el-form-item label="目标URL">
                  <el-input v-model="newTask.targetURL" placeholder="https://example.com/login" />
                </el-form-item>
                <el-form-item label="爆破模式">
                  <el-select v-model="newTask.mode">
                    <el-option label="密码优先" value="password_first" />
                    <el-option label="用户名优先" value="username_first" />
                    <el-option label="混合模式" value="mixed" />
                    <el-option label="智能模式" value="smart" />
                  </el-select>
                </el-form-item>
                <el-form-item label="固定用户名">
                  <el-input v-model="newTask.username" placeholder="留空则使用字典" />
                </el-form-item>
                <el-form-item label="固定密码">
                  <el-input v-model="newTask.password" placeholder="留空则使用字典" />
                </el-form-item>
                <el-form-item label="并发数">
                  <el-input-number v-model="newTask.maxConcurrent" :min="1" :max="100" />
                </el-form-item>
                <el-form-item label="请求间隔(s)">
                  <el-input-number v-model="newTask.interval" :min="0" :max="10" :step="0.5" />
                </el-form-item>
                <el-form-item>
                  <el-button v-if="!isRunning" type="primary" @click="startTask">开始爆破</el-button>
                  <el-button v-else type="danger" @click="stopTask">停止</el-button>
                </el-form-item>
              </el-form>
            </el-card>
            
            <el-card v-if="currentTask" class="task-progress">
              <template #header>
                <span>任务进度</span>
              </template>
              <el-progress :percentage="currentTask.progress || 0" :status="currentTask.status === 'completed' ? 'success' : undefined" />
              <div class="task-info">
                <el-tag>状态: {{ currentTask.status }}</el-tag>
                <el-tag type="info">已尝试: {{ currentTask.current_idx }} / {{ currentTask.total_count || '?' }}</el-tag>
                <el-tag type="success">成功: {{ currentTask.success_count }}</el-tag>
                <el-tag type="danger">失败: {{ currentTask.failed_count }}</el-tag>
              </div>
            </el-card>
            
            <el-card class="task-list">
              <template #header>
                <span>任务列表</span>
              </template>
              <el-table :data="tasks" stripe>
                <el-table-column prop="name" label="名称" />
                <el-table-column prop="targetURL" label="目标" show-overflow-tooltip />
                <el-table-column prop="mode" label="模式" />
                <el-table-column prop="status" label="状态">
                  <template #default="{ row }">
                    <el-tag :type="row.status === 'completed' ? 'success' : row.status === 'running' ? 'primary' : 'info'">
                      {{ row.status }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="150">
                  <template #default="{ row }">
                    <el-button size="small" @click="currentTask = row">查看</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-card>
          </div>
          
          <div v-if="activeTab === 'results'" class="panel">
            <h2>结果报告</h2>
            <el-empty description="暂无结果" />
          </div>
        </main>
      </div>
      
      <footer class="app-footer">
        <span>WebBrute v1.0.0</span>
      </footer>
    </div>
  </el-config-provider>
</template>

<style scoped>
.app-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #1a1a2e;
  color: #e0e0e0;
}

.app-header {
  padding: 16px 24px;
  background: #16213e;
  border-bottom: 1px solid #0f3460;
}

.app-header h1 {
  margin: 0;
  font-size: 20px;
  color: #e94560;
}

.main-content {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.sidebar {
  width: 200px;
  background: #16213e;
  border-right: 1px solid #0f3460;
}

.sidebar-menu {
  border: none;
  background: transparent;
}

.content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}

.panel h2 {
  margin-top: 0;
  margin-bottom: 16px;
  color: #e94560;
}

.add-form,
.task-form,
.target-list,
.task-list,
.task-progress {
  margin-bottom: 20px;
  background: #16213e;
}

.analyze-result {
  display: flex;
  gap: 8px;
  margin-top: 16px;
}

.task-info {
  display: flex;
  gap: 12px;
  margin-top: 16px;
  flex-wrap: wrap;
}

.app-footer {
  padding: 12px 24px;
  background: #16213e;
  border-top: 1px solid #0f3460;
  text-align: center;
  font-size: 12px;
  color: #888;
}
</style>
