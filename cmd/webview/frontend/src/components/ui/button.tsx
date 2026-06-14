import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '~/lib/utils';

export const buttonVariants = cva(
  'inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-vision-accent disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        default: 'bg-vision-accent text-white hover:bg-vision-accent/90',
        destructive: 'bg-vision-red text-white hover:bg-vision-red/90',
        outline: 'border border-vision-border bg-transparent hover:bg-vision-surface',
        secondary: 'bg-vision-surface text-vision-text hover:bg-vision-surface/80',
        ghost: 'hover:bg-vision-surface',
        link: 'text-vision-accent underline-offset-4 hover:underline',
      },
      size: {
        default: 'h-9 px-4 py-2',
        sm: 'h-8 rounded-md px-3 text-xs',
        lg: 'h-10 rounded-md px-8',
        icon: 'h-9 w-9',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  }
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  children: React.ReactNode;
}

export function Button(props: ButtonProps) {
  const { class: className, variant, size, children, ...rest } = props;
  return (
    <button
      class={cn(buttonVariants({ variant, size, class: className }))}
      {...rest}
    >
      {children}
    </button>
  );
}
