<script setup>
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const searchQuery = ref('')
const SearchList = ref([])
const loading = ref(false)

const SearchListHandler = (q) => {
  if (!q || !q.trim()) {
    SearchList.value = []
    return
  }

  loading.value = true
  fetch(`http://localhost:8080/api/search?search=${encodeURIComponent(q)}`, { method: 'GET' })
      .then(res => {
        if (!res.ok) throw new Error('Network response was not ok');
        return res.json();
      })
      .then(data => {
        console.log('搜索结果:', data)
        SearchList.value = data.data || []
        searchQuery.value = q
      })
      .catch(error => {
        console.error('搜索失败:', error);
        SearchList.value = []
      })
      .finally(() => {
        loading.value = false
      })
}

const fetchData = (query) => {
  SearchListHandler(query)
}

watch(
    () => route.query.q,
    (newQuery) => {
      fetchData(newQuery)
    },
    { immediate: true }
)

const JumpToByID = (Uid) => {
  router.push({ path: '/project', query: { uid: Uid } })
  console.log('跳转项目页面:', Uid)
}
</script>

<template>
  <div class="search-page">
    <h2>搜索结果</h2>
    <p v-if="searchQuery">搜索关键词: {{ searchQuery }}</p>
    <p v-else>请输入搜索内容</p>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else-if="SearchList.length > 0" class="search-list">
      <div v-for="(item, index) in SearchList" :key="index" class="search-item" @click="JumpToByID(item.pid)">
        <div class="sImage">
          <img
              v-if="item.pid"
              :src="`http://localhost:8080/api/tools/image/find?imageName=${encodeURIComponent(String(item.pid))}`"
              loading="lazy"
              :alt="item.title"
          />
        </div>
        <div class="sMessage">
          <div class="title">{{item.title}}</div>
          <div class="content">{{item.description}}</div>
          <div class="time">{{ item.time }}</div>
        </div>
      </div>
    </div>

    <div v-else-if="searchQuery" class="no-result">
      未找到相关结果
    </div>
  </div>
</template>


<style scoped>
.search-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 30px 20px;
  min-height: calc(100vh - 80px);
}

h2 {
  font-size: 24px;
  color: #1a1a2e;
  margin-bottom: 20px;
  font-weight: 600;
}

p {
  font-size: 16px;
  color: #666;
  margin-bottom: 25px;
}

.loading,
.no-result {
  text-align: center;
  color: #999;
  padding: 60px 20px;
  font-size: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-top: 20px;
}

.search-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
  margin-top: 20px;
}

.search-item {
  display: flex;
  gap: 20px;
  padding: 20px;
  background: #fff;
  border: 1px solid #e8e8e8;
  border-radius: 12px;
  transition: all 0.3s ease;
  cursor: pointer;
}

.search-item:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
  border-color: #d0d0d0;
  transform: translateY(-2px);
}

.sImage {
  flex-shrink: 0;
  width: 120px;
  height: 120px;
  border-radius: 8px;
  overflow: hidden;
  background: #f5f5f5;
}

.sImage img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.search-item:hover .sImage img {
  transform: scale(1.05);
}

.sMessage {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  min-width: 0;
}

.title {
  font-size: 18px;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 10px;
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.content {
  font-size: 14px;
  color: #666;
  line-height: 1.6;
  margin-bottom: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
}

.time {
  font-size: 12px;
  color: #999;
  margin-top: auto;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .search-page {
    padding: 20px 15px;
  }

  h2 {
    font-size: 20px;
  }

  .search-item {
    flex-direction: column;
    padding: 15px;
  }

  .sImage {
    width: 100%;
    height: 200px;
  }

  .title {
    font-size: 16px;
  }

  .content {
    font-size: 13px;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .search-page {
    padding: 25px 20px;
  }

  .sImage {
    width: 100px;
    height: 100px;
  }
}
</style>

