<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import IssueRemark from "./components/Project/IssueRemark.vue"
import Comment from "./components/Project/RemarkInProject.vue"

const router = useRouter()
const route = useRoute()
const uid = route.query.uid

const projectDB = ref(null)
const PraiseCount = ref(0)
const praiseB = ref(false)
const CommentCount = ref(0)
const loading = ref(true)
const showIssueBox = ref(false)
const commentKey = ref(0)

const goBack = () => {
  router.back()
}

const loadData = async () => {
  if (!uid) {
    alert('缺少项目ID参数')
    return
  }

  try {
    const formData = new FormData()
    formData.append('pid', uid)

    const [projectRes, praiseRes, commentRes, praiseJudgeRes] = await Promise.all([
      fetch("http://localhost:8080/api/projects/showOne", { method: 'POST', body: formData }),
      fetchPraiseCount(),
      fetchCommentCount(),
      fetchPraiseJudge()
    ])

    const projectResult = await projectRes.json()
    if (projectResult.code === 200) {
      projectDB.value = projectResult.data
    }
  } catch (error) {
    console.error('加载失败:', error)
  } finally {
    loading.value = false
  }
}

const fetchPraiseCount = async () => {
  try {
    const data = new FormData()
    data.append('pid', uid)
    const res = await fetch("http://localhost:8080/api/upvote/count", { method: 'POST', body: data })
    const result = await res.json()
    if (result.code === 200) PraiseCount.value = result.data
  } catch {}
}

const fetchCommentCount = async () => {
  try {
    const data = new FormData()
    data.append('pid', uid)
    const res = await fetch("http://localhost:8080/api/comment/count", { method: 'POST', body: data })
    const result = await res.json()
    if (result.code === 200) CommentCount.value = result.data
  } catch {}
}

const fetchPraiseJudge = async () => {
  try {
    const data = new FormData()
    data.append('account', localStorage.getItem('account'))
    data.append('pid', uid)
    const res = await fetch("http://localhost:8080/api/upvote/judge", { method: 'POST', body: data })
    const result = await res.json()
    if (result.code === 200) praiseB.value = result.data
  } catch {}
}

const clickPraise = async () => {
  const data = new FormData()
  data.append('account', localStorage.getItem('account'))
  data.append('pid', uid)

  try {
    const url = praiseB.value
        ? "http://localhost:8080/api/upvote/subtract"
        : "http://localhost:8080/api/upvote/add"

    const res = await fetch(url, {
      method: 'POST',
      headers:{
        "Authorization": localStorage.getItem('token'),
      },
      body: data
    })
    const result = await res.json()
    if (result.code === 200) {
      praiseB.value = !praiseB.value
      PraiseCount.value += praiseB.value ? 1 : -1
    }
  } catch (error) {
    console.error('操作失败:', error)
  }
}

const IssueRemarkSwitch = () => {
  showIssueBox.value = !showIssueBox.value
}

const closeIssueBox = () => {
  showIssueBox.value = false
}

const handleCommentSuccess = () => {
  showIssueBox.value = false
  commentKey.value++
  CommentCount.value++
}

onMounted(() => { loadData() })
</script>

