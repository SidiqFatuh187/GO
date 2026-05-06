<template>
  <section class="py-32 px-6 lg:px-12 max-w-7xl mx-auto">
    <!-- Divider -->
    <div class="gold-line opacity-30 mb-32"></div>

    <div class="mb-20 text-center reveal">
      <div class="section-num mb-4">02 — Cara Kerja</div>
      <h2 class="font-display text-5xl md:text-6xl font-light" style="color:#f0ead6">
        Tiga langkah<br/>
        <span class="text-gold-gradient font-semibold italic">menuju hasil terbaik</span>
      </h2>
    </div>

    <div class="grid md:grid-cols-3 gap-12">
      <div
        v-for="(step, i) in steps"
        :key="step.title"
        class="reveal"
        :style="{ transitionDelay: `${i * 100}ms` }"
      >
        <div class="font-display text-7xl font-light mb-4" style="color:rgba(201,168,76,0.2); line-height:1">
          0{{ i + 1 }}
        </div>
        <div class="gold-line mb-6 opacity-30 w-12"></div>
        <h3 class="font-display text-2xl font-semibold mb-3" style="color:#f0ead6">{{ step.title }}</h3>
        <p class="text-sm leading-relaxed" style="color:#6b6555">{{ step.desc }}</p>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useReveal } from '../composables/useReveal.js'

const steps = [
  { title: 'Hubungkan Data',   desc: 'Integrasikan sumber data Anda dalam hitungan menit. Tidak perlu keahlian teknis.' },
  { title: 'Konfigurasikan AI', desc: 'Sesuaikan model AI dengan kebutuhan spesifik bisnis Anda menggunakan antarmuka tanpa kode.' },
  { title: 'Raih Hasil',       desc: 'Saksikan produktivitas melonjak sementara tim Anda fokus pada pekerjaan yang benar-benar penting.' },
]

useReveal()
</script>