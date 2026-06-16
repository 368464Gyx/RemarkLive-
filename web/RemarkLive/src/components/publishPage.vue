<script setup>
import { ref, watch, onMounted } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const Vtitle = ref('')
const Vdescription = ref('')
const Vtype = ref('thing')
const selectedImage = ref(null)
const imagePreviewUrl = ref('')
const publishing = ref(false)

const today = getTodayFormats()
const Uid = Date.now()

const handleImageChange = (event) => {
  const file = event.target.files[0]
  if (file) {
    if (file.size > 10 * 1024 * 1024) {
      alert('图片大小不能超过 10MB')
      return
    }
    selectedImage.value = file
    imagePreviewUrl.value = URL.createObjectURL(file)
  }
}

const removeImage = () => {
  selectedImage.value = null
  imagePreviewUrl.value = ''
}

const sendInformationToGloud = () => {
  if (!Vtitle.value.trim()) {
    alert('请输入标题')
    return
  }
  if (!Vdescription.value.trim()) {
    alert('请输入内容')
    return
  }

  publishing.value = true

  const formData = new FormData()
  formData.append('title', Vtitle.value)
  formData.append('description', Vdescription.value)
  formData.append('type', Vtype.value)
  formData.append('account', localStorage.getItem('account'))
  formData.append('date', today.hyphenSeparated)
  formData.append('pid', Uid.toString())

  if (selectedImage.value) {
    formData.append('image', selectedImage.value)
  }

  fetch("http://localhost:8080/api/projects/add", {
    method: 'POST',
    headers:{
      "Authorization": localStorage.getItem('token'),
    },
    body: formData
  })
      .then(response => response.text())
      .then(text => {
        try {
          const data = JSON.parse(text)
          if (data.code === 200) {
            alert('🎉 发布成功！')
            router.push('/lobby')
          } else {
            alert('发布失败: ' + data.msg)
          }
        } catch (e) {
          console.error('JSON 解析失败:', e)
          alert('服务器返回数据格式错误，请联系管理员')
        }
      })
      .catch(error => {
        console.error('请求失败:', error)
        alert('网络错误，请检查后端服务是否启动')
      })
      .finally(() => {
        publishing.value = false
      })
}

function getTodayFormats() {
  const today = new Date()
  const year = today.getFullYear()
  const month = today.getMonth() + 1
  const day = today.getDate()
  const format1 = `${year}-${month}-${day}`
  const paddedMonth = month.toString().padStart(2, '0')
  const paddedDay = day.toString().padStart(2, '0')
  const format2 = `${year}${paddedMonth}${paddedDay}`
  return {
    hyphenSeparated: format1,
    compact: format2,
    year: year,
    month: month,
    day: day
  }
}
</script>

<template>
  <div class="publish-page">
    <!-- 页面标题 -->
    <div class="page-header">
      <div class="header-top">
        <span class="header-dot"></span>
        <h2 class="page-title">发布新点评</h2>
        <span class="header-dot right"></span>
      </div>
      <p class="page-subtitle">分享你的观点，让世界听到你的声音</p>
    </div>

    <!-- 表单卡片 -->
    <div class="publish-card">
      <!-- 图片上传区 -->
      <div class="upload-section">
        <div
            class="upload-area"
            :class="{ 'has-image': imagePreviewUrl }"
            @click="!imagePreviewUrl && $refs.fileInput.click()"
        >
          <input
              type="file"
              ref="fileInput"
              accept="image/*"
              @change="handleImageChange"
              style="display: none"
          />

          <!-- 无图片状态 -->
          <div v-if="!imagePreviewUrl" class="upload-placeholder">
            <div class="upload-icon">
              <svg viewBox="0 0 48 48" width="48" height="48">
                <path fill="currentColor" d="M42 38V10q0-1.2-.9-2.1-.9-.9-2.1-.9H9q-1.2 0-2.1.9Q6 8.8 6 10v28q0 1.2.9 2.1.9.9 2.1.9h30q1.2 0 2.1-.9.9-.9.9-2.1ZM11.15 30.3l5.7-7.65 5.45 7.15 7.85-10.15 6.7 8.35q.6.75.125 1.375Q36.5 30 35.5 30h-23q-.95 0-1.4-.65-.45-.65.05-1.4Z"/>
              </svg>
            </div>
            <p class="upload-text">点击上传图片</p>
            <p class="upload-hint">支持 JPG、PNG、GIF 格式，最大 10MB</p>
          </div>

          <!-- 有图片预览 -->
          <div v-else class="image-preview">
            <img :src="imagePreviewUrl" alt="预览图片" />
            <div class="image-overlay">
              <button class="overlay-btn" @click.stop="$refs.fileInput.click()">
                <span>更换</span>
              </button>
              <button class="overlay-btn danger" @click.stop="removeImage">
                <span>删除</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 表单区域 -->
      <div class="form-section">
        <!-- 标题 -->
        <div class="form-group">
          <label class="form-label">
