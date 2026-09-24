import type { JSX } from 'solid-js'
import { splitProps } from 'solid-js'
import { tv, type VariantProps } from 'tailwind-variants'

export const tab = tv({
    base: 'rounded-t-lg px-4 py-2 text-sm font-medium transition-colors',
    variants: {
        active: {
            true: 'bg-bg-soft text-yellow',
            false: 'text-fg-muted hover:bg-bg-muted hover:text-fg',
        },
    },
    defaultVariants: {
        active: false,
    },
})

export interface TabProps extends JSX.ButtonHTMLAttributes<HTMLButtonElement>, VariantProps<typeof tab> {}

export function Tab(props: TabProps) {
    const [local, rest] = splitProps(props, ['active', 'class'])
    return <button class={tab({ active: local.active, class: local.class })} {...rest} />
}
