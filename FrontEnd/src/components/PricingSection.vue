<template>
  <section class="py-32 px-6 lg:px-12 max-w-7xl mx-auto">
    <div class="mb-16 text-center reveal">
      <div class="section-num mb-4">04 — Harga</div>
      <h2 class="font-display text-5xl md:text-6xl font-light mb-4" style="color:#f0ead6">
        Harga yang <span class="text-gold-gradient font-semibold italic">transparan</span>
      </h2>
      <p style="color:#6b6555">Tidak ada biaya tersembunyi. Tidak ada kejutan.</p>

      <!-- Annual toggle -->
      <div class="flex items-center justify-center gap-4 mt-8">
        <span class="text-sm transition-colors" :style="{ color: !annual ? '#f0ead6' : '#6b6555' }">Bulanan</span>
        <button @click="annual = !annual" class="w-12 h-6 rounded-full relative transition-colors duration-300"
                :style="{ background: annual ? 'rgba(201,168,76,0.7)' : '#1a180f' }">
          <div class="absolute top-1 w-4 h-4 rounded-full transition-all duration-300"
               :style="{ background:'#f0ead6', left: annual ? '28px' : '4px' }"></div>
        </button>
        <span class="text-sm transition-colors" :style="{ color: annual ? '#f0ead6' : '#6b6555' }">
          Tahunan <span style="color:#c9a84c; font-size:0.75rem">-20%</span>
        </span>
      </div>
    </div>

    <div class="grid md:grid-cols-3 gap-6 max-w-5xl mx-auto">
      <div
        v-for="(plan, i) in plans"
        :key="plan.name"
        class="pricing-card rounded-sm p-8 reveal"
        :class="{ featured: plan.featured }"
        :style="{ transitionDelay: `${i * 80}ms` }"
      >
        <div v-if="plan.featured" class="tag mb-4">Paling Populer</div>
        <div class="text-xs tracking-widest uppercase mb-3" style="color:#6b6555">{{ plan.name }}</div>
        <div class="font-display text-5xl font-semibold mb-1" style="color:#f0ead6; line-height:1">
          <template v-if="plan.isCustom">Kustom</template>
          <template v-else>
            Rp {{ annual ? plan.priceAnnual : plan.price }}
            <span class="text-base font-sans font-light" style="color:#6b6555">/bln</span>
          </template>
        </div>
        <p class="text-xs mb-8" style="color:#6b6555">{{ plan.desc }}</p>
        <div class="gold-line mb-8 opacity-20"></div>
        <ul class="space-y-3 mb-10">
          <li v-for="feat in plan.features" :key="feat" class="flex items-start gap-2 text-sm" style="color:rgba(240,234,214,0.7)">
            <svg width="14" height="14" viewBox="0 0 14 14" fill="none" class="mt-0.5 shrink-0">
              <path d="M2 7l3.5 3.5L12 3" stroke="#c9a84c" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            {{ feat }}
          </li>
        </ul>
        <a href="#" :class="plan.featured ? 'btn-primary' : 'btn-ghost'" class="block text-center px-6 py-3 rounded-sm">
          Mulai Sekarang
        </a>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref } from 'vue'
import { useReveal } from '../composables/useReveal.js'

const annual = ref(false)

const plans = [
  {
    name: 'Starter', price: '299K', priceAnnual: '239K', isCustom: false,
    desc: 'Sempurna untuk tim kecil', featured: false,
    features: ['5 pengguna', '10 otomatisasi', 'Integrasi dasar', 'Dukungan email', 'Dashboard standar'],
  },
  {
    name: 'Professional', price: '799K', priceAnnual: '639K', isCustom: false,
    desc: 'Untuk tim yang ingin berkembang pesat', featured: true,
    features: ['25 pengguna', 'Otomatisasi tak terbatas', '200+ integrasi', 'Dukungan prioritas 24/7', 'Analitik lanjutan', 'Custom domain'],
  },
  {
    name: 'Enterprise', price: '', priceAnnual: '', isCustom: true,
    desc: 'Solusi skala enterprise', featured: false,
    features: ['Pengguna tak terbatas', 'Infrastruktur dedicated', 'SLA 99.99%', 'Onboarding personal', 'Kontrak kustom'],
  },
]

useReveal()
</script>

<style scoped>
.pricing-card {
  background: linear-gradient(160deg, rgba(26,24,15,0.9) 0%, rgba(17,16,9,0.9) 100%);
  border: 1px solid rgba(201,168,76,0.1);
  transition: all 0.3s ease;
}
.pricing-card.featured {
  border-color: rgba(201,168,76,0.45);
  box-shadow: 0 0 60px rgba(201,168,76,0.1);
}
.pricing-card:hover:not(.featured) {
  border-color: rgba(201,168,76,0.25);
}
</style>