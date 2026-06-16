<script setup>
import { useRouter, useRoute } from 'vue-router'
import { computed } from 'vue'
import NavTop from './components/TopNav.vue'

const route = useRoute()

// 不需要导航栏的页面
const hideNavRoutes = ['/login', '/myhome', '/project']
const showNav = computed(() => !hideNavRoutes.includes(route.path))
</script>

<template>
  <NavTop v-if="showNav" />
  <div class="container">
    <router-view />
  </div>
</template>

<style scoped>
.container{
  width: 90%;
  margin: 0 auto;
  background-color: #f4f4f4;
}
</style>
