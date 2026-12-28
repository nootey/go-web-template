import type { RouteRecordRaw } from "vue-router";
import Login from "../../domains/auth/pages/Login.vue";

declare module "vue-router" {
    interface RouteMeta {
        title?: string;
        hideNavigation?: boolean;
        requiresAuth?: boolean;
        guestOnly?: boolean;
        requiresSignup?: boolean; // open only when the server allows sign up
        emailConfirmed?: boolean;
        permsAny?: string[]; // allow if the user has ANY of these
        permsAll?: string[]; // allow only if the user has ALL of these
    }
}

const routes: RouteRecordRaw[] = [
    {
        path: "/",
        name: "dashboard",
        meta: { title: "Dashboard", requiresAuth: true },
        component: () => import("../../domains/index/Dashboard.vue"),
    },
    {
        path: "/login",
        name: "login",
        meta: { title: "Login", guestOnly: true, hideNavigation: true },
        component: Login,
    },
    {
        path: "/signup",
        name: "sign.up",
        meta: { title: "Sign up", guestOnly: true, requiresSignup: true, hideNavigation: true },
        component: () => import("../../domains/auth/pages/SignUp.vue"),
    },
    {
        path: "/forgot-password",
        name: "forgot.password",
        meta: { title: "Forgot password", guestOnly: true, hideNavigation: true },
        component: () => import("../../domains/auth/pages/ForgotPassword.vue"),
    },
    {
        path: "/reset-password",
        name: "reset.password",
        meta: { title: "Reset password", hideNavigation: true },
        component: () => import("../../domains/auth/pages/ResetPassword.vue"),
    },
    {
        path: "/confirm-email",
        name: "confirm.email",
        meta: { title: "Confirm email", hideNavigation: true },
        component: () => import("../../domains/auth/pages/ConfirmEmail.vue"),
    },
    {
        path: "/:pathMatch(.*)*",
        name: "NotFound",
        component: () => import("../../domains/index/NotFound.vue"),
        meta: { title: "Not found" },
    },
];

export default routes;
