<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Guacamole from 'guacamole-common-js'
import { Keyboard as KeyboardIcon, MousePointer2 } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const displayRef = ref<HTMLDivElement | null>(null)
let client: any = null
let tunnel: any = null

onMounted(() => {
    const deviceId = route.params.id
    if (!deviceId) return

    // 1. Manually construct the base URL
    const baseUrl = `ws://${window.location.hostname}:8080/api/v1/ws/guacamole`
    // 2. Use URLSearchParams to ensure the format is 100% correct
    const params = new URLSearchParams({
        device_id: deviceId.toString(),
        width: Math.floor(window.innerWidth).toString(),
        height: Math.floor(window.innerHeight).toString(),
        dpi: Math.floor(window.devicePixelRatio * 96).toString()
    })

    const finalUrl = `${baseUrl}?${params.toString()}`

    console.log("Connecting to:", finalUrl)

    // 3. Pass the FINAL string to the tunnel
    const tunnelUrl = finalUrl
    tunnel = new Guacamole.WebSocketTunnel(tunnelUrl)
    client = new Guacamole.Client(tunnel)

    if (displayRef.value) {
        displayRef.value.innerHTML = ""
        displayRef.value.appendChild(client.getDisplay().getElement())
    }

    client.onerror = (error: any) => {
        console.error("Guacamole Error:", error)
    }

    client.onstatechange = (state: number) => {
        const states = ["IDLE", "CONNECTING", "WAITING", "CONNECTED", "DISCONNECTING", "DISCONNECTED"]
        console.log("Status:", states[state])
    }

    try {
        client.connect("")
    } catch (error) {
        console.error("Connection failed:", error)
        return
    }

    // 8. Setup Mouse input injection
    const displayElement = client.getDisplay().getElement()
    const mouse = new Guacamole.Mouse(displayElement)

    // Always send mouse events
    mouse.onmousedown = mouse.onmouseup = mouse.onmousemove = (state: any) => {
        client.sendMouseState(state)
    }

    // 9. Setup Keyboard input injection
    const keyboard = new Guacamole.Keyboard(document)
    keyboard.onkeydown = (keysym: any) => {
        client.sendKeyEvent(1, keysym)
    }
    keyboard.onkeyup = (keysym: any) => {
        client.sendKeyEvent(0, keysym)
    }

    // 10. Auto-resize handler
    window.onresize = () => {
        if (client) {
            client.sendSize(window.innerWidth, window.innerHeight)
        }
    }

    onUnmounted(() => {
        if (client) client.disconnect()
    })
})

</script>

<template>
    <div class="h-screen w-full bg-slate-950 flex flex-col items-center justify-center p-12 overflow-hidden relative font-sans">
        <!-- Floating Status Bar -->
        <div class="absolute top-6 left-1/2 -translate-x-1/2 z-50 flex items-center space-x-4 bg-slate-900/90 border border-slate-700/50 px-5 py-2.5 rounded-full shadow-2xl backdrop-blur-xl animate-in fade-in slide-in-from-top-4 duration-500">
            <div class="flex items-center space-x-2">
                <div class="bg-emerald-500 shadow-[0_0_12px_rgba(16,185,129,0.5)] w-2.5 h-2.5 rounded-full animate-pulse"></div>
                <span class="text-xs font-bold tracking-wider uppercase text-emerald-400">
                    Live Session
                </span>
            </div>
            
            <div class="h-4 w-px bg-slate-700"></div>

            <div class="flex items-center space-x-3 text-[10px] font-medium text-slate-400">
                <span>Direct Input Mode</span>
            </div>

            <button @click="router.push('/endpoints')" class="group flex items-center space-x-2 bg-red-500/10 hover:bg-red-500 px-3 py-1.5 rounded-full transition-all duration-300 border border-red-500/30">
                <span class="text-[10px] font-bold text-red-500 group-hover:text-white uppercase tracking-tighter">Exit</span>
            </button>
        </div>

        <!-- RDP Container -->
        <div class="relative w-full h-full max-w-[1400px] max-h-[800px] bg-black border-4 border-slate-800 shadow-[0_0_100px_rgba(0,0,0,0.8)] rounded-2xl overflow-hidden transition-all duration-700 ring-4 ring-emerald-500/10">
            
            <div id="displayRef" ref="displayRef" class="w-full h-full overflow-hidden block isolate cursor-none shadow-inner"></div>
            
            <!-- Contextual Indicators Overlay -->
            <div class="absolute bottom-6 right-6 flex items-center space-x-3 opacity-40 hover:opacity-100 transition-opacity">
                <div class="p-2 bg-slate-900 border border-slate-700 rounded-lg">
                    <MousePointer2 class="w-4 h-4 text-slate-300" />
                </div>
                <div class="p-2 bg-slate-900 border border-slate-700 rounded-lg">
                    <KeyboardIcon class="w-4 h-4 text-slate-300" />
                </div>
            </div>
        </div>
    </div>
</template>

<style>
/* 
    DO NOT apply display: flex or max-width to Guacamole's internal canvases!
    Guacamole relies on strict position:absolute layered rendering.
    If you flex its inner wrapper, the base canvas layer gets pushed out of bounds / hidden,
    leaving only the absolute-positioned mouse canvas visible.
*/
#displayRef > div {
    /* Let Guacamole manage its wrapper, but ensure it scales */
    width: 100%;
    height: 100%;
    position: relative;
}

#displayRef canvas {
    cursor: none; /* Hide browser cursor, Guacamole will show the remote one */
}
</style>