// src/router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import MainLayout from '@/components/layout/MainLayout.vue'

const router = createRouter({
    history: createWebHistory(),
    routes: [
        {
            path: '/',
            component: MainLayout,
            children: [
                {
                    path: '',
                    name: 'Dashboard',
                    component: () => import('@/views/DashboardView.vue'),
                },
                {
                    path: 'endpoints',
                    name: 'Endpoints',
                    component: () => import('@/views/EndpointsView.vue'),
                },
                {
                    path: '/remote-control/:id',
                    name: 'RemoteControl',
                    component: () => import('@/views/RemoteControlView.vue'),
                },
            ],
        },
    ],
})

export default router