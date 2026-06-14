import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '~/lib/utils';

export const cardVariants = cva(
  'rounded-lg border border-vision-border bg-vision-surface text-vision-text shadow-sm',
  {
    variants: {
      variant: {
        default: '',
        muted: 'bg-vision-bg',
        accent: 'border-vision-accent/50',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  }
);

export interface CardProps extends VariantProps<typeof cardVariants> {
  class?: string;
  children: React.ReactNode;
}

export function Card(props: CardProps) {
  const { class: className, variant, children, ...rest } = props;
  return (
    <div class={cn(cardVariants({ variant }), className)} {...rest}>
      {children}
    </div>
  );
}

export interface CardHeaderProps {
  class?: string;
  children: React.ReactNode;
}

export function CardHeader(props: CardHeaderProps) {
  return <div class="flex flex-col space-y-1.5 p-4">{props.children}</div>;
}

export interface CardTitleProps {
  class?: string;
  children: React.ReactNode;
}

export function CardTitle(props: CardTitleProps) {
  return <h3 class="text-lg font-semibold leading-none tracking-tight">{props.children}</h3>;
}

export interface CardContentProps {
  class?: string;
  children: React.ReactNode;
}

export function CardContent(props: CardContentProps) {
  return <div class="p-4 pt-0">{props.children}</div>;
}
