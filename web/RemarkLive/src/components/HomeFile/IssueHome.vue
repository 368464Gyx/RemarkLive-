<script setup>
import { ref, onMounted } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const account = localStorage.getItem('account')

const issuesList = ref([])
const loading = ref(true)
const showEditBox = ref(false)
const currentIssue = ref(null)
const editForm = ref({ title: '', description: '', type: 'thing' })

onMounted(() => {
  const data = new FormData()
  data.append('account', account)
  fetch("http://localhost:8080/api/projects/queryprivate", { method: 'POST', body: data })
      .then(r => r.json())
      .then(d => {
        if (d.code === 200) issuesList.value = d.data
      })
      .catch(e => console.error(e))
      .finally(() => { loading.value = false })
})

const JumpTo = (uid) => {
  router.push({ path: '/project', query: { uid } })
}

const openEditBox = (issue) => {
  currentIssue.value = issue
  editForm.value = { title: issue.title, description: issue.description, type: issue.type }
  showEditBox.value = true
}

const closeEditBox = () => {
  showEditBox.value = false
  currentIssue.value = null
}

const saveEdit = () => {
  const data = new FormData()
  data.append('pid', currentIssue.value.pid)
  data.append('description', editForm.value.description)
  data.append('type', editForm.value.type)

  fetch("http://localhost:8080/api/projects/alter", {
    method: 'POST',
    headers:{
      "Authorization": localStorage.getItem('token'),
    },
    body: data
  })
      .then(r => r.json())
      .then(d => {
        if (d.code === 200) {
          const idx = issuesList.value.findIndex(i => i.pid === currentIssue.value.pid)
          if (idx !== -1) {
            issuesList.value[idx].description = editForm.value.description
            issuesList.value[idx].type = editForm.value.type
          }
          closeEditBox()
          alert('修改成功')
        } else {
          alert('修改失败: ' + d.message)
        }
      })
      .catch(() => alert('网络错误'))
}

const deleteIssue = (issue) => {
  if (!confirm(`确定删除「${issue.title}」？不可恢复！`)) return

  const data = new FormData()
  data.append('pid', issue.pid)

  fetch("http://localhost:8080/api/projects/delete", {
    method: 'POST',
    headers:{
      "Authorization": localStorage.getItem('token'),
    },
    body: data
  })
      .then(r => r.json())
      .then(d => {
        if (d.code === 200) {
          issuesList.value = issuesList.value.filter(i => i.pid !== issue.pid)
          alert('已删除')
        } else {
          alert('删除失败: ' + d.message)
        }
      })
      .catch(() => alert('网络错误'))
}
</script>

<template>
  <div class="issue-home">
    <div v-if="loading" class="status-text">加载中...</div>
    <div v-else-if="issuesList.length === 0" class="status-text">暂无发布内容</div>

    <div v-else class="issue-list">
      <div class="issue-item" v-for="item in issuesList" :key="item.pid" @click="JumpTo(item.pid)">
        <div class="issue-img">
          <img :src="`http://localhost:8080/api/tools/image/find?imageName=${encodeURIComponent(String(item.pid))}`" />
        </div>
        <div class="issue-info">
          <div class="issue-head">
            <span class="issue-title">{{ item.title }}</span>
            <span class="issue-type">{{ item.type }}</span>
          </div>
          <p class="issue-desc">{{ item.description }}</p>
          <div class="issue-stats">
            <span>{{ item.commentCount ?? 0 }} 评论</span>
            <span>{{ item.praiseCount ?? 0 }} 点赞</span>
          </div>
        </div>
        <div class="issue-actions" @click.stop>
          <button class="act-edit" @click="openEditBox(item)">修改</button>
          <button class="act-del" @click="deleteIssue(item)">删除</button>
        </div>
      </div>
    </div>

    <!-- 编辑弹窗 -->
    <div v-if="showEditBox" class="overlay" @click.self="closeEditBox">
      <div class="modal">
        <div class="modal-head">
          <span>修改项目</span>
          <button class="modal-close" @click="closeEditBox">&times;</button>
        </div>
        <div class="modal-body">
          <label class="field-label">标题</label>
          <input class="field-input" :value="editForm.title" readonly />
          <label class="field-label">描述</label>
          <textarea class="field-textarea" v-model="editForm.description"></textarea>
          <label class="field-label">类型</label>
          <select class="field-select" v-model="editForm.type">
            <option value="thing">事件</option>
            <option value="human">人物</option>
            <option value="objects">物品</option>
          </select>
        </div>
        <div class="modal-foot">
          <button class="btn-cancel" @click="closeEditBox">取消</button>
          <button class="btn-confirm" @click="saveEdit">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.issue-home { max-width: 80vh; }
