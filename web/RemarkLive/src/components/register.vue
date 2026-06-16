<script setup>
import {ref,watch} from "vue";

const Vaccount = ref('')
const Vnick = ref('')
const Vpassword = ref('')
const handleRegister = () => {
  // 创建FormData对象，使用application/x-www-form-urlencoded格式
  const formData = new FormData()
  formData.append('nick', Vnick.value)
  formData.append('account', Vaccount.value)
  formData.append('password', Vpassword.value)

  fetch("http://localhost:8080/api/user/add",{
    method:'POST',
    // 不需要设置Content-Type，FormData会自动处理
    body: formData
  })
      .then(response => {
        if (!response.ok) {
          throw new Error('请求失败: ' + response.status)
        }
        return response.json()
      })
      .then(data => {
        console.log('注册响应:', data)
        if (data.status === 'success') {
          alert('注册成功')
          location.reload()
        } else {
          alert('注册失败: ' + data.message)
        }
      })
      .catch(error => {
        console.error('注册失败:', error)
        alert('注册失败，请检查网络连接或联系管理员')
      })
}
const modeName = ref('')
const haveAccount = ()=>{
  modeName.value = "login"
}
const emit = defineEmits(["click"])
watch(() => modeName.value, ()=>{
  emit("click",modeName.value)
}, true)
</script>

<template>
  <div class="containerR">
    <h2 class="form-title">注 册</h2>
    <input type="text" placeholder="注册账户" id="account" v-model="Vaccount">
    <input type="text" placeholder="昵称" id="nick" v-model="Vnick">
    <input type="password" placeholder="密码" id="init_password" v-model="Vpassword">
    <button id="registerBtn" @click="handleRegister">注册</button>
    <div class="ifHaveaccount" @click="haveAccount">已有账号？点击登录</div>
  </div>
</template>

<style scoped>
.containerR {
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

.containerR > input {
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

.containerR > input:focus {
  border-color: #333;
  background-color: #fff;
}

.containerR > input::placeholder {
  color: #999;
  font-size: 1.5vh;
}

#registerBtn {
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

#registerBtn:hover {
  background-color: #333;
}

#registerBtn:active {
  transform: scale(0.98);
}

.ifHaveaccount {
  color: #666;
  font-size: 1.5vh;
  text-align: center;
  cursor: pointer;
  transition: color 0.2s;
  margin-top: 1vh;
}

.ifHaveaccount:hover {
  color: #1a1a1a;
}
input{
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
input:focus {
  border-color: #333;
  background-color: #fff;
}

input::placeholder {
  color: #999;
  font-size: 1.5vh;
}
</style>

