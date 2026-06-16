<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const commentList = ref([])
const projectTitles = ref({})
const loading = ref(true)

const loadProjectTitles = async () => {
  const pids = [...new Set(commentList.value.map(c => c.uid))]
  for (const pid of pids) {
    if (!projectTitles.value[pid]) {
      try {
        const r = await fetch(`http://localhost:8080/api/projects/show/title?pid=${pid}`)
        const d = await r.json()
        projectTitles.value[pid] = d.code === 200 ? d.data : '未知'
      } catch {
        projectTitles.value[pid] = '未知'
      }
    }
  }
}

const goToProject = (uid) => {
  router.push({ path: '/project', query: { uid } })
}

onMounted(async () => {
  const data = new FormData()
  data.append('account', localStorage.getItem('account'))
  try {
    const r = await fetch("http://localhost:8080/api/comment/querybyaccount", { method: 'POST', body: data })
    const d = await r.json()
    if (d.code === 200) {
      commentList.value = d.data || []
      if (commentList.value.length > 0) await loadProjectTitles()
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="comment-home">
    <div v-if="loading" class="status-text">加载中...</div>
    <div v-else-if="commentList.length === 0" class="status-text">暂无评论记录</div>

    <div v-else class="comment-list">
      <div class="comment-item" v-for="item in commentList" :key="item.id" @click="goToProject(item.uid)">
        <p class="comment-text">{{ item.content }}</p>
        <div class="comment-meta">
          <span class="comment-project">{{ projectTitles[item.uid] || '...' }}</span>
          <span class="comment-pid">{{ item.uid }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.comment-home { max-width: 80vh; }
.status-text { text-align: center; color: #999; padding: 6vh 0; font-size: 1.6vh; }

.comment-list {
  display: flex;
  flex-direction: column;
  gap: 1.5vh;
}

.comment-item {
  padding: 2vh;
  background: #fafbff;
  border: 1px solid #eee;
  border-radius: 1.2vh;
  cursor: pointer;
  transition: border-color 0.2s;
}

.comment-item:hover { border-color: #d0dff5; }

.comment-text {
  font-size: 1.5vh;
  color: #444;
  line-height: 1.7;
  margin: 0 0 1.5vh 0;
}

.comment-meta {
  display: flex;
  align-items: center;
  gap: 1vh;
  padding-top: 1.2vh;
  border-top: 1px solid #eee;
}

.comment-project {
  font-size: 1.3vh;
  font-weight: 600;
  color: #45a0f4;
  background: #f0f5ff;
  padding: 0.3vh 1vh;
  border-radius: 3vh;
}

.comment-pid {
  font-size: 1.2vh;
  color: #bbb;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
