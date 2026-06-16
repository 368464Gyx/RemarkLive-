<script setup>
import login from './components/login.vue'
import register from './components/register.vue'
import { ref } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const ModeReceive = ref("login")

const ClickMode = (val) => {
  ModeReceive.value = val
}

const backHtml = () => {
  router.push('/')
}
</script>

<template>
  <img src="./assets/back.png" id="back" @click="backHtml">
  <div class="container">
    <div class="introduce">
      <h1>点评系统</h1>
    </div>
    <div class="sw_mode">
      <login @click="ClickMode" v-if="ModeReceive === 'login'"/>
      <register @click="ClickMode" v-else />
    </div>
  </div>
</template>

<style scoped>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

#back {
  width: 5vh;
  height: 5vh;
  position: fixed;
  left: 3vh;
  top: 3vh;
  cursor: pointer;
  z-index: 100;
  transition: opacity 0.2s;
}

#back:hover {
  opacity: 0.6;
}

.container {
  width: 100%;
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background-color: #f5f5f5;
}

.introduce {
  position: absolute;
  top: 20%;
  left: 50%;
  transform: translateX(-50%);
  text-align: center;
}

.introduce h1 {
  font-size: 4vh;
  font-weight: 600;
  color: #1a1a1a;
  letter-spacing: 0.15em;
}

.sw_mode {
  width: 48vh;
  min-height: 52vh;
  background: #ffffff;
  border-radius: 1vh;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  padding: 4vh 4.5vh;
}

@media (max-width: 768px) {
  .introduce h1 {
    font-size: 3vh;
  }

  .sw_mode {
    width: 90%;
    max-width: 42vh;
    padding: 3.5vh;
  }

  #back {
    width: 4vh;
    height: 4vh;
    left: 2vh;
    top: 2vh;
  }
}
</style>

