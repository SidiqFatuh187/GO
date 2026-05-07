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

      <h1 class="font-display text-3xl font-light mb-1 text-center" style="color:#f0ead6">Buat akun</h1>
      <p class="text-xs text-center mb-8 tracking-wide" style="color:#6b6555">Daftar untuk mulai menggunakan Nuvora</p>

      <div class="flex flex-col gap-4">
        <div>
          <label class="text-xs tracking-widest uppercase mb-2 block" style="color:#6b6555">Nama</label>
          <input
            v-model="form.name"
            type="text"
            placeholder="Nama kamu"
            class="w-full px-4 py-3 rounded-sm text-sm outline-none"
            style="background:#0a0906; border:1px solid rgba(201,168,76,0.2); color:#f0ead6"
          />
        </div>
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
        <div>
          <label class="text-xs tracking-widest uppercase mb-2 block" style="color:#6b6555">Konfirmasi Password</label>
          <input
            v-model="form.confirmPassword"
            type="password"
            placeholder="••••••••"
            class="w-full px-4 py-3 rounded-sm text-sm outline-none"
            style="background:#0a0906; border:1px solid rgba(201,168,76,0.2); color:#f0ead6"
          />
        </div>

        <button
          @click="register"
          :disabled="loading"
          class="btn-primary w-full py-3 rounded-sm mt-2"
          :style="loading ? 'opacity:0.6; cursor:not-allowed' : ''"
        >
          {{ loading ? 'Mendaftarkan...' : 'Daftar' }}
        </button>

        <p v-if="error" class="text-xs text-center" style="color:#f87171">{{ error }}</p>

        <p class="text-xs text-center" style="color:#6b6555">
          Sudah punya akun?
          <router-link to="/login" style="color:#c9a84c" class="hover:underline">Masuk di sini</router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const form = reactive({ name: '', email: '', password: '', confirmPassword: '' })
const error = ref('')
const loading = ref(false)

const register = async () => {
  // Validasi
  if (!form.name || !form.email || !form.password || !form.confirmPassword) {
    error.value = 'Semua field wajib diisi'
    return
  }
  if (form.password !== form.confirmPassword) {
    error.value = 'Password dan konfirmasi password tidak cocok'
    return
  }
  if (form.password.length < 6) {
    error.value = 'Password minimal 6 karakter'
    return
  }

  loading.value = true
  error.value = ''

  try {
    const res = await fetch('http://localhost:8080/api/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: form.name,
        email: form.email,
        password: form.password,
      }),
    })

    const data = await res.json()

    if (!res.ok) {
      error.value = data.error || 'Registrasi gagal'
      return
    }

    localStorage.setItem('user_id', data.user_id)
    router.push('/')  // redirect ke Dashboard

  } catch (e) {
    error.value = 'Tidak bisa konek ke server'
  } finally {
    loading.value = false
  }
}
</script>