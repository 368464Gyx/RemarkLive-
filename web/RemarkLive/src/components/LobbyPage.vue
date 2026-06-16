<script setup>
import Nav from './Lobby/nav.vue'
import Thing from './Lobby/thing.vue'
import Human from "./Lobby/human.vue"
import Objects from "./Lobby/objects.vue"
import { ref } from "vue"

const LobbyNavReceive = ref("thing")

const Lobby_name = (val) => {
  LobbyNavReceive.value = val
}
</script>

<template>
  <div class="lobby-page">
    <div class="lobby-header">
      <h2 class="lobby-title">点评广场</h2>
      <p class="lobby-subtitle">发现精彩点评</p>
    </div>

    <div class="lobby-content">
      <Nav @click="Lobby_name" />
      <div class="lobby-show">
        <Thing v-if="LobbyNavReceive === 'thing'" />
        <Human v-else-if="LobbyNavReceive === 'human'" />
        <Objects v-else-if="LobbyNavReceive === 'objects'" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.lobby-page {
  width: 100%;
  min-height: 80vh;
  padding: 3vh 2vh;
}

.lobby-header {
  text-align: center;
  margin-bottom: 3vh;
}

.lobby-title {
  font-size: 3vh;
  font-weight: 700;
  color: #1a1a2e;
  margin: 0 0 0.5vh 0;
  letter-spacing: 1px;
}

.lobby-subtitle {
  font-size: 1.5vh;
  color: #999;
  margin: 0;
}

.lobby-content {
  max-width: 160vh;
  margin: 0 auto;
}

.lobby-show {
  padding: 1vh 0;
}
</style>
