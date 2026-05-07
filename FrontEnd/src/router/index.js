import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../pages/Dashboard.vue'
import Login from '../pages/Login.vue'
import Register from '../pages/Register.vue'

const routes = [{
        path: '/',
        component: Dashboard,
        meta: { requiresAuth: true } // ← halaman yang butuh login
    },
    {
        path: '/login',
        component: Login
    },
    {
        path: '/register',
        name: 'Register',
        component: Register
    },
]

const router = createRouter({
    history: createWebHistory(),
    routes,
})

// Cek sebelum pindah halaman
router.beforeEach((to, from, next) => {
    const isLoggedIn = localStorage.getItem('user_id')

    if (to.meta.requiresAuth && !isLoggedIn) {
        next('/login') // redirect ke login kalau belum login
    } else {
        next()
    }
})

export default router