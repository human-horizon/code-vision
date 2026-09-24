import type { JSX } from 'solid-js'
import { splitProps } from 'solid-js'
import { tv, type VariantProps } from 'tailwind-variants'

export const badge = tv({
    base: 'inline-flex items-center rounded px-1.5 py-0.5 text-xs font-medium',
    variants: {
        tone: {
            orange: 'bg-bg-muted text-orange',
            green: 'bg-bg-muted text-green',
            blue: 'bg-bg-muted text-blue',
            muted: 'bg-bg-muted text-fg-muted',
        },
    },
    defaultVariants: {
        tone: 'muted',
    },
})

export interface BadgeProps extends JSX.HTMLAttributes<HTMLSpanElement>, VariantProps<typeof badge> {}

export function Badge(props: BadgeProps) {
    const [local, rest] = splitProps(props, ['tone', 'class'])
    return <span class={badge({ tone: local.tone, class: local.class })} {...rest} />
}