<!--            <span class="label-icon">📝</span>-->
            <span>标题</span>
          </label>
          <div class="input-wrapper">
            <input
                type="text"
                placeholder="起一个吸引人的标题..."
                class="form-input title-input"
                v-model="Vtitle"
                maxlength="50"
            />
            <span class="input-counter">{{ Vtitle.length }}/50</span>
          </div>
        </div>

        <!-- 内容 -->
        <div class="form-group">
          <label class="form-label">
            <span class="label-icon"></span>
            <span>内容</span>
          </label>
          <div class="input-wrapper">
            <textarea
                placeholder="写下你独特的观点和见解..."
                class="form-input content-input"
                v-model="Vdescription"
                maxlength="500"
            ></textarea>
            <span class="input-counter">{{ Vdescription.length }}/500</span>
          </div>
        </div>

        <!-- 分类选择 -->
        <div class="form-group">
          <label class="form-label">
<!--            <span class="label-icon">🏷️</span>-->
            <span>分类</span>
          </label>
          <div class="type-selector">
            <label
                class="type-option"
                :class="{ active: Vtype === 'thing' }"
            >
              <input type="radio" value="thing" v-model="Vtype" />
              <span class="type-dot"></span>
              <span class="type-text">事件</span>
            </label>
            <label
                class="type-option"
                :class="{ active: Vtype === 'human' }"
            >
              <input type="radio" value="human" v-model="Vtype" />
              <span class="type-dot"></span>
              <span class="type-text">人物</span>
            </label>
            <label
                class="type-option"
                :class="{ active: Vtype === 'objects' }"
            >
              <input type="radio" value="objects" v-model="Vtype" />
              <span class="type-dot"></span>
              <span class="type-text">物品</span>
            </label>
          </div>
        </div>
      </div>

      <!-- 发布按钮 -->
      <div class="button-section">
        <button
            class="publish-btn"
            :class="{ loading: publishing }"
            :disabled="publishing"
            @click="sendInformationToGloud"
        >
          <span v-if="!publishing" class="btn-content">
<!--            <span>📤</span>-->
            <span>立即发布</span>
          </span>
          <span v-else class="btn-content">
            <span class="btn-spinner"></span>
            <span>发布中...</span>
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.publish-page {
  width: 100%;
  min-height: 80vh;
  padding: 4vh 2vh;
}

/* ===== 页面标题区 ===== */
.page-header {
  text-align: center;
  margin-bottom: 4vh;
  padding-top: 2vh;
}

.header-top {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2vh;
  margin-bottom: 1.5vh;
}

.header-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #45a0f4;
}

.header-dot.right {
  background: #0345d1;
}

.page-title {
  font-size: 3.5vh;
  font-weight: 800;
  color: #1a1a2e;
  margin: 0;
  letter-spacing: 2px;
}

.page-subtitle {
  font-size: 1.5vh;
  color: #888;
  letter-spacing: 1px;
  margin: 0;
}

