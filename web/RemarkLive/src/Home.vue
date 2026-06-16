<script setup>
import AccountHome from "./components/HomeFile/AccountHome.vue"
import CommentHome from "./components/HomeFile/CommentHome.vue"
import IssueHome from "./components/HomeFile/IssueHome.vue"
import { ref } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const account = localStorage.getItem('account')
const nick = localStorage.getItem('nick')

const activeTab = ref('account')

const selectTab = (tab) => {
  activeTab.value = tab
}

const goBack = () => {
  router.push('/')
}

const quitAccount = () => {
  localStorage.removeItem('account')
  localStorage.removeItem('nick')
  localStorage.removeItem('token')
  router.push('/')
}


const alterimage = ref(false)
const selectedFile = ref(null)

const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) {
    selectedFile.value = file
  }
}

const alterHeaderImage = async () => {
  if (!selectedFile.value) {
    alert('请先选择图片文件')
    return
  }

  // 验证文件类型
  const allowedTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
  if (!allowedTypes.includes(selectedFile.value.type)) {
    alert('仅支持 jpg、png、gif、webp 格式的图片')
    return
  }

  // 验证文件大小（5MB）
  const maxSize = 5 * 1024 * 1024
  if (selectedFile.value.size > maxSize) {
    alert('文件大小不能超过 5MB')
    return
  }

  try {
    const formData = new FormData()
    formData.append('headerimage', selectedFile.value)
    formData.append('account', account)

    const response = await fetch('http://localhost:8080/api/user/upheaderfile', {
      method: 'POST',
      headers: {
        "Authorization": localStorage.getItem('token'),
      },
      body: formData
    })

    const result = await response.json()

    if (result.code === 200) {
      alert('头像修改成功')
      alterimage.value = false
      selectedFile.value = null
      // 刷新页面或重新加载头像
      window.location.reload()
    } else {
      alert(result.message || '头像修改失败')
    }
  } catch (error) {
    console.error('上传头像失败:', error)
    alert('上传失败，请重试')
  }
}
</script>

<template>
  <div class="myhome-page">
    <!-- 返回按钮 -->
    <button class="back-btn" @click="goBack">
      <svg viewBox="0 0 24 24" width="18" height="18">
        <path fill="currentColor" d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z"/>
      </svg>
    </button>

    <div class="alter-image-box" v-if="alterimage">
      <div class="alter-overlay" @click.self="alterimage = false">
        <div class="alter-modal">
          <h3 class="alter-title">修改头像</h3>
          <div class="upImage">
            <input
                type="file"
                accept="image/*"
                class="alter-image-input"
                @change="handleFileSelect"
                ref="fileInput"
            >
            <div v-if="selectedFile" class="selected-preview">
              <img :src="URL.createObjectURL(selectedFile)" alt="预览" />
            </div>
          </div>
          <div class="alter-Btn">
            <button class="alter-btn confirm" @click="alterHeaderImage">确认修改</button>
            <button class="alter-btn cancel" @click="alterimage=false; selectedFile=null">取消</button>
          </div>
        </div>
      </div>
    </div>

    <div class="myhome-layout">
      <!-- 左侧边栏 -->
      <aside class="sidebar">
        <div class="sidebar-avatar" @click="alterimage=true">
          <img :src="`http://localhost:8080/api/image/header/show?imageuid=${account}`" />
        </div>
        <div class="sidebar-nick">{{ nick || account }}</div>

        <nav class="sidebar-nav">
          <span
              class="sidebar-link"
              :class="{ active: activeTab === 'account' }"
              @click="selectTab('account')"
          >账户信息</span>
          <span
              class="sidebar-link"
              :class="{ active: activeTab === 'issues' }"
              @click="selectTab('issues')"
          >我的发布</span>
          <span
              class="sidebar-link"
              :class="{ active: activeTab === 'comments' }"
              @click="selectTab('comments')"
          >我的评论</span>
        </nav>

        <button class="sidebar-quit" @click="quitAccount">退出登录</button>
      </aside>

      <!-- 右侧内容区 -->
      <main class="main-content">
        <AccountHome v-if="activeTab === 'account'" />
        <IssueHome v-if="activeTab === 'issues'" />
        <CommentHome v-if="activeTab === 'comments'" />
      </main>
    </div>
  </div>
</template>

<style scoped>
.myhome-page {
  width: 100%;
  min-height: 100vh;
  padding: 3vh 2vh;
  box-sizing: border-box;
}

.back-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 4.5vh;
  height: 4.5vh;
  border: 1px solid #ddd;
  border-radius: 1vh;
  background: #fff;
  color: #888;
  cursor: pointer;
  margin-bottom: 2vh;
  transition: border-color 0.2s, color 0.2s;
}

.back-btn:hover {
  border-color: #45a0f4;
  color: #45a0f4;
}

