import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../pages/Dashboard.vue'
import Login from '../pages/Login.vue'
import Register from '../pages/Register.vue'

const routes = [{
        path: '/login',
        name: 'login',
        component: Login,

    },
    {
        path: '/register',
        name: 'Register',
        component: Register
    },
    {
        path: '/',
        name: 'Dashboard',
        component: Dashboard,
        meta: { requiresAuth: true },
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