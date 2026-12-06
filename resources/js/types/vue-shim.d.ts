// Lets plain TypeScript tools (the linter's type check) import .vue files; vue-tsc reads the real components.
declare module '*.vue' {
    import type { DefineComponent } from 'vue';
    const component: DefineComponent;
    export default component;
}
