<script setup>
import { ref } from "vue"

const props = defineProps({
  uid: { type: String, required: true }
})

const emit = defineEmits(['close', 'success'])

const remarkText = ref('')
const submitting = ref(false)

const cancelIssuesBTN = () => {
  emit('close')
}

const releaseremarkTools = () => {
  if (!remarkText.value.trim()) {
    alert('请输入评论内容')
    return
  }

  submitting.value = true

  const formData = new FormData()
  formData.append('comment', remarkText.value)
  formData.append('uid', props.uid)
  formData.append('account', localStorage.getItem('account'))

  fetch("http://localhost:8080/api/comment/add", {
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
            emit('success')
          } else {
            alert('发布失败: ' + data.message)
          }
        } catch (e) {
          alert('服务器返回数据格式错误')
        }
      })
      .catch(() => {
        alert('网络错误，请检查后端服务')
      })
      .finally(() => {
        submitting.value = false
      })
}
</script>

<template>
  <div class="remark-box">
    <h3 class="remark-title">发表评论</h3>
    <textarea
        class="remark-textarea"
        v-model="remarkText"
        placeholder="写下你的看法..."
        maxlength="500"
    ></textarea>
    <div class="remark-counter">{{ remarkText.length }}/500</div>
    <div class="remark-buttons">
      <button class="btn-cancel" @click="cancelIssuesBTN">取消</button>
      <button class="btn-submit" :disabled="submitting" @click="releaseremarkTools">
        {{ submitting ? '发布中...' : '发布' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.remark-box {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.remark-title {
  font-size: 2vh;
  font-weight: 600;
  color: #1a1a2e;
  margin: 0 0 2vh 0;
}

.remark-textarea {
  flex: 1;
  width: 100%;
  border: 2px solid #eee;
  border-radius: 1vh;
  padding: 1.5vh;
  font-size: 1.6vh;
  color: #333;
  resize: none;
  outline: none;
  box-sizing: border-box;
  font-family: inherit;
  line-height: 1.6;
  transition: border-color 0.2s;
}

.remark-textarea:focus {
  border-color: #45a0f4;
}

.remark-textarea::placeholder {
  color: #bbb;
}

.remark-counter {
  text-align: right;
  font-size: 1.2vh;
  color: #aaa;
  margin: 0.5vh 0 2vh 0;
}

.remark-buttons {
  display: flex;
  gap: 1.5vh;
}

.remark-buttons button {
  flex: 1;
  padding: 1.5vh 0;
  border-radius: 1vh;
  font-size: 1.7vh;
  font-weight: 600;
  cursor: pointer;
  border: none;
  transition: background 0.2s;
}

.btn-cancel {
  background: #f0f0f0;
  color: #666;
}

.btn-cancel:hover {
  background: #e0e0e0;
}

.btn-submit {
  background: #45a0f4;
  color: #fff;
}

.btn-submit:hover {
  background: #3085d4;
}

.btn-submit:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
