<template>
  <section class="py-32 px-6 lg:px-12" style="background:rgba(17,16,9,0.5)">
    <div class="max-w-7xl mx-auto">
      <div class="mb-16 text-center reveal">
        <div class="section-num mb-4">03 — Testimoni</div>
        <h2 class="font-display text-5xl md:text-6xl font-light" style="color:#f0ead6">
          Kata mereka<br/>
          <span class="text-gold-gradient font-semibold italic">tentang Nuvora</span>
        </h2>
      </div>

      <div class="grid md:grid-cols-3 gap-6">
        <div
          v-for="(t, i) in testimonials"
          :key="t.name"
          class="testimonial-card p-8 rounded-sm reveal"
          :style="{ transitionDelay: `${i * 100}ms` }"
        >
          <div class="flex gap-1 mb-5">
            <span v-for="n in 5" :key="n" style="color:#c9a84c; font-size:0.875rem">★</span>
          </div>
          <p class="font-display text-base leading-relaxed mb-6 italic font-light"
             style="color:rgba(240,234,214,0.8)">"{{ t.quote }}"</p>
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full flex items-center justify-center text-sm font-semibold shrink-0"
                 style="background:linear-gradient(135deg,#c9a84c,#e8c97a); color:#0a0906">
              {{ t.name[0] }}
            </div>
            <div>
              <div class="text-sm font-medium" style="color:#f0ead6">{{ t.name }}</div>
              <div class="text-xs" style="color:#6b6555">{{ t.role }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useReveal } from '../composables/useReveal.js'

const testimonials = [
  { quote: 'Nuvora mengubah cara tim kami bekerja. Apa yang dulu butuh tiga hari, kini selesai dalam dua jam.', name: 'Rafi Kurniawan', role: 'CTO, TechVenture ID' },
  { quote: 'Platform terbaik yang pernah kami gunakan. Onboarding mudah dan dukungannya luar biasa responsif.',  name: 'Sari Indah',     role: 'Head of Operations, Growfast' },
  { quote: 'ROI kami meningkat 340% dalam tiga bulan pertama. Tidak ada platform lain yang mampu memberikan hasil seperti ini.', name: 'Budi Santoso', role: 'CEO, Nusantara Digital' },
]

useReveal()
</script>

<style scoped>
.testimonial-card {
  background: rgba(26,24,15,0.5);
  border: 1px solid rgba(201,168,76,0.1);
  transition: border-color 0.3s ease, transform 0.3s ease;
}
.testimonial-card:hover {
  border-color: rgba(201,168,76,0.25);
  transform: translateY(-3px);
}
</style>