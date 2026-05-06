<template>
  <nav class="fixed top-0 left-0 right-0 z-50 nav-glass" :class="{ 'shadow-2xl': scrolled }">
    <div class="max-w-7xl mx-auto px-6 lg:px-12 h-16 flex items-center justify-between">
      <!-- Logo -->
      <div class="flex items-center gap-2">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
          <path d="M12 2L2 7l10 5 10-5-10-5z" fill="#c9a84c" opacity="0.9"/>
          <path d="M2 17l10 5 10-5M2 12l10 5 10-5" stroke="#c9a84c" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
        <span class="font-display text-xl font-semibold tracking-wider" style="color:#f0ead6">Nuvora</span>
      </div>

      <!-- Desktop Nav -->
      <div class="hidden md:flex items-center gap-8 text-sm" style="color:#6b6555">
        <a v-for="item in navItems" :key="item" href="#" class="hover-line hover:text-cream transition-colors duration-200"
           style="--tw-text-opacity:1">{{ item }}</a>
      </div>

      <!-- CTA -->
      <div class="hidden md:flex items-center gap-3">
        <a href="#" class="btn-ghost px-5 py-2 rounded-sm">Masuk</a>
        <a href="#" class="btn-primary px-5 py-2 rounded-sm">Mulai Gratis</a>
      </div>

      <!-- Mobile toggle -->
      <button @click="mobileOpen = !mobileOpen" class="md:hidden p-1" style="color:#f0ead6">
        <svg v-if="!mobileOpen" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.5">
          <path d="M3 6h18M3 12h18M3 18h18"/>
        </svg>
        <svg v-else width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.5">
          <path d="M18 6L6 18M6 6l12 12"/>
        </svg>
      </button>
    </div>

    <!-- Mobile menu -->
    <div v-if="mobileOpen" class="md:hidden px-6 py-6 flex flex-col gap-5"
         style="border-top: 1px solid rgba(201,168,76,0.1)">
      <a v-for="item in navItems" :key="item" href="#"
         class="text-sm transition-colors" style="color:#6b6555">{{ item }}</a>
      <div class="pt-2 flex flex-col gap-3">
        <a href="#" class="btn-ghost px-5 py-2.5 rounded-sm text-center">Masuk</a>
        <a href="#" class="btn-primary px-5 py-2.5 rounded-sm text-center">Mulai Gratis</a>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const scrolled   = ref(false)
const mobileOpen = ref(false)

const navItems = ['Produk', 'Solusi', 'Harga', 'Blog', 'Tentang']

const onScroll = () => { scrolled.value = window.scrollY > 20 }
onMounted(()   => window.addEventListener('scroll', onScroll, { passive: true }))
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<style scoped>
.nav-glass {
  background: rgba(10, 9, 6, 0.7);
  backdrop-filter: blur(20px);
  border-bottom: 1px solid rgba(201, 168, 76, 0.1);
  transition: box-shadow 0.3s ease;
}
</style>