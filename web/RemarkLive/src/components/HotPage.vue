<script setup>
import { ref, onMounted } from 'vue'

const activeTab = ref('/hot')

const setActive = (path) => {
  activeTab.value = path
}
</script>

<template>
  <div class="hot-page">
    <!-- 页面标题区 -->
    <div class="hot-header">
      <div class="header-decoration"></div>
      <h2 class="page-title">
        <span class="title-icon">🔥</span>
        点评热点
        <span class="title-sub">Hot Topics</span>
      </h2>
      <div class="header-decoration"></div>
    </div>

    <!-- 导航标签栏 -->
    <div class="hot-nav-container">
      <div class="hot-nav">
        <router-link
            to="/hot"
            class="nav-item"
            :class="{ active: activeTab === '/hot' }"
            @click="setActive('/hot')"
        >
          <span class="nav-icon"></span>
          <span class="nav-text">总榜</span>
        </router-link>
        <router-link
            to="/hot/thing"
            class="nav-item"
            :class="{ active: activeTab === '/hot/thing' }"
            @click="setActive('/hot/thing')"
        >
          <span class="nav-icon">📰</span>
          <span class="nav-text">事件</span>
        </router-link>
        <router-link
            to="/hot/human"
            class="nav-item"
            :class="{ active: activeTab === '/hot/human' }"
            @click="setActive('/hot/human')"
        >
          <span class="nav-icon">👤</span>
          <span class="nav-text">人物</span>
        </router-link>
        <router-link
            to="/hot/object"
            class="nav-item"
            :class="{ active: activeTab === '/hot/object' }"
            @click="setActive('/hot/object')"
        >
          <span class="nav-icon">🎯</span>
          <span class="nav-text">物品</span>
        </router-link>
      </div>
      <div class="nav-indicator"></div>
    </div>

    <!-- 内容展示区 -->
    <div class="hot-content-wrapper">
      <div class="content-decoration-left"></div>
      <div class="content-decoration-right"></div>
      <div class="hot-list-area">
        <router-view></router-view>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hot-page {
  width: 100%;
  min-height: 80vh;
  padding: 3vh 0;
  position: relative;
  overflow: hidden;
}

/* ===== 页面标题区 ===== */
.hot-header {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2vh;
  margin-bottom: 4vh;
  padding: 0 2vh;
}

.header-decoration {
  flex: 1;
  height: 2px;
  background: linear-gradient(90deg, transparent, #45a0f4, transparent);
  position: relative;
}

.header-decoration::before {
  content: '';
  position: absolute;
  top: -4px;
  left: 50%;
  transform: translateX(-50%);
  width: 10px;
  height: 10px;
  background: #45a0f4;
  border-radius: 50%;
  animation: pulse 2s infinite;
}

.page-title {
  font-size: 3.5vh;
  font-weight: bold;
  color: #1a1a1a;
  display: flex;
  align-items: center;
  gap: 1vh;
  position: relative;
  text-shadow: 2px 2px 4px rgba(69, 160, 244, 0.1);
}

.title-icon {
  font-size: 4vh;
  animation: fire-float 3s ease-in-out infinite;
}

.title-sub {
  font-size: 1.8vh;
  font-weight: normal;
  color: #999;
  margin-left: 1vh;
  letter-spacing: 2px;
}

@keyframes fire-float {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-5px); }
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: translateX(-50%) scale(1); }
  50% { opacity: 0.5; transform: translateX(-50%) scale(1.5); }
}

/* ===== 导航标签栏 ===== */
.hot-nav-container {
  position: relative;
  margin-bottom: 4vh;
  padding: 0 2vh;
}

.hot-nav {
  display: flex;
  justify-content: center;
  gap: 2vh;
  background: linear-gradient(135deg, #ffffff 0%, #f8f9ff 100%);
  border-radius: 2vh;
  padding: 1vh 2vh;
  box-shadow: 0 4px 20px rgba(3, 69, 209, 0.1);
  border: 1px solid rgba(3, 69, 209, 0.08);
  position: relative;
  z-index: 1;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 0.8vh;
  padding: 1.5vh 3vh;
  border-radius: 1.5vh;
  font-size: 1.8vh;
  font-weight: 600;
  color: #666;
  text-decoration: none;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
  cursor: pointer;
  background: transparent;
}

.nav-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #45a0f4 0%, #0345d1 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
  border-radius: 1.5vh;
  z-index: -1;
}

.nav-item:hover {
  color: #45a0f4;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(69, 160, 244, 0.2);
}

.nav-item.active {
  color: white;
  box-shadow: 0 4px 16px rgba(3, 69, 209, 0.3);
}

.nav-item.active::before {
  opacity: 1;
}

.nav-icon {
  font-size: 2.2vh;
  transition: transform 0.3s ease;
}

.nav-item:hover .nav-icon {
  transform: scale(1.2) rotate(10deg);
}

.nav-item.active .nav-icon {
  animation: icon-bounce 0.5s ease;
}

.nav-text {
  letter-spacing: 1px;
}

@keyframes icon-bounce {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.3); }
}

/* ===== 内容展示区 ===== */
.hot-content-wrapper {
  position: relative;
  padding: 0 2vh;
}

.content-decoration-left,
.content-decoration-right {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 100px;
  height: 300px;
  opacity: 0.1;
  pointer-events: none;
}

.content-decoration-left {
  left: -20px;
  background: linear-gradient(180deg, #45a0f4, transparent);
  border-radius: 50px;
}

.content-decoration-right {
  right: -20px;
  background: linear-gradient(180deg, transparent, #45a0f4);
  border-radius: 50px;
}

.hot-list-area {
  max-width: 140vh;
  margin: 0 auto;
  background: linear-gradient(135deg, #ffffff 0%, #f8faff 100%);
  border-radius: 2vh;
  padding: 2vh;
  box-shadow: 0 8px 32px rgba(3, 69, 209, 0.08);
  border: 1px solid rgba(3, 69, 209, 0.1);
  position: relative;
  z-index: 1;
  overflow: hidden;
}

.hot-list-area::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(90deg, #45a0f4, #0345d1, #45a0f4);
  background-size: 200% 100%;
  animation: shimmer 3s infinite;
}

@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

/* ===== 响应式设计 ===== */
@media (max-width: 768px) {
  .hot-nav {
    flex-wrap: wrap;
    gap: 1vh;
  }

  .nav-item {
    padding: 1.2vh 2vh;
    font-size: 1.6vh;
  }

  .page-title {
    font-size: 2.8vh;
  }
}
</style>
