<script setup>
import { ref, onMounted } from "vue"

const Account = localStorage.getItem('account')
const Nick = localStorage.getItem('nick')

const IsrecomposeLeaveBox = ref(false)
const leaveText = ref('')
const LeaveMessageText = ref('')
const newNick = ref('')
const IsAlterNickBox = ref(false)

const getPraiseCount = ref(0)
const getCommentCount = ref(0)
const postPraiseCount = ref(0)
const postCommentCount = ref(0)

// 加载留言
const loadLeaveWord = () => {
  const data = new FormData()
  data.append('account', Account)
  fetch("http://localhost:8080/api/leaveword/query", { method: 'POST', body: data })
      .then(r => r.json())
      .then(d => { LeaveMessageText.value = d.code === 200 ? d.data : '暂无留言' })
      .catch(() => { LeaveMessageText.value = '暂无留言' })
}

// 加载统计
const loadStats = () => {
  fetch(`http://localhost:8080/api/tools/query/count/upvoted?uid=${Account}`)
      .then(r => r.json()).then(d => { if (d.code === 200) getPraiseCount.value = d.data })
      .catch(() => {})
  fetch(`http://localhost:8080/api/tools/query/count/commented?uid=${Account}`)
      .then(r => r.json()).then(d => { if (d.code === 200) getCommentCount.value = d.data })
      .catch(() => {})
  fetch(`http://localhost:8080/api/tools/query/count/comment?account=${Account}`)
      .then(r => r.json()).then(d => { if (d.code === 200) postCommentCount.value = d.data })
      .catch(() => {})
  fetch(`http://localhost:8080/api/tools/query/count/upvote?account=${Account}`)
      .then(r => r.json()).then(d => { if (d.code === 200) postPraiseCount.value = d.data })
      .catch(() => {})
}

// 修改留言
const openRecomposeBox = () => {
  leaveText.value = LeaveMessageText.value
  IsrecomposeLeaveBox.value = true
}

const closeRecomposeBox = () => {
  IsrecomposeLeaveBox.value = false
  leaveText.value = ''
}

const submitRecompose = () => {
  if (!leaveText.value.trim()) { alert('留言不能为空'); return }
  if (leaveText.value.length > 500) { alert('不能超过500字'); return }

  const data = new FormData()
  data.append('account', Account)
  data.append('leaveword', leaveText.value)

  fetch("http://localhost:8080/api/leaveword/update", {
    method: 'POST',
    headers:{
      "Authorization": localStorage.getItem('token'),
    },
    body: data
  })
      .then(r => r.json())
      .then(d => {
        if (d.code === 200) {
          alert('修改成功')
          LeaveMessageText.value = leaveText.value
          closeRecomposeBox()
        } else {
          alert('修改失败: ' + d.message)
        }
      })
      .catch(() => alert('网络错误'))
}

// 修改昵称
const revampNick = () => {
  if (!newNick.value.trim()) { alert('昵称不能为空'); return }

  const data = new FormData()
  data.append('account', Account)
  data.append('newnick', newNick.value)

  fetch("http://localhost:8080/api/user/upnick", {
    method: 'POST',
    headers:{
      "Authorization": localStorage.getItem('token'),
    },
    body: data
  })
      .then(r => r.json())
      .then(d => {
        if (d.code === 200) {
          localStorage.setItem('nick', newNick.value)
          alert('修改成功')
          IsAlterNickBox.value = false
          location.reload()
        } else {
          alert('修改失败: ' + d.message)
        }
      })
      .catch(() => alert('网络错误'))
}

onMounted(() => {
  loadLeaveWord()
  loadStats()
})
</script>

