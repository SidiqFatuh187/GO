<template>
  <div style="position:fixed; bottom:20px; right:20px; background:#1a180f; border:1px solid #c9a84c; padding:12px 16px; border-radius:8px; z-index:9999; font-size:13px">
    API Status: <strong :style="{ color: status === 'Connected ✅' ? '#4ade80' : '#f87171' }">{{ status }}</strong>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../services/api.js'

const status = ref('Checking...')

onMounted(async () => {
  try {
    const res = await api.get('/hello')
    status.value = 'Connected ✅'
  } catch (e) {
    status.value = 'Failed ❌'
  }
})
</script>