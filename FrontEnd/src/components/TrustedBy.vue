<template>
  <div class="py-12 overflow-hidden" style="border-top:1px solid rgba(201,168,76,0.1); border-bottom:1px solid rgba(201,168,76,0.1)">
    <p class="text-center text-xs tracking-widest uppercase mb-8" style="color:#6b6555">
      Dipercaya oleh perusahaan terkemuka
    </p>
    <div class="overflow-hidden">
      <div class="marquee-track gap-16 px-8">
        <span
          v-for="(logo, i) in doubledLogos"
          :key="i"
          class="logo-item whitespace-nowrap px-8"
        >{{ logo }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const logos = ['Tokopedia', 'Gojek', 'Traveloka', 'Bukalapak', 'Blibli', 'OVO', 'Dana']
const doubledLogos = computed(() => [...logos, ...logos])
</script>

<style scoped>
.logo-item {
  font-family: 'Cormorant Garamond', serif;
  font-size: 1.1rem;
  letter-spacing: 0.15em;
  color: #f0ead6;
  opacity: 0.3;
  transition: opacity 0.3s;
  filter: saturate(0);
}
.logo-item:hover { opacity: 0.6; }
</style>