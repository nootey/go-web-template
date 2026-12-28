import "@fontsource-variable/figtree";
import "primeicons/primeicons.css";
import "./pkg/style/global.css";

import { createApp } from "vue";
import App from "./App.vue";
import router from "./pkg/router/router.ts";
import { createPinia } from "pinia";

// PrimeVue core + theme
import PrimeVue from "primevue/config";
import { AppPreset } from "./pkg/style/theme.ts";

// PrimeVue services & directives
import ConfirmationService from "primevue/confirmationservice";
import Tooltip from "primevue/tooltip";
import Ripple from "primevue/ripple";
import ToastService from "primevue/toastservice";

// After a deploy, an open tab asks for page files that no longer exist. The time check
// stops a reload loop when the file is still missing after the reload.
const CHUNK_RELOAD_KEY = "chunk-reload-at";
window.addEventListener("vite:preloadError", (event) => {
    const lastReload = Number(sessionStorage.getItem(CHUNK_RELOAD_KEY) ?? 0);
    if (Date.now() - lastReload < 10_000) return;

    event.preventDefault();
    sessionStorage.setItem(CHUNK_RELOAD_KEY, String(Date.now()));
    window.location.reload();
});

const app = createApp(App);

// Plugins
app.use(createPinia());
app.use(router);
app.use(PrimeVue, {
    theme: {
        preset: AppPreset,
        options: {
            prefix: "p",
            darkModeSelector: ".app-dark",
            // Must match the layer order declared in global.css.
            cssLayer: { name: "primevue", order: "theme, base, primevue" },
        },
    },
    ripple: true,
    pt: {
        panel: {
            root: { class: "rounded-2xl" },
            title: { class: "text-lg tracking-tight" },
            contentWrapper: { class: "min-w-0" },
        },
        dialog: {
            title: { class: "tracking-tight" },
        },
    },
});

app.use(ToastService);
app.use(ConfirmationService);

// Directives
app.directive("tooltip", Tooltip);
app.directive("ripple", Ripple);

app.mount("#app");
