// Vite Plus can't look inside .vue files. vue-tsc can, and uses their real types instead of this one.
declare module '*.vue' {
    import type { DefineComponent } from 'vue';

    const component: DefineComponent;
    export default component;
}
