export default defineAppConfig({
  ui: {
    colors: {
      primary: 'blue',
      neutral: 'zinc',
    },
    button: {
      defaultVariants: {
        color: 'primary',
        variant: 'solid',
      },
    },
    skeleton: {
      base: 'rounded-md bg-elevated skeleton-shimmer',
    },
    icons: {
      loading: 'i-lucide-loader-2',
    },
    input: {
      slots: {
        root: 'relative flex items-center w-full [&_input]:transition-shadow [&_input]:duration-200',
      },
    },
    textarea: {
      slots: {
        root: '[&_textarea]:transition-shadow [&_textarea]:duration-200',
      },
    },
    inputNumber: {
      slots: {
        root: 'relative flex items-center w-full [&_input]:transition-shadow [&_input]:duration-200',
      },
    },
    select: {
      slots: {
        base: 'transition-all duration-200',
        trailingIcon: 'group-data-[state=open]:rotate-180 transition-transform',
      },
      compoundVariants: [{
        color: 'primary' as const,
        variant: ['outline' as const, 'subtle' as const],
        class: 'focus:ring-1 focus:ring-inset focus:ring-accented data-[state=open]:ring-primary data-[state=open]:ring-2',
      }],
    },
  },
})