/* ===== 表单卡片 ===== */
.publish-card {
  max-width: 100vh;
  margin: 0 auto;
  background: linear-gradient(135deg, #ffffff 0%, #f8faff 100%);
  border-radius: 2vh;
  padding: 3vh;
  box-shadow: 0 8px 32px rgba(3, 69, 209, 0.08);
  border: 1px solid rgba(3, 69, 209, 0.08);
}

/* ===== 图片上传区 ===== */
.upload-section {
  margin-bottom: 3vh;
}

.upload-area {
  width: 100%;
  height: 32vh;
  border: 2px dashed #d0dff5;
  border-radius: 1.5vh;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, #f8faff 0%, #f0f5ff 100%);
}

.upload-area:hover {
  border-color: #45a0f4;
  background: linear-gradient(135deg, #f0f5ff 0%, #e6f0ff 100%);
  box-shadow: 0 4px 16px rgba(69, 160, 244, 0.1);
}

.upload-area.has-image {
  border-style: solid;
  border-color: #d0dff5;
  background: transparent;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 1.5vh;
}

.upload-icon {
  color: #45a0f4;
  opacity: 0.6;
  transition: all 0.3s ease;
}

.upload-area:hover .upload-icon {
  opacity: 1;
  transform: translateY(-4px);
}

.upload-text {
  font-size: 2vh;
  font-weight: 600;
  color: #45a0f4;
}

.upload-hint {
  font-size: 1.3vh;
  color: #aaa;
}

/* 图片预览 */
.image-preview {
  width: 100%;
  height: 100%;
  position: relative;
}

.image-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.image-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2vh;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.image-preview:hover .image-overlay {
  opacity: 1;
}

.overlay-btn {
  padding: 1vh 3vh;
  border: 2px solid white;
  border-radius: 1vh;
  background: transparent;
  color: white;
  font-size: 1.6vh;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
}

.overlay-btn:hover {
  background: rgba(255, 255, 255, 0.2);
}

.overlay-btn.danger:hover {
  background: rgba(255, 80, 80, 0.6);
  border-color: #ff5050;
}

/* ===== 表单区域 ===== */
.form-section {
  display: flex;
  flex-direction: column;
  gap: 2.5vh;
}

.form-group {
  width: 100%;
}

.form-label {
  display: flex;
  align-items: center;
  gap: 1vh;
  font-size: 1.8vh;
  font-weight: 600;
  color: #333;
  margin-bottom: 1vh;
}

.label-icon {
  font-size: 2vh;
}

.input-wrapper {
  position: relative;
}

.form-input {
  width: 100%;
  border: 2px solid #e8ecf4;
  border-radius: 1.2vh;
  padding: 1.5vh 2vh;
  font-size: 1.7vh;
  color: #333;
  background: #fafbff;
  transition: all 0.3s ease;
  outline: none;
  box-sizing: border-box;
}

.form-input:focus {
  border-color: #45a0f4;
  background: #fff;
  box-shadow: 0 0 0 4px rgba(69, 160, 244, 0.1);
}

.form-input::placeholder {
  color: #bbb;
}

.title-input {
  height: 7vh;
  font-size: 2vh;
}

.content-input {
  height: 18vh;
  resize: vertical;
  line-height: 1.6;
  font-family: inherit;
}

.input-counter {
  position: absolute;
  right: 1.5vh;
  bottom: 1vh;
  font-size: 1.2vh;
  color: #aaa;
  pointer-events: none;
  background: rgba(250, 251, 255, 0.9);
  padding: 0.2vh 1vh;
  border-radius: 0.5vh;
}

/* ===== 分类选择器 ===== */
.type-selector {
  display: flex;
  gap: 2vh;
}

.type-option {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1vh;
  padding: 1.8vh 2vh;
  border: 2px solid #e8ecf4;
  border-radius: 1.2vh;
  cursor: pointer;
  transition: all 0.3s ease;
  background: #fafbff;
  position: relative;
}

.type-option input[type="radio"] {
  display: none;
}

.type-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 2px solid #d0dff5;
  transition: all 0.3s ease;
  flex-shrink: 0;
}

.type-text {
  font-size: 1.8vh;
  font-weight: 600;
  color: #888;
  transition: all 0.3s ease;
}

.type-option:hover {
  border-color: #45a0f4;
  background: #f0f7ff;
}

.type-option:hover .type-text {
  color: #45a0f4;
}

.type-option.active {
  border-color: #45a0f4;
  background: linear-gradient(135deg, #e6f2ff 0%, #d9ecff 100%);
  box-shadow: 0 4px 12px rgba(69, 160, 244, 0.15);
}

.type-option.active .type-dot {
  border-color: #45a0f4;
  background: #45a0f4;
  box-shadow: 0 0 0 4px rgba(69, 160, 244, 0.15);
}

.type-option.active .type-text {
  color: #0345d1;
}

/* ===== 发布按钮 ===== */
.button-section {
  margin-top: 3vh;
  text-align: center;
}

.publish-btn {
  width: 100%;
  height: 7.5vh;
  border: none;
  border-radius: 1.5vh;
  background: linear-gradient(135deg, #45a0f4 0%, #0345d1 100%);
  color: white;
  font-size: 2.2vh;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(3, 69, 209, 0.3);
}

.publish-btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  transition: left 0.5s ease;
}

.publish-btn:hover::before {
  left: 100%;
}

.publish-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 24px rgba(3, 69, 209, 0.4);
}

.publish-btn:active {
  transform: translateY(0);
}

.publish-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
  transform: none;
}

.btn-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1.5vh;
}

.btn-spinner {
  width: 2.5vh;
  height: 2.5vh;
  border: 3px solid rgba(255,255,255,0.3);
  border-top: 3px solid white;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* ===== 响应式 ===== */
@media (max-width: 768px) {
  .publish-card {
    padding: 2vh;
  }

  .upload-area {
    height: 25vh;
  }

  .type-selector {
    flex-direction: column;
    gap: 1vh;
  }

  .page-title {
    font-size: 2.8vh;
  }
}
</style>
