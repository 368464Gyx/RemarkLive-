<script setup>
import { ref, watch } from "vue"
import { useRouter } from 'vue-router'

const router = useRouter()
const modeName = ref('')
const account_l = ref('')
const password_l = ref('')

const noAccount = () => {
  modeName.value = "register"
}

const emit = defineEmits(["click"])
watch(() => modeName.value, () => {
  emit("click", modeName.value)
}, true)

const loginAccount = () => {
  const loginData = new FormData()
  loginData.append('account', account_l.value)
  loginData.append('password', password_l.value)

  fetch("http://localhost:8080/api/user/login", {
    method: 'POST',
    body: loginData
  })
      .then(response => {
        if (!response.ok) {
          throw new Error('请求失败: ' + response.status)
        }
        return response.json()
      })
      .then(data => {
        console.log('登录响应:', data)
        if (data.status === 'success') {
          alert('登录成功')
          localStorage.setItem('account', data.data.account)
          localStorage.setItem('nick', data.data.nick)
          localStorage.setItem('token', data.data.token)
          router.push('/')
        } else {
          alert('登录失败: ' + data.message)
        }
      })
      .catch(error => {
        console.error('登录失败:', error)
        alert('登录失败，请检查网络连接或联系管理员')
      })
}
</script>

<template>
  <div class="containerL">
    <h2 class="form-title">登 录</h2>
    <input type="text" placeholder="用户名" id="account" v-model="account_l">
    <input type="password" placeholder="密码" id="password" v-model="password_l">
    <button @click="loginAccount">登录</button>
    <div class="ifHaventaccount" @click="noAccount">没有账号？点击注册</div>
  </div>
</template>

<style scoped>
.containerL {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.form-title {
  font-size: 2.8vh;
  font-weight: 500;
  color: #1a1a1a;
  text-align: center;
  margin-bottom: 4vh;
  letter-spacing: 0.2em;
}

.containerL > input {
  width: 100%;
  height: 5.5vh;
  border: 1px solid #e0e0e0;
  border-radius: 0.5vh;
  padding: 0 1.8vh;
  background-color: #fafafa;
  font-size: 1.6vh;
  color: #333;
  outline: none;
  transition: all 0.2s;
  margin-bottom: 2vh;
}

.containerL > input:focus {
  border-color: #333;
  background-color: #fff;
}

.containerL > input::placeholder {
  color: #999;
  font-size: 1.5vh;
}

button {
  width: 100%;
  height: 5.5vh;
  margin: 1vh 0 2vh 0;
  border: none;
  border-radius: 0.5vh;
  background-color: #1a1a1a;
  color: white;
  font-size: 1.7vh;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  letter-spacing: 0.1em;
}

button:hover {
  background-color: #333;
}

button:active {
  transform: scale(0.98);
}

.ifHaventaccount {
  color: #666;
  font-size: 1.5vh;
  text-align: center;
  cursor: pointer;
  transition: color 0.2s;
  margin-top: 1vh;
}

.ifHaventaccount:hover {
  color: #1a1a1a;
}
</style>

