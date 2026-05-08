<template>
  <div class="min-h-screen" style="background:#0a0906; color:#f0ead6">

    <!-- Sidebar -->
    <aside class="fixed top-0 left-0 h-screen w-56 flex flex-col"
           style="background:#111009; border-right:1px solid rgba(201,168,76,0.1)">
      <!-- Logo -->
      <div class="flex items-center gap-2 px-6 py-5" style="border-bottom:1px solid rgba(201,168,76,0.1)">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
          <path d="M12 2L2 7l10 5 10-5-10-5z" fill="#c9a84c"/>
          <path d="M2 17l10 5 10-5M2 12l10 5 10-5" stroke="#c9a84c" stroke-width="1.5"/>
        </svg>
        <span class="font-display text-lg font-semibold tracking-wider" style="color:#f0ead6">Nuvora</span>
      </div>

      <!-- Nav -->
      <nav class="flex flex-col gap-1 px-3 py-4 flex-1">
        <a v-for="item in navItems" :key="item.label" href="#"
           class="flex items-center gap-3 px-3 py-2.5 rounded-sm text-sm transition-colors"
           :style="item.active
             ? 'background:rgba(201,168,76,0.1); color:#c9a84c'
             : 'color:#6b6555'">
          <span>{{ item.icon }}</span>
          {{ item.label }}
        </a>
      </nav>
      <!-- User -->
      <div class="px-4 py-4" style="border-top:1px solid rgba(201,168,76,0.1)">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold"
              style="background:linear-gradient(135deg,#c9a84c,#e8c97a); color:#0a0906">A</div>
          <div>
            <div class="text-sm" style="color:#f0ead6">Admin</div>
            <div class="text-xs" style="color:#6b6555">admin@nuvora.id</div>
          </div>
        </div>
        <!-- Tombol logout -->
        <button @click="logout"
                class="w-full py-2 rounded-sm text-xs tracking-widest uppercase transition-colors"
                style="border:1px solid rgba(201,168,76,0.2); color:#6b6555"
                @mouseenter="e => e.target.style.color='#c9a84c'"
                @mouseleave="e => e.target.style.color='#6b6555'">
          Keluar
        </button>
      </div>
    </aside>

    <!-- Main content -->
    <main class="ml-56 p-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="section-num mb-1">Dashboard</div>
        <h1 class="font-display text-4xl font-light" style="color:#f0ead6">
          Selamat datang kembali 👋
        </h1>
      </div>

      <!-- Stat cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <div v-for="stat in stats" :key="stat.label"
             class="p-5 rounded-sm"
             style="background:#1a180f; border:1px solid rgba(201,168,76,0.12)">
          <div class="text-xl mb-3">{{ stat.icon }}</div>
          <div class="font-display text-3xl font-semibold text-gold-gradient mb-1">{{ stat.value }}</div>
          <div class="text-xs tracking-wide" style="color:#6b6555">{{ stat.label }}</div>
          <div class="text-xs mt-1" :style="{ color: stat.up ? '#4ade80' : '#f87171' }">
            {{ stat.up ? '▲' : '▼' }} {{ stat.change }}
          </div>
        </div>
      </div>

      <!-- Chart placeholder -->
      <div class="rounded-sm p-6 mb-6"
           style="background:#1a180f; border:1px solid rgba(201,168,76,0.12)">
        <div class="flex items-center justify-between mb-6">
          <h2 class="font-display text-xl font-semibold" style="color:#f0ead6">Pendapatan Bulanan</h2>
          <span class="tag">2025</span>
        </div>

        <!-- Simple bar chart dari data dummy -->
        <div class="flex items-end gap-2 h-40">
          <div v-for="(bar, i) in chartData" :key="i"
               class="flex-1 rounded-t-sm relative group cursor-pointer transition-all duration-300"
               :style="{
                 height: (bar.value / maxChart * 100) + '%',
                 background: bar.active
                   ? 'linear-gradient(180deg,#e8c97a,#c9a84c)'
                   : 'rgba(201,168,76,0.2)'
               }"
               @mouseenter="bar.active = true"
               @mouseleave="bar.active = false">
            <div class="absolute -top-7 left-1/2 -translate-x-1/2 text-xs opacity-0 group-hover:opacity-100 transition-opacity whitespace-nowrap"
                 style="color:#c9a84c">
              {{ bar.label }}
            </div>
          </div>
        </div>
        <div class="flex gap-2 mt-2">
          <div v-for="(bar, i) in chartData" :key="i"
               class="flex-1 text-center text-xs" style="color:#6b6555">{{ bar.month }}</div>
        </div>
      </div>

      <!-- Table -->
      <div class="rounded-sm p-6"
           style="background:#1a180f; border:1px solid rgba(201,168,76,0.12)">
        <h2 class="font-display text-xl font-semibold mb-5" style="color:#f0ead6">Transaksi Terbaru</h2>
        <table class="w-full text-sm">
          <thead>
            <tr style="border-bottom:1px solid rgba(201,168,76,0.1)">
              <th class="text-left pb-3 text-xs tracking-widest uppercase font-normal" style="color:#6b6555">Nama</th>
              <th class="text-left pb-3 text-xs tracking-widest uppercase font-normal" style="color:#6b6555">Jumlah</th>
              <th class="text-left pb-3 text-xs tracking-widest uppercase font-normal" style="color:#6b6555">Status</th>
              <th class="text-left pb-3 text-xs tracking-widest uppercase font-normal" style="color:#6b6555">Tanggal</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="tx in transactions" :key="tx.id"
                style="border-bottom:1px solid rgba(201,168,76,0.05)">
              <td class="py-3" style="color:#f0ead6">{{ tx.name }}</td>
              <td class="py-3 font-display" style="color:#c9a84c">{{ tx.amount }}</td>
              <td class="py-3">
                <span class="text-xs px-2 py-1 rounded-sm"
                      :style="tx.status === 'Sukses'
                        ? 'background:rgba(74,222,128,0.1); color:#4ade80'
                        : 'background:rgba(248,113,113,0.1); color:#f87171'">
                  {{ tx.status }}
                </span>
              </td>
              <td class="py-3 text-xs" style="color:#6b6555">{{ tx.date }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </main>

  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter() 

const logout = () => {
  // logout 
  localStorage.removeItem('user_id')
  router.push('/login')
}

const navItems = [
  { icon: '📊', label: 'Dashboard', active: true },
  { icon: '👥', label: 'Pengguna',  active: false },
  { icon: '📈', label: 'Laporan',   active: false },
  { icon: '⚙️', label: 'Pengaturan', active: false },
]

const stats = [
  { icon: '💰', value: 'Rp 48.2M', label: 'Total Pendapatan', change: '12% vs bulan lalu', up: true },
  { icon: '👥', value: '2.847',    label: 'Total Pengguna',   change: '8% vs bulan lalu',  up: true },
  { icon: '📦', value: '1.293',    label: 'Transaksi',        change: '3% vs bulan lalu',  up: true },
  { icon: '📉', value: '1.8%',     label: 'Churn Rate',       change: '0.2% vs bulan lalu', up: false },
]

const chartData = ref([
  { month: 'Jan', value: 40, label: 'Rp 40M', active: false },
  { month: 'Feb', value: 28, label: 'Rp 28M', active: false },
  { month: 'Mar', value: 55, label: 'Rp 55M', active: false },
  { month: 'Apr', value: 48, label: 'Rp 48M', active: false },
  { month: 'Mei', value: 70, label: 'Rp 70M', active: false },
  { month: 'Jun', value: 62, label: 'Rp 62M', active: false },
  { month: 'Jul', value: 80, label: 'Rp 80M', active: false },
  { month: 'Agu', value: 75, label: 'Rp 75M', active: false },
  { month: 'Sep', value: 90, label: 'Rp 90M', active: false },
  { month: 'Okt', value: 85, label: 'Rp 85M', active: false },
  { month: 'Nov', value: 95, label: 'Rp 95M', active: false },
  { month: 'Des', value: 48, label: 'Rp 48M', active: false },
])

const maxChart = computed(() => Math.max(...chartData.value.map(b => b.value)))

const transactions = [
  { id: 1, name: 'Rafi Kurniawan',  amount: 'Rp 2.400.000', status: 'Sukses', date: '06 Mei 2025' },
  { id: 2, name: 'Sari Indah',      amount: 'Rp 800.000',   status: 'Sukses', date: '05 Mei 2025' },
  { id: 3, name: 'Budi Santoso',    amount: 'Rp 3.200.000', status: 'Gagal',  date: '04 Mei 2025' },
  { id: 4, name: 'Dewi Lestari',    amount: 'Rp 1.500.000', status: 'Sukses', date: '03 Mei 2025' },
  { id: 5, name: 'Agus Prasetyo',   amount: 'Rp 960.000',   status: 'Sukses', date: '02 Mei 2025' },
]
</script>