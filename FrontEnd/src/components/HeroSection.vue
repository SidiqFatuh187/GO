<template>
  <section class="relative min-h-screen flex flex-col items-center justify-center pt-16 overflow-hidden">
    <!-- Orbs -->
    <div class="orb w-96 h-96 top-20 -left-32" style="background:rgba(180,120,30,0.18)"></div>
    <div class="orb w-80 h-80 bottom-20 -right-20" style="background:rgba(120,80,10,0.14)"></div>
    <div class="orb w-64 h-64 top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2" style="background:rgba(150,100,20,0.1)"></div>

    <!-- Grid lines -->
    <div class="absolute inset-0" style="opacity:0.03; background-image:linear-gradient(rgba(201,168,76,1) 1px,transparent 1px),linear-gradient(90deg,rgba(201,168,76,1) 1px,transparent 1px); background-size:60px 60px;"></div>

    <div class="relative z-10 text-center max-w-5xl mx-auto px-6">
      <!-- Badge -->
      <div class="inline-flex mb-8 reveal" ref="badge">
        <span class="tag">✦ Platform Baru Tersedia</span>
      </div>

      <!-- Headline -->
      <h1 class="font-display text-6xl md:text-8xl lg:text-9xl font-light leading-none mb-6 reveal" style="color:#f0ead6">
        Bangun<br/>
        <em class="text-gold-gradient not-italic font-semibold">Masa Depan</em><br/>
        Bersama Kami
      </h1>

      <!-- Subheading -->
      <p class="text-lg md:text-xl max-w-2xl mx-auto mb-12 leading-relaxed reveal" style="color:#6b6555">
        Platform kecerdasan buatan yang dirancang untuk tim modern — otomatiskan alur kerja,
        percepat inovasi, dan raih hasil luar biasa.
      </p>

      <!-- Buttons -->
      <div class="flex flex-col sm:flex-row gap-4 justify-center reveal">
        <a href="#" class="btn-primary px-8 py-4 rounded-sm text-center">Mulai Sekarang — Gratis</a>
        <a href="#" class="btn-ghost px-8 py-4 rounded-sm text-center flex items-center justify-center gap-2">
          <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24">
            <circle cx="12" cy="12" r="10"/><path d="M10 8l6 4-6 4V8z" fill="currentColor"/>
          </svg>
          Lihat Demo
        </a>
      </div>

      <!-- Stats -->
      <div class="mt-20 grid grid-cols-3 gap-8 max-w-2xl mx-auto reveal">
        <div v-for="stat in stats" :key="stat.label" class="text-center">
          <div class="font-display text-4xl md:text-5xl font-semibold text-gold-gradient mb-1" style="line-height:1">{{ stat.value }}</div>
          <div class="text-xs tracking-widest uppercase" style="color:#6b6555">{{ stat.label }}</div>
        </div>
      </div>
    </div>

    <!-- Scroll indicator -->
    <div class="absolute bottom-8 left-1/2 -translate-x-1/2 scroll-indicator flex flex-col items-center gap-2" style="opacity:0.4">
      <span class="text-xs tracking-widest uppercase" style="color:#6b6555">Scroll</span>
      <svg width="14" height="20" fill="none" stroke="#c9a84c" stroke-width="1.5">
        <path d="M7 1v18M1 13l6 6 6-6"/>
      </svg>
    </div>
  </section>
</template>

<script setup>
import { onMounted } from 'vue'
import { useReveal } from '../composables/useReveal.js'

const stats = [
  { value: '50K+', label: 'Pengguna Aktif' },
  { value: '99.9%', label: 'Uptime' },
  { value: '4.9★', label: 'Rating' },
]

useReveal()
</script>