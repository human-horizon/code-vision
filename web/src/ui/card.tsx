import type { JSX } from 'solid-js'
import { splitProps } from 'solid-js'
import { tv, type VariantProps } from 'tailwind-variants'

export const card = tv({
    base: 'rounded-lg border border-border bg-bg-soft p-4',
    variants: {
        variant: {
            default: '',
            dashed: 'border-dashed bg-transparent',
        },
    },
    defaultVariants: {
        variant: 'default',
    },
})

export interface CardProps extends JSX.HTMLAttributes<HTMLDivElement>, VariantProps<typeof card> {}

export function Card(props: CardProps) {
    const [local, rest] = splitProps(props, ['variant', 'class'])
    return <div class={card({ variant: local.variant, class: local.class })} {...rest} />
}
