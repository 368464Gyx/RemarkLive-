<script setup>
import { ref } from "vue"

const activeTab = ref("thing")

const emit = defineEmits(["click"])

const selectTab = (tab) => {
  activeTab.value = tab
  emit("click", tab)
}
</script>

<template>
  <div class="lobby-nav">
    <div
        class="nav-item"
        :class="{ active: activeTab === 'thing' }"
        @click="selectTab('thing')"
    >事件</div>
    <div
        class="nav-item"
        :class="{ active: activeTab === 'human' }"
        @click="selectTab('human')"
    >人物</div>
    <div
        class="nav-item"
        :class="{ active: activeTab === 'objects' }"
        @click="selectTab('objects')"
    >物品</div>
  </div>
</template>

<style scoped>
.lobby-nav {
  display: flex;
  background: #fff;
  border-bottom: 2px solid #eee;
  margin-bottom: 2.5vh;
}

.nav-item {
  flex: 1;
  text-align: center;
  padding: 2vh 0;
  font-size: 1.8vh;
  font-weight: 600;
  color: #999;
  cursor: pointer;
  position: relative;
  transition: color 0.2s;
  user-select: none;
}

.nav-item:hover {
  color: #666;
}

.nav-item.active {
  color: #1a1a2e;
}

.nav-item.active::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 30%;
  right: 30%;
  height: 3px;
  background: #45a0f4;
  border-radius: 2px;
}
</style>