<template>
  <div class="account-home">
    <!-- 用户信息卡片 -->
    <div class="info-card">
      <div class="info-row">
        <span class="info-nick">{{ Nick }}</span>
        <button class="info-edit" @click="IsAlterNickBox = true">
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="#999" stroke-width="2">
            <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/>
            <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/>
          </svg>
        </button>
      </div>
      <div class="info-id">ID: {{ Account }}</div>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-grid">
      <div class="stat-item">
        <span class="stat-num">{{ getPraiseCount }}</span>
        <span class="stat-label">被赞</span>
      </div>
      <div class="stat-item">
        <span class="stat-num">{{ getCommentCount }}</span>
        <span class="stat-label">被评论</span>
      </div>
      <div class="stat-item">
        <span class="stat-num">{{ postPraiseCount }}</span>
        <span class="stat-label">点赞</span>
      </div>
      <div class="stat-item">
        <span class="stat-num">{{ postCommentCount }}</span>
        <span class="stat-label">评论</span>
      </div>
    </div>

    <!-- 留言卡片 -->
    <div class="leave-card">
      <div class="leave-header">
        <span class="leave-label">个性留言</span>
        <button class="leave-edit" @click="openRecomposeBox">
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="#999" stroke-width="2">
            <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/>
            <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/>
          </svg>
        </button>
      </div>
      <p class="leave-text">{{ LeaveMessageText }}</p>
    </div>

    <!-- 修改留言弹窗 -->
    <div v-if="IsrecomposeLeaveBox" class="overlay" @click.self="closeRecomposeBox">
      <div class="modal">
        <div class="modal-head">
          <span>修改留言</span>
          <button class="modal-close" @click="closeRecomposeBox">&times;</button>
        </div>
        <textarea class="modal-textarea" v-model="leaveText" maxlength="500" placeholder="写留言..."></textarea>
        <div class="modal-counter">{{ leaveText.length }}/500</div>
        <div class="modal-foot">
          <button class="btn-cancel" @click="closeRecomposeBox">取消</button>
          <button class="btn-confirm" @click="submitRecompose">确认</button>
        </div>
      </div>
    </div>

    <!-- 修改昵称弹窗 -->
    <div v-if="IsAlterNickBox" class="overlay" @click.self="IsAlterNickBox = false">
      <div class="modal modal-sm">
        <div class="modal-head">
          <span>修改昵称</span>
          <button class="modal-close" @click="IsAlterNickBox = false">&times;</button>
        </div>
        <input class="modal-input" v-model="newNick" maxlength="20" placeholder="新昵称" />
        <div class="modal-foot">
          <button class="btn-cancel" @click="IsAlterNickBox = false">取消</button>
          <button class="btn-confirm" @click="revampNick">确认</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.account-home {
  max-width: 80vh;
}

.info-card {
  background: #fafbff;
  border: 1px solid #eee;
  border-radius: 1.2vh;
  padding: 2.5vh;
  margin-bottom: 2vh;
}

.info-row {
  display: flex;
  align-items: center;
  gap: 1vh;
  margin-bottom: 1vh;
}

.info-nick {
  font-size: 2.5vh;
  font-weight: 700;
  color: #1a1a2e;
}

.info-edit {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0.3vh;
  opacity: 0.5;
}

.info-edit:hover { opacity: 1; }

.info-id {
  font-size: 1.4vh;
  color: #999;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 1.5vh;
  margin-bottom: 2vh;
}

.stat-item {
  text-align: center;
  padding: 2vh 0;
  background: #fafbff;
  border: 1px solid #eee;
  border-radius: 1vh;
}

.stat-num {
  display: block;
  font-size: 2.8vh;
  font-weight: 700;
  color: #1a1a2e;
}

.stat-label {
  font-size: 1.3vh;
  color: #999;
  margin-top: 0.5vh;
}

.leave-card {
  background: #fafbff;
  border: 1px solid #eee;
  border-radius: 1.2vh;
  padding: 2.5vh;
}

.leave-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1.5vh;
}

.leave-label {
  font-size: 1.6vh;
  font-weight: 600;
  color: #555;
}

.leave-edit {
  display: inline-flex;
  align-items: center;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0.3vh;
  opacity: 0.5;
}

.leave-edit:hover { opacity: 1; }

.leave-text {
  font-size: 1.6vh;
  color: #555;
  line-height: 1.8;
  margin: 0;
}

/* 弹窗 */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.35);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 200;
}

.modal {
  width: 55vh;
  max-width: 90vw;
  background: #fff;
  border-radius: 1.5vh;
  overflow: hidden;
}

.modal-sm { width: 40vh; }

.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2vh 2.5vh;
  border-bottom: 1px solid #eee;
  font-size: 1.8vh;
  font-weight: 600;
  color: #1a1a2e;
}

.modal-close {
  background: none;
  border: none;
  font-size: 2.5vh;
  color: #999;
  cursor: pointer;
}

.modal-textarea {
  width: 100%;
  min-height: 20vh;
  border: none;
  outline: none;
  padding: 2vh 2.5vh;
  font-size: 1.6vh;
  color: #333;
  resize: vertical;
  box-sizing: border-box;
  font-family: inherit;
  line-height: 1.6;
}

.modal-input {
  width: 100%;
  border: none;
  outline: none;
  padding: 2vh 2.5vh;
  font-size: 1.6vh;
  color: #333;
  box-sizing: border-box;
}

.modal-counter {
  text-align: right;
  padding: 0 2.5vh 1vh;
  font-size: 1.2vh;
  color: #aaa;
}

.modal-foot {
  display: flex;
  gap: 1.5vh;
  padding: 1.5vh 2.5vh;
  border-top: 1px solid #eee;
  justify-content: flex-end;
}

.modal-foot button {
  padding: 1vh 3vh;
  border-radius: 1vh;
  font-size: 1.5vh;
  font-weight: 600;
  cursor: pointer;
  border: none;
}

.btn-cancel {
  background: #f0f0f0;
  color: #666;
}
.btn-cancel:hover { background: #e0e0e0; }

.btn-confirm {
  background: #45a0f4;
  color: #fff;
}
.btn-confirm:hover { background: #3085d4; }
</style>
