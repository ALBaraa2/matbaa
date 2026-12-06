export type ButtonVariant = 'primary' | 'accent' | 'success' | 'secondary' | 'ghost' | 'danger';
export type ButtonSize = 'sm' | 'md';

const variants: Record<ButtonVariant, string> = {
    primary: 'bg-navy-900 text-white hover:bg-navy-800 disabled:bg-slate-300',
    accent: 'bg-accent-600 text-white hover:bg-accent-700 disabled:bg-slate-300',
    success: 'bg-emerald-700 text-white hover:bg-emerald-800 disabled:bg-slate-300',
    secondary: 'bg-white text-slate-700 border border-line hover:bg-slate-50 disabled:text-slate-400',
    ghost: 'text-accent-700 hover:bg-accent-50 disabled:text-slate-400',
    danger: 'bg-white text-red-700 border border-red-200 hover:bg-red-50',
};

const sizes: Record<ButtonSize, string> = {
    sm: 'h-8 px-3 text-[13px] gap-1.5',
    md: 'h-10 px-4 text-sm gap-2',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md') {
    return `inline-flex shrink-0 items-center justify-center whitespace-nowrap rounded-lg font-medium transition-colors disabled:cursor-not-allowed ${variants[variant]} ${sizes[size]}`;
}

/** Shared look for inputs, selects and textareas. */
export const controlClass =
    'w-full rounded-lg border border-line bg-white px-3 text-sm text-slate-800 placeholder:text-slate-400 hover:border-slate-300 focus:border-accent-600 focus:outline-none focus:ring-2 focus:ring-accent-100 aria-invalid:border-red-400';
