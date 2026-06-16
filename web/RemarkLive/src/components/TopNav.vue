<script setup>
import { ref, onMounted } from "vue"
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()
const account = localStorage.getItem('account')

const MyNick = ref('')
const menuOpen = ref(false)

const navigateTo = (path) => {
  menuOpen.value = false
  router.push(path)
}

const isActive = (path) => {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

const toggleMenu = () => {
  menuOpen.value = !menuOpen.value
}

const closeMenu = () => {
  menuOpen.value = false
}

const JumpToMyCenter = () => {
  if (!localStorage.getItem('account')) {
    router.push('/login')
  } else {
    router.push('/myhome')
  }
}

const sMessage = ref('') // 搜索内容

const SearchTo = () => {
  if (!sMessage.value.trim()) return

  if (route.path === '/search') {
    router.replace({ path: '/search', query: { q: sMessage.value } })
  } else {
    router.push({ path: '/search', query: { q: sMessage.value } })
  }
}

onMounted(() => {
  const nick = localStorage.getItem('nick')
  MyNick.value = nick || account || '未登录'
})
</script>

<template>
  <header class="topnav">
    <div class="topnav-inner">
      <!-- Logo：PC 显示文字，手机显示图片 -->
      <div class="nav-logo" @click="toggleMenu">
        <span class="logo-text desk-only">RemarkLive</span>
        <img class="logo-img mob-only" src="../assets/RemarkLogo.png" alt="logo" />
      </div>

      <!-- PC 导航菜单 -->
      <nav class="nav-menu desk-only">
        <span
            class="nav-link" :class="{ active: isActive('/') }"
            @click="navigateTo('/')"
        >首页</span>
        <span
            class="nav-link" :class="{ active: isActive('/lobby') }"
            @click="navigateTo('/lobby')"
        >大厅</span>
        <span
            class="nav-link" :class="{ active: isActive('/hot') }"
            @click="navigateTo('/hot')"
        >热点</span>
        <span
            class="nav-link" :class="{ active: isActive('/publish') }"
            @click="navigateTo('/publish')"
        >发布</span>
      </nav>

      <!-- PC 搜索区 -->
      <div class="nav-search desk-only">
        <svg class="search-icon" viewBox="0 0 24 24" width="16" height="16">
          <circle cx="11" cy="11" r="7" fill="none" stroke="#aaa" stroke-width="2"/>
          <path d="M16.5 16.5L21 21" stroke="#aaa" stroke-width="2" stroke-linecap="round"/>
        </svg>
        <input type="text" placeholder="搜索..." v-model="sMessage"  @keyup.enter="SearchTo"/>
      </div>

      <!-- 用户区 -->
      <div class="nav-user" @click="JumpToMyCenter">
        <div class="user-avatar">
          <img :src="`http://localhost:8080/api/image/header/show?imageuid=${account}`" />
        </div>
        <span class="user-nick desk-only">{{ MyNick }}</span>
      </div>
    </div>
  </header>

  <!-- 手机遮罩层 -->
  <div
      class="menu-overlay"
      :class="{ open: menuOpen }"
      @click="closeMenu"
  ></div>

  <!-- 手机侧滑抽屉 -->
  <aside class="menu-drawer" :class="{ open: menuOpen }">
    <div class="drawer-head">
      <span class="drawer-title">Remark Live</span>
      <span class="drawer-close" @click="closeMenu">✕</span>
    </div>

    <div class="drawer-search">
      <svg viewBox="0 0 24 24" width="16" height="16">
        <circle cx="11" cy="11" r="7" fill="none" stroke="#aaa" stroke-width="2"/>
        <path d="M16.5 16.5L21 21" stroke="#aaa" stroke-width="2" stroke-linecap="round"/>
      </svg>
      <input type="text" placeholder="搜索..." v-model="sMessage"  @keyup.enter="SearchTo"/>
    </div>

    <nav class="drawer-menu">
      <span class="drawer-link" :class="{ active: isActive('/') }" @click="navigateTo('/')">首页</span>
      <span class="drawer-link" :class="{ active: isActive('/lobby') }" @click="navigateTo('/lobby')">点评大厅</span>
      <span class="drawer-link" :class="{ active: isActive('/hot') }" @click="navigateTo('/hot')">点评热点</span>
      <span class="drawer-link" :class="{ active: isActive('/publish') }" @click="navigateTo('/publish')">发布点评</span>
    </nav>

    <div class="drawer-footer" @click="navigateTo('/myhome')">
      <div class="user-avatar">
        <img :src="`http://localhost:8080/api/image/header/show?imageuid=${account}`" />
      </div>
      <div>
        <div class="footer-nick">{{ MyNick }}</div>
        <div class="footer-hint">查看个人中心</div>
      </div>
    </div>
  </aside>
</template>

<style scoped>
/* ===== 顶栏 ===== */
.topnav {
  width: 100%;
  background: #fff;
  border-bottom: 1px solid #eee;
  position: sticky;
  top: 0;
  z-index: 50;
}

.topnav-inner {
  max-width: 180vh;
  margin: 0 auto;
  height: 8vh;
  display: flex;
  align-items: center;
  padding: 0 2vh;
  gap: 2vh;
}

/* Logo */
.nav-logo {
  flex-shrink: 0;
  cursor: pointer;
  user-select: none;
}

.logo-text {
  font-size: 2.2vh;
  font-weight: 800;
  color: #1a1a2e;
}

.logo-img {
  width: 5vh;
  height: 5vh;
  object-fit: contain;
}

/* 显示/隐藏 */
.desk-only { display: block; }
.mob-only  { display: none;  }

/* 导航菜单 */
.nav-menu {
  display: flex;
  gap: 3vh;
  flex: 1;
}

.nav-link {
  font-size: 1.6vh;
  font-weight: 600;
  color: #888;
  cursor: pointer;
  padding: 1vh 0;
  position: relative;
  transition: color 0.2s;
  user-select: none;
  white-space: nowrap;
}

.nav-link:hover { color: #555; }
.nav-link.active { color: #1a1a2e; }

.nav-link::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: #45a0f4;
  border-radius: 1px;
  transform: scaleX(0);
  transition: transform 0.2s;
}

.nav-link.active::after { transform: scaleX(1); }

/* 搜索 */
.nav-search {
  display: flex;
  align-items: center;
  gap: 1vh;
  background: #f5f6f8;
  border-radius: 2vh;
  padding: 0.8vh 1.5vh;
  flex-shrink: 0;
  width: 22vh;
}

.search-icon { flex-shrink: 0; }

.nav-search input {
  flex: 1;
  border: none;
  background: transparent;
  outline: none;
  font-size: 1.4vh;
  color: #333;
  min-width: 0;
}

.nav-search input::placeholder { color: #aaa; }

/* 用户区 */
.nav-user {
  display: flex;
  align-items: center;
  gap: 1vh;
  cursor: pointer;
  flex-shrink: 0;
  user-select: none;
}

.user-avatar {
  width: 4vh;
  height: 4vh;
  border-radius: 50%;
  overflow: hidden;
  background: #f0f0f0;
  flex-shrink: 0;
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-nick {
  font-size: 1.4vh;
  font-weight: 600;
  color: #555;
  max-width: 10vh;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ===== 遮罩 ===== */
.menu-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.3);
  z-index: 99;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.25s;
}

.menu-overlay.open {
  opacity: 1;
  pointer-events: auto;
}

/* ===== 抽屉 ===== */
.menu-drawer {
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  width: 70vw;
  max-width: 320px;
  background: #fff;
  z-index: 100;
  transform: translateX(-100%);
  transition: transform 0.25s;
  display: flex;
  flex-direction: column;
  box-shadow: 2px 0 16px rgba(0,0,0,0.1);
}

.menu-drawer.open {
  transform: translateX(0);
}

.drawer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2.5vh 2.5vh 2vh;
  border-bottom: 1px solid #eee;
}

.drawer-title {
  font-size: 2.2vh;
  font-weight: 700;
  color: #1a1a2e;
}

.drawer-close {
  font-size: 2.5vh;
  color: #999;
  cursor: pointer;
  padding: 0.5vh;
}

/* 抽屉搜索 */
.drawer-search {
  display: flex;
  align-items: center;
  gap: 1vh;
  background: #f5f6f8;
  border-radius: 1vh;
  padding: 1.2vh 1.8vh;
  margin: 2vh;
}

.drawer-search input {
  flex: 1;
  border: none;
  background: transparent;
  outline: none;
  font-size: 1.5vh;
  color: #333;
}

.drawer-search input::placeholder { color: #aaa; }

/* 抽屉菜单 */
.drawer-menu {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 1vh 2vh;
}

.drawer-link {
  display: block;
  padding: 2vh 1vh;
  font-size: 1.8vh;
  font-weight: 600;
  color: #555;
  cursor: pointer;
  border-radius: 1vh;
  transition: background 0.15s;
}

.drawer-link:hover { background: #f5f6f8; }
.drawer-link.active { color: #45a0f4; background: #f0f5ff; }

/* 抽屉底部 */
.drawer-footer {
  display: flex;
  align-items: center;
  gap: 1.5vh;
  padding: 2vh;
  border-top: 1px solid #eee;
  cursor: pointer;
}

.drawer-footer .user-avatar {
  width: 5vh;
  height: 5vh;
}

.footer-nick {
  font-size: 1.6vh;
  font-weight: 600;
  color: #333;
}

.footer-hint {
  font-size: 1.3vh;
  color: #999;
  margin-top: 0.3vh;
}

/* ===== 响应式 ===== */
@media (max-width: 768px) {
  .desk-only { display: none;  }
  .mob-only  { display: block; }

  .topnav-inner {
    height: 7vh;
    justify-content: space-between;
    padding: 0 1.5vh;
  }

  .nav-user .user-avatar {
    width: 4.5vh;
    height: 4.5vh;
  }
}

@media (min-width: 769px) {
  .menu-overlay,
  .menu-drawer {
    display: none;
  }
}
</style>
