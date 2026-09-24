import type { JSX } from 'solid-js'
import { splitProps } from 'solid-js'
import { tv, type VariantProps } from 'tailwind-variants'

export const button = tv({
    base: 'inline-flex items-center justify-center gap-1 whitespace-nowrap rounded text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue disabled:pointer-events-none disabled:opacity-50',
    variants: {
        variant: {
            primary: 'bg-blue text-bg hover:bg-aqua',
            success: 'bg-green text-bg hover:bg-aqua',
            danger: 'text-red hover:text-orange',
            ghost: 'text-fg hover:bg-bg-muted',
        },
        size: {
            sm: 'px-2 py-0.5 text-xs',
            md: 'px-3 py-1 text-xs',
            lg: 'px-4 py-2 text-sm',
        },
    },
    defaultVariants: {
        variant: 'primary',
        size: 'md',
    },
})

export interface ButtonProps
    extends JSX.ButtonHTMLAttributes<HTMLButtonElement>,
        VariantProps<typeof button> {}

export function Button(props: ButtonProps) {
    const [local, rest] = splitProps(props, ['variant', 'size', 'class'])
    return <button class={button({ variant: local.variant, size: local.size, class: local.class })} {...rest} />
}
