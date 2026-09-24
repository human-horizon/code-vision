import type { JSX } from 'solid-js'
import { splitProps } from 'solid-js'
import { tv, type VariantProps } from 'tailwind-variants'

export const panel = tv({
    base: 'h-full overflow-auto bg-bg-soft p-2',
    variants: {
        bordered: {
            true: 'border-r border-border-strong',
            false: '',
        },
    },
    defaultVariants: {
        bordered: true,
    },
})

export const panelTitle = tv({
    base: 'mb-2 px-2 text-xs font-bold uppercase tracking-wider text-fg-muted',
})

export interface PanelProps extends JSX.HTMLAttributes<HTMLElement>, VariantProps<typeof panel> {}

export function Panel(props: PanelProps) {
    const [local, rest] = splitProps(props, ['bordered', 'class'])
    return <aside class={panel({ bordered: local.bordered, class: local.class })} {...rest} />
}

export function PanelTitle(props: JSX.HTMLAttributes<HTMLHeadingElement>) {
    const [local, rest] = splitProps(props, ['class'])
    return <h3 class={panelTitle({ class: local.class })} {...rest} />
}
