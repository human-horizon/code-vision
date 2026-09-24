import { tv, type VariantProps } from 'tailwind-variants'

export const spinner = tv({
    base: 'animate-pulse text-2xl',
    variants: {
        tone: {
            accent: 'text-yellow',
            muted: 'text-fg-muted',
        },
    },
    defaultVariants: {
        tone: 'accent',
    },
})

export interface SpinnerProps extends VariantProps<typeof spinner> {
    label?: string
}

export function Spinner(props: SpinnerProps) {
    return (
        <div class="text-center">
            <div class={spinner({ tone: props.tone })}>⏳</div>
            {props.label && <div class="mt-2 text-fg-muted">{props.label}</div>}
        </div>
    )
}
