<template>
  <section class="py-24 px-6 lg:px-12 relative overflow-hidden">
    <div class="orb w-96 h-96 -top-20 left-1/2 -translate-x-1/2" style="background:rgba(180,120,30,0.18)"></div>
    <div class="max-w-3xl mx-auto text-center relative z-10 reveal">
      <h2 class="font-display text-5xl md:text-7xl font-light mb-6" style="color:#f0ead6">
        Siap untuk<br/>
        <span class="text-gold-gradient font-semibold italic">mulai hari ini?</span>
      </h2>
      <p class="mb-10" style="color:#6b6555">
        Bergabunglah dengan 50.000+ pengguna yang telah mengubah cara kerja mereka.
      </p>
      <div class="flex flex-col sm:flex-row gap-4 justify-center">
        <a href="#" class="btn-primary px-10 py-4 rounded-sm">Daftar Gratis — Tanpa Kartu Kredit</a>
        <a href="#" class="btn-ghost px-10 py-4 rounded-sm">Hubungi Sales</a>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useReveal } from '../composables/useReveal.js'
useReveal()
</script>