.status-text { text-align: center; color: #999; padding: 6vh 0; font-size: 1.6vh; }

.issue-list {
  display: flex;
  flex-direction: column;
  gap: 1.5vh;
}

.issue-item {
  display: flex;
  gap: 2vh;
  padding: 2vh;
  background: #fafbff;
  border: 1px solid #eee;
  border-radius: 1.2vh;
  cursor: pointer;
  transition: border-color 0.2s;
}

.issue-item:hover { border-color: #d0dff5; }

.issue-img {
  width: 11vh;
  height: 11vh;
  border-radius: 1vh;
  overflow: hidden;
  background: #f0f0f0;
  flex-shrink: 0;
}

.issue-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.issue-info {
  flex: 1;
  min-width: 0;
}

.issue-head {
  display: flex;
  align-items: center;
  gap: 1vh;
  margin-bottom: 0.8vh;
}

.issue-title {
  font-size: 1.8vh;
  font-weight: 600;
  color: #1a1a2e;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.issue-type {
  font-size: 1.2vh;
  font-weight: 600;
  color: #45a0f4;
  background: #f0f5ff;
  padding: 0.3vh 1vh;
  border-radius: 3vh;
  flex-shrink: 0;
}

.issue-desc {
  font-size: 1.4vh;
  color: #777;
  line-height: 1.5;
  margin: 0 0 1vh 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.issue-stats {
  display: flex;
  gap: 2vh;
  font-size: 1.3vh;
  color: #aaa;
}

.issue-actions {
  display: flex;
  flex-direction: column;
  gap: 0.8vh;
  flex-shrink: 0;
}

.issue-actions button {
  padding: 0.8vh 2vh;
  border: none;
  border-radius: 0.8vh;
  font-size: 1.3vh;
  font-weight: 600;
  cursor: pointer;
}

.act-edit { background: #f0f5ff; color: #45a0f4; }
.act-edit:hover { background: #e0ecff; }
.act-del { background: #fff0f0; color: #e8596b; }
.act-del:hover { background: #ffe0e0; }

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

.modal-body {
  padding: 2vh 2.5vh;
  display: flex;
  flex-direction: column;
  gap: 1vh;
}

.field-label {
  font-size: 1.4vh;
  font-weight: 600;
  color: #555;
}

.field-input,
.field-textarea,
.field-select {
  border: 1px solid #ddd;
  border-radius: 0.8vh;
  padding: 1vh 1.5vh;
  font-size: 1.5vh;
  color: #333;
  outline: none;
  box-sizing: border-box;
  font-family: inherit;
}

.field-input:focus,
.field-textarea:focus,
.field-select:focus { border-color: #45a0f4; }

.field-textarea {
  min-height: 12vh;
  resize: vertical;
}

.field-input[readonly] {
  background: #f5f5f5;
  color: #999;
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

.btn-cancel { background: #f0f0f0; color: #666; }
.btn-cancel:hover { background: #e0e0e0; }
.btn-confirm { background: #45a0f4; color: #fff; }
.btn-confirm:hover { background: #3085d4; }
</style>
