<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const humanHot = ref({ pid: '', title: '' })
const objectsHot = ref({ pid: '', title: '' })
const thingHot = ref({ pid: '', title: '' })

const currentIndex = ref(0)
const carouselItems = ref([])
let autoplayTimer = null

const GetMaxHot = (TypeText) => {
  return new Promise((resolve, reject) => {
    const TypeData = new FormData()
    TypeData.append('type', TypeText)
    fetch("http://localhost:8080/api/tools/query/project/maxtype", {
      method: 'POST',
      body: TypeData
    })
        .then(response => {
          if (!response.ok) {
            throw new Error('请求失败: ' + response.status)
          }
          return response.json()
        })
        .then(data => {
          if (data.code === 200 && data.data) {
            resolve(data.data)
          } else {
            reject(new Error(data.message))
          }
        })
        .catch(error => {
          console.error('获取失败:', error)
          reject(error)
        })
  })
}

const nextSlide = () => {
  if (carouselItems.value.length === 0) return
  currentIndex.value = (currentIndex.value + 1) % carouselItems.value.length
}

const prevSlide = () => {
  if (carouselItems.value.length === 0) return
  currentIndex.value = currentIndex.value === 0
      ? carouselItems.value.length - 1
      : currentIndex.value - 1
}

const goToSlide = (index) => {
  currentIndex.value = index
}

const startAutoplay = () => {
  stopAutoplay()
  autoplayTimer = setInterval(nextSlide, 4000)
}

const stopAutoplay = () => {
  if (autoplayTimer) {
    clearInterval(autoplayTimer)
    autoplayTimer = null
  }
}

onMounted(async () => {
  try {
    const [humanData, objectsData, thingData] = await Promise.all([
      GetMaxHot('human'),
      GetMaxHot('objects'),
      GetMaxHot('thing')
    ])

    humanHot.value = humanData || { pid: '', title: '' }
    objectsHot.value = objectsData || { pid: '', title: '' }
    thingHot.value = thingData || { pid: '', title: '' }

    carouselItems.value = [
      { ...humanHot.value, type: '人物' },
      { ...objectsHot.value, type: '物品' },
      { ...thingHot.value, type: '事件' }
    ]

    startAutoplay()
  } catch (error) {
    console.error('加载热门数据失败:', error)
  }
})

onUnmounted(() => {
  stopAutoplay()
})

const JumpTo = (Uid) => {
  router.push({ path: '/project', query: { uid: Uid } })
}
</script>

<template>
  <div class="HotSlideshow" @mouseenter="stopAutoplay" @mouseleave="startAutoplay">
    <div class="carousel-container">
      <div class="carousel-track" :style="{ transform: `translateX(-${currentIndex * 100}%)` }">
        <div v-for="(item, index) in carouselItems" :key="index" class="Hot-Item" @click="JumpTo(item.pid)">
          <div class="Hot-Item-Image">
            <img
                v-if="item.pid"
                :src="`http://localhost:8080/api/tools/image/find?imageName=${encodeURIComponent(String(item.pid))}`"
                loading="lazy"
                :alt="item.title"
            />
            <div v-else class="placeholder">暂无图片</div>
          </div>
          <div class="HotContent">
            <span class="HotType">{{ item.type }}</span>
            <div class="HotTitle">{{ item.title || '加载中...' }}</div>
          </div>
        </div>
      </div>

      <button class="carousel-btn prev-btn" @click="prevSlide">
        <svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="2.5">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
      </button>

      <button class="carousel-btn next-btn" @click="nextSlide">
        <svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="2.5">
          <polyline points="9 18 15 12 9 6"></polyline>
        </svg>
      </button>

      <div class="carousel-indicators">
        <button
            v-for="(item, index) in carouselItems"
            :key="index"
            class="indicator"
            :class="{ active: index === currentIndex }"
            @click="goToSlide(index)"
        ></button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.HotSlideshow {
  position: relative;
  width: 100%;
  max-width: 120vh;
  margin: 0 auto;
  padding: 0 2vh;
}