<template>
  <div class="project-page">
    <!-- 返回按钮 -->
    <button class="back-btn" @click="goBack">
      <svg viewBox="0 0 24 24" width="20" height="20">
        <path fill="currentColor" d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z"/>
      </svg>
      <span>返回</span>
    </button>

    <!-- 加载态 -->
    <div v-if="loading" class="loading-state">加载中...</div>

    <!-- 主内容 -->
    <div v-else-if="projectDB" class="project-container">
      <!-- 上半部分：图片 + 信息 -->
      <div class="project-top">
        <div class="project-image">
          <img :src="`http://localhost:8080/api/tools/image/find?imageName=${encodeURIComponent(String(uid))}`" />
        </div>
        <div class="project-info">
          <h1 class="project-title">{{ projectDB.title }}</h1>
          <div class="project-divider"></div>
          <p class="project-desc">{{ projectDB.description }}</p>
          <div class="project-actions">
            <button class="action-btn praise-btn" :class="{ active: praiseB }" @click="clickPraise">
              <svg viewBox="0 0 24 24" width="18" height="18" :fill="praiseB ? '#e8596b' : 'none'" :stroke="praiseB ? '#e8596b' : '#999'" stroke-width="2">
                <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
              </svg>
              <span>{{ PraiseCount }}</span>
            </button>
            <button class="action-btn comment-btn" @click="IssueRemarkSwitch">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="#999" stroke-width="2">
                <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
              </svg>
              <span>{{ CommentCount }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 下半部分：评论列表 -->
      <div class="project-comments">
        <div class="comments-header">
          <h3 class="comments-title">评论</h3>
        </div>
        <Comment :uid="uid" :key="commentKey" />
      </div>
    </div>

    <!-- 空态 -->
    <div v-else class="empty-state">项目不存在</div>

    <!-- 评论弹窗遮罩 -->
    <div v-if="showIssueBox" class="overlay" @click.self="closeIssueBox">
      <div class="overlay-box">
        <IssueRemark :uid="uid" @close="closeIssueBox" @success="handleCommentSuccess" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.project-page {
  width: 100%;
  min-height: 100vh;
  padding: 3vh 2vh;
  position: relative;
}

.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.8vh;
  padding: 1vh 2vh;
  border: 1px solid #ddd;
  border-radius: 1vh;
  background: #fff;
  color: #666;
  font-size: 1.6vh;
  cursor: pointer;
  margin-bottom: 3vh;
  transition: border-color 0.2s, color 0.2s;
}

.back-btn:hover {
  border-color: #45a0f4;
  color: #45a0f4;
}

.loading-state, .empty-state {
  text-align: center;
  padding: 15vh 0;
  color: #999;
  font-size: 2vh;
}

.project-container {
  max-width: 140vh;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 3vh;
}

/* 上半部分 */
.project-top {
  display: flex;
  gap: 3vh;
  background: #fff;
  border-radius: 1.5vh;
  border: 1px solid #eee;
  overflow: hidden;
}

.project-image {
  flex-shrink: 0;
  width: 35vh;
  height: 40vh;
  background: #f5f6f8;
  display: flex;
  align-items: center;
  justify-content: center;
}

.project-image img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.project-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 3vh 3vh 3vh 0;
  min-width: 0;
}

.project-title {
  font-size: 3.5vh;
  font-weight: 700;
  color: #1a1a2e;
  margin: 0;
  line-height: 1.3;
}

.project-divider {
  width: 50px;
  height: 2px;
  background: #45a0f4;
  margin: 1.5vh 0;
  border-radius: 1px;
}

.project-desc {
  font-size: 1.8vh;
  color: #555;
  line-height: 1.8;
  flex: 1;
  margin: 0;
}

.project-actions {
  display: flex;
  gap: 3vh;
  margin-top: 2vh;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.8vh;
  padding: 1vh 2.5vh;
  border: 1px solid #eee;
  border-radius: 1vh;
  background: #fafafa;
  color: #666;
  font-size: 1.7vh;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
}

.action-btn:hover {
  border-color: #ddd;
  background: #f0f0f0;
}

.praise-btn.active {
  border-color: #fdd;
  background: #fff5f5;
  color: #e8596b;
}

/* 评论区域 */
.project-comments {
  background: #fff;
  border-radius: 1.5vh;
  border: 1px solid #eee;
  padding: 2vh 3vh;
}

.comments-header {
  margin-bottom: 2vh;
}

.comments-title {
  font-size: 2.2vh;
  font-weight: 600;
  color: #1a1a2e;
  margin: 0;
}

/* 弹窗遮罩 */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.overlay-box {
  width: 60vh;
  max-height: 70vh;
  background: #fff;
  border-radius: 1.5vh;
  padding: 3vh;
  box-shadow: 0 8px 32px rgba(0,0,0,0.15);
}

@media (max-width: 768px) {
  .project-top {
    flex-direction: column;
  }
  .project-image {
    width: 100%;
    height: 30vh;
  }
  .project-info {
    padding: 2vh;
  }
  .overlay-box {
    width: 90vw;
  }
}
</style>
