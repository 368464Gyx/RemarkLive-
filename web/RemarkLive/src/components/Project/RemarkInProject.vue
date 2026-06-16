<script setup>
import { ref, onMounted } from "vue"

const props = defineProps({
  uid: { type: String, required: true }
})

const CommentDB = ref([])
const nickCache = ref({})
const loading = ref(true)

const loadComments = async () => {
  try {
    const data = new FormData()
    data.append('pid', props.uid)

    const response = await fetch("http://localhost:8080/api/comment/showbyuid", {
      method: 'POST', body: data
    })

    const result = await response.json()
    if (result.code === 200) {
      CommentDB.value = result.data || []
      if (CommentDB.value.length > 0) {
        await loadAllNicks()
      }
    }
  } catch (error) {
    console.error('加载评论失败:', error)
  } finally {
    loading.value = false
  }
}

const loadAllNicks = async () => {
  const uniqueAccounts = [...new Set(CommentDB.value.map(c => c.account))]
  const promises = uniqueAccounts.map(account => loadNickByAccount(account))
  await Promise.all(promises)
}

const loadNickByAccount = async (account) => {
  try {
    const data = new FormData()
    data.append('account', account)
    const response = await fetch("http://localhost:8080/api/user/getnickbyaccount", {
      method: 'POST', body: data
    })
    const result = await response.json()
    nickCache.value[account] = result.code === 200 ? result.data.nick : '未知用户'
  } catch {
    nickCache.value[account] = '未知用户'
  }
}

const getNick = (account) => {
  return nickCache.value[account] || '...'
}

onMounted(() => { loadComments() })
</script>

<template>
  <div class="comment-list">
    <div v-if="loading" class="list-loading">加载评论...</div>

    <div v-else-if="CommentDB.length === 0" class="list-empty">
      暂无评论，来说点什么吧
    </div>

    <div v-else class="list-items">
      <div class="comment-item" v-for="comment in CommentDB" :key="comment.id">
        <div class="comment-avatar">
          <img
              :src="`http://localhost:8080/api/image/header/show?imageuid=${comment.account}`"
              alt="头像"
          />
        </div>
        <div class="comment-body">
          <div class="comment-nick">{{ getNick(comment.account) }}</div>
          <div class="comment-content">{{ comment.content }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.comment-list {
  width: 100%;
}

.list-loading, .list-empty {
  text-align: center;
  padding: 4vh 0;
  color: #aaa;
  font-size: 1.5vh;
}

.list-items {
  display: flex;
  flex-direction: column;
  gap: 2vh;
}

.comment-item {
  display: flex;
  gap: 1.5vh;
}

.comment-avatar {
  width: 5vh;
  height: 5vh;
  flex-shrink: 0;
  border-radius: 50%;
  overflow: hidden;
  background: #f0f0f0;
}

.comment-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.comment-body {
  flex: 1;
  min-width: 0;
}

.comment-nick {
  font-size: 1.5vh;
  font-weight: 600;
  color: #555;
  margin-bottom: 0.6vh;
}

.comment-content {
  font-size: 1.6vh;
  color: #333;
  line-height: 1.6;
  background: #f7f8fa;
  border-radius: 0 1vh 1vh 1vh;
  padding: 1.2vh 1.8vh;
  word-break: break-all;
}
</style>
