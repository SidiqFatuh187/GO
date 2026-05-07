<template>
  <div class="min-h-screen flex items-center justify-center" style="background:#0a0906">
    <div class="w-full max-w-sm p-8 rounded-sm" style="background:#1a180f; border:1px solid rgba(201,168,76,0.2)">
      <!-- Logo -->
      <div class="flex items-center gap-2 mb-8 justify-center">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
          <path d="M12 2L2 7l10 5 10-5-10-5z" fill="#c9a84c"/>
          <path d="M2 17l10 5 10-5M2 12l10 5 10-5" stroke="#c9a84c" stroke-width="1.5"/>
        </svg>
        <span class="font-display text-xl font-semibold tracking-wider" style="color:#f0ead6">Nuvora</span>
      </div>

      <h1 class="font-display text-3xl font-light mb-1 text-center" style="color:#f0ead6">Selamat datang</h1>
      <p class="text-xs text-center mb-8 tracking-wide" style="color:#6b6555">Masuk ke dashboard kamu</p>

      <div class="flex flex-col gap-4">
        <div>
          <label class="text-xs tracking-widest uppercase mb-2 block" style="color:#6b6555">Email</label>
          <input
            v-model="form.email"
            type="email"
            placeholder="kamu@email.com"
            class="w-full px-4 py-3 rounded-sm text-sm outline-none"
            style="background:#0a0906; border:1px solid rgba(201,168,76,0.2); color:#f0ead6"
          />
        </div>
        <div>
          <label class="text-xs tracking-widest uppercase mb-2 block" style="color:#6b6555">Password</label>
          <input
            v-model="form.password"
            type="password"
            placeholder="••••••••"
            class="w-full px-4 py-3 rounded-sm text-sm outline-none"
            style="background:#0a0906; border:1px solid rgba(201,168,76,0.2); color:#f0ead6"
          />
        </div>
        <p class="text-xs text-center" style="color:#6b6555">
                belum punya akun?
                <router-link to="/register" style="color:#c9a84c" class="hover:underline">Daftar di sini</router-link>
              </p>
        <button @click="login" class="btn-primary w-full py-3 rounded-sm mt-2">
          Masuk
        </button>

        <p v-if="error" class="text-xs text-center" style="color:#f87171">{{ error }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const form = reactive({ email: '', password: '' })
const error = ref('')
const loading = ref(false)

const login = async () => {
  if (!form.email || !form.password) {
    error.value = 'Email dan password wajib diisi'
    return
  }

  loading.value = true
  error.value = ''

  try {
    const res = await fetch('http://localhost:8080/api/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form),
    })

    const data = await res.json()

    if (!res.ok) {
      error.value = data.error || 'Login gagal'
      return
    }

    localStorage.setItem('user_id', data.user_id)
    router.push('/')

  } catch (e) {
    error.value = 'Tidak bisa konek ke server'
  } finally {
    loading.value = false
  }
}
</script>