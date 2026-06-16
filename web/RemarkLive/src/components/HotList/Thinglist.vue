<script setup>
import { ref, onMounted } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const list = ref([])
const loading = ref(true)

onMounted(() => {
  const ThingData = new FormData()
  ThingData.append("type", "thing")

  fetch("http://localhost:8080/api/tools/hotlist/type", {
    method: 'POST',
    body: ThingData
  })
      .then(response => {
        if (!response.ok) {
          throw new Error('请求失败: ' + response.status)
        }
        return response.json()
      })
      .then(data => {
        if (data.code === 200) {
          list.value = data.data
        } else {
          console.error('响应失败: ' + data.message)
        }
      })
      .catch(error => {
        console.error('加载失败:', error)
      })
      .finally(() => {
        loading.value = false
      })
})

const JumpTo = (Uid) => {
  router.push({ path: '/project', query: { uid: Uid } })
}

const getRankBadge = (index) => {
  if (index === 0) return ''
  if (index === 1) return '🥈'
  if (index === 2) return '🥉'
  return (index + 1).toString().padStart(2, '0')
}

const getRankClass = (index) => {
  if (index === 0) return 'rank-gold'
  if (index === 1) return 'rank-silver'
  if (index === 2) return 'rank-bronze'
  return 'rank-normal'
}
</script>

<template>
  <div class="hotlist-container">
    <div class="hotlist-header">
      <h3 class="list-title">📰 事件热点排行</h3>
      <div class="header-line"></div>
    </div>

    <div v-if="loading" class="loading-wrapper">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <div v-else-if="list.length === 0" class="empty-state">
      <div class="empty-icon">📰</div>
      <p>暂无事件数据</p>
    </div>

    <div v-else class="hotlist-content">
      <div
          v-for="(item, index) in list"
          :key="item.pid || index"
          class="hotlist-item"
          :class="getRankClass(index)"
          @click="JumpTo(item.pid)"
      >
        <div class="rank-badge" :class="getRankClass(index)">
          <span class="rank-number">{{ getRankBadge(index) }}</span>
        </div>
        <div class="item-content">
          <h4 class="item-title">{{ item.title }}</h4>
          <p class="item-description">{{ item.description }}</p>
        </div>
        <div class="item-arrow">
          <svg viewBox="0 0 24 24" width="24" height="24">
            <path fill="currentColor" d="M8.59 16.59L13.17 12 8.59 7.41 10 6l6 6-6 6-1.41-1.41z"/>
          </svg>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hotlist-container {
  width: 100%;
  padding: 2vh 0;
}

.hotlist-header {
  margin-bottom: 3vh;
  text-align: center;
}

.list-title {
  font-size: 2.5vh;
  font-weight: bold;
  color: #1a1a1a;
  margin-bottom: 1vh;
}

.header-line {
  width: 60px;
  height: 3px;
  background: linear-gradient(90deg, #2196F3, #1976D2);
  margin: 0 auto;
  border-radius: 2px;
}

.loading-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 8vh 0;
  gap: 2vh;
}

.loading-spinner {
  width: 50px;
  height: 50px;
  border: 4px solid #e3f2fd;
  border-top: 4px solid #2196F3;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.empty-state {
  text-align: center;
  padding: 8vh 0;
  color: #999;
}

.empty-icon {
  font-size: 8vh;
  margin-bottom: 2vh;
  opacity: 0.5;
}

.hotlist-content {
  display: flex;
  flex-direction: column;
  gap: 1.5vh;
}

.hotlist-item {
  display: flex;
  align-items: center;
  gap: 2vh;
  padding: 2vh;
  background: linear-gradient(135deg, #ffffff 0%, #f8f9ff 100%);
  border-radius: 1.5vh;
  box-shadow: 0 2px 8px rgba(33, 150, 243, 0.06);
  border: 1px solid rgba(33, 150, 243, 0.08);
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.hotlist-item::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 4px;
  background: linear-gradient(180deg, #2196F3, #1976D2);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.hotlist-item:hover {
  transform: translateX(8px);
  box-shadow: 0 4px 16px rgba(33, 150, 243, 0.15);
  border-color: rgba(33, 150, 243, 0.2);
}

.hotlist-item:hover::before {
  opacity: 1;
}

.rank-badge {
  min-width: 6vh;
  height: 6vh;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  font-size: 2.5vh;
  font-weight: bold;
  flex-shrink: 0;
}

.rank-gold {
  background: linear-gradient(135deg, #ffd700 0%, #ffaa00 100%);
  color: #fff;
  box-shadow: 0 4px 12px rgba(255, 215, 0, 0.4);
  animation: gold-glow 2s ease-in-out infinite;
}

.rank-silver {
  background: linear-gradient(135deg, #c0c0c0 0%, #a0a0a0 100%);
  color: #fff;
  box-shadow: 0 4px 12px rgba(192, 192, 192, 0.3);
}

.rank-bronze {
  background: linear-gradient(135deg, #cd7f32 0%, #b87333 100%);
  color: #fff;
  box-shadow: 0 4px 12px rgba(205, 127, 50, 0.3);
}

.rank-normal {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
  color: #2196F3;
  box-shadow: 0 2px 6px rgba(33, 150, 243, 0.08);
}

@keyframes gold-glow {
  0%, 100% { box-shadow: 0 4px 12px rgba(255, 215, 0, 0.4); }
  50% { box-shadow: 0 4px 20px rgba(255, 215, 0, 0.6); }
}

.rank-number {
  font-size: inherit;
}

.item-content {
  flex: 1;
  min-width: 0;
}

.item-title {
  font-size: 1.8vh;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 0.8vh;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-description {
  font-size: 1.5vh;
  color: #666;
  line-height: 1.6;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.item-arrow {
  color: #999;
  opacity: 0;
  transition: all 0.3s ease;
  flex-shrink: 0;
}

.hotlist-item:hover .item-arrow {
  opacity: 1;
  color: #2196F3;
  transform: translateX(4px);
}

.hotlist-item.rank-gold {
  background: linear-gradient(135deg, #fff9e6 0%, #fff3cc 100%);
  border-color: rgba(255, 215, 0, 0.2);
}

.hotlist-item.rank-silver {
  background: linear-gradient(135deg, #f5f5f5 0%, #e8e8e8 100%);
  border-color: rgba(192, 192, 192, 0.2);
}

.hotlist-item.rank-bronze {
  background: linear-gradient(135deg, #fff5eb 0%, #ffe8d6 100%);
  border-color: rgba(205, 127, 50, 0.2);
}
</style>