.carousel-container {
  position: relative;
  width: 100%;
  overflow: hidden;
  border-radius: 2vh;
  box-shadow: 0 0.5vh 2.5vh rgba(0, 0, 0, 0.15);
}

.carousel-track {
  display: flex;
  transition: transform 0.5s cubic-bezier(0.4, 0, 0.2, 1);
}

.Hot-Item {
  min-width: 100%;
  flex-shrink: 0;
  background: #ffffff;
}

.Hot-Item-Image {
  width: 100%;
  height: 45vh;
  overflow: hidden;
  position: relative;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
}

.Hot-Item-Image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.5s ease;
}

.Hot-Item:hover .Hot-Item-Image img {
  transform: scale(1.05);
}

.placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #999;
  font-size: 2vh;
  background: linear-gradient(135deg, #e0e0e0 0%, #f5f5f5 100%);
}

.HotContent {
  padding: 2.5vh 3vh;
  background: white;
}

.HotType {
  display: inline-block;
  padding: 0.5vh 1.5vh;
  background: linear-gradient(135deg, #d1d1d1 0%, #d4edfa 100%);
  color: #3c3b3b;
  font-size: 1.4vh;
  font-weight: 600;
  border-radius: 2vh;
  margin-bottom: 1.5vh;
}

.HotTitle {
  font-size: 2.2vh;
  font-weight: 600;
  color: #2d3748;
  line-height: 1.6;
  word-break: break-word;
}

.carousel-btn {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  background: rgba(255, 255, 255, 0.95);
  border: none;
  width: 6vh;
  height: 6vh;
  border-radius: 50%;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #667eea;
  box-shadow: 0 0.3vh 1.5vh rgba(0, 0, 0, 0.2);
  transition: all 0.3s ease;
  z-index: 10;
}

.carousel-btn:hover {
  background: white;
  box-shadow: 0 0.5vh 2vh rgba(102, 126, 234, 0.4);
  transform: translateY(-50%) scale(1.1);
}

.prev-btn {
  left: 2vh;
}

.next-btn {
  right: 2vh;
}

.carousel-indicators {
  position: absolute;
  bottom: 2vh;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 1vh;
  z-index: 10;
}

.indicator {
  width: 1.2vh;
  height: 1.2vh;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.6);
  border: 0.2vh solid rgba(255, 255, 255, 0.8);
  cursor: pointer;
  transition: all 0.3s ease;
  padding: 0;
}

.indicator:hover {
  background: rgba(255, 255, 255, 0.9);
  transform: scale(1.2);
}

.indicator.active {
  background: white;
  width: 3vh;
  border-radius: 1vh;
  box-shadow: 0 0.2vh 1vh rgba(255, 255, 255, 0.5);
}

@media (max-width: 768px) {
  .PublicityBox {
    font-size: 2.2vh;
    padding: 2.5vh 2vh;
  }

  .HotSlideshow {
    padding: 0 1vh;
  }

  .Hot-Item-Image {
    height: 30vh;
  }

  .HotContent {
    padding: 2vh;
  }

  .HotType {
    font-size: 1.2vh;
    padding: 0.4vh 1.2vh;
  }

  .HotTitle {
    font-size: 1.8vh;
  }

  .carousel-btn {
    width: 4.5vh;
    height: 4.5vh;
  }

  .carousel-btn svg {
    width: 24px;
    height: 24px;
  }

  .prev-btn {
    left: 1vh;
  }

  .next-btn {
    right: 1vh;
  }

  .carousel-indicators {
    bottom: 1.5vh;
  }

  .indicator {
    width: 1vh;
    height: 1vh;
  }

  .indicator.active {
    width: 2.5vh;
  }
}

@media (min-width: 1200px) {
  .HotSlideshow {
    max-width: 140vh;
  }

  .Hot-Item-Image {
    height: 50vh;
  }

  .HotTitle {
    font-size: 2.5vh;
  }
}
</style>