<template>
  <div class="time-page">
    <h1>当前时间</h1>
    <p class="time">{{ currentTime }}</p>
    <p class="date">{{ currentDate }}</p>
  </div>
</template>

<script>
import { ref, onMounted, onUnmounted } from 'vue' 

export default {
  name: 'TimePage',
  setup() {
    const currentTime = ref('')
    const currentDate = ref('')
    let timer = null

    const updateTime = () => {
      const now = new Date()
      currentTime.value = now.toLocaleTimeString()
      currentDate.value = now.toLocaleDateString()
    }

    onMounted(() => {
      updateTime()
      timer = setInterval(updateTime, 1000)
    })

    onUnmounted(() => {
      if (timer) clearInterval(timer)
    })

    return { currentTime, currentDate }
  }
}
</script>

<style scoped>
.time-page {
  text-align: center;
  padding: 40px;
}
.time {
  font-size: 48px;
  font-weight: bold;
  color: #42b983;
}
.date {
  font-size: 24px;
  color: #666;
  margin-top: 10px;
}
</style>
