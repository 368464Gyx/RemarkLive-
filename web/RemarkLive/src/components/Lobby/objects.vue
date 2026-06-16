<script setup>
import { ref, onMounted } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const dataObject = ref([])
const commentCounts = ref({})
const praiseCounts = ref({})
const loading = ref(true)

const loadData = async () => {
  try {
    const response = await fetch('http://localhost:8080/api/projects/show', {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: `type=${encodeURIComponent('objects')}`
    })
    const result = await response.json()
    if (result.code === 200) {
      dataObject.value = result.data
      const promises = dataObject.value.map(item =>
          Promise.all([
            fetchCommentCount(item.pid),
            fetchPraiseCount(item.pid)
          ])
      )
      await Promise.all(promises)
    }
  } catch (error) {
    console.error('请求出错:', error)
  } finally {
    loading.value = false
  }
}

const fetchCommentCount = async (u_ID) => {
  try {
    const data = new FormData()
    data.append('pid', u_ID)
    const response = await fetch("http://localhost:8080/api/comment/count", {
      method: 'POST', body: data
    })
    const result = await response.json()
    commentCounts.value[u_ID] = result.code === 200 ? result.data : 0
  } catch {
    commentCounts.value[u_ID] = 0
  }
}

const fetchPraiseCount = async (u_ID) => {
  try {
    const data = new FormData()
    data.append('pid', u_ID)
    const response = await fetch("http://localhost:8080/api/upvote/count", {
      method: 'POST', body: data
    })
    const result = await response.json()
    praiseCounts.value[u_ID] = result.code === 200 ? result.data : 0
  } catch {
    praiseCounts.value[u_ID] = 0
  }
}

const JumpTo = (Uid) => {
  router.push({ path: '/project', query: { uid: Uid } })
}

onMounted(() => { loadData() })
</script>

<template>
  <div class="card-grid">
    <div v-if="loading" class="loading-state">加载中...</div>

    <div v-else-if="dataObject.length === 0" class="empty-state">
      <p>暂无物品点评</p>
    </div>

    <div
        v-else
        v-for="item in dataObject"
        :key="item.pid"
        class="card"
        @click="JumpTo(item.pid)"
    >
      <div class="card-image">
        <img
            :src="`http://localhost:8080/api/tools/image/find?imageName=${encodeURIComponent(String(item.pid))}`"
            loading="lazy"
        />
      </div>
      <div class="card-info">
        <span class="card-title">{{ item.title }}</span>
        <div class="card-stats">
          <span class="stat praise"> {{ praiseCounts[item.pid] ?? 0 }}</span>
          <span class="stat comment"> {{ commentCounts[item.pid] ?? 0 }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.card-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 2vh;
}

.loading-state, .empty-state {
  grid-column: 1 / -1;
  text-align: center;
  padding: 8vh 0;
  color: #999;
  font-size: 1.8vh;
}

.card {
  border-radius: 1.2vh;
  overflow: hidden;
  background: #fff;
  border: 1px solid #eee;
  cursor: pointer;
  transition: box-shadow 0.2s, transform 0.2s;
}

.card:hover {
  box-shadow: 0 4px 16px rgba(0,0,0,0.08);
  transform: translateY(-2px);
}

.card-image {
  height: 20vh;
  background: #f5f6f8;
  display: flex;
  align-items: center;
  justify-content: center;
}

.card-image img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.card-info {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1.2vh 1.5vh;
  gap: 1vh;
}

.card-title {
  font-size: 1.7vh;
  font-weight: 600;
  color: #1a1a2e;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}

.card-stats {
  display: flex;
  gap: 1.5vh;
  flex-shrink: 0;
}

.stat {
  font-size: 1.5vh;
  color: #999;
  display: flex;
  align-items: center;
  gap: 0.4vh;
}

.stat.praise { color: #e8596b; }
.stat.comment { color: #45a0f4; }

@media (max-width: 900px) {
  .card-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 500px) {
  .card-grid { grid-template-columns: 1fr; }
}
</style>