.myhome-layout {
  max-width: 140vh;
  margin: 0 auto;
  display: flex;
  gap: 3vh;
  height: calc(100vh - 14vh);
}

/* 修改头像弹窗 */
.alter-image-box {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 9999;
}

.alter-overlay {
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  animation: fadeIn 0.2s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.alter-modal {
  background: #fff;
  border-radius: 2vh;
  padding: 3vh 4vh;
  min-width: 40vh;
  max-width: 60vh;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
  animation: slideUp 0.3s ease-out;
}

@keyframes slideUp {
  from {
    transform: translateY(20px);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

.alter-title {
  font-size: 2.2vh;
  font-weight: 700;
  color: #1a1a2e;
  margin: 0 0 2.5vh 0;
  text-align: center;
}

.upImage {
  margin-bottom: 2.5vh;
}

.alter-image-input {
  width: 100%;
  padding: 1.5vh;
  border: 2px dashed #ddd;
  border-radius: 1vh;
  background: #fafafa;
  cursor: pointer;
  transition: border-color 0.2s;
  font-size: 1.4vh;
}

.alter-image-input:hover {
  border-color: #45a0f4;
}

.selected-preview {
  margin-top: 2vh;
  display: flex;
  justify-content: center;
}

.selected-preview img {
  max-width: 20vh;
  max-height: 20vh;
  border-radius: 1vh;
  border: 2px solid #eee;
  object-fit: cover;
}

.alter-Btn {
  display: flex;
  gap: 1.5vh;
  justify-content: center;
}

.alter-btn {
  flex: 1;
  padding: 1.2vh 2vh;
  border: none;
  border-radius: 1vh;
  font-size: 1.6vh;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.alter-btn.confirm {
  background: linear-gradient(135deg, #45a0f4, #3b8fd9);
  color: #fff;
}

.alter-btn.confirm:hover {
  background: linear-gradient(135deg, #3b8fd9, #2d7bc4);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(69, 160, 244, 0.3);
}

.alter-btn.cancel {
  background: #f5f5f5;
  color: #666;
}

.alter-btn.cancel:hover {
  background: #e8e8e8;
}

/* 侧边栏 */
.sidebar {
  width: 26vh;
  flex-shrink: 0;
  background: #fff;
  border-radius: 1.5vh;
  border: 1px solid #eee;
  padding: 3vh 2vh;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.sidebar-avatar {
  width: 10vh;
  height: 10vh;
  border-radius: 50%;
  overflow: hidden;
  background: #f0f0f0;
  margin-bottom: 1.5vh;
  cursor: pointer;
  transition: transform 0.2s;
}

.sidebar-avatar:hover {
  transform: scale(1.05);
}

.sidebar-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.sidebar-nick {
  font-size: 2vh;
  font-weight: 700;
  color: #1a1a2e;
  margin-bottom: 3vh;
}

.sidebar-nav {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 0.5vh;
  flex: 1;
}

.sidebar-link {
  display: block;
  padding: 1.5vh 2vh;
  font-size: 1.6vh;
  font-weight: 600;
  color: #666;
  cursor: pointer;
  border-radius: 1vh;
  transition: background 0.15s, color 0.15s;
  user-select: none;
}

.sidebar-link:hover {
  background: #f5f6f8;
}

.sidebar-link.active {
  background: #f0f5ff;
  color: #45a0f4;
}

.sidebar-quit {
  width: 100%;
  padding: 1.5vh 0;
  border: none;
  border-radius: 1vh;
  background: #fafafa;
  color: #e8596b;
  font-size: 1.5vh;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.sidebar-quit:hover {
  background: #fff0f0;
}

/* 右侧内容 */
.main-content {
  flex: 1;
  background: #fff;
  border-radius: 1.5vh;
  border: 1px solid #eee;
  overflow-y: auto;
  padding: 2vh 3vh;
}

.main-content::-webkit-scrollbar {
  width: 6px;
}

.main-content::-webkit-scrollbar-thumb {
  background: #ddd;
  border-radius: 3px;
}

@media (max-width: 768px) {
  .myhome-layout {
    flex-direction: column;
    height: auto;
  }

  .sidebar {
    width: 100%;
    flex-direction: row;
    flex-wrap: wrap;
    justify-content: center;
    padding: 2vh;
    gap: 1vh;
  }

  .sidebar-avatar {
    width: 6vh;
    height: 6vh;
    margin-bottom: 0;
  }

  .sidebar-nick {
    margin-bottom: 0;
    font-size: 1.6vh;
  }

  .sidebar-nav {
    flex-direction: row;
    width: auto;
    flex: unset;
  }

  .sidebar-link {
    font-size: 1.4vh;
    padding: 1vh;
  }

  .sidebar-quit {
    width: auto;
    padding: 1vh 2vh;
  }

  .main-content {
    min-height: 50vh;
  }

  .alter-modal {
    min-width: 90vw;
    padding: 2vh;
  }
}
</style>

