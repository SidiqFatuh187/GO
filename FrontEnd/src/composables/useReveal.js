import { onMounted, onUnmounted } from 'vue'

export function useReveal() {
    const check = () => {
        document.querySelectorAll('.reveal').forEach(el => {
            if (el.getBoundingClientRect().top < window.innerHeight - 80) {
                el.classList.add('visible')
            }
        })
    }

    onMounted(() => {
        window.addEventListener('scroll', check, { passive: true })
        setTimeout(check, 120)
    })

    onUnmounted(() => {
        window.removeEventListener('scroll', check)
    })
}