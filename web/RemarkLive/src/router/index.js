import { createRouter, createWebHistory } from 'vue-router'

const routes = [
    // ====== 登录页面 ======
    {
        path: '/login',
        name: 'Login',
        component: () => import('../Login.vue')
    },

    // ====== 主区域（带导航栏，由 App.vue 的 v-if 控制） ======
    {
        path: '/',
        name: 'Home',
        component: () => import('../components/HomePage.vue')
    },
    {
        path: '/lobby',
        name: 'Lobby',
        component: () => import('../components/LobbyPage.vue')
    },
    {
        path: '/hot',
        name: 'Hot',
        component: () => import('../components/HotPage.vue'),
        children: [
            { path: '', name: 'HotAll', component: () => import('../components/HotList/Allhot.vue') },
            { path: 'thing', name: 'HotThing', component: () => import('../components/HotList/Thinglist.vue') },
            { path: 'human', name: 'HotHuman', component: () => import('../components/HotList/Humanlist.vue') },
            { path: 'object', name: 'HotObject', component: () => import('../components/HotList/Objectlist.vue') }
        ]
    },
    {
        path: '/publish',
        name: 'Publish',
        component: () => import('../components/publishPage.vue'),
        meta: { requiresAuth: true }
    },

    // ====== 独立页面（无导航栏） ======
    {
        path: '/myhome',
        name: 'MyHome',
        component: () => import('../Home.vue'),
        meta: { requiresAuth: true }
    },
    {
        path: '/project',
        name: 'Project',
        component: () => import('../projects.vue'),
        props: route => ({ uid: route.query.uid })
    },
    {
        path: '/search',
        name: 'Search',
        component: () => import('../Search.vue'),
        meta: { requiresAuth: true }
    },

    // 404 兜底
    {
        path: '/:pathMatch(.*)*',
        redirect: '/'
    }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

// 路由守卫：需要登录的页面未登录时跳转登录页
router.beforeEach((to, from, next) => {
    if (to.meta.requiresAuth && !localStorage.getItem('account')) {
        next('/login')
    } else {
        next()
    }
})

export default router
