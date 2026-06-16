<script setup>
import Slideshow from "./HomePage/slideshow.vue";

const token = localStorage.getItem('token')
console.log("token:================>",token)
</script>

<template>
  <div class="PublicityBox">
    欢迎使用 RemarkLive 点评生活网页~~~
  </div>
  <Slideshow />
</template>

<style scoped>
.PublicityBox {
  text-align: center;
  padding: 3vh 2vh;
  background: linear-gradient(135deg, #d1d1d1 0%, #d4edfa 100%);
  color: #2d1832;
  font-size: 2.8vh;
  font-weight: 600;
  letter-spacing: 0.1em;
  border-radius: 1.5vh;
  margin-bottom: 3vh;
  box-shadow: 0 0.5vh 2vh rgba(102, 126, 234, 0.3);
}
</style>
