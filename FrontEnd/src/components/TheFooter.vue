<template>
  <footer style="border-top:1px solid rgba(201,168,76,0.1)" class="py-16 px-6 lg:px-12">
    <div class="max-w-7xl mx-auto">
      <div class="grid grid-cols-2 md:grid-cols-5 gap-12 mb-16">
        <!-- Brand -->
        <div class="col-span-2">
          <div class="flex items-center gap-2 mb-4">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
              <path d="M12 2L2 7l10 5 10-5-10-5z" fill="#c9a84c"/>
              <path d="M2 17l10 5 10-5M2 12l10 5 10-5" stroke="#c9a84c" stroke-width="1.5"/>
            </svg>
            <span class="font-display text-lg font-semibold tracking-wider" style="color:#f0ead6">Nuvora</span>
          </div>
          <p class="text-sm leading-relaxed max-w-xs" style="color:#6b6555">
            Platform AI untuk tim modern yang ingin bergerak lebih cepat dan lebih cerdas.
          </p>
        </div>

        <!-- Link columns -->
        <div v-for="col in footerLinks" :key="col.heading">
          <h4 class="text-xs tracking-widest uppercase mb-5" style="color:rgba(201,168,76,0.7)">{{ col.heading }}</h4>
          <ul class="space-y-3">
            <li v-for="link in col.links" :key="link">
              <a href="#" class="text-sm hover-line transition-colors" style="color:#6b6555">{{ link }}</a>
            </li>
          </ul>
        </div>
      </div>

      <div class="gold-line opacity-20 mb-8"></div>

      <div class="flex flex-col md:flex-row justify-between items-center gap-4 text-xs" style="color:#6b6555">
        <p>© 2025 Nuvora. Seluruh hak cipta dilindungi.</p>
        <div class="flex gap-6">
          <a href="#" class="hover:text-cream transition-colors hover-line">Privasi</a>
          <a href="#" class="hover:text-cream transition-colors hover-line">Syarat</a>
          <a href="#" class="hover:text-cream transition-colors hover-line">Cookie</a>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup>
const footerLinks = [
  { heading: 'Produk',     links: ['Fitur', 'Harga', 'Changelog', 'Roadmap'] },
  { heading: 'Perusahaan', links: ['Tentang', 'Blog', 'Karier', 'Pers'] },
  { heading: 'Dukungan',   links: ['Dokumentasi', 'API', 'Komunitas', 'Status'] },
]
</script>