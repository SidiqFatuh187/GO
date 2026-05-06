<template>
  <section class="py-32 px-6 lg:px-12 max-w-7xl mx-auto">
    <div class="mb-20 text-center reveal">
      <div class="section-num mb-4">01 — Fitur Unggulan</div>
      <h2 class="font-display text-5xl md:text-6xl font-light mb-6" style="color:#f0ead6">
        Dirancang untuk<br/>
        <span class="text-gold-gradient font-semibold italic">Kecepatan &amp; Presisi</span>
      </h2>
      <p class="max-w-xl mx-auto" style="color:#6b6555">
        Setiap fitur dibangun dengan mempertimbangkan produktivitas nyata — bukan sekadar tampilan.
      </p>
    </div>

    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-5">
      <div
        v-for="(feature, i) in features"
        :key="feature.title"
        class="feature-card p-8 rounded-sm reveal"
        :style="{ transitionDelay: `${i * 80}ms` }"
      >
        <div class="text-2xl mb-5">{{ feature.icon }}</div>
        <h3 class="font-display text-xl font-semibold mb-3" style="color:#f0ead6">{{ feature.title }}</h3>
        <p class="text-sm leading-relaxed" style="color:#6b6555">{{ feature.desc }}</p>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useReveal } from '../composables/useReveal.js'

const features = [
  { icon: '⚡', title: 'Otomatisasi Cerdas',   desc: 'Otomatiskan tugas berulang dengan AI yang memahami konteks bisnis Anda secara mendalam.' },
  { icon: '🧠', title: 'Analitik Prediktif',   desc: 'Ambil keputusan berbasis data dengan model prediktif yang terus belajar dan berkembang.' },
  { icon: '🔒', title: 'Keamanan Enterprise',  desc: 'Enkripsi end-to-end, compliance SOC2 & ISO 27001, serta kontrol akses granular.' },
  { icon: '🔗', title: 'Integrasi Seamless',   desc: 'Terhubung dengan 200+ tool favorit Anda — Slack, Notion, HubSpot, dan lainnya.' },
  { icon: '📊', title: 'Dashboard Real-time',  desc: 'Pantau KPI dan metrik bisnis dalam satu tampilan yang bersih dan mudah dipahami.' },
  { icon: '🤝', title: 'Kolaborasi Tim',       desc: 'Ruang kerja bersama dengan permission berbasis peran untuk tim dari berbagai skala.' },
]

useReveal()
</script>

<style scoped>
.feature-card {
  background: linear-gradient(135deg, rgba(26,24,15,0.8) 0%, rgba(17,16,9,0.8) 100%);
  border: 1px solid rgba(201,168,76,0.12);
  transition: border-color 0.3s ease, transform 0.3s ease, box-shadow 0.3s ease;
}
.feature-card:hover {
  border-color: rgba(201,168,76,0.35);
  transform: translateY(-4px);
  box-shadow: 0 20px 60px rgba(201,168,76,0.08);
}
</style